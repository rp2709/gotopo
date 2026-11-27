package graph

import (
	"fmt"
	"time"
)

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

type Stats struct {
	Length      float64
	Climb       float64
	SunExposure time.Duration
	Duration    time.Duration
}

func NewStats(p Path, t time.Time) Stats {
	return Stats{
		Length:      p.Length(),
		Climb:       p.Climb(),
		SunExposure: p.SunExposure(t),
		Duration:    p.Duration(),
	}
}

func Comparison(s1 Stats, s2 Stats) {
	fmt.Printf("Relative difference of length: %f\n", (s2.Length-s1.Length)/s1.Length*100)
	fmt.Printf("Relative difference of climb: %f\n", (s2.Climb-s1.Climb)/s1.Climb*100)
	fmt.Printf("Relative difference of sun exposure: %f\n", (s2.SunExposure.Seconds()-s1.SunExposure.Seconds())/s1.Duration.Seconds()*100)
	fmt.Printf("Relative difference of duration: %f\n", (s2.Duration.Seconds()-s1.Duration.Seconds())/s1.Duration.Seconds()*100)
}
