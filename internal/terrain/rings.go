package terrain

import (
	"errors"
	"math"
)

type RingConfig struct {
	Rings    int
	Segments int
	Radial   int
	Angular  int
}

func DefaultConfig() RingConfig {
	return RingConfig{Rings: 12, Segments: 8, Radial: 3, Angular: 2}
}

func RingRadii(inner, outer float64, rings int) ([]float64, error) {
	if inner <= 0 {
		return nil, errors.New("terrain: inner radius must be positive")
	}
	if outer <= inner {
		return nil, errors.New("terrain: outer radius must exceed inner radius")
	}
	if rings < 1 {
		return nil, errors.New("terrain: rings must be >= 1")
	}
	out := make([]float64, rings+1)
	out[0] = inner
	scale := math.Log(outer / inner)
	for i := 1; i <= rings; i++ {
		out[i] = inner * math.Exp(scale*float64(i)/float64(rings))
	}
	out[rings] = outer
	return out, nil
}

func AngleRange(segment, segments int) (float64, float64) {
	span := 2 * math.Pi / float64(segments)
	theta1 := span * float64(segment)
	return theta1, theta1 + span
}

func RadialRange(radii []float64, ring int) (float64, float64) {
	return radii[ring], radii[ring+1]
}

type Point struct {
	X float64
	Y float64
}

func SectorPoints(r1, r2, theta1, theta2 float64, radial, angular int) []Point {
	points := make([]Point, 0, radial*angular)
	for i := 0; i < radial; i++ {
		f := (float64(i) + 0.5) / float64(radial)
		r := r1 + (r2-r1)*f
		for j := 0; j < angular; j++ {
			af := (float64(j) + 0.5) / float64(angular)
			theta := theta1 + (theta2-theta1)*af
			points = append(points, Point{
				X: r * math.Cos(theta),
				Y: r * math.Sin(theta),
			})
		}
	}
	return points
}
