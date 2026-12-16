package graph

import (
	"math"
	"time"

	"github.com/rp2709/gotopo/utils"
	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-gpx"
)

func (p existingPath) toGpx() gpx.GPX {
	startCoord := p.path[0].Shape.Coord(0)
	start := geom.NewPoint(geom.XY).SetSRID(2056).MustSetCoords(geom.Coord{startCoord.X(), startCoord.Y()})
	endshp := p.path[len(p.path)-1].Shape
	endCoord := endshp.Coord(endshp.NumCoords() - 1)
	end := geom.NewPoint(geom.XY).SetSRID(2056).MustSetCoords(geom.Coord{endCoord.X(), endCoord.Y()})

	conv := utils.GetLV95ToWGS84Proj()
	err := conv.Convert(start)
	if err != nil {
		panic(err)
	}
	err = conv.Convert(end)
	if err != nil {
		panic(err)
	}
	slat, slon := start.Y(), start.X()
	elat, elon := end.Y(), end.X()

	trace := gpx.GPX{
		Version: "1.0",
		Creator: "gotopo utility",
		Wpt: []*gpx.WptType{
			{
				Lat:  slat,
				Lon:  slon,
				Ele:  p.path[0].Shape.FlatCoords()[2],
				Time: p.departureTime,
				Name: "start",
				Cmt:  "start point of path",
			},
			{
				Lat:  elat,
				Lon:  elon,
				Ele:  endshp.FlatCoords()[(endshp.NumCoords()-1)*endshp.Stride()+2],
				Time: p.departureTime.Add(p.path.Duration()),
				Name: "end",
				Cmt:  "end point of path",
			},
		},
		Trk: []*gpx.TrkType{
			{
				Name:   "Path",
				Cmt:    "made by me",
				Desc:   "description",
				Number: 0,
				TrkSeg: make([]*gpx.TrkSegType, 0, len(p.path)),
			},
		},
	}
	t := p.departureTime
	for _, e := range p.path {
		startTime := t
		duration := DefaultEdgeDuration(e)
		endTime := startTime.Add(duration)
		coords := e.Shape.Coords()
		distances := make([]float64, len(coords))
		totalDistance := 0.0
		for i := 1; i < len(coords); i++ {
			dx := coords[i].X() - coords[i-1].X()
			dy := coords[i].Y() - coords[i-1].Y()
			totalDistance += math.Hypot(dx, dy)
			distances[i] = totalDistance
		}
		trackPoints := make([]*gpx.WptType, 0, e.Shape.NumCoords())
		for i, point := range coords {
			pt := geom.NewPoint(geom.XY).SetSRID(2056).MustSetCoords(geom.Coord{point.X(), point.Y()})
			err = conv.Convert(pt)
			if err != nil {
				panic(err)
			}
			plat, plon := pt.Y(), pt.X()
			pointTime := startTime
			if totalDistance > 0 {
				pointTime = startTime.Add(time.Duration(float64(duration) * distances[i] / totalDistance))
				if i == len(coords)-1 {
					pointTime = endTime
				}
			} else if i == len(coords)-1 {
				pointTime = endTime
			}
			trackPoints = append(trackPoints, &gpx.WptType{
				Lat:  plat,
				Lon:  plon,
				Ele:  e.Shape.FlatCoords()[i*e.Shape.Stride()+2],
				Time: pointTime,
				Name: "waypoint",
				Cmt:  "just a waypoint",
			})
		}
		trace.Trk[0].TrkSeg = append(trace.Trk[0].TrkSeg, &gpx.TrkSegType{
			TrkPt: trackPoints,
		})
		t = endTime
	}
	return trace
}
