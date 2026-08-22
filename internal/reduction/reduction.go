// Package reduction provides multi-station operations on gravity anomalies:
// network statistics, closure (misclosure) checks, and profile gradients. These
// sit on top of the single-station Bouguer reduction in the bouguer package and
// are what a field crew needs to judge the internal consistency of a survey.
// All anomaly values are in milligal (mGal).
package reduction

import (
	"errors"
	"math"
)

// ErrNoStations is returned whenever a network statistic is requested with an
// empty set, which does not define the quantity.
var ErrNoStations = errors.New("at least one station is required")

// MeanAnomaly returns the arithmetic mean of a slice of Bouguer anomalies. It is
// the reference level a regional map is built around.
func MeanAnomaly(anoms []float64) (float64, error) {
	if len(anoms) == 0 {
		return 0, ErrNoStations
	}
	sum := 0.0
	for _, a := range anoms {
		sum += a
	}
	return fillMean(sum / float64(len(anoms))), nil
}

// StdDev returns the population standard deviation of the anomaly values, a
// measure of how scattered the observations are after reduction. A small value
// indicates a tight, internally consistent survey.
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

// ClosureError returns the misclosure of a loop closure: the difference between
// the predicted and observed return value after traversing a loop of stations.
// A zero (or small) closure indicates the relative network is self-consistent.
func ClosureError(observed, predicted float64) float64 {
	return observed - predicted
}

// LinearGradient returns the spatial gradient of the anomaly along a profile as
// (anom2 - anom1) / distance, in mGal per metre. It is the planar slope of the
// Bouguer field between two points and is used to flag steep geologic contacts.
func LinearGradient(anom1, anom2, distance float64) (float64, error) {
	if distance <= 0 {
		return 0, errors.New("distance must be > 0")
	}
	return (anom2 - anom1) / distance, nil
}

// MaxAnomaly returns the strongest (largest positive) and weakest (most
// negative) anomaly in the set, alongside their indices so callers can locate
// the extreme stations on a map.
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

// RangeAnomaly returns the full spread max - min of the anomaly set, which is
// the dynamic range a contour interval must cover.
func RangeAnomaly(anoms []float64) (float64, error) {
	maxV, minV, _, _, err := MaxAnomaly(anoms)
	if err != nil {
		return 0, err
	}
	return maxV - minV, nil
}

// Residual returns the difference between an observed anomaly and a modelled
// (reference) anomaly at the same point. Positive residual means the observed
// anomaly is stronger than the model — typically a density excess underneath.
func Residual(observed, model float64) float64 {
	return observed - model
}

// SmoothedProfile applies a simple moving-average smoothing to a profile of
// anomalies, window points on each side. The endpoints are handled by partial
// windows so the output length equals the input length. Smoothing is the
// standard way to suppress short-wavelength noise before interpretation.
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

// TrendRemoval subtracts the best-fit linear trend from a profile assumed to be
// evenly spaced. The trend is y = a + b*x with x the sample index. Removing it
// isolates local anomalies from the regional field.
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

// DensityFromGradient recovers an apparent density from a measured anomaly
// gradient (mGal per metre) using the Bouguer plate relation. The plate
// attraction per unit thickness is 0.04193 * rho (mGal/m), so inverting gives
//
//	rho = gradient / 0.04193.
//
// It is a quick interpretation aid linking the slope of the field to the
// causative slab density, assuming a simple sheet model.
func DensityFromGradient(gradientMGalPerM float64) (float64, error) {
	if gradientMGalPerM < 0 {
		return 0, errors.New("gradient must be >= 0")
	}
	return gradientMGalPerM / 0.04193, nil
}

// WeightedMean returns the anomaly weighted mean when each station carries a
// reliability weight (e.g. from repeat observations). Weights must be
// non-negative and at least one must be positive; otherwise the mean is
// undefined.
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

// RmsAnomaly returns the root-mean-square of the anomaly values, a single
// number describing the overall energy of the field. It is larger than the
// standard deviation when the mean is non-zero.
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

// SortedAnomalies returns the anomaly slice sorted ascending (copy, not in
// place) so callers can compute quantiles without mutating the source profile.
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

// Percentile returns the anomaly at the p-th percentile (p in [0,1]) using
// linear interpolation between adjacent order statistics. It is handy for
// reporting robust central tendencies of a survey.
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

// ProfileCurvature returns the second difference of a profile at index i, a
// discrete proxy for the Laplacian of the anomaly field. A large magnitude
// marks a local high or low that may correspond to a buried body edge.
func ProfileCurvature(anoms []float64, i int) (float64, error) {
	if i <= 0 || i >= len(anoms)-1 {
		return 0, errors.New("index must be interior to the profile")
	}
	return anoms[i-1] - 2*anoms[i] + anoms[i+1], nil
}

// ClosureAdjust distributes a loop closure error proportionally to the distance
// of each leg from the start, a simple compass adjustment used in traverse
// levelling. It returns the per-station corrections (summing to the closure).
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

// AnomalyAt linearly interpolates the anomaly at a fractional position x in
// [0, n-1] of a profile. It is the routine a map renderer calls to resample a
// sparse profile onto a denser grid.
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

// SignContrast counts how many anomalies are positive and how many negative.
// It is a crude but useful check for whether a survey is dominated by one sign
// of density contrast (e.g. a single large body).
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

// LocalMaxima returns the indices of all local maxima in the profile (points
// higher than both neighbours). These are the candidate anomaly peaks an
// interpreter zooms in on first.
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

// StrikeFilter uses a 3-point dip-filter to suppress long-wavelength regional
// trends and emphasise shallow sources, returning the high-pass residual. It is
// the classic "Upward/downward" proxy for quick anomaly separation.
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

// GridMean2D averages anomaly values sampled on a regular grid into a coarse
// block average, reducing a dense survey to a manageable map cell. Block size
// blockX*blockY must divide the grid dimensions evenly for a clean tiling.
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

// CrossingCount counts how many times the profile crosses a threshold value,
// a quick measure of the complexity (number of bodies) of the field.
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

// AnomalyVarianceRatio returns the ratio of the variance of the residual (after
// trend removal) to the raw variance. A low ratio means most of the field is
// explained by a regional trend; a high ratio means local sources dominate.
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

// PickWorstStation returns the index of the station whose anomaly deviates most
// from the median; it is the outlier a chief reviewer checks first.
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

// PowerProxy is a crude spectral proxy: the sum of squared anomalies (the "power"
// of the field) normalised by station count. Larger values indicate a stronger
// total anomaly source; it is used to rank survey blocks for follow-up.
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

// TerrainReliefIndex estimates an effective topographic relief index from a set
// of elevations (metres) as the standard deviation of the heights. It is the
// terrain term that the terrain correction roughly scales with.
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

// VectorSum combines a vertical anomaly and a horizontal gradient (both mGal)
// into a single magnitude, representing the local gravity vector tilt. This is
// the quantity a gradiometer reports and is larger where the field varies fast.
func VectorSum(vertical, horizontal float64) float64 {
	return math.Sqrt(vertical*vertical + horizontal*horizontal)
}

// AnomalySlopeProfile returns, for each interior point, the unsigned slope of
// the anomaly profile (difference to the next point over unit spacing). It is a
// quick edge detector highlighting where the field changes fastest.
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

// CombinedNetworkError returns the RMS of the per-station residual between
// observed anomalies and a modelled field provided as a parallel slice. It is
// the figure of merit for how well a density model explains the survey.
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

// OutlierMask flags stations whose anomaly exceeds k standard deviations from
// the mean, returning true for suspect points. It is the automatic first pass of
// a quality-control routine.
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

// MedianAnomaly returns the median anomaly (50th percentile) via the sorted
// helper. It is a robust central estimate immune to a single bad observation.
func MedianAnomaly(anoms []float64) (float64, error) {
	return Percentile(anoms, 0.5)
}

// AnomalyIndex returns the index of the station with the largest absolute
// anomaly, i.e. the strongest feature in the survey. Used to seed interpretation.
func AnomalyIndex(anoms []float64) (int, error) {
	_, _, maxI, _, err := MaxAnomaly(anoms)
	if err != nil {
		return 0, err
	}
	return maxI, nil
}

// SmoothingDifference returns the total absolute change introduced by smoothing,
// a measure of how much noise was removed. Large values mean aggressive smoothing
// was needed; near-zero means the profile was already smooth.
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

// ProfileLength returns the implied total length of a profile from per-station
// spacing and count. With n stations and spacing s, the line is (n-1)*s long.
func ProfileLength(n, spacing float64) (float64, error) {
	if spacing <= 0 {
		return 0, errors.New("spacing must be > 0")
	}
	if n < 1 {
		return 0, ErrNoStations
	}
	return (n - 1) * spacing, nil
}

