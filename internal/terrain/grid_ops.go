package terrain

import (
	"errors"
	"math"
)

func GridDifference(a, b *Grid) (*Grid, error) {
	if a == nil || b == nil {
		return nil, errors.New("terrain: nil grid")
	}
	if a.Rows() != b.Rows() || a.Cols() != b.Cols() || a.CellSize != b.CellSize {
		return nil, errors.New("terrain: grids must share geometry")
	}
	if a.OriginX != b.OriginX || a.OriginY != b.OriginY {
		return nil, errors.New("terrain: grids must share origin")
	}
	out := make([][]float64, a.Rows())
	for i := range out {
		out[i] = make([]float64, a.Cols())
		for j := range out[i] {
			out[i][j] = a.Heights[i][j] - b.Heights[i][j]
		}
	}
	return NewGrid(a.OriginX, a.OriginY, a.CellSize, out)
}

func CropGrid(g *Grid, x0, y0, x1, y1 float64) (*Grid, error) {
	if g == nil {
		return nil, errors.New("terrain: nil grid")
	}
	if x1 <= x0 || y1 <= y0 {
		return nil, errors.New("terrain: crop bounds must be increasing")
	}
	if !g.Inside(x0, y0) || !g.Inside(x1, y1) {
		return nil, errors.New("terrain: crop bounds outside grid")
	}
	c0 := int(math.Round((x0 - g.OriginX) / g.CellSize))
	r0 := int(math.Round((y0 - g.OriginY) / g.CellSize))
	c1 := int(math.Round((x1 - g.OriginX) / g.CellSize))
	r1 := int(math.Round((y1 - g.OriginY) / g.CellSize))
	if c1 <= c0 || r1 <= r0 {
		return nil, errors.New("terrain: crop must span at least one cell")
	}
	out := make([][]float64, r1-r0+1)
	for i := range out {
		out[i] = append([]float64(nil), g.Heights[r0+i][c0:c1+1]...)
	}
	return NewGrid(x0, y0, g.CellSize, out)
}

func CoarsenGrid(g *Grid, factor int) (*Grid, error) {
	if g == nil {
		return nil, errors.New("terrain: nil grid")
	}
	if factor < 1 {
		return nil, errors.New("terrain: coarsen factor must be >= 1")
	}
	rows := g.Rows() / factor
	cols := g.Cols() / factor
	if rows == 0 || cols == 0 {
		return nil, errors.New("terrain: grid too small to coarsen")
	}
	out := make([][]float64, rows)
	for i := range out {
		out[i] = make([]float64, cols)
		for j := range out[i] {
			sum := 0.0
			for di := 0; di < factor; di++ {
				for dj := 0; dj < factor; dj++ {
					sum += g.Heights[i*factor+di][j*factor+dj]
				}
			}
			out[i][j] = sum / float64(factor*factor)
		}
	}
	return NewGrid(g.OriginX, g.OriginY, g.CellSize*float64(factor), out)
}

func RadialHeightProfile(g *Grid, x, y float64, radii []float64, segments int) ([]float64, error) {
	if len(radii) < 2 {
		return nil, errors.New("terrain: radii must have at least two entries")
	}
	if segments < 1 {
		return nil, errors.New("terrain: segments must be >= 1")
	}
	out := make([]float64, len(radii)-1)
	for i := 0; i < len(radii)-1; i++ {
		mean, err := MeanRingHeight(g, x, y, radii[i], radii[i+1], segments, DefaultConfig())
		if err != nil {
			return nil, err
		}
		out[i] = mean
	}
	return out, nil
}

func AzimuthHeightProfile(g *Grid, x, y, r1, r2 float64, segments int) ([]float64, error) {
	if segments < 1 {
		return nil, errors.New("terrain: segments must be >= 1")
	}
	out := make([]float64, segments)
	for s := 0; s < segments; s++ {
		theta1, theta2 := AngleRange(s, segments)
		mean, err := MeanSectorHeight(g, x, y, r1, r2, theta1, theta2, DefaultConfig())
		if err != nil {
			return nil, err
		}
		out[s] = mean
	}
	return out, nil
}

func RegionalPlane(g *Grid) (*Grid, error) {
	if g == nil {
		return nil, errors.New("terrain: nil grid")
	}
	if g.Rows() < 2 || g.Cols() < 2 {
		return nil, errors.New("terrain: grid too small for plane")
	}
	var sx, sy, sz, sxx, syy, sxy, sxz, syz, n float64
	for i, row := range g.Heights {
		for j, h := range row {
			x := g.OriginX + float64(j)*g.CellSize
			y := g.OriginY + float64(i)*g.CellSize
			sx += x
			sy += y
			sz += h
			sxx += x * x
			syy += y * y
			sxy += x * y
			sxz += x * h
			syz += y * h
			n++
		}
	}
	det := n*(sxx*syy-sxy*sxy) - sx*(sx*syy-sxy*sy) + sy*(sx*sxy-sxx*sy)
	if math.Abs(det) < 1e-12 {
		return nil, errors.New("terrain: degenerate plane fit")
	}
	detA := sz*(sxx*syy-sxy*sxy) - sx*(sxz*syy-sxy*syz) + sy*(sxz*sxy-sxx*syz)
	detB := n*(sxz*syy-sxy*syz) - sz*(sx*syy-sxy*sy) + sy*(sx*syz-sxz*sy)
	detC := n*(sxx*syz-sxz*sxy) - sx*(sx*syz-sxz*sy) + sz*(sx*sxy-sxx*sy)
	a := detA / det
	b := detB / det
	c := detC / det
	out := make([][]float64, g.Rows())
	for i := range out {
		out[i] = make([]float64, g.Cols())
		for j := range out[i] {
			x := g.OriginX + float64(j)*g.CellSize
			y := g.OriginY + float64(i)*g.CellSize
			out[i][j] = a + b*x + c*y
		}
	}
	return NewGrid(g.OriginX, g.OriginY, g.CellSize, out)
}

func ResidualRelief(g *Grid) (*Grid, error) {
	if g == nil {
		return nil, errors.New("terrain: nil grid")
	}
	plane, err := RegionalPlane(g)
	if err != nil {
		return nil, err
	}
	return GridDifference(g, plane)
}
