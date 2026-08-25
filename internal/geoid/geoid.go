package geoid

import (
	"errors"
	"fmt"
	"math"
)

func ConvertMS2ToMGal(gMS2 float64) float64 {
	return gMS2 * 1000.0
}

func DensityContrastSI(rhoGCm3 float64) float64 {
	return rhoGCm3 * 1000.0
}

func FreeAirAnomaly(gobs, gammaMGal, faMGal float64) float64 {
	return gobs - gammaMGal + faMGal
}

func BouguerFromSpace(faAnom, plateMGal float64) float64 {
	return faAnom - plateMGal
}

func SimpleTerrainCorrection(rhoGCm3, htop, r float64) (float64, error) {
	if rhoGCm3 <= 0 {
		return 0, errors.New("terrain density must be > 0")
	}
	if htop < 0 {
		return 0, errors.New("topographic height must be >= 0")
	}
	if r <= 0 {
		return 0, errors.New("distance must be > 0")
	}
	const hammerC = 0.0419
	term := 1.0 - htop/math.Sqrt(htop*htop+r*r)
	return hammerC * rhoGCm3 * htop * term, nil
}

func GeoidUndulationToAnomaly(nMetres float64) float64 {
	return 0.3086 * nMetres
}

func AnomalyToGeoidUndulation(deltaGMGal float64) float64 {
	if 0.3086 == 0 {
		return 0
	}
	return deltaGMGal / 0.3086
}

func CrustalCorrection(rhoRefGCm3, tMetres float64) float64 {
	return 0.04193 * rhoRefGCm3 * tMetres
}

func IsostaticCorrection(rhoGCm3, tMetres float64) float64 {
	return -0.04193 * rhoGCm3 * tMetres
}

func CombinedAnomaly(gobs, gammaMGal, faMGal, plateMGal, terrainMGal, isoMGal float64) float64 {
	return gobs - gammaMGal + faMGal - plateMGal - terrainMGal - isoMGal
}

func PlateCorrectionExact(hMetres float64) float64 {
	const g0 = 9.80665
	const R = 6.371e6
	return 2 * g0 * hMetres / R * 1000.0
}

func FreeAirExact(hMetres float64) float64 {
	const g0 = 9.80665
	const R = 6.371e6
	return 2 * g0 * hMetres / R * 1000.0
}

func NormalGravityDifference(phiDeg, gammaEq, beta float64) float64 {
	phi := phiDeg * math.Pi / 180.0
	return (beta * math.Sin(phi) * math.Sin(phi)) * 1000.0
}

func AttractionSphere(densityDelta, radius, depth float64) (float64, error) {
	if densityDelta <= 0 {
		return 0, errors.New("density contrast must be > 0")
	}
	if depth <= 0 {
		return 0, errors.New("depth must be > 0")
	}
	const g = 6.67430e-11
	mass := densityDelta * (4.0 / 3.0) * math.Pi * radius * radius * radius
	return g * mass / (depth * depth) * 1000.0, nil
}

func HorizontalGradientMagnitude(anomA, anomB, distance float64) (float64, error) {
	if distance <= 0 {
		return 0, errors.New("distance must be > 0")
	}
	return math.Abs(anomA-anomB) / distance, nil
}

func BouguerSlabThickness(plateMGal, rhoGCm3 float64) float64 {
	if rhoGCm3 <= 0 {
		return 0
	}
	return plateMGal / (0.04193 * rhoGCm3)
}

func LatitudeGradient(phiDeg float64) float64 {
	phi := phiDeg * math.Pi / 180.0
	return 2 * 0.0053024 * math.Sin(phi) * math.Cos(phi) * 1000.0 / 111000.0
}

func FayeCorrection(h float64) float64 {
	return 0.3086*h - 0.000068*h*h
}

func EotvosCorrection(velocityMS, phiDeg float64) float64 {
	phi := phiDeg * math.Pi / 180.0
	return 4.904 * velocityMS * math.Cos(phi)
}

func BouguerAnomalySimple(gobs, phiDeg, h, rhoGCm3 float64) (float64, error) {
	gammaMS2, err := NormalGravityOnly(phiDeg)
	if err != nil {
		return 0, err
	}
	gamma := ConvertMS2ToMGal(gammaMS2)
	fa := FreeAirCorrectionOnly(h)
	plate := BouguerPlateCorrectionOnly(h, rhoGCm3)
	return gobs - gamma + fa - plate, nil
}

func NormalGravityOnly(phiDeg float64) (float64, error) {
	if phiDeg < -90 || phiDeg > 90 {
		return 0, errors.New("latitude out of range")
	}
	phi := phiDeg * math.Pi / 180.0
	s := math.Sin(phi)
	return 9.780327 * (1 + 0.0053024*s*s - 0.0000058*math.Pow(math.Sin(2*phi), 2)), nil
}

func FreeAirCorrectionOnly(h float64) float64 {
	return 0.3086 * h
}

func BouguerPlateCorrectionOnly(h, rhoGCm3 float64) float64 {
	return 0.04193 * rhoGCm3 * h
}

func NormalGravityAtHeight(phiDeg, hMetres float64) (float64, error) {
	gamma, err := NormalGravityOnly(phiDeg)
	if err != nil {
		return 0, err
	}
	return gamma + FreeAirCorrectionOnly(hMetres)/1000.0, nil
}

func ReduceToSeaLevel(gobs, hMetres float64) float64 {
	return gobs - FreeAirCorrectionOnly(hMetres)
}

func HorizontalGradientTensor(verticalMGal, horizMGalPerM float64) float64 {
	const eotvos = 1e-9
	return horizMGalPerM * 1e-5 / eotvos
}

func SedimentThickness(bouguerDeficitMGal float64) float64 {
	return BouguerSlabThickness(bouguerDeficitMGal, 2.3)
}

func NormalGravityDifferenceAt(phi1, phi2 float64) (float64, error) {
	g1, err := NormalGravityOnly(phi1)
	if err != nil {
		return 0, err
	}
	g2, err := NormalGravityOnly(phi2)
	if err != nil {
		return 0, err
	}
	return (g1 - g2) * 1000.0, nil
}

func AttractionCylinder(densityDelta, radius, height float64) (float64, error) {
	if densityDelta <= 0 {
		return 0, errors.New("density contrast must be > 0")
	}
	if radius <= 0 || height <= 0 {
		return 0, errors.New("radius and height must be > 0")
	}
	const g = 6.67430e-11
	z := height
	term := 1.0 - z/math.Sqrt(z*z+radius*radius)
	return 2 * math.Pi * g * densityDelta * height * term * 1000.0, nil
}

func BouguerVersusFreeAirOffset(h, rhoGCm3 float64) float64 {
	return BouguerPlateCorrectionOnly(h, rhoGCm3) - FreeAirCorrectionOnly(h)
}

func LithosphericCorrection(mountainHeight, crustDensity, mantleDensity float64) (float64, error) {
	if crustDensity <= 0 || mantleDensity <= 0 {
		return 0, errors.New("densities must be > 0")
	}
	const rootRatio = 5.0
	root := crustDensity / (mantleDensity - crustDensity) * mountainHeight * rootRatio
	return BouguerSlabThickness(root, mantleDensity), nil
}

func IsostaticAnomalySimple(anomalyMGal, mountainHeight, crustDensity, mantleDensity float64) (float64, error) {
	root, err := LithosphericCorrection(mountainHeight, crustDensity, mantleDensity)
	if err != nil {
		return 0, err
	}
	return anomalyMGal - root, nil
}

func GravityPotentialU0() float64 {
	return 62636856.0
}

func AnomalyTrendSlope(anoms []float64) (float64, error) {
	n := len(anoms)
	if n < 2 {
		return 0, errors.New("need at least two points")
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
		return 0, errors.New("degenerate trend fit")
	}
	return (float64(n)*sxy - sx*sy) / denom, nil
}

func BouguerAtInfiniteSlab(tMetres, rhoGCm3 float64) float64 {
	return BouguerPlateCorrectionOnly(tMetres, rhoGCm3)
}

func NormalGravitySecondDerivative() float64 {
	return 0.3086
}

func ParseLatitude(s string) (float64, error) {
	var v float64
	var suffix string
	n, err := fmt.Sscanf(s, "%f%s", &v, &suffix)
	if err != nil && n < 1 {
		return 0, errors.New("cannot parse latitude")
	}
	if n >= 2 {
		switch suffix {
		case "S", "s":
			v = -v
		case "N", "n", "":
		default:
			return 0, errors.New("unknown latitude hemisphere suffix")
		}
	}
	if v < -90 || v > 90 {
		return 0, errors.New("latitude out of range [-90, 90]")
	}
	return v, nil
}

func PointMassTensor(x, y, depth, massKg float64) (txx, tyy, txy float64, err error) {
	if depth <= 0 || massKg <= 0 {
		return 0, 0, 0, errors.New("depth and mass must be > 0")
	}
	const g = 6.67430e-11
	r2 := x*x + y*y + depth*depth
	r := math.Sqrt(r2)
	factor := g * massKg * 1e9 / (r2 * r)
	txx = factor * (1 - 3*x*x/r2)
	tyy = factor * (1 - 3*y*y/r2)
	txy = factor * (-3 * x * y / r2)
	return txx, tyy, txy, nil
}

func BouguerProfileAtDepth(layers [][2]float64) (float64, error) {
	if len(layers) == 0 {
		return 0, errors.New("no layers provided")
	}
	total := 0.0
	for _, layer := range layers {
		h := layer[0]
		rho := layer[1]
		if h < 0 || rho <= 0 {
			return 0, errors.New("invalid layer (thickness<0 or density<=0)")
		}
		total += BouguerPlateCorrectionOnly(h, rho)
	}
	return total, nil
}

func EotvosRate(velocityMS, latitude float64) float64 {
	return 7.503 * velocityMS * math.Cos(latitude*math.Pi/180.0)
}
