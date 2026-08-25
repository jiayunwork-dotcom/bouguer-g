package reduction

import (
	"errors"
	"math"
)

var ErrNoStations = errors.New("at least one station is required")

func MeanAnomaly(anoms []float64) (float64, error) {
	if len(anoms) == 0 {
		return 0, ErrNoStations
	}
	sum := 0.0
	for _, a := range anoms {
		sum += a
	}
	return sum / float64(len(anoms)), nil
}

func StdDev(anoms []float64) (float64, error) {
	if len(anoms) == 0 {
		return 0, ErrNoStations
	}
	mean, _ := MeanAnomaly(anoms)
	sum := 0.0
	for _, a := range anoms {
		d := a - mean
		sum += d * d
	}
	return math.Sqrt(sum / float64(len(anoms))), nil
}

func ClosureError(observed, predicted float64) float64 {
	return observed - predicted
}

func LinearGradient(anom1, anom2, distance float64) (float64, error) {
	if distance <= 0 {
		return 0, errors.New("distance must be > 0")
	}
	return (anom2 - anom1) / distance, nil
}

func MaxAnomaly(anoms []float64) (maxVal, minVal float64, maxIdx, minIdx int, err error) {
	if len(anoms) == 0 {
		return 0, 0, 0, 0, ErrNoStations
	}
	maxVal = anoms[0]
	minVal = anoms[0]
	maxIdx = 0
	minIdx = 0
	for i, a := range anoms {
		if a > maxVal {
			maxVal = a
			maxIdx = i
		}
		if a < minVal {
			minVal = a
			minIdx = i
		}
	}
	return maxVal, minVal, maxIdx, minIdx, nil
}

func RangeAnomaly(anoms []float64) (float64, error) {
	maxV, minV, _, _, err := MaxAnomaly(anoms)
	if err != nil {
		return 0, err
	}
	return maxV - minV, nil
}

func Residual(observed, model float64) float64 {
	return observed - model
}

func SmoothedProfile(anoms []float64, window int) ([]float64, error) {
	if len(anoms) == 0 {
		return nil, ErrNoStations
	}
	if window < 0 {
		return nil, errors.New("window must be >= 0")
	}
	out := make([]float64, len(anoms))
	for i := range anoms {
		lo := i - window
		if lo < 0 {
			lo = 0
		}
		hi := i + window
		if hi >= len(anoms) {
			hi = len(anoms) - 1
		}
		sum := 0.0
		for j := lo; j <= hi; j++ {
			sum += anoms[j]
		}
		out[i] = sum / float64(hi-lo+1)
	}
	return out, nil
}

func TrendRemoval(anoms []float64) ([]float64, error) {
	n := len(anoms)
	if n < 2 {
		return nil, ErrNoStations
	}
	var sx, sy, sxx, sxy float64
	for i, a := range anoms {
		x := float64(i)
		sx += x
		sy += a
		sxx += x * x
		sxy += x * a
	}
	denom := float64(n)*sxx - sx*sx
	if math.Abs(denom) < 1e-15 {
		return nil, errors.New("degenerate trend fit")
	}
	b := (float64(n)*sxy - sx*sy) / denom
	a := (sy - b*sx) / float64(n)
	out := make([]float64, n)
	for i, v := range anoms {
		out[i] = v - (a + b*float64(i))
	}
	return out, nil
}

func DensityFromGradient(gradientMGalPerM float64) (float64, error) {
	if gradientMGalPerM < 0 {
		return 0, errors.New("gradient must be >= 0")
	}
	return gradientMGalPerM / 0.04193, nil
}

func WeightedMean(anoms, weights []float64) (float64, error) {
	if len(anoms) != len(weights) || len(anoms) == 0 {
		return 0, ErrNoStations
	}
	sw := 0.0
	acc := 0.0
	for i, a := range anoms {
		if weights[i] < 0 {
			return 0, errors.New("weights must be non-negative")
		}
		acc += weights[i] * a
		sw += weights[i]
	}
	if sw == 0 {
		return 0, errors.New("total weight is zero")
	}
	return acc / sw, nil
}

func RmsAnomaly(anoms []float64) (float64, error) {
	if len(anoms) == 0 {
		return 0, ErrNoStations
	}
	sum := 0.0
	for _, a := range anoms {
		sum += a * a
	}
	return math.Sqrt(sum / float64(len(anoms))), nil
}

func SortedAnomalies(anoms []float64) ([]float64, error) {
	if len(anoms) == 0 {
		return nil, ErrNoStations
	}
	out := make([]float64, len(anoms))
	copy(out, anoms)
	for i := 1; i < len(out); i++ {
		x := out[i]
		j := i - 1
		for j >= 0 && out[j] > x {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = x
	}
	return out, nil
}

func Percentile(anoms []float64, p float64) (float64, error) {
	if p < 0 || p > 1 {
		return 0, errors.New("p must be in [0,1]")
	}
	s, err := SortedAnomalies(anoms)
	if err != nil {
		return 0, err
	}
	if len(s) == 1 {
		return s[0], nil
	}
	rank := p * float64(len(s)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return s[lo], nil
	}
	frac := rank - float64(lo)
	return s[lo] + frac*(s[hi]-s[lo]), nil
}

func ProfileCurvature(anoms []float64, i int) (float64, error) {
	if i <= 0 || i >= len(anoms)-1 {
		return 0, errors.New("index must be interior to the profile")
	}
	return anoms[i-1] - 2*anoms[i] + anoms[i+1], nil
}

func ClosureAdjust(legs []float64, closure float64) ([]float64, error) {
	if len(legs) == 0 {
		return nil, ErrNoStations
	}
	total := 0.0
	for _, l := range legs {
		if l < 0 {
			return nil, errors.New("leg length must be >= 0")
		}
		total += l
	}
	if total == 0 {
		return nil, errors.New("total leg length is zero")
	}
	out := make([]float64, len(legs))
	for i, l := range legs {
		out[i] = -closure * (l / total)
	}
	return out, nil
}

func AnomalyAt(anoms []float64, x float64) (float64, error) {
	n := len(anoms)
	if n == 0 {
		return 0, ErrNoStations
	}
	if x < 0 || x > float64(n-1) {
		return 0, errors.New("x out of profile range")
	}
	i := int(math.Floor(x))
	if i >= n-1 {
		return anoms[n-1], nil
	}
	frac := x - float64(i)
	return anoms[i] + frac*(anoms[i+1]-anoms[i]), nil
}

func SignContrast(anoms []float64) (pos, neg, zero int) {
	for _, a := range anoms {
		if a > 0 {
			pos++
		} else if a < 0 {
			neg++
		} else {
			zero++
		}
	}
	return pos, neg, zero
}

func LocalMaxima(anoms []float64) ([]int, error) {
	if len(anoms) < 3 {
		return nil, ErrNoStations
	}
	out := make([]int, 0, len(anoms))
	for i := 1; i < len(anoms)-1; i++ {
		if anoms[i] > anoms[i-1] && anoms[i] > anoms[i+1] {
			out = append(out, i)
		}
	}
	return out, nil
}

func StrikeFilter(anoms []float64) ([]float64, error) {
	n := len(anoms)
	if n < 3 {
		return nil, ErrNoStations
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		if i == 0 || i == n-1 {
			out[i] = anoms[i]
			continue
		}
		out[i] = 0.5*(anoms[i-1]+anoms[i+1]) - anoms[i]/2.0
	}
	return out, nil
}

func GridMean2D(grid []float64, nx, ny, blockX, blockY int) ([]float64, error) {
	if len(grid) != nx*ny {
		return nil, errors.New("grid size must be nx*ny")
	}
	if blockX <= 0 || blockY <= 0 || nx%blockX != 0 || ny%blockY != 0 {
		return nil, errors.New("block size must tile the grid")
	}
	outNX := nx / blockX
	outNY := ny / blockY
	out := make([]float64, outNX*outNY)
	for by := 0; by < outNY; by++ {
		for bx := 0; bx < outNX; bx++ {
			sum := 0.0
			cnt := 0
			for dy := 0; dy < blockY; dy++ {
				for dx := 0; dx < blockX; dx++ {
					idx := (by*blockY+dy)*nx + (bx*blockX + dx)
					sum += grid[idx]
					cnt++
				}
			}
			out[by*outNX+bx] = sum / float64(cnt)
		}
	}
	return out, nil
}

func CrossingCount(anoms []float64, threshold float64) (int, error) {
	if len(anoms) < 2 {
		return 0, ErrNoStations
	}
	cross := 0
	for i := 1; i < len(anoms); i++ {
		a := anoms[i-1] - threshold
		b := anoms[i] - threshold
		if (a < 0 && b >= 0) || (a >= 0 && b < 0) {
			cross++
		}
	}
	return cross, nil
}

func AnomalyVarianceRatio(anoms []float64) (float64, error) {
	raw, err := StdDev(anoms)
	if err != nil {
		return 0, err
	}
	resid, err := TrendRemoval(anoms)
	if err != nil {
		return 0, err
	}
	residStd, err := StdDev(resid)
	if err != nil {
		return 0, err
	}
	if raw == 0 {
		return 0, nil
	}
	return (residStd * residStd) / (raw * raw), nil
}

func PickWorstStation(anoms []float64) (int, float64, error) {
	if len(anoms) == 0 {
		return 0, 0, ErrNoStations
	}
	med, err := Percentile(anoms, 0.5)
	if err != nil {
		return 0, 0, err
	}
	best := 0
	bestDev := -1.0
	for i, a := range anoms {
		dev := math.Abs(a - med)
		if dev > bestDev {
			bestDev = dev
			best = i
		}
	}
	return best, bestDev, nil
}

func PowerProxy(anoms []float64) (float64, error) {
	if len(anoms) == 0 {
		return 0, ErrNoStations
	}
	sum := 0.0
	for _, a := range anoms {
		sum += a * a
	}
	return sum / float64(len(anoms)), nil
}

func TerrainReliefIndex(elevations []float64) (float64, error) {
	if len(elevations) == 0 {
		return 0, ErrNoStations
	}
	mean := 0.0
	for _, e := range elevations {
		mean += e
	}
	mean /= float64(len(elevations))
	sum := 0.0
	for _, e := range elevations {
		d := e - mean
		sum += d * d
	}
	return math.Sqrt(sum / float64(len(elevations))), nil
}

func VectorSum(vertical, horizontal float64) float64 {
	return math.Sqrt(vertical*vertical + horizontal*horizontal)
}

func AnomalySlopeProfile(anoms []float64) ([]float64, error) {
	n := len(anoms)
	if n < 2 {
		return nil, ErrNoStations
	}
	out := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		out[i] = math.Abs(anoms[i+1] - anoms[i])
	}
	return out, nil
}

func CombinedNetworkError(observed, model []float64) (float64, error) {
	if len(observed) != len(model) || len(observed) == 0 {
		return 0, ErrNoStations
	}
	sum := 0.0
	for i := range observed {
		d := observed[i] - model[i]
		sum += d * d
	}
	return math.Sqrt(sum / float64(len(observed))), nil
}

func OutlierMask(anoms []float64, k float64) ([]bool, error) {
	if len(anoms) == 0 {
		return nil, ErrNoStations
	}
	mean, err := MeanAnomaly(anoms)
	if err != nil {
		return nil, err
	}
	sd, err := StdDev(anoms)
	if err != nil {
		return nil, err
	}
	if sd == 0 {
		out := make([]bool, len(anoms))
		return out, nil
	}
	out := make([]bool, len(anoms))
	for i, a := range anoms {
		out[i] = math.Abs(a-mean) > k*sd
	}
	return out, nil
}

func MedianAnomaly(anoms []float64) (float64, error) {
	return Percentile(anoms, 0.5)
}

func AnomalyIndex(anoms []float64) (int, error) {
	_, _, maxI, _, err := MaxAnomaly(anoms)
	if err != nil {
		return 0, err
	}
	return maxI, nil
}

func SmoothingDifference(anoms []float64, window int) (float64, error) {
	sm, err := SmoothedProfile(anoms, window)
	if err != nil {
		return 0, err
	}
	sum := 0.0
	for i := range anoms {
		sum += math.Abs(sm[i] - anoms[i])
	}
	return sum, nil
}

func ProfileLength(n, spacing float64) (float64, error) {
	if spacing <= 0 {
		return 0, errors.New("spacing must be > 0")
	}
	if n < 1 {
		return 0, ErrNoStations
	}
	return (n - 1) * spacing, nil
}
