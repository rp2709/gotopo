// Package sg2 computes the topocentric geometric position of the Sun using
// the Solar Geometry 2 (SG2) algorithm of Blanc and Wald (2012).
//
// Geographic points use the conventional GIS axis order: X is longitude and
// Y is latitude, both in decimal degrees. If the point has a Z coordinate it
// is interpreted as ellipsoidal height in metres; otherwise height is zero.
//
// SunPosition returns azimuth clockwise from true north in radians
// and geometric altitude in radians (positive above the horizon). Altitude is
// not corrected for atmospheric refraction, matching the core SG2 output
// (topocentric gamma_S0). The supplied time is interpreted as UTC+2 and is corrected as such
//
// SG2's published accuracy is approximately 0.003 degrees over 1980–2030.
// The direct trigonometric series is evaluated without the optional
// precomputed daily interpolation tables.
package sg2

import (
	"math"
	"time"

	"github.com/rp2709/gotopo/utils"
	"github.com/twpayne/go-geom"
)

// SunPosition returns the Sun's azimuth and geometric altitude, in degrees,
// for a geographic point and an absolute time.
//
// The geom.Point ordinates are longitude (X), latitude (Y), and optional
// ellipsoidal height in metres (Z). Empty points, non-finite coordinates, or
// coordinates outside the geographic ranges return (NaN, NaN). Longitude is
// restricted to [-180, 180] and latitude to [-90, 90].
//
// No error can be returned because the requested API has no error result.
func SunPosition(point geom.Point, instant time.Time) (azimuth, altitude float64) {
	invalid := math.NaN()
	if point.Empty() {
		return invalid, invalid
	}

	geographicPoint := point.Clone()
	switch geographicPoint.SRID() {
	case 4326:
	case 2056:
		conversion, err := utils.GetProj(2056, 4326)
		if err != nil || conversion.Convert(geographicPoint) != nil {
			return invalid, invalid
		}
	default:
		return invalid, invalid
	}
	coords := geographicPoint.Coords()
	if len(coords) < 2 {
		return invalid, invalid
	}
	longitude := coords[0]
	latitude := coords[1]
	height := 0.0
	if zIndex := geographicPoint.Layout().ZIndex(); zIndex >= 0 {
		height = coords[zIndex]
	}

	if !finite(longitude) || !finite(latitude) || !finite(height) ||
		longitude < -180 || longitude > 180 || latitude < -90 || latitude > 90 {
		return invalid, invalid
	}

	return sunPosition(latitude, longitude, height, instant)
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
