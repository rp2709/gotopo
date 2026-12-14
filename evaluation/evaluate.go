package evaluation

import (
	"context"
	"os"

	"github.com/rp2709/gotopo/gotopo"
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

	_ = data

	return nil
}
