package graph

import (
	"math"
	"time"

	"github.com/rp2709/gotopo/gotopo"
	"github.com/rp2709/gotopo/schema"
	"github.com/rp2709/gotopo/sg2"
	"github.com/rp2709/gotopo/viewsheds_generation"
	"github.com/twpayne/go-geom"
)

var roadTypeScores = map[schema.ObjectType]float64{
	schema.OBJECT_TYPE_SORTIE_AUTOROUTE:            1.0,
	schema.OBJECT_TYPE_ENTREE_AUTOROUTE:            1.0,
	schema.OBJECT_TYPE_AUTOROUTE:                   1.0,
	schema.OBJECT_TYPE_AIRE_DE_REPOS:               1.0,
	schema.OBJECT_TYPE_LIAISON:                     1.0,
	schema.OBJECT_TYPE_ACCES:                       1.0,
	schema.OBJECT_TYPE_ACCES_DE_SERVICE:            1.0,
	schema.OBJECT_TYPE_ROUTE_10M:                   0.8,
	schema.OBJECT_TYPE_ROUTE_8M:                    0.7,
	schema.OBJECT_TYPE_ROUTE_6M:                    0.6,
	schema.OBJECT_TYPE_ROUTE_4M:                    0.2,
	schema.OBJECT_TYPE_ROUTE_3M:                    0.0,
	schema.OBJECT_TYPE_PLACE:                       0.0,
	schema.OBJECT_TYPE_TRAIN_AUTOBUS:               1.0,
	schema.OBJECT_TYPE_BAC:                         0.5,
	schema.OBJECT_TYPE_CHEMIN_2M:                   0.05,
	schema.OBJECT_TYPE_CHEMIN_1M:                   0.1,
	schema.OBJECT_TYPE_FRAGMENT_CHEMIN_1M:          0.0,
	schema.OBJECT_TYPE_FRAGMENT_CHEMIN_2M:          0.0,
	schema.OBJECT_TYPE_MARQUE_TRACEE:               0.5,
	schema.OBJECT_TYPE_SEMI_AUTOROUTE:              1.0,
	schema.OBJECT_TYPE_VIA_FERRATA:                 1.0,
	schema.OBJECT_TYPE_MOBILITE_DOUCE_NON_ATTRIBUE: 0.0,
}

var surfaceTypeScores = map[schema.SurfaceType]float64{
	schema.SURFACE_DURE:          0.0,
	schema.SURFACE_NATURE:        0.5,
	schema.SURFACE_INCONNU:       0.4,
	schema.SURFACE_PAS_DE_VALEUR: 0.4,
}

// Percentage of the distance spent in the sun
func sunExposureMetric(e gotopo.EdgeAgg, t time.Time) float64 {
	if len(e.Viewsheds) == 0 {
		return 0
	}

	centerCoord := e.Shape.Coord(e.Shape.NumCoords() / 2)
	edgeCenter := geom.NewPoint(geom.XY).SetSRID(e.Shape.SRID()).MustSetCoords(geom.Coord{centerCoord.X(), centerCoord.Y()})
	azimuth, altitude := sg2.SunPosition(*edgeCenter, t)
	if math.IsNaN(altitude) || altitude <= 0 {
		return 0
	}
	azimuth = azimuth * math.Pi / 180
	zenith := math.Pi/2 - altitude*math.Pi/180
	packingMethod := viewsheds_generation.DefaultEvenPackingMethod

	score := 0.0
	validNb := 0
	for _, vs := range e.Viewsheds {
		if !vs.Valid {
			continue
		}
		obstruction := packingMethod.Interpolate(vs, azimuth, zenith)
		if math.IsNaN(obstruction) || math.IsInf(obstruction, 0) {
			continue
		}
		validNb++
		score += 1.0 - obstruction
	}

	if validNb == 0 {
		return 0
	}

	return score / float64(validNb)
}

func distanceMetric(e gotopo.EdgeAgg, _ time.Time) float64 {
	return 1.0
}

func roadTypeMetric(e gotopo.EdgeAgg, _ time.Time) float64 {
	return roadTypeScores[e.RoadType]
}

func surfaceTypeMetric(e gotopo.EdgeAgg, _ time.Time) float64 {
	return surfaceTypeScores[e.SurfaceType]
}

func slopeMetric(e gotopo.EdgeAgg, _ time.Time) float64 {
	slopeScore := 0.0
	coords := e.Shape.Coords()
	for i := 0; i < e.Shape.NumCoords()-1; i++ {
		currentAlti := e.Shape.FlatCoords()[i*e.Shape.Stride()+2]
		nextAlti := e.Shape.FlatCoords()[(i+1)*e.Shape.Stride()+2]
		dx, dy := coords[i+1].X()-coords[i].X(), coords[i+1].Y()-coords[i].Y()
		slope := (nextAlti - currentAlti) / math.Sqrt(dx*dx+dy*dy)
		if slope > 0 {
			slopeScore += slope
		}
	}
	// I would like to map this slope percentage to values where 1.0 is the steepest slope there is
	// and 0.0 flat or descending. I am assuming that there is no road with a slope greater than 30% and therefore multiply the slope by 3
	return 3 * slopeScore
}

const (
	flatCyclingSpeedKmh = 16.0
	minCyclingSpeedKmh  = 5.0
	maxCyclingSpeedKmh  = 35.0
)

func DefaultEdgeDuration(e gotopo.EdgeAgg) time.Duration {
	coords := e.Shape.FlatCoords()
	stride := e.Shape.Stride()
	n := e.Shape.NumCoords()

	if n < 2 || e.Length <= 0 {
		return 0
	}

	startElevation := coords[2]
	endElevation := coords[(n-1)*stride+2]

	slope := (endElevation - startElevation) / e.Length

	// Convert gradient to percentage.
	slopePercent := slope * 100

	speed := flatCyclingSpeedKmh

	if slopePercent > 0 {
		speed -= 1.44 * slopePercent
	} else {
		speed += 0.86 * -slopePercent
	}

	speed = math.Max(minCyclingSpeedKmh,
		math.Min(maxCyclingSpeedKmh, speed))

	// Convert metres and km/h into seconds.
	seconds := e.Length * 3.6 / speed

	return time.Duration(seconds * float64(time.Second))
}

func (metrics Metrics) Balance() {
	sumOfWeight := 0.0
	for _, m := range metrics {
		sumOfWeight += m.weight
	}
	if sumOfWeight == 0.0 {
		return
	}
	adjustment := 1.0 / sumOfWeight
	for i := range metrics {
		metrics[i].weight *= adjustment
	}
}
