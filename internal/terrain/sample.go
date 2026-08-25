package terrain

import "errors"

func MeanSectorHeight(g *Grid, x, y, r1, r2, theta1, theta2 float64, cfg RingConfig) (float64, error) {
	if cfg.Radial < 1 || cfg.Angular < 1 {
		return 0, errors.New("terrain: sector sample counts must be >= 1")
	}
	if r2 <= r1 {
		return 0, errors.New("terrain: invalid sector radii")
	}
	points := SectorPoints(r1, r2, theta1, theta2, cfg.Radial, cfg.Angular)
	sum := 0.0
	inside := 0
	for _, p := range points {
		px := x + p.X
		py := y + p.Y
		if !g.Inside(px, py) {
			continue
		}
		h, err := g.HeightAt(px, py)
		if err != nil {
			return 0, err
		}
		sum += h
		inside++
	}
	if inside == 0 {
		return 0, errors.New("terrain: sector has no samples inside grid")
	}
	return sum / float64(inside), nil
}

func MeanRingHeight(g *Grid, x, y, r1, r2 float64, segments int, cfg RingConfig) (float64, error) {
	if segments < 1 {
		return 0, errors.New("terrain: segments must be >= 1")
	}
	sum := 0.0
	for s := 0; s < segments; s++ {
		theta1, theta2 := AngleRange(s, segments)
		h, err := MeanSectorHeight(g, x, y, r1, r2, theta1, theta2, cfg)
		if err != nil {
			return 0, err
		}
		sum += h
	}
	return sum / float64(segments), nil
}
