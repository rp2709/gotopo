package evaluation

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/twpayne/go-geom"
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
	line = strings.TrimSpace(strings.TrimRight(line, "\r"))
	columns := strings.Split(line, ";")
	// The device may emit a trailing ';', producing a final empty column.
	if len(columns) == colCount+1 && columns[colCount] == "" {
		columns = columns[:colCount]
	}
	if len(columns) != colCount {
		return climatMeterDataPoint{}, fmt.Errorf("expected %d columns, got %d", colCount, len(columns))
	}

	timestamp, err := time.Parse(time.DateTime, strings.TrimSpace(columns[colTime]))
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
