package reduction

import (
	"math"
	"testing"
)

func sample() []float64 {
	return []float64{10, 12, 11, 9, 13}
}

func TestMeanAnomaly(t *testing.T) {
	mean, err := MeanAnomaly(sample())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(mean-11) > 1e-9 {
		t.Fatalf("mean = %v, want 11", mean)
	}
}

func TestStdDev(t *testing.T) {
	sd, err := StdDev(sample())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// population std of {10,12,11,9,13} = sqrt(10/5)=sqrt(2)=1.4142
	if math.Abs(sd-math.Sqrt(2)) > 1e-9 {
		t.Fatalf("std = %v, want %v", sd, math.Sqrt(2))
	}
}

func TestClosureError(t *testing.T) {
	if ClosureError(100, 98) != 2 {
		t.Fatal("closure = observed - predicted = 2")
	}
}

func TestLinearGradient(t *testing.T) {
	g, err := LinearGradient(10, 20, 100)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(g-0.1) > 1e-9 {
		t.Fatalf("gradient = %v, want 0.1", g)
	}
}

func TestMaxAnomaly(t *testing.T) {
	maxV, minV, maxI, minI, err := MaxAnomaly(sample())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if maxV != 13 || maxI != 4 {
		t.Fatalf("max = %v@%d", maxV, maxI)
	}
	if minV != 9 || minI != 3 {
		t.Fatalf("min = %v@%d", minV, minI)
	}
}

func TestRangeAnomaly(t *testing.T) {
	r, err := RangeAnomaly(sample())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(r-4) > 1e-9 {
		t.Fatalf("range = %v, want 4", r)
	}
}

func TestResidual(t *testing.T) {
	if Residual(15, 10) != 5 {
		t.Fatal("residual = observed - model")
	}
}

func TestSmoothedProfile(t *testing.T) {
	out, err := SmoothedProfile([]float64{0, 10, 0, 10, 0}, 1)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// point 2 (index 2) averages 10,0,10 -> 6.666...
	if math.Abs(out[2]-20.0/3.0) > 1e-9 {
		t.Fatalf("smoothed[2] = %v, want 6.667", out[2])
	}
}

func TestTrendRemoval(t *testing.T) {
	out, err := TrendRemoval([]float64{0, 1, 2, 3, 4})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	for _, v := range out {
		if math.Abs(v) > 1e-9 {
			t.Fatalf("detrended values should be ~0, got %v", v)
		}
	}
}

func TestDensityFromGradient(t *testing.T) {
	got, err := DensityFromGradient(0.04193 * 2.5)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(got-2.5) > 1e-9 {
		t.Fatalf("density = %v, want 2.5", got)
	}
}

func TestWeightedMean(t *testing.T) {
	got, err := WeightedMean([]float64{10, 20}, []float64{3, 1})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(got-12.5) > 1e-9 {
		t.Fatalf("weighted mean = %v, want 12.5", got)
	}
}

func TestRmsAnomaly(t *testing.T) {
	rms, err := RmsAnomaly([]float64{3, 4})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(rms-3.5355339059) > 1e-9 { // sqrt(12.5)
		t.Fatalf("rms = %v, want 3.5355", rms)
	}
}

func TestPercentile(t *testing.T) {
	got, err := Percentile([]float64{1, 2, 3, 4, 5}, 0.5)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(got-3) > 1e-9 {
		t.Fatalf("median = %v, want 3", got)
	}
}

func TestProfileCurvature(t *testing.T) {
	c, err := ProfileCurvature([]float64{1, 5, 1}, 1)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if c != -8 { // 1 - 2*5 + 1 = -8
		t.Fatalf("curvature = %v, want -8", c)
	}
}

func TestClosureAdjust(t *testing.T) {
	out, err := ClosureAdjust([]float64{1, 1, 2}, 4)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	sum := 0.0
	for _, v := range out {
		sum += v
	}
	if math.Abs(sum+4) > 1e-9 {
		t.Fatalf("sum of corrections = %v, want -4", sum)
	}
}

func TestAnomalyAt(t *testing.T) {
	got, err := AnomalyAt([]float64{0, 10, 20}, 1.5)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(got-15) > 1e-9 {
		t.Fatalf("interp = %v, want 15", got)
	}
}

func TestSignContrast(t *testing.T) {
	pos, neg, zero := SignContrast([]float64{1, -2, 0, 3, -4})
	if pos != 2 || neg != 2 || zero != 1 {
		t.Fatalf("counts = %d/%d/%d", pos, neg, zero)
	}
}

func TestLocalMaxima(t *testing.T) {
	out, err := LocalMaxima([]float64{1, 5, 1, 3, 0})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(out) != 2 || out[0] != 1 || out[1] != 3 {
		t.Fatalf("maxima at %v", out)
	}
}

func TestStrikeFilter(t *testing.T) {
	out, err := StrikeFilter([]float64{0, 10, 0, 10, 0})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// out[1] = 0.5*(a0+a2) - a1/2 = 0.5*(0+0) - 10/2 = -5
	if math.Abs(out[1]+5) > 1e-9 {
		t.Fatalf("strike[1] = %v, want -5", out[1])
	}
}

func TestGridMean2D(t *testing.T) {
	grid := []float64{1, 1, 2, 2, 3, 3, 4, 4}
	out, err := GridMean2D(grid, 4, 2, 2, 1)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// each 2-wide block averages to 1, 2, 3, 4 respectively
	if math.Abs(out[0]-1) > 1e-9 || math.Abs(out[3]-4) > 1e-9 {
		t.Fatalf("grid mean = %v", out)
	}
}

func TestCrossingCount(t *testing.T) {
	c, err := CrossingCount([]float64{-1, 1, -1, 1}, 0)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if c != 3 {
		t.Fatalf("crossings = %v, want 3", c)
	}
}

func TestAnomalyVarianceRatio(t *testing.T) {
	r, err := AnomalyVarianceRatio([]float64{0, 1, 2, 3, 4})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if r >= 1 {
		t.Fatalf("ratio should be < 1 after detrend, got %v", r)
	}
}

func TestPickWorstStation(t *testing.T) {
	idx, dev, err := PickWorstStation([]float64{10, 10, 10, 50})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if idx != 3 || math.Abs(dev-40) > 1e-9 {
		t.Fatalf("worst = idx %d dev %v", idx, dev)
	}
}

func TestPowerProxy(t *testing.T) {
	p, err := PowerProxy([]float64{3, 4})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(p-12.5) > 1e-9 { // (9+16)/2
		t.Fatalf("power = %v, want 12.5", p)
	}
}

func TestTerrainReliefIndex(t *testing.T) {
	r, err := TerrainReliefIndex([]float64{0, 100, 200})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	want := math.Sqrt((100*100 + 100*100) / 3.0)
	if math.Abs(r-want) > 1e-9 {
		t.Fatalf("relief = %v, want %v", r, want)
	}
}

func TestVectorSum(t *testing.T) {
	if math.Abs(VectorSum(3, 4)-5) > 1e-9 {
		t.Fatal("3-4-5 triangle")
	}
}

func TestAnomalySlopeProfile(t *testing.T) {
	out, err := AnomalySlopeProfile([]float64{0, 5, 2})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if out[0] != 5 || out[1] != 3 {
		t.Fatalf("slopes = %v", out)
	}
}

func TestCombinedNetworkError(t *testing.T) {
	got, err := CombinedNetworkError([]float64{10, 20}, []float64{9, 18})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	want := math.Sqrt((1.0 + 4.0) / 2.0)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("rms = %v, want %v", got, want)
	}
}

func TestOutlierMask(t *testing.T) {
	mask, err := OutlierMask([]float64{10, 10, 10, 100}, 1)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !mask[3] {
		t.Fatal("last station should be flagged")
	}
	if mask[0] {
		t.Fatal("first stations should not be flagged")
	}
}

func TestMedianAnomaly(t *testing.T) {
	got, err := MedianAnomaly([]float64{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got != 3 {
		t.Fatalf("median = %v, want 3", got)
	}
}

func TestAnomalyIndex(t *testing.T) {
	idx, err := AnomalyIndex([]float64{1, 5, 3})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if idx != 1 { // max abs is 5 at index 1
		t.Fatalf("index = %v, want 1", idx)
	}
}

func TestSmoothingDifference(t *testing.T) {
	d, err := SmoothingDifference([]float64{0, 10, 0}, 1)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if d <= 0 {
		t.Fatal("smoothing should change the profile")
	}
}

func TestProfileLength(t *testing.T) {
	got, err := ProfileLength(5, 10)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got != 40 { // (5-1)*10
		t.Fatalf("length = %v, want 40", got)
	}
}
