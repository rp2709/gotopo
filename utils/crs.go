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
	pj, err := proj.NewCRSToCRS(fmt.Sprintf("EPSG:%d", srcEPSG), fmt.Sprintf("EPSG:%d", destEPSG), nil)
	if err != nil {
		return Conversion{}, err
	}
	pj, err = pj.NormalizeForVisualization()
	if err != nil {
		return Conversion{}, err
	}
	return Conversion{pj, srcEPSG, destEPSG}, nil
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
	if point == nil {
		return fmt.Errorf("cannot convert a nil point")
	}
	if conversion.pj == nil {
		return fmt.Errorf("conversion has no projection")
	}
	if point.SRID() != conversion.srcEPSG {
		return fmt.Errorf("point has incorrect source EPSG code. Got %d, expected %d", point.SRID(), conversion.srcEPSG)
	}
	if point.Empty() {
		return fmt.Errorf("cannot convert an empty point")
	}
	if point.Stride() < 2 || len(point.FlatCoords()) != point.Stride() {
		return fmt.Errorf("point has invalid coordinate layout %s with %d ordinates", point.Layout(), len(point.FlatCoords()))
	}

	coords := point.Coords()
	coord, err := conversion.pj.Forward(proj.NewCoord(coords[0], coords[1], 0.0, 0.0))
	if err != nil {
		return err
	}
	geomCoords := append(geom.Coord(nil), coords...)
	geomCoords[0], geomCoords[1] = coord.X(), coord.Y()
	convertedPoint := point.Clone()
	_, err = convertedPoint.SetCoords(geomCoords)
	if err != nil {
		return err
	}
	convertedPoint.SetSRID(conversion.destEPSG)
	*point = *convertedPoint
	return nil
}
