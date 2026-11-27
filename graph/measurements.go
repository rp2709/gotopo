package graph

import "time"

// Length in meters of the whole path
func (p Path) Length() float64 {
	totalLength := 0.0
	for _, edge := range p {
		totalLength += edge.Length
	}
	return totalLength
}

// Climb returns the sum of altitude gains along the path
func (p Path) Climb() float64 {
	sumOfGains := 0.0

	for _, e := range p {
		coords := e.Shape.FlatCoords()
		for i := 0; i < e.Shape.NumCoords()-1; i++ {
			currentAlti := coords[i*e.Shape.Stride()+2]
			nextAlti := coords[(i+1)*e.Shape.Stride()+2]
			if nextAlti > currentAlti {
				sumOfGains += nextAlti - currentAlti
			}
		}
	}

	return sumOfGains / float64(len(p))
}

func (p Path) SunExposure(departureTime time.Time) time.Duration {
	t := departureTime
	timeInTheSun := time.Duration(0)
	for _, edge := range p {
		travelTime := DefaultEdgeDuration(edge)
		exposition := sunExposureMetric(edge, t)
		timeInTheSun += time.Duration(travelTime.Seconds()*exposition) * time.Second
	}
	return timeInTheSun
}

func (p Path) Duration() time.Duration {
	d := time.Duration(0)
	for _, edge := range p {
		d += DefaultEdgeDuration(edge)
	}
	return d
}
