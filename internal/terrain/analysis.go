package terrain

import (
	"errors"
	"math"
)

func CompleteBouguerAnomaly(simple, terrain float64) float64 {
	return simple + terrain
}

func ResidualAnomaly(observed, regional float64) float64 {
	return observed - regional
}

func HeightStatistics(g *Grid) (minH, maxH, meanH float64, err error) {
	if g == nil || len(g.Heights) == 0 {
		return 0, 0, 0, ErrEmptyGrid
	}
	minH = g.Heights[0][0]
	maxH = minH
	sum := 0.0
	count := 0
	for _, row := range g.Heights {
		for _, h := range row {
			if h < minH {
				minH = h
			}
			if h > maxH {
				maxH = h
			}
			sum += h
			count++
		}
	}
	return minH, maxH, sum / float64(count), nil
}

func ReliefRoughness(g *Grid) (float64, error) {
	_, _, mean, err := HeightStatistics(g)
	if err != nil {
		return 0, err
	}
	sum := 0.0
	count := 0
	for _, row := range g.Heights {
		for _, h := range row {
			d := h - mean
			sum += d * d
			count++
		}
	}
	return math.Sqrt(sum / float64(count)), nil
}

func TerrainProfile(g *Grid, xs, ys []float64, rho float64) ([]float64, error) {
	if len(xs) != len(ys) {
		return nil, errors.New("terrain: coordinate slices must have equal length")
	}
	out := make([]float64, len(xs))
	for i := range xs {
		c, err := TerrainCorrection(g, xs[i], ys[i], rho)
		if err != nil {
			return nil, err
		}
		out[i] = c
	}
	return out, nil
}

func MeanGridHeight(g *Grid) (float64, error) {
	_, _, mean, err := HeightStatistics(g)
	return mean, err
}

func MaxGridHeight(g *Grid) (float64, error) {
	maxH, _, _, err := HeightStatistics(g)
	return maxH, err
}

func MinGridHeight(g *Grid) (float64, error) {
	_, minH, _, err := HeightStatistics(g)
	return minH, err
}
