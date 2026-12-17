package evaluation

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/rp2709/gotopo/sg2"
	"github.com/rp2709/gotopo/utils"
	"github.com/rp2709/gotopo/viewsheds_generation"
	"github.com/rp2709/gotopo/vrt_reader"
	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-gpx"
)

/*
The data from the nano climatmeter is formatted like a CSV file using ';' as separator.
There might be multiple traces in one file.
Each trace starts with the device name and the column headers.
Then comes one datapoint per line until EOF or a new header.
*/

const (
	climatMeterDeviceHeader   = "NanoClimameter MSa-LECEA v.20260506"
	climatMeterColumnsHeaders = "aaaa-mm-dd hh:mm:ss;record;Latitude;Longitude;Altitude[m];Vitesse[km/h];Direction[deg];Temperature[C];Humidite[%];Pression[hPa];IR BOT[C];IR TOP[C];PM1[ug/m3];PM2.5[ug/m3];PM10[ug/m3];Bruit[dB];LuxHaut;LuxBas;DistGauche[cm];DistDroite[cm]"
)

const (
	colTime = iota
	colRecord
	colLatitude
	colLongitude
	colAltitude
	colVelocity
	colDirection
	colTemperature
	colHumidity
	colPressure
	colIRBottom
	colIRTop
	colPM1
	colPM25
	colPM10
	colNoise
	colLuxTop
	colLuxBottom
	colDistLeftCm
	colDistRightCm
	colCount
)

type climatMeterData []climatMeterTrace

type climatMeterTrace []climatMeterDataPoint

type climatMeterDataPoint struct {
	Time              time.Time
	Sequence          int
	Location          *geom.Point
	Altitude          float64
	Velocity          float64
	Direction         float64 // in degrees
	Temperature       float64 // C
	Humidity          float64 // %
	Pressure          float64 // hPa
	IrradiationTop    float64 // C
	IrradiationBottom float64 // C
	Pm1               float64 // ug/m3
	Pm2dot5           float64 // ug/m3
	Pm10              float64 // ug/m3
	Noise             float64 // dB
	LuminosityTop     float64 // lux
	LuminosityBot     float64 // lux
	DistanceLeft      float64 // m
	DistanceRight     float64 // m
}

func (data climatMeterData) SetCrsTo(epsg int) error {
	var srcEpsg int
	hasPoint := false
	for _, trace := range data {
		for _, dataPoint := range trace {
			if dataPoint.Location == nil {
				return fmt.Errorf("cannot convert a dataset point with a nil location")
			}
			if !hasPoint {
				srcEpsg = dataPoint.Location.SRID()
				hasPoint = true
			}
		}
	}
	if !hasPoint {
		return nil
	}

	conversion, err := utils.GetProj(srcEpsg, epsg)
	if err != nil {
		return err
	}

	converted := make(map[*geom.Point]*geom.Point)
	for _, trace := range data {
		for _, dataPoint := range trace {
			point := dataPoint.Location
			if _, ok := converted[point]; ok {
				continue
			}
			convertedPoint := point.Clone()
			if err := conversion.Convert(convertedPoint); err != nil {
				return err
			}
			converted[point] = convertedPoint
		}
	}

	for point, convertedPoint := range converted {
		*point = *convertedPoint
	}
	return nil
}

func (data climatMeterData) SetTimeZone(location time.Location) error {
	transformation := func(dataPoint *climatMeterDataPoint) error {
		dataPoint.Time = dataPoint.Time.In(&location)
		return nil
	}
	return data.TransformDataPoints(transformation)
}

func (trace climatMeterTrace) Bounds(margin float64) (minx, maxx, miny, maxy float64) {
	minx = math.Inf(1)
	miny = math.Inf(1)
	maxx = math.Inf(-1)
	maxy = math.Inf(-1)
	for _, point := range trace {
		if point.Location.X() < minx {
			minx = point.Location.X()
		}
		if point.Location.X() > maxx {
			maxx = point.Location.X()
		}
		if point.Location.Y() < miny {
			miny = point.Location.Y()
		}
		if point.Location.Y() > maxy {
			maxy = point.Location.Y()
		}
	}
	return minx - margin, maxx + margin, miny - margin, maxy + margin
}

// ToGPX converts the data to one GPX 1.1 track per individual gps trace. Location coordinates must be WGS84 (EPSG:4326).
func (data climatMeterData) ToGPX() []gpx.GPX {
	var result []gpx.GPX

	for _, trace := range data {
		segment := &gpx.TrkSegType{
			TrkPt: make([]*gpx.WptType, 0, len(trace)),
		}
		for _, dataPoint := range trace {
			coords := dataPoint.Location.Coords()
			segment.TrkPt = append(segment.TrkPt, &gpx.WptType{
				Lat:  coords[1],
				Lon:  coords[0],
				Ele:  dataPoint.Altitude,
				Time: dataPoint.Time,
			})
		}
		track := &gpx.TrkType{
			Name:   "NanoClimatmetre",
			TrkSeg: []*gpx.TrkSegType{segment}, // only one segment because we have a continuous set of points
		}

		result = append(result, gpx.GPX{
			Version: "1.1",
			Creator: "gotopo utility",
			Trk:     []*gpx.TrkType{track},
		})
	}

	return result
}

func (data climatMeterData) TransformDataPoints(transformation func(*climatMeterDataPoint) error) error {
	for ti := range data {
		for pi := range data[ti] {
			err := transformation(&data[ti][pi])
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// sunExposureExperiment will compare the sun exposure estimated from sensors to the obstructed method that is used to
// generate the viewsheds.
func (data climatMeterData) sunExposureExperiment(dsm *vrt_reader.RasterDataset, maxDistance float64, maxAltitude float64, clustering luxClustering) ([][]float64, error) {
	result := make([][]float64, 0, len(data))
	for _, trace := range data {
		dsm.LoadArea(trace.Bounds(maxDistance))
		traceResult := make([]float64, 0, len(trace))
		for _, point := range trace {
			azimuth, altitude := sg2.SunPosition(*point.Location, point.Time)
			rayAzimuth, zenithAngle, aboveHorizon, valid := sunRayAngles(azimuth, altitude)
			if !valid {
				traceResult = append(traceResult, math.NaN())
				continue
			}

			inTheSun := false
			if aboveHorizon {
				direction := viewsheds_generation.SphericalToVector3(rayAzimuth, zenithAngle)
				inTheSun = !viewsheds_generation.Obstructed(dsm, point.Altitude, *point.Location, direction, maxDistance, maxAltitude, func(x float64) float64 { return x + 2.0 })
			}
			sensorEstimate := point.estimateSunExposureFromSensors(clustering)
			inTheSunFloat := 0.0
			if inTheSun {
				inTheSunFloat = 1
			}
			traceResult = append(traceResult, sensorEstimate-inTheSunFloat)
		}
		result = append(result, traceResult)
	}
	return result, nil
}

func sunRayAngles(azimuth, altitude float64) (rayAzimuth, zenithAngle float64, aboveHorizon, valid bool) {
	if math.IsNaN(azimuth) || math.IsInf(azimuth, 0) || math.IsNaN(altitude) || math.IsInf(altitude, 0) {
		return 0, 0, false, false
	}
	return math.Pi/2 - azimuth, math.Pi/2 - altitude, altitude > 0, true
}

// Returns an estimation of how exposed to the sun the point is, 0.0 being completely in the shade and 1.0 completely in the sun
func (point climatMeterDataPoint) estimateSunExposureFromSensors(clustering luxClustering) float64 {
	if point.Time.IsZero() || point.LuminosityTop < 0 || math.IsNaN(point.LuminosityTop) || math.IsInf(point.LuminosityTop, 0) {
		return math.NaN()
	}
	cluster, ok := clustering.groups[luxClusterKeyFor(point.Time)]
	if !ok || !cluster.accepted {
		return math.NaN()
	}
	centerGap := cluster.highCenter - cluster.lowCenter
	if centerGap <= 0 || math.IsNaN(centerGap) || math.IsInf(centerGap, 0) {
		return math.NaN()
	}
	score := (math.Log1p(point.LuminosityTop) - cluster.lowCenter) / centerGap
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

type parseState int

const (
	expectDeviceHeader parseState = iota
	expectColumnsHeader
	expectDataPoint
)

func parseClimatMeterData(reader io.Reader) (climatMeterData, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var (
		data   climatMeterData
		state  = expectDeviceHeader
		lineNo int
	)

	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}

		switch state {
		case expectDeviceHeader:
			if strings.TrimSpace(line) != climatMeterDeviceHeader {
				return nil, fmt.Errorf("line %d: expected device header %q, got %q", lineNo, climatMeterDeviceHeader, strings.TrimSpace(line))
			}
			data = append(data, make(climatMeterTrace, 0))
			state = expectColumnsHeader

		case expectColumnsHeader:
			trimmed := strings.TrimSpace(line)
			if trimmed == climatMeterDeviceHeader {
				// Repeated device header before columns; ignore.
				continue
			}
			if trimmed != climatMeterColumnsHeaders {
				return nil, fmt.Errorf("line %d: expected columns header %q, got %q", lineNo, climatMeterColumnsHeaders, trimmed)
			}
			state = expectDataPoint

		case expectDataPoint:
			trimmed := strings.TrimSpace(line)
			if trimmed == climatMeterDeviceHeader {
				// New trace. If the current trace has no data points, the header
				// block was repeated/restarted before any data; reuse it.
				if len(data) == 0 || len(data[len(data)-1]) > 0 {
					data = append(data, make(climatMeterTrace, 0))
				}
				state = expectColumnsHeader
				continue
			}

			dataPoint, err := parseClimatMeterDataPoint(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNo, err)
			}
			last := len(data) - 1
			data[last] = append(data[last], dataPoint)

		default:
			return nil, fmt.Errorf("line %d: invalid parser state", lineNo)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading climatmeter data: %w", err)
	}

	switch state {
	case expectDeviceHeader:
		if len(data) == 0 {
			return nil, fmt.Errorf("no climatmeter data found")
		}
	case expectColumnsHeader:
		return nil, fmt.Errorf("unexpected end of file: expected columns header")
	case expectDataPoint:
		if len(data) == 0 || len(data[len(data)-1]) == 0 {
			return nil, fmt.Errorf("unexpected end of file: trace contains no data points")
		}
	}

	return data, nil
}

func parseClimatMeterDataPoint(line string) (climatMeterDataPoint, error) {
	tz, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		panic(err)
	}
	line = strings.TrimSpace(strings.TrimRight(line, "\r"))
	columns := strings.Split(line, ";")
	// The device may emit a trailing ';', producing a final empty column.
	if len(columns) == colCount+1 && columns[colCount] == "" {
		columns = columns[:colCount]
	}
	if len(columns) != colCount {
		return climatMeterDataPoint{}, fmt.Errorf("expected %d columns, got %d", colCount, len(columns))
	}

	timestamp, err := time.ParseInLocation(time.DateTime, strings.TrimSpace(columns[colTime]), tz)
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse time %q: %w", columns[colTime], err)
	}
	sequence, err := strconv.Atoi(strings.TrimSpace(columns[colRecord]))
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse record %q: %w", columns[colRecord], err)
	}

	lat, err := parseFloat(columns[colLatitude])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse latitude %q: %w", columns[colLatitude], err)
	}
	lon, err := parseFloat(columns[colLongitude])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse longitude %q: %w", columns[colLongitude], err)
	}
	altitude, err := parseFloat(columns[colAltitude])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse altitude %q: %w", columns[colAltitude], err)
	}
	velocity, err := parseFloat(columns[colVelocity])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse velocity %q: %w", columns[colVelocity], err)
	}
	direction, err := parseFloat(columns[colDirection])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse direction %q: %w", columns[colDirection], err)
	}
	temperature, err := parseFloat(columns[colTemperature])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse temperature %q: %w", columns[colTemperature], err)
	}
	humidity, err := parseFloat(columns[colHumidity])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse humidity %q: %w", columns[colHumidity], err)
	}
	pressure, err := parseFloat(columns[colPressure])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse pressure %q: %w", columns[colPressure], err)
	}
	irradiationBottom, err := parseFloat(columns[colIRBottom])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse IR bottom %q: %w", columns[colIRBottom], err)
	}
	irradiationTop, err := parseFloat(columns[colIRTop])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse IR top %q: %w", columns[colIRTop], err)
	}
	pm1, err := parseFloat(columns[colPM1])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse PM1 %q: %w", columns[colPM1], err)
	}
	pm25, err := parseFloat(columns[colPM25])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse PM2.5 %q: %w", columns[colPM25], err)
	}
	pm10, err := parseFloat(columns[colPM10])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse PM10 %q: %w", columns[colPM10], err)
	}
	noise, err := parseFloat(columns[colNoise])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse noise %q: %w", columns[colNoise], err)
	}
	luminosityTop, err := parseFloat(columns[colLuxTop])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse luminosity top %q: %w", columns[colLuxTop], err)
	}
	luminosityBot, err := parseFloat(columns[colLuxBottom])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse luminosity bottom %q: %w", columns[colLuxBottom], err)
	}
	distanceLeftCm, err := parseFloat(columns[colDistLeftCm])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse distance left %q: %w", columns[colDistLeftCm], err)
	}
	distanceRightCm, err := parseFloat(columns[colDistRightCm])
	if err != nil {
		return climatMeterDataPoint{}, fmt.Errorf("parse distance right %q: %w", columns[colDistRightCm], err)
	}

	point := geom.NewPoint(geom.XY).SetSRID(4326).MustSetCoords(geom.Coord{lon, lat})

	return climatMeterDataPoint{
		Time:              timestamp,
		Sequence:          sequence,
		Location:          point,
		Altitude:          altitude,
		Velocity:          velocity,
		Direction:         direction,
		Temperature:       temperature,
		Humidity:          humidity,
		Pressure:          pressure,
		IrradiationTop:    irradiationTop,
		IrradiationBottom: irradiationBottom,
		Pm1:               pm1,
		Pm2dot5:           pm25,
		Pm10:              pm10,
		Noise:             noise,
		LuminosityTop:     luminosityTop,
		LuminosityBot:     luminosityBot,
		DistanceLeft:      distanceLeftCm / 100.0,
		DistanceRight:     distanceRightCm / 100.0,
	}, nil
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}
