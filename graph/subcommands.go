package graph

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rp2709/gotopo/gotopo"
	"github.com/twpayne/go-geom"
)

func doCreate(db gotopo.DatabaseConfig, args []string) error {
	pathFlagset := flag.NewFlagSet("path create", flag.ExitOnError)
	startX := pathFlagset.Float64("start-x", 2540426.90, "start X coordinate")
	startY := pathFlagset.Float64("start-y", 1187322.16, "start Y coordinate")
	endX := pathFlagset.Float64("end-x", 2539815.1, "end X coordinate")
	endY := pathFlagset.Float64("end-y", 1198109.3, "end Y coordinate")
	departureTimeStr := pathFlagset.String("departure-time", "2026-11-27 14:00:00", "departure time in DateTime format (year-month-day hh:mm:ss)")

	distanceWeight := pathFlagset.Float64("distance-weight", 0.2, "distance weight")
	roadTypeWeight := pathFlagset.Float64("road-type-weight", 0.2, "road type weight")
	slopeWeight := pathFlagset.Float64("slope-weight", 0.2, "slope weight")
	sunExposureWeight := pathFlagset.Float64("sun-exposure-weight", 0.2, "sun exposure weight")
	surfaceWeight := pathFlagset.Float64("surface-weight", 0.2, "surface weight")

	err := pathFlagset.Parse(args)
	if err != nil {
		return err
	}

	departureTime, err := time.Parse(time.DateTime, *departureTimeStr)
	if err != nil {
		return err
	}

	var metrics = Metrics{
		Metric{
			name:     "distance",
			evaluate: distanceMetric,
			weight:   *distanceWeight,
		},
		Metric{
			name:     "road type",
			evaluate: roadTypeMetric,
			weight:   *roadTypeWeight,
		},
		Metric{
			name:     "surface type",
			evaluate: surfaceTypeMetric,
			weight:   *surfaceWeight,
		},
		Metric{
			name:     "slope",
			evaluate: slopeMetric,
			weight:   *slopeWeight,
		},
		Metric{
			name:     "sun exposure",
			evaluate: sunExposureMetric,
			weight:   *sunExposureWeight,
		},
	}

	metrics.Balance() //forces sum of weight to be 100%

	ctx := context.Background()
	queries, conn, err := db.Connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	startPoint := geom.NewPoint(geom.XY).SetSRID(2056).MustSetCoords(geom.Coord{*startX, *startY})
	endPoint := geom.NewPoint(geom.XY).SetSRID(2056).MustSetCoords(geom.Coord{*endX, *endY})

	startVertex, err := queries.GetClosestVertexWithin(ctx, gotopo.GetClosestVertexWithinParams{
		Point:       startPoint,
		MaxDistance: 100.0,
	})
	if err != nil {
		return err
	}
	slog.Info("found starting vertex", "vertex_id", startVertex)

	endVertex, err := queries.GetClosestVertexWithin(ctx, gotopo.GetClosestVertexWithinParams{
		Point:       endPoint,
		MaxDistance: 50.0,
	})
	if err != nil {
		return err
	}
	slog.Info("found ending vertex", "vertex_id", endVertex)

	margin := 5000.0

	minX := min(startPoint.X(), endPoint.X()) - margin
	minY := min(startPoint.Y(), endPoint.Y()) - margin
	maxX := max(startPoint.X(), endPoint.X()) + margin
	maxY := max(startPoint.Y(), endPoint.Y()) + margin

	pathArea := geom.NewPolygon(geom.XY).SetSRID(2056).MustSetCoords([][]geom.Coord{{
		{minX, minY},
		{maxX, minY},
		{maxX, maxY},
		{minX, maxY},
		{minX, minY}, // ring must be closed
	}})

	slog.Debug("Start loading graph")
	rows, err := queries.GetGraphWithin(ctx, pathArea)
	if err != nil {
		return err
	}
	slog.Info("loaded graph", "rows", len(rows))

	g := FromRows(rows)
	slog.Info("starting to compute shortest path")
	path, err := ShortestPath(g, startVertex, endVertex, departureTime, metrics, DefaultEdgeDuration)
	if err != nil {
		return err
	}

	slog.Info("shortest path found", "length", len(path))
	pathId, err := queries.AddPath(ctx, pgtype.Timestamp{
		Time:             departureTime,
		InfinityModifier: 0,
		Valid:            true,
	})

	if err != nil {
		return err
	}

	pathEdges := make([]gotopo.AddEdgesToPathParams, 0, len(path))
	for i, edge := range path {
		pathEdges = append(pathEdges, gotopo.AddEdgesToPathParams{
			PathID: pathId,
			EdgeID: edge.EdgeID,
			Seq:    int32(i),
		})
	}

	_, err = queries.AddEdgesToPath(ctx, pathEdges)

	slog.Info("Saved new path", "id", pathId)
	return err
}

func doStats(db gotopo.DatabaseConfig, args []string) error {
	flags := flag.NewFlagSet("path stats", flag.ExitOnError)
	firstPathId := flags.Int("fst-pid", 1, "First Path ID")
	secondPathId := flags.Int("snd-pid", -1, "Second Path ID")
	err := flags.Parse(args)
	if err != nil {
		return err
	}

	ctx := context.Background()
	queries, conn, err := db.Connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	rows, err := queries.GetPath(ctx, int32(*firstPathId))
	if err != nil {
		return err
	}
	path1 := newExistingPath(rows)

	stats1 := NewStats(path1.path, path1.departureTime)
	txt, err := json.MarshalIndent(stats1, "", "  ")
	if err != nil {
		return err
	}
	println(string(txt))

	if *secondPathId == -1 {
		return nil
	}

	rows, err = queries.GetPath(ctx, int32(*secondPathId))
	if err != nil {
		return err
	}
	path2 := newExistingPath(rows)

	stats2 := NewStats(path2.path, path2.departureTime)
	txt, err = json.MarshalIndent(stats2, "", "  ")
	if err != nil {
		return err
	}
	println(string(txt))

	Comparison(stats1, stats2)

	return nil
}

func doExport(db gotopo.DatabaseConfig, args []string) error {
	flags := flag.NewFlagSet("path stats", flag.ExitOnError)
	firstPathId := flags.Int("id", 1, "id of the path to export")
	output := flags.String("output", "trace.gpx", "name of the output file")
	err := flags.Parse(args)
	if err != nil {
		return err
	}

	ctx := context.Background()
	queries, conn, err := db.Connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	rows, err := queries.GetPath(ctx, int32(*firstPathId))
	if err != nil {
		return err
	}
	path := newExistingPath(rows)

	file, err := os.Create(*output)
	if err != nil {
		return err
	}
	defer file.Close()

	gpx := path.toGpx()
	err = gpx.WriteIndent(file, "", "  ")

	return err
}
