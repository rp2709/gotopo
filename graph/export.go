package graph

import (
	"github.com/rp2709/gotopo/utils"
	"github.com/twpayne/go-gpx"
)

func (p existingPath) toGpx() gpx.GPX {
	start := p.path[0].Shape.Coord(0)
	endshp := p.path[len(p.path)-1].Shape
	end := endshp.Coord(endshp.NumCoords() - 1)

	slat, slon := utils.ToWGS84(start.X(), start.Y())
	elat, elon := utils.ToWGS84(end.X(), end.Y())

	trace := gpx.GPX{
		Version: "1.0",
		Creator: "gotopo utility",
		Wpt: []*gpx.WptType{
			{
				Lat:  slat,
				Lon:  slon,
				Time: p.departureTime,
				Name: "start",
				Cmt:  "start point of path",
			},
			{
				Lat:  elat,
				Lon:  elon,
				Time: p.departureTime.Add(p.path.Duration()),
				Name: "start",
				Cmt:  "start point of path",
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
		t = t.Add(DefaultEdgeDuration(e))
		trackPoints := make([]*gpx.WptType, 0, e.Shape.NumCoords())
		for i, point := range e.Shape.Coords() {
			plat, plon := utils.ToWGS84(point.X(), point.Y())
			trackPoints = append(trackPoints, &gpx.WptType{
				Lat:  plat,
				Lon:  plon,
				Ele:  e.Shape.FlatCoords()[i*e.Shape.Stride()+2],
				Time: t,
				Name: "waypoint",
				Cmt:  "just a waypoint",
			})
		}
		trace.Trk[0].TrkSeg = append(trace.Trk[0].TrkSeg, &gpx.TrkSegType{
			TrkPt: trackPoints,
		})
	}
	return trace
}
