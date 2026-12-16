package sg2

import (
	"math"
	"testing"
	"time"

	"github.com/rp2709/gotopo/utils"
	"github.com/twpayne/go-geom"
)

func TestSunPositionAcceptsWGS84AndLV95WithoutMutatingInput(t *testing.T) {
	instant := time.Date(2026, 8, 18, 11, 20, 9, 0, time.UTC)
	wgs84 := geom.NewPoint(geom.XYZ).SetSRID(4326).MustSetCoords(geom.Coord{7.4386325, 46.9510828, 543.2})
	lv95 := wgs84.Clone()
	conversion, err := utils.GetProj(4326, 2056)
	if err != nil {
		t.Fatalf("GetProj() error = %v", err)
	}
	if err := conversion.Convert(lv95); err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	wgs84Before := append(geom.Coord(nil), wgs84.Coords()...)
	lv95Before := append(geom.Coord(nil), lv95.Coords()...)

	wgsAzimuth, wgsAltitude := SunPosition(*wgs84, instant)
	lvAzimuth, lvAltitude := SunPosition(*lv95, instant)
	if math.IsNaN(wgsAzimuth) || math.IsNaN(wgsAltitude) || math.IsNaN(lvAzimuth) || math.IsNaN(lvAltitude) {
		t.Fatalf("SunPosition returned NaN: WGS84=(%v, %v), LV95=(%v, %v)", wgsAzimuth, wgsAltitude, lvAzimuth, lvAltitude)
	}
	if math.Abs(wgsAzimuth-lvAzimuth) > 1e-7 || math.Abs(wgsAltitude-lvAltitude) > 1e-7 {
		t.Errorf("positions differ: WGS84=(%v, %v), LV95=(%v, %v)", wgsAzimuth, wgsAltitude, lvAzimuth, lvAltitude)
	}
	if wgs84.SRID() != 4326 || !equalSunCoords(wgs84.Coords(), wgs84Before) {
		t.Errorf("WGS84 input changed: SRID=%d, coords=%v", wgs84.SRID(), wgs84.Coords())
	}
	if lv95.SRID() != 2056 || !equalSunCoords(lv95.Coords(), lv95Before) {
		t.Errorf("LV95 input changed: SRID=%d, coords=%v", lv95.SRID(), lv95.Coords())
	}
}

func TestSunPositionReturnsNaNForUnsupportedOrInvalidCoordinates(t *testing.T) {
	instant := time.Now()
	for _, point := range []*geom.Point{
		geom.NewPoint(geom.XY).SetSRID(3857).MustSetCoords(geom.Coord{828381, 593273}),
		geom.NewPoint(geom.XY).SetSRID(4326).MustSetCoords(geom.Coord{181, 0}),
	} {
		azimuth, altitude := SunPosition(*point, instant)
		if !math.IsNaN(azimuth) || !math.IsNaN(altitude) {
			t.Errorf("SunPosition(%v) = (%v, %v), want (NaN, NaN)", point, azimuth, altitude)
		}
	}
}

func equalSunCoords(a, b geom.Coord) bool {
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
