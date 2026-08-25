package terrain

import "errors"

func EstimateDensity(g *Grid, x, y, targetCorrection float64) (float64, error) {
	if g == nil {
		return 0, errors.New("terrain: nil grid")
	}
	if targetCorrection <= 0 {
		return 0, errors.New("terrain: target correction must be positive")
	}
	lo := 0.5
	hi := 5.0
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		c, err := TerrainCorrection(g, x, y, mid)
		if err != nil {
			return 0, err
		}
		if c < targetCorrection {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

func DensityForSlab(correctionMGal, heightM float64) (float64, error) {
	if heightM <= 0 {
		return 0, errors.New("terrain: height must be positive")
	}
	if correctionMGal < 0 {
		return 0, errors.New("terrain: correction must be non-negative")
	}
	return correctionMGal / (0.04193 * heightM), nil
}
