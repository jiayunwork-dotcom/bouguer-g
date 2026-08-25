package terrain

import (
	"errors"
	"math"
)

var (
	ErrEmptyGrid = errors.New("terrain: grid has no cells")
	ErrCellSize  = errors.New("terrain: cell size must be positive")
	ErrRagged    = errors.New("terrain: grid rows must have equal length")
)

type Grid struct {
	OriginX  float64
	OriginY  float64
	CellSize float64
	Heights  [][]float64
}

func NewGrid(originX, originY, cellSize float64, heights [][]float64) (*Grid, error) {
	if cellSize <= 0 {
		return nil, ErrCellSize
	}
	if len(heights) == 0 || len(heights[0]) == 0 {
		return nil, ErrEmptyGrid
	}
	cols := len(heights[0])
	for _, row := range heights {
		if len(row) != cols {
			return nil, ErrRagged
		}
	}
	copied := make([][]float64, len(heights))
	for i := range heights {
		copied[i] = append([]float64(nil), heights[i]...)
	}
	return &Grid{OriginX: originX, OriginY: originY, CellSize: cellSize, Heights: copied}, nil
}

func (g *Grid) Rows() int {
	return len(g.Heights)
}

func (g *Grid) Cols() int {
	return len(g.Heights[0])
}

func (g *Grid) XMin() float64 {
	return g.OriginX
}

func (g *Grid) XMax() float64 {
	return g.OriginX + float64(g.Cols()-1)*g.CellSize
}

func (g *Grid) YMin() float64 {
	return g.OriginY
}

func (g *Grid) YMax() float64 {
	return g.OriginY + float64(g.Rows()-1)*g.CellSize
}

func (g *Grid) Inside(x, y float64) bool {
	return x >= g.XMin() && x <= g.XMax() && y >= g.YMin() && y <= g.YMax()
}

func (g *Grid) HeightAt(x, y float64) (float64, error) {
	if !g.Inside(x, y) {
		return 0, errors.New("terrain: point outside grid")
	}
	col := (x - g.OriginX) / g.CellSize
	row := (y - g.OriginY) / g.CellSize
	c0 := int(math.Floor(col))
	r0 := int(math.Floor(row))
	if c0 < 0 {
		c0 = 0
	}
	if r0 < 0 {
		r0 = 0
	}
	if c0 >= g.Cols()-1 {
		c0 = g.Cols() - 2
	}
	if r0 >= g.Rows()-1 {
		r0 = g.Rows() - 2
	}
	fc := col - float64(c0)
	fr := row - float64(r0)
	h00 := g.Heights[r0][c0]
	h01 := g.Heights[r0][c0+1]
	h10 := g.Heights[r0+1][c0]
	h11 := g.Heights[r0+1][c0+1]
	top := h00 + fc*(h01-h00)
	bottom := h10 + fc*(h11-h10)
	return top + fr*(bottom-top), nil
}

func (g *Grid) CellCenter(row, col int) (float64, float64) {
	x := g.OriginX + float64(col)*g.CellSize
	y := g.OriginY + float64(row)*g.CellSize
	return x, y
}

func (g *Grid) InscribedRadius(x, y float64) float64 {
	d := x - g.XMin()
	d = math.Min(d, g.XMax()-x)
	d = math.Min(d, y-g.YMin())
	return math.Min(d, g.YMax()-y)
}

func (g *Grid) MaxRadius(x, y float64) float64 {
	dx := math.Max(x-g.XMin(), g.XMax()-x)
	dy := math.Max(y-g.YMin(), g.YMax()-y)
	return math.Sqrt(dx*dx + dy*dy)
}
