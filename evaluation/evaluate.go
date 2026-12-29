package evaluation

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"os"

	"github.com/rp2709/gotopo/gotopo"
	"github.com/rp2709/gotopo/vrt_reader"
	"github.com/twpayne/go-geom"
)

const (
	sunExposureMaxDistance = 40000.0
	sunExposureMaxAltitude = 4500.0
	sunExposureReportPath  = "sun_exposure_report.html"
)

func Run(db gotopo.DatabaseConfig, _ []string) error {
	ctx := context.Background()
	queries, conn, err := db.Connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	slog.Info("Opening sensor data file")
	file, err := os.Open("/home/raphael/Downloads/DATA_vCM_YLB/DATANANO_1.TXT")
	if err != nil {
		return err
	}
	defer file.Close()

	slog.Info("Parsing sensor data file")
	data, err := parseClimatMeterData(file)
	if err != nil {
		return err
	}
	slog.Info("Fitting top-lux clusters by date and half-hour")
	luxClusters := fitLuxClusters(data)
	luxClusters.logDiagnostics()

	slog.Info("Export raw data as gpx")
	traces := data.ToGPX()
	for i, trace := range traces {
		rawGpxfile, err := os.Create(fmt.Sprintf("untouched.%d.gpx", i))
		if err != nil {
			return err
		}
		err = trace.WriteIndent(rawGpxfile, "", "  ")
		if err != nil {
			rawGpxfile.Close()
			return err
		}
		rawGpxfile.Close()
	}

	slog.Info("Converting to LV95")
	err = data.SetCrsTo(2056)
	if err != nil {
		return err
	}

	slog.Info("Opening dsm")
	dsm, err := vrt_reader.OpenDataset("../geodata/swissSurface3D-2M/swisssurface3d.vrt", 0)
	if err != nil {
		return err
	}

	slog.Info("Comparing sensor estimates at original GPS positions")
	originalPositionErrors, err := data.sunExposureExperiment(dsm, sunExposureMaxDistance, sunExposureMaxAltitude, luxClusters)
	if err != nil {
		return err
	}

	slog.Info("Opening dem")
	dem, err := vrt_reader.OpenDataset("../geodata/swissAlti3D-2M/swissalti3d.vrt", 0)
	if err != nil {
		panic(err)
	}
	dem.LoadArea(data[1].Bounds(20000))

	slog.Info("Snapping to edges")
	err = data.TransformDataPoints(snapToClosestEdge(ctx, queries, dem))
	if err != nil {
		return err
	}

	slog.Info("Comparing sensor estimates at snapped positions")
	snappedPositionErrors, err := data.sunExposureExperiment(dsm, sunExposureMaxDistance, sunExposureMaxAltitude, luxClusters)
	if err != nil {
		return err
	}
	if err := writeSunExposureReport(sunExposureReportPath, originalPositionErrors, snappedPositionErrors); err != nil {
		return err
	}
	slog.Info("Wrote sun exposure report", "path", sunExposureReportPath)

	slog.Info("Convert back to WGS84")
	err = data.SetCrsTo(4326)
	if err != nil {
		return err
	}
	/*
		slog.Info("Replacing altitude with sun exposure for visualisation")
		if err := data.TransformDataPoints(func(point *climatMeterDataPoint) error {
			return replaceAltitudeWithSunExposure(point, luxClusters)
		}); err != nil {
			return err
		}*/

	slog.Info("Export corrected trace")
	traces = data.ToGPX()
	for i, trace := range traces {
		correctedGpx, err := os.Create(fmt.Sprintf("corrected.%d.gpx", i))
		if err != nil {
			return err
		}
		err = trace.WriteIndent(correctedGpx, "", "  ")
		if err != nil {
			correctedGpx.Close()
			return err
		}
		correctedGpx.Close()
	}

	// path quality experiments:
	// ...

	return nil
}

func snapToClosestEdge(ctx context.Context, queries *gotopo.Queries, dem *vrt_reader.RasterDataset) func(point *climatMeterDataPoint) error {
	return func(point *climatMeterDataPoint) error {
		onNetwork, err := queries.GetClosestPointOnAnyEdgeFrom(ctx, point.Location)
		if err != nil {
			return err
		}
		point.Location = onNetwork.(*geom.Point)
		point.Altitude = float64(dem.ValueAt(point.Location.X(), point.Location.Y()))
		return nil
	}
}

func replaceAltitudeWithSunExposure(point *climatMeterDataPoint, clustering luxClustering) error {
	exposure := point.estimateSunExposureFromSensors(clustering)
	if math.IsNaN(exposure) || math.IsInf(exposure, 0) {
		point.Altitude = -1
	} else {
		point.Altitude = 10 * exposure
	}
	return nil
}
