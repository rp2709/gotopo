package utils

import (
	"fmt"

	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-proj/v11"
)

type Conversion struct {
	pj                *proj.PJ
	srcEPSG, destEPSG int
}

func GetProj(srcEPSG, destEPSG int) (Conversion, error) {
	pj, err := proj.NewCRSToCRS(fmt.Sprintf("EPSG:%i", srcEPSG), fmt.Sprintf("EPSG:%i", destEPSG), nil)
	return Conversion{pj, srcEPSG, destEPSG}, err
}

func GetWGS84ToLV95Proj() Conversion {
	cv, err := GetProj(4326, 2056)
	if err != nil {
		panic(err)
	}
	return cv
}

func GetLV95ToWGS84Proj() Conversion {
	cv, err := GetProj(2056, 4326)
	if err != nil {
		panic(err)
	}
	return cv
}

func (conversion Conversion) Convert(point *geom.Point) error {
	if point.SRID() != conversion.srcEPSG {
		return fmt.Errorf("point has incorrect source EPSG code. Got %d, expected %d", point.SRID(), conversion.srcEPSG)
	}
	coord, err := conversion.pj.Forward(proj.NewCoord(point.X(), point.Y(), 0.0, 0.0))
	if err != nil {
		return err
	}
	point.SetSRID(conversion.destEPSG)
	geomCoords := geom.Coord{coord.X(), coord.Y()}
	_, err = point.SetCoords(geomCoords)
	if err != nil {
		return err
	}
	return nil
}
