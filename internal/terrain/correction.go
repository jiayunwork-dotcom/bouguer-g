package terrain

import (
	"errors"
	"math"
)

const (
	GravityConstant = 6.67430e-11
	MS2ToMGal       = 1e5
)

func DensitySI(rhoGCC float64) float64 {
	return rhoGCC * 1000
}

func SectorCorrection(r1, r2, theta1, theta2, height, rho float64) (float64, error) {
	if r1 < 0 || r2 <= r1 {
		return 0, errors.New("terrain: invalid sector radii")
	}
	if theta2 <= theta1 {
		return 0, errors.New("terrain: invalid sector angles")
	}
	if rho <= 0 {
		return 0, errors.New("terrain: density must be positive")
	}
	if height == 0 {
		return 0, nil
	}
	dTheta := theta2 - theta1
	z := math.Abs(height)
	outer := math.Sqrt(r2*r2 + z*z)
	inner := math.Sqrt(r1*r1 + z*z)
	attraction := GravityConstant * DensitySI(rho) * dTheta * ((r2 - r1) - (outer - inner))
	if attraction < 0 {
		attraction = 0
	}
	return attraction * MS2ToMGal, nil
}

func TerrainCorrection(g *Grid, x, y, rho float64) (float64, error) {
	return TerrainCorrectionConfig(g, x, y, rho, DefaultConfig())
}

func TerrainCorrectionConfig(g *Grid, x, y, rho float64, cfg RingConfig) (float64, error) {
	if g == nil {
		return 0, errors.New("terrain: nil grid")
	}
	if !g.Inside(x, y) {
		return 0, errors.New("terrain: station outside grid")
	}
	if rho <= 0 {
		return 0, errors.New("terrain: density must be positive")
	}
	if cfg.Rings < 1 || cfg.Segments < 1 || cfg.Radial < 1 || cfg.Angular < 1 {
		return 0, errors.New("terrain: ring and sample counts must be >= 1")
	}
	stationH, err := g.HeightAt(x, y)
	if err != nil {
		return 0, err
	}
	maxR := g.InscribedRadius(x, y)
	if maxR <= g.CellSize {
		return 0, errors.New("terrain: station too close to grid edge")
	}
	inner := g.CellSize * 0.5
	radii, err := RingRadii(inner, maxR, cfg.Rings)
	if err != nil {
		return 0, err
	}
	total := 0.0
	for ring := 0; ring < cfg.Rings; ring++ {
		r1, r2 := RadialRange(radii, ring)
		for segment := 0; segment < cfg.Segments; segment++ {
			theta1, theta2 := AngleRange(segment, cfg.Segments)
			meanH, err := MeanSectorHeight(g, x, y, r1, r2, theta1, theta2, cfg)
			if err != nil {
				return 0, err
			}
			c, err := SectorCorrection(r1, r2, theta1, theta2, meanH-stationH, rho)
			if err != nil {
				return 0, err
			}
			total += c
		}
	}
	return total, nil
}
