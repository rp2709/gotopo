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

/**
The data from the nano climatmeter is formated like a csv file using ; as separator
There might be multiple traces in one file
Each trace starts with the name of the device and the column headers
Then comes one datapoint per line until EOF or a new header
*/

const (
	climatMeterDeviceHeader   = "NanoClimameter MSa-LECEA v.20260506"
	climatMeterColumnsHeaders = "aaaa-mm-dd hh:mm:ss;record;Latitude;Longitude;Altitude[m];Vitesse[km/h];Direction[deg];Temperature[C];Humidite[%];Pression[hPa];IR BOT[C];IR TOP[C];PM1[ug/m3];PM2.5[ug/m3];PM10[ug/m3];Bruit[dB];LuxHaut;LuxBas;DistGauche[cm];DistDroite[cm]"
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
	Temperature       float64 // c
	Humidity          float64
	Pressure          float64 //hPa
	IrradiationTop    float64
	IrradiationBottom float64
	Pm1               float64 // ug/m3
	Pm2dot5           float64 // ug/m3
	Pm10              float64
	Noise             float64 //db
	LuminosityTop     float64 // Lux
	LuminosityBot     float64 // Lux
	DistanceLeft      float64 // m
	DistanceRight     float64 // m
}

func parseClimatMeterData(reader io.Reader) (climatMeterData, error) {
	data := make(climatMeterData, 0)
	lineParsers := []lineParser{parseDeviceHeaderLine}
	lineNumber := 0

	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		lineNumber++
		cumulativeError := ""
		for _, parser := range lineParsers {
			nextParsers, err := parser(scanner.Text(), &data)
			if err != nil {
				cumulativeError += err.Error() + "\n"
				continue
			}
			lineParsers = nextParsers
			cumulativeError = ""
			break
		}
		if cumulativeError != "" {
			return nil, fmt.Errorf("couldn't parse climatmeter data. No parser could read line %d : %s", lineNumber, cumulativeError)
		}
	}
	return data, nil
}

type lineParser func(string, *climatMeterData) ([]lineParser, error)

func parseDataPointLine(line string, data *climatMeterData) ([]lineParser, error) {
	columns := strings.Split(line, ";")
	if len(columns) != 20 {
		return nil, fmt.Errorf("expected 20 columns, got %d", len(columns))
	}

	parseFloat := func(s string) (float64, error) {
		return strconv.ParseFloat(strings.TrimSpace(s), 64)
	}

	timestamp, err := time.Parse(time.DateTime, strings.TrimSpace(columns[0]))
	if err != nil {
		return nil, fmt.Errorf("parse time: %w", err)
	}
	sequence, err := strconv.Atoi(strings.TrimSpace(columns[1]))
	if err != nil {
		return nil, fmt.Errorf("parse sequence: %w", err)
	}

	lat, err := parseFloat(columns[2])
	if err != nil {
		return nil, fmt.Errorf("parse latitude: %w", err)
	}
	lon, err := parseFloat(columns[3])
	if err != nil {
		return nil, fmt.Errorf("parse longitude: %w", err)
	}
	altitude, err := parseFloat(columns[4])
	if err != nil {
		return nil, fmt.Errorf("parse altitude: %w", err)
	}
	velocity, err := parseFloat(columns[5])
	if err != nil {
		return nil, fmt.Errorf("parse velocity: %w", err)
	}
	direction, err := parseFloat(columns[6])
	if err != nil {
		return nil, fmt.Errorf("parse direction: %w", err)
	}
	temperature, err := parseFloat(columns[7])
	if err != nil {
		return nil, fmt.Errorf("parse temperature: %w", err)
	}
	humidity, err := parseFloat(columns[8])
	if err != nil {
		return nil, fmt.Errorf("parse humidity: %w", err)
	}
	pressure, err := parseFloat(columns[9])
	if err != nil {
		return nil, fmt.Errorf("parse pressure: %w", err)
	}
	irradiationBottom, err := parseFloat(columns[10])
	if err != nil {
		return nil, fmt.Errorf("parse IR bottom: %w", err)
	}
	irradiationTop, err := parseFloat(columns[11])
	if err != nil {
		return nil, fmt.Errorf("parse IR top: %w", err)
	}
	pm1, err := parseFloat(columns[12])
	if err != nil {
		return nil, fmt.Errorf("parse PM1: %w", err)
	}
	pm25, err := parseFloat(columns[13])
	if err != nil {
		return nil, fmt.Errorf("parse PM2.5: %w", err)
	}
	pm10, err := parseFloat(columns[14])
	if err != nil {
		return nil, fmt.Errorf("parse PM10: %w", err)
	}
	noise, err := parseFloat(columns[15])
	if err != nil {
		return nil, fmt.Errorf("parse noise: %w", err)
	}
	luminosityTop, err := parseFloat(columns[16])
	if err != nil {
		return nil, fmt.Errorf("parse luminosity top: %w", err)
	}
	luminosityBot, err := parseFloat(columns[17])
	if err != nil {
		return nil, fmt.Errorf("parse luminosity bottom: %w", err)
	}
	distanceLeftCm, err := parseFloat(columns[18])
	if err != nil {
		return nil, fmt.Errorf("parse distance left: %w", err)
	}
	distanceRightCm, err := parseFloat(columns[19])
	if err != nil {
		return nil, fmt.Errorf("parse distance right: %w", err)
	}

	if len(*data) == 0 {
		return nil, fmt.Errorf("data point before trace header")
	}

	point := geom.NewPoint(geom.XY).SetSRID(4326).MustSetCoords(geom.Coord{lon, lat})

	dataPoint := climatMeterDataPoint{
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
	}

	last := len(*data) - 1
	(*data)[last] = append((*data)[last], dataPoint)

	return []lineParser{parseDataPointLine, parseDeviceHeaderLine}, nil
}

func parseDeviceHeaderLine(line string, data *climatMeterData) ([]lineParser, error) {
	if line != climatMeterDeviceHeader {
		return nil, fmt.Errorf("Expected climatMeterDeviceHeader but got %s", line)
	}
	*data = append(*data, make(climatMeterTrace, 0))
	return []lineParser{parseColumnsHeadersLine}, nil
}

func parseColumnsHeadersLine(line string, _ *climatMeterData) ([]lineParser, error) {
	if line != climatMeterColumnsHeaders {
		return nil, fmt.Errorf("Expected climatMeterColumnsHeaders but got %s", line)
	}
	return []lineParser{parseDataPointLine, parseDeviceHeaderLine}, nil
}
