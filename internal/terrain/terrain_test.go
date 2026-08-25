package terrain

import (
	"math"
	"testing"
)

func flatGrid(size int, h float64) *Grid {
	rows := make([][]float64, size)
	for i := range rows {
		rows[i] = make([]float64, size)
		for j := range rows[i] {
			rows[i][j] = h
		}
	}
	g, err := NewGrid(0, 0, 100, rows)
	if err != nil {
		panic(err)
	}
	return g
}

func peakGrid() *Grid {
	rows := make([][]float64, 9)
	for i := range rows {
		rows[i] = make([]float64, 9)
	}
	for i := 3; i <= 5; i++ {
		for j := 3; j <= 5; j++ {
			rows[i][j] = 100
		}
	}
	g, err := NewGrid(0, 0, 100, rows)
	if err != nil {
		panic(err)
	}
	return g
}

func TestFlatGridZeroCorrection(t *testing.T) {
	g := flatGrid(9, 50)
	got, err := TerrainCorrection(g, 400, 400, 2.67)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("flat terrain correction = %v, want 0", got)
	}
}

func TestPeakGridPositiveCorrection(t *testing.T) {
	g := peakGrid()
	got, err := TerrainCorrection(g, 400, 400, 2.67)
	if err != nil {
		t.Fatal(err)
	}
	if got <= 0 {
		t.Fatalf("peak terrain correction = %v, want > 0", got)
	}
}

func TestSymmetryEqualCorrection(t *testing.T) {
	g := peakGrid()
	left, err := TerrainCorrection(g, 300, 400, 2.67)
	if err != nil {
		t.Fatal(err)
	}
	right, err := TerrainCorrection(g, 500, 400, 2.67)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(left-right) > 1e-9 {
		t.Fatalf("symmetric corrections differ: left=%.6f right=%.6f", left, right)
	}
}

func TestDensityDoublingScalesCorrection(t *testing.T) {
	g := peakGrid()
	low, err := TerrainCorrection(g, 400, 400, 1.0)
	if err != nil {
		t.Fatal(err)
	}
	high, err := TerrainCorrection(g, 400, 400, 2.0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(high-2*low) > 1e-9 {
		t.Fatalf("correction with rho=2 (%.6f) != 2*rho=1 (%.6f)", high, low)
	}
}

func TestHeightAtBilinear(t *testing.T) {
	rows := [][]float64{{0, 10}, {20, 30}}
	g, err := NewGrid(0, 0, 100, rows)
	if err != nil {
		t.Fatal(err)
	}
	got, err := g.HeightAt(50, 50)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-15) > 1e-9 {
		t.Fatalf("bilinear height at center = %v, want 15", got)
	}
}

func TestRingRadiiMonotonic(t *testing.T) {
	radii, err := RingRadii(50, 400, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(radii) != 9 {
		t.Fatalf("len(radii) = %d, want 9", len(radii))
	}
	for i := 1; i < len(radii); i++ {
		if radii[i] <= radii[i-1] {
			t.Fatalf("radii not monotonic at %d: %v", i, radii)
		}
	}
	if radii[len(radii)-1] != 400 {
		t.Fatalf("last radius = %v, want 400", radii[len(radii)-1])
	}
}

func TestTerrainProfileLength(t *testing.T) {
	g := peakGrid()
	xs := []float64{300, 400, 500}
	ys := []float64{400, 400, 400}
	got, err := TerrainProfile(g, xs, ys, 2.67)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("profile length = %d, want 3", len(got))
	}
	for _, c := range got {
		if c < 0 {
			t.Fatalf("profile correction negative: %v", got)
		}
	}
}

func TestEstimateDensity(t *testing.T) {
	g := peakGrid()
	target, err := TerrainCorrection(g, 400, 400, 2.5)
	if err != nil {
		t.Fatal(err)
	}
	got, err := EstimateDensity(g, 400, 400, target)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-2.5) > 1e-3 {
		t.Fatalf("estimated density = %.4f, want ~2.5", got)
	}
}

func TestCompleteBouguerAnomaly(t *testing.T) {
	if got := CompleteBouguerAnomaly(-100, 12.5); math.Abs(got+87.5) > 1e-9 {
		t.Fatalf("complete anomaly = %v, want -87.5", got)
	}
}

func TestGridValidation(t *testing.T) {
	if _, err := NewGrid(0, 0, 0, [][]float64{{0}}); err == nil {
		t.Fatal("zero cell size must error")
	}
	if _, err := NewGrid(0, 0, 100, [][]float64{{1}, {2, 3}}); err == nil {
		t.Fatal("ragged grid must error")
	}
}

func TestStatistics(t *testing.T) {
	g := flatGrid(4, 7)
	minH, maxH, meanH, err := HeightStatistics(g)
	if err != nil {
		t.Fatal(err)
	}
	if minH != 7 || maxH != 7 || meanH != 7 {
		t.Fatalf("stats = %v/%v/%v, want 7/7/7", minH, maxH, meanH)
	}
}

func TestGridDifference(t *testing.T) {
	a := flatGrid(3, 10)
	b := flatGrid(3, 4)
	d, err := GridDifference(a, b)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.HeightAt(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-6) > 1e-9 {
		t.Fatalf("difference height = %v, want 6", got)
	}
}

func TestCropGrid(t *testing.T) {
	g := flatGrid(5, 3)
	got, err := CropGrid(g, 100, 100, 300, 300)
	if err != nil {
		t.Fatal(err)
	}
	if got.Rows() != 3 || got.Cols() != 3 {
		t.Fatalf("crop size = %dx%d, want 3x3", got.Rows(), got.Cols())
	}
}

func TestCoarsenGrid(t *testing.T) {
	rows := [][]float64{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}, {13, 14, 15, 16}}
	g, err := NewGrid(0, 0, 100, rows)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CoarsenGrid(g, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Cols() != 2 || got.Rows() != 2 {
		t.Fatalf("coarsened size = %dx%d, want 2x2", got.Rows(), got.Cols())
	}
	if math.Abs(got.Heights[0][0]-3.5) > 1e-9 {
		t.Fatalf("coarsened cell = %v, want 3.5", got.Heights[0][0])
	}
}

func TestRegionalPlaneFlat(t *testing.T) {
	g := flatGrid(5, 100)
	plane, err := RegionalPlane(g)
	if err != nil {
		t.Fatal(err)
	}
	h, err := plane.HeightAt(200, 200)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(h-100) > 1e-6 {
		t.Fatalf("plane height = %v, want 100", h)
	}
}

func TestRadialHeightProfile(t *testing.T) {
	g := peakGrid()
	got, err := RadialHeightProfile(g, 400, 400, []float64{100, 200, 300}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("radial profile length = %d, want 2", len(got))
	}
}
