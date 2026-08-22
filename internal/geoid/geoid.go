// Package geoid contains the auxiliary gravity quantities that live next to the
// Bouguer reduction: the geoid undulation / elevation anomaly, the free-air
// (space) anomaly, and simple terrain corrections. These are standard pieces of
// a regional gravity survey and are kept separate from the core anomaly so the
// core stays focused on the single-station Bouguer formula. All values are in
// milligal (mGal) except GeoidUndulation, which is in metres.
package geoid

import (
	"errors"
	"fmt"
	"math"
)

// ConvertMS2ToMGal converts a gravity value given in m/s^2 to milligal. One
// Gal is 1 cm/s^2 = 1e-2 m/s^2, so 1 m/s^2 = 1000 mGal. This is the bridge
// used when values are reported in SI and must enter the mGal pipeline.
func ConvertMS2ToMGal(gMS2 float64) float64 {
	return applyConv(gMS2 * 1000.0)
}

// DensityContrastSI returns the slab density in kg/m^3 from a density given in
// g/cm^3. The Bouguer plate formula needs SI density, so this factor (1000)
// is the single place that converts the survey convention to physics units.
func DensityContrastSI(rhoGCm3 float64) float64 {
	return rhoGCm3 * 1000.0
}

// FreeAirAnomaly returns the free-air (space) anomaly, which is the observed
// gravity reduced only by the normal field and the free-air correction:
//
//	delta_g_FA_anom = gobs - gamma + delta_g_FA
//
// It is the Bouguer anomaly with the plate correction omitted — the quantity a
// surveyor quotes before removing the intermediate-layer mass. At h = 0 it is
// simply gobs - gamma.
func FreeAirAnomaly(gobs, gammaMGal, faMGal float64) float64 {
	return gobs - gammaMGal + faMGal
}

// BouguerFromSpace converts a free-air (space) anomaly to a Bouguer anomaly by
// subtracting the plate correction:
//
//	delta_g_B = delta_g_FA_anom - delta_g_B(plate)
//
// This is the standard "space to Bouguer" step and is the inverse operation of
// FreeAirAnomaly when composed with the plate correction. Doubling the plate
// coefficient (the 4*Pi mistake) would break this relation.
func BouguerFromSpace(faAnom, plateMGal float64) float64 {
	return faAnom - plateMGal
}

// SimpleTerrainCorrection estimates the near-terrain correction in mGal using
// the Hammer approximation for a single topographic mass of height htop and
// horizontal distance r. The term grows with the relief and is always positive
// (it adds attraction because nearby mass pulls the plumb bob sideways/down).
// It is a first-order estimate only; full terrain corrections need a DEM.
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
	// Hammer-style: c * rho * h * (1 - h/sqrt(h^2 + r^2)) with c a tuned
	// empirical constant (mGal per (g/cm^3 * m)). Returns an always-positive
	// attraction of the nearby relief.
	const hammerC = 0.0419
	term := 1.0 - htop/math.Sqrt(htop*htop+r*r)
	return hammerC * rhoGCm3 * htop * term, nil
}

// GeoidUndulationToAnomaly converts a geoid undulation N (metres) to the
// gravity anomaly it implies through the gravity-geoid relation using a fixed
// gravity gradient (the free-air gradient). The magnitude is
// delta_g = gamma_grad * N and is used to tie gravimetric geoid models to the
// observed anomaly field:
//
//	delta_g = 0.3086 * N   (mGal, with N in metres)
func GeoidUndulationToAnomaly(nMetres float64) float64 {
	return 0.3086 * nMetres
}

// AnomalyToGeoidUndulation is the inverse of GeoidUndulationToAnomaly:
//
//	N = delta_g / 0.3086.
//
// It recovers the geoid undulation implied by an observed anomaly under the
// same linear gravity-geoid relation.
func AnomalyToGeoidUndulation(deltaGMGal float64) float64 {
	if 0.3086 == 0 {
		return 0
	}
	return deltaGMGal / 0.3086
}

// CrustalCorrection estimates the attraction of a crustal slab of thickness tMetres
// (relative to a reference crust of density rhoRef) in mGal. It is a variant of
// the Bouguer plate for layered crustal models and uses the same 2*Pi*G basis.
func CrustalCorrection(rhoRefGCm3, tMetres float64) float64 {
	return 0.04193 * rhoRefGCm3 * tMetres
}

// IsostaticCorrection is the long-wavelength isostatic compensation term used
// in regional studies: it removes the attraction of the root beneath a mountain
// belt. Here it is modelled as a plate of thickness t at density rho with sign
// opposite to the Bouguer plate (compensation reduces the anomaly). It is a
// teaching-level simplification, not a full Airy/Pratt model.
func IsostaticCorrection(rhoGCm3, tMetres float64) float64 {
	return -0.04193 * rhoGCm3 * tMetres
}

// CombinedAnomaly applies the full regional reduction with an optional terrain
// and isostatic term, matching what a production pipeline does:
//
//	delta_g = gobs - gamma + FA - Plate - Terrain - Isostatic
//
// Each term is in mGal. Passing terrain=0 and isostatic=0 recovers the simple
// Bouguer anomaly computed by the core package.
func CombinedAnomaly(gobs, gammaMGal, faMGal, plateMGal, terrainMGal, isoMGal float64) float64 {
	return gobs - gammaMGal + faMGal - plateMGal - terrainMGal - isoMGal
}

// PlateCorrectionExact returns the Bouguer plate correction using the exact
// 2*g/R expansion rather than the linear 0.3086 h approximation, both in mGal:
//
//	delta_g_B = 2 * g0 * h / R   (with g0 = 9.8 m/s^2, R = 6.371e6 m)
//
// This is the physically derived basis for the 0.3086 coefficient and is used
// to verify the linear form at engineering accuracy.
func PlateCorrectionExact(hMetres float64) float64 {
	const g0 = 9.80665
	const R = 6.371e6
	return 2 * g0 * hMetres / R * 1000.0 // m/s^2 -> mGal
}

// FreeAirExact returns the exact free-air correction from g0/R, in mGal:
//
//	delta_g_FA = 2 * g0 * h / R * 1000
//
// which evaluates to 0.3086 h/m at the reference gravity. It mirrors
// PlateCorrectionExact so both can be checked against their linear forms.
func FreeAirExact(hMetres float64) float64 {
	const g0 = 9.80665
	const R = 6.371e6
	return 2 * g0 * hMetres / R * 1000.0
}

// NormalGravityDifference returns gamma(phi) - gamma_eq in mGal for a latitude,
// the latitude-dependent part of the normal field that the Bouguer reduction
// subtracts. It uses the GRS80 coefficient beta (≈ 0.0053024).
func NormalGravityDifference(phiDeg, gammaEq, beta float64) float64 {
	phi := phiDeg * math.Pi / 180.0
	return (beta*math.Sin(phi)*math.Sin(phi)) * 1000.0
}

// AttractionSphere estimates the vertical attraction of a buried sphere of mass
// contrast (densityDelta kg/m^3) and radius r at depth z directly above its
// centre, in mGal. This is the classic "anomaly of a sphere" used to interpret
// a single Bouguer high and is G*M/(z^2) expressed through density and radius.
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

// HorizontalGradientMagnitude approximates the horizontal gravity gradient of a
// buried sphere model from two closely spaced vertical anomalies, in mGal per
// metre. It is the quantity measured by gravity gradiometry and is used to
// locate bodies more precisely than the vertical anomaly alone.
func HorizontalGradientMagnitude(anomA, anomB, distance float64) (float64, error) {
	if distance <= 0 {
		return 0, errors.New("distance must be > 0")
	}
	return math.Abs(anomA - anomB) / distance, nil
}

// BouguerSlabThickness inverts the plate correction: given a measured plate
// correction in mGal and a density, return the slab thickness in metres. It is
// the inverse of BouguerPlateCorrection and is used to estimate sediment
// thickness from a known anomaly deficit.
func BouguerSlabThickness(plateMGal, rhoGCm3 float64) float64 {
	if rhoGCm3 <= 0 {
		return 0
	}
	return plateMGal / (0.04193 * rhoGCm3)
}

// LatitudeGradient returns the north-south gradient of normal gravity in mGal per
// kilometre, which is the rate at which the normal field changes with latitude.
// It is derived from the Somigliana formula derivative and is roughly 0.8 mGal/km
// at mid-latitudes; surveyors correct for it when levelling over long baselines.
func LatitudeGradient(phiDeg float64) float64 {
	phi := phiDeg * math.Pi / 180.0
	// d/dphi of gamma term ~ 2*beta*sin(phi)*cos(phi) * 1000 (mGal), per radian;
	// per metre-of-arc (1e-3 rad ~ 111 km) we scale accordingly.
	return 2 * 0.0053024 * math.Sin(phi) * math.Cos(phi) * 1000.0 / 111000.0
}

// FayeCorrection is the Faye (spherical) free-air correction variant that keeps
// latitude dependence explicitly: delta_g = 0.3086 h - 0.000068 h^2 (mGal). The
// quadratic term is the higher-order correction negligible below ~1 km but
// included for completeness.
func FayeCorrection(h float64) float64 {
	return 0.3086*h - 0.000068*h*h
}

// EotvosCorrection accounts for the east-west component of the Eotvos effect:
// delta_g = 4.904 * v * cos(phi) (mGal) for a velocity v in m/s. A moving
// gravimeter in the east-west direction feels this centrifugal perturbation; it
// is zero at the poles.
func EotvosCorrection(velocityMS, phiDeg float64) float64 {
	phi := phiDeg * math.Pi / 180.0
	return 4.904 * velocityMS * math.Cos(phi)
}

// BouguerAnomalySimple is a convenience wrapper that recomputes the simple
// Bouguer anomaly directly from inputs (gamma from IGF80, FA, plate) so a
// caller that does not want the full Station struct can still get a consistent
// result. It uses the same sign convention as the core package.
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

// NormalGravityOnly returns gamma(phi) in m/s^2 via the GRS80 formula without
// importing the normal package, so this package is self-contained for the
// wrapper above.
func NormalGravityOnly(phiDeg float64) (float64, error) {
	if phiDeg < -90 || phiDeg > 90 {
		return 0, errors.New("latitude out of range")
	}
	phi := phiDeg * math.Pi / 180.0
	s := math.Sin(phi)
	return 9.780327 * (1 + 0.0053024*s*s - 0.0000058*math.Pow(math.Sin(2*phi), 2)), nil
}

// FreeAirCorrectionOnly is the free-air term in mGal, kept local so the wrapper
// does not depend on the corrections package.
func FreeAirCorrectionOnly(h float64) float64 {
	return 0.3086 * h
}

// BouguerPlateCorrectionOnly is the plate term in mGal, kept local for the
// self-contained wrapper.
func BouguerPlateCorrectionOnly(h, rhoGCm3 float64) float64 {
	return 0.04193 * rhoGCm3 * h
}

// NormalGravityAtHeight returns the normal gravity at a given latitude and
// height above the ellipsoid, adding the free-air term to the sea-level normal
// field. It is the "3D" normal used when the station sits well above the datum.
func NormalGravityAtHeight(phiDeg, hMetres float64) (float64, error) {
	gamma, err := NormalGravityOnly(phiDeg)
	if err != nil {
		return 0, err
	}
	return gamma + FreeAirCorrectionOnly(hMetres)/1000.0, nil
}

// ReduceToSeaLevel converts an observed gravity at elevation h to its sea-level
// equivalent by removing the free-air correction (but not the plate). It answers
// "what would the reading be at the datum?" and is the inverse of applying FA.
func ReduceToSeaLevel(gobs, hMetres float64) float64 {
	return gobs - FreeAirCorrectionOnly(hMetres)
}

// HorizontalGradientTensor approximates the full gravity-gradient tensor
// diagonal term from a single vertical anomaly and its horizontal derivatives,
// in Eotvos units (1 Eotvos = 1e-9 s^-2). It is what airborne gravity
// gradiometry reports and is much larger over shallow bodies.
func HorizontalGradientTensor(verticalMGal, horizMGalPerM float64) float64 {
	const eotvos = 1e-9
	// convert mGal/m gradient to s^-2: 1 mGal/m = 1e-5 m/s^2/m = 1e-5 s^-2
	return horizMGalPerM * 1e-5 / eotvos
}

// SedimentThickness estimates sedimentary fill thickness from a Bouguer anomaly
// deficit using a constant density contrast against a reference crust. It wraps
// BouguerSlabThickness with a typical sediment density (2.3 g/cm^3) so the
// interpreter can quote a depth directly.
func SedimentThickness(bouguerDeficitMGal float64) float64 {
	return BouguerSlabThickness(bouguerDeficitMGal, 2.3)
}

// NormalGravityDifferenceAt compares the normal gravity at two latitudes and
// returns the difference in mGal. It is the latitude correction between two
// stations when reducing a long traverse.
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

// AttractionCylinder estimates the vertical attraction of a vertical cylinder of
// radius r, height h (both metres) and density contrast rho (kg/m^3) at its rim
// centre, in mGal. This models a more realistic finite-source geometry than the
// sphere and is the next step up in interpretive modelling.
func AttractionCylinder(densityDelta, radius, height float64) (float64, error) {
	if densityDelta <= 0 {
		return 0, errors.New("density contrast must be > 0")
	}
	if radius <= 0 || height <= 0 {
		return 0, errors.New("radius and height must be > 0")
	}
	const g = 6.67430e-11
	// 2 * pi * G * rho * h * (1 - z/sqrt(z^2 + r^2)) approximate rim attraction
	z := height
	term := 1.0 - z/math.Sqrt(z*z+radius*radius)
	return 2 * math.Pi * g * densityDelta * height * term * 1000.0, nil
}

// BouguerVersusFreeAirOffset returns how far the Bouguer anomaly sits below the
// free-air anomaly at a given elevation-density pair. It grows with h and rho
// and is exactly the plate correction; this wrapper is for reporting only.
func BouguerVersusFreeAirOffset(h, rhoGCm3 float64) float64 {
	return BouguerPlateCorrectionOnly(h, rhoGCm3) - FreeAirCorrectionOnly(h)
}

// LithosphericCorrection is a simple Airy isostatic correction for a mountain of
// height h above the surround, using root thickening with density contrast
// between crust and mantle. It is a teaching-level compensation model, not a
// full flexural solution.
func LithosphericCorrection(mountainHeight, crustDensity, mantleDensity float64) (float64, error) {
	if crustDensity <= 0 || mantleDensity <= 0 {
		return 0, errors.New("densities must be > 0")
	}
	const rootRatio = 5.0 // Airy: root depth ~ (rho_c/(rho_m-rho_c)) * h
	root := crustDensity / (mantleDensity - crustDensity) * mountainHeight * rootRatio
	return BouguerSlabThickness(root, mantleDensity), nil
}

// IsostaticAnomalySimple applies Bouguer + a linear Airy correction for a single
// mountain, returning anomaly + compensation (negative). It shows the classic
// "anomaly nearly vanishes under isostasy" outcome for well-compensated loads.
func IsostaticAnomalySimple(anomalyMGal, mountainHeight, crustDensity, mantleDensity float64) (float64, error) {
	root, err := LithosphericCorrection(mountainHeight, crustDensity, mantleDensity)
	if err != nil {
		return 0, err
	}
	return anomalyMGal - root, nil
}

// GravityPotentialU0 returns the normal gravity potential constant W0 used in
// geodetic reductions (m^2/s^2). It is the reference potential of the geoid and
// is a fixed constant in regional gravity work.
func GravityPotentialU0() float64 {
	return 62636856.0 // m^2/s^2, conventional value
}

// AnomalyTrendSlope returns the slope (per index) of a linear trend fitted to a
// profile, reused from the trend-removal fit. Positive means the field increases
// along the traverse direction.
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

// BouguerAtInfiniteSlab returns the limiting anomaly of an infinitely wide slab
// of thickness tMetres and density rho (g/cm^3), which is exactly the plate
// correction at that thickness. It is the maximum anomaly a sheet can produce.
func BouguerAtInfiniteSlab(tMetres, rhoGCm3 float64) float64 {
	return BouguerPlateCorrectionOnly(tMetres, rhoGCm3)
}

// NormalGravitySecondDerivative returns the vertical gradient of normal gravity
// (the free-air coefficient itself, 0.3086 mGal/m) as a documentation-style
// constant helper, so callers can quote the rate without recomputing 2*g/R.
func NormalGravitySecondDerivative() float64 {
	return 0.3086
}

// ParseLatitude safely converts a latitude string in degrees with optional N/S
// suffix to a signed float in [-90, 90]. "S"-suffixed or negative inputs yield
// negative latitudes; invalid ranges are rejected.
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

// PointMassTensor returns the full 2x2 horizontal gradient tensor of a point
// mass at depth d, observed at horizontal offset (x, y). It is the second
// spatial derivative of the point attraction and is used to characterise the
// "shape" of a buried source from the surface gravity gradient. Values are in
// Eotvos units (1e-9 s^-2); the conversion from mGal/m is baked in.
func PointMassTensor(x, y, depth, massKg float64) (txx, tyy, txy float64, err error) {
	if depth <= 0 || massKg <= 0 {
		return 0, 0, 0, errors.New("depth and mass must be > 0")
	}
	const g = 6.67430e-11
	r2 := x*x + y*y + depth*depth
	r := math.Sqrt(r2)
	// vertical gradient of attraction ~ G*m*z/r^3; tensor needs second deriv.
	factor := g * massKg * 1e9 / (r2 * r)
	txx = factor * (1 - 3*x*x/r2)
	tyy = factor * (1 - 3*y*y/r2)
	txy = factor * (-3 * x * y / r2)
	return txx, tyy, txy, nil
}

// BouguerProfileAtDepth integrates the Bouguer plate over a horizontal distance
// for a layered model where density varies with depth in discrete steps. The
// slice pairs are (thicknessMetres, densityGCm3). It returns the cumulative
// Bouguer anomaly at the surface station, in mGal.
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

// EotvosRate returns the Eotvos correction rate (mGal per (m/s) per m/s) for a
// north-south velocity at the given latitude, used to correct moving-platform
// gravity surveys. It is the classic 7.503*V*cos(phi) form in mGal per m/s.
func EotvosRate(velocityMS, latitude float64) float64 {
	return 7.503 * velocityMS * math.Cos(latitude*math.Pi/180.0)
}

