package utils

import (
	"math"
	"testing"

	"github.com/twpayne/go-geom"
)

func TestGetProjGISAxisOrderAndRoundTrip(t *testing.T) {
	const (
		longitude = 7.4386325
		latitude  = 46.9510828
	)

	toLV95, err := GetProj(4326, 2056)
	if err != nil {
		t.Fatalf("GetProj(4326, 2056) error = %v", err)
	}
	point := geom.NewPoint(geom.XY).SetSRID(4326).MustSetCoords(geom.Coord{longitude, latitude})
	if err := toLV95.Convert(point); err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if point.SRID() != 2056 {
		t.Fatalf("SRID = %d, want 2056", point.SRID())
	}
	if math.Abs(point.X()-2600000) > 2 || math.Abs(point.Y()-1200000) > 2 {
		t.Errorf("LV95 coordinates = %v, want approximately [2600000 1200000]", point.Coords())
	}

	toWGS84, err := GetProj(2056, 4326)
	if err != nil {
		t.Fatalf("GetProj(2056, 4326) error = %v", err)
	}
	if err := toWGS84.Convert(point); err != nil {
		t.Fatalf("round-trip Convert() error = %v", err)
	}
	if math.Abs(point.X()-longitude) > 1e-7 || math.Abs(point.Y()-latitude) > 1e-7 {
		t.Errorf("round-trip coordinates = %v, want [%v %v]", point.Coords(), longitude, latitude)
	}
}

func TestConvertPreservesAdditionalOrdinates(t *testing.T) {
	conversion, err := GetProj(4326, 2056)
	if err != nil {
		t.Fatalf("GetProj() error = %v", err)
	}
	point := geom.NewPoint(geom.XYZM).SetSRID(4326).MustSetCoords(geom.Coord{7.4386325, 46.9510828, 543.2, 17.5})

	if err := conversion.Convert(point); err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if got := point.Coords(); got[2] != 543.2 || got[3] != 17.5 {
		t.Errorf("extra ordinates = %v, want Z=543.2 and M=17.5", got)
	}
	if point.SRID() != 2056 {
		t.Errorf("SRID = %d, want 2056", point.SRID())
	}
}

func TestConvertReturnsErrorsForInvalidPointsWithoutMutation(t *testing.T) {
	conversion, err := GetProj(4326, 2056)
	if err != nil {
		t.Fatalf("GetProj() error = %v", err)
	}

	t.Run("nil", func(t *testing.T) {
		if err := conversion.Convert(nil); err == nil {
			t.Fatal("Convert(nil) error = nil, want an error")
		}
	})

	t.Run("empty", func(t *testing.T) {
		point := geom.NewPointEmpty(geom.XYZM).SetSRID(4326)
		if err := conversion.Convert(point); err == nil {
			t.Fatal("Convert(empty point) error = nil, want an error")
		}
		if point.SRID() != 4326 || !point.Empty() {
			t.Errorf("empty point changed after failed conversion: SRID=%d, coords=%v", point.SRID(), point.Coords())
		}
	})

	t.Run("wrong source SRID", func(t *testing.T) {
		original := geom.Coord{7.4386325, 46.9510828, 543.2, 17.5}
		point := geom.NewPoint(geom.XYZM).SetSRID(2056).MustSetCoords(append(geom.Coord(nil), original...))
		if err := conversion.Convert(point); err == nil {
			t.Fatal("Convert() error = nil, want an SRID error")
		}
		if point.SRID() != 2056 || !equalCoords(point.Coords(), original) {
			t.Errorf("point changed after failed conversion: SRID=%d, coords=%v", point.SRID(), point.Coords())
		}
	})
}

func equalCoords(a, b geom.Coord) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
