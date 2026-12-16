package evaluation

import (
	"context"
	"os"

	"github.com/rp2709/gotopo/gotopo"
	"github.com/rp2709/gotopo/vrt_reader"
	"github.com/twpayne/go-geom"
)

func Run(db gotopo.DatabaseConfig, _ []string) error {
	ctx := context.Background()
	queries, conn, err := db.Connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	_ = queries

	file, err := os.Open("/home/raphael/Downloads/DATA_vCM_YLB/DATANANO_1.TXT")
	if err != nil {
		return err
	}
	defer file.Close()

	data, err := parseClimatMeterData(file)
	if err != nil {
		return err
	}

	err = data.SetCrsTo(2056)
	if err != nil {
		return err
	}

	dsm, err := vrt_reader.OpenDataset("../geodata/swissSurface3D/swisssurface3d.vrt", 0)
	if err != nil {
		return err
	}

	_ = dsm

	// sun exposure experiments:
	// - sun exposure at exact point from trace -> []relative error (use dsm directly, with altitude provided)
	// - sun exposure at points attached to edges -> []relative error (use dsm directly, with altitude provided)
	// - comparison between viewshed approximations and direct use of dsm for random sample points

	// path quality experiments:
	// ...

	return nil
}

func snapToClosestEdge(ctx context.Context, queries gotopo.Queries) func(point *climatMeterDataPoint) error {
	return func(point *climatMeterDataPoint) error {
		onNetwork, err := queries.GetClosestPointOnAnyEdgeFrom(ctx, point.Location)
		if err != nil {
			return err
		}
		point.Location = onNetwork.(*geom.Point)
		return nil
	}
}
