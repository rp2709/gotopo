package graph

import (
	"math"
	"testing"
	"time"

	"github.com/twpayne/go-geom"
)

func TestExistingPathToGPXExportsXYZLineString(t *testing.T) {
	shape := geom.NewLineString(geom.XYZ).SetSRID(2056).MustSetCoords([]geom.Coord{
		{2600000, 1200000, 500},
		{2600100, 1200000, 501},
	})
	departure := time.Date(2026, 8, 18, 11, 20, 9, 0, time.UTC)
	path := existingPath{
		path:          Path{{Shape: shape, Length: 100}},
		departureTime: departure,
	}

	got := path.toGpx()
	if len(got.Wpt) != 2 || len(got.Trk) != 1 || len(got.Trk[0].TrkSeg) != 1 {
		t.Fatalf("unexpected GPX shape: waypoints=%d tracks=%d", len(got.Wpt), len(got.Trk))
	}
	assertGPXCoordinate(t, got.Wpt[0].Lat, got.Wpt[0].Lon, 46.951, 7.439)
	assertGPXCoordinate(t, got.Trk[0].TrkSeg[0].TrkPt[0].Lat, got.Trk[0].TrkSeg[0].TrkPt[0].Lon, 46.951, 7.439)
	if got.Wpt[0].Ele != 500 || got.Wpt[1].Ele != 501 || got.Trk[0].TrkSeg[0].TrkPt[1].Ele != 501 {
		t.Errorf("GPX elevations not preserved: start=%v end=%v track end=%v", got.Wpt[0].Ele, got.Wpt[1].Ele, got.Trk[0].TrkSeg[0].TrkPt[1].Ele)
	}
}

func assertGPXCoordinate(t *testing.T, lat, lon, expectedLat, expectedLon float64) {
	t.Helper()
	if math.Abs(lat-expectedLat) > 0.01 || math.Abs(lon-expectedLon) > 0.01 {
		t.Errorf("GPX coordinate (lat=%v, lon=%v), want approximately (lat=%v, lon=%v)", lat, lon, expectedLat, expectedLon)
	}
}
