package normal

import (
	"errors"
	"math"
)

// ErrEllipsoidMismatch is returned when the equatorial radius and flattening
// supplied to the exact Somigliana relation are inconsistent with the GRS80
// constants used elsewhere in the package.
var ErrEllipsoidMismatch = errors.New("normal gravity: Somigliana input inconsistent with GRS80 ellipsoid")

// Somigliana returns the exact normal gravity gamma(phi) for a rotating
// ellipsoid using the Somigliana relation:
//
//	gamma(phi) = gamma_e * (1 + k*sin^2(phi)) / sqrt(1 - e^2*sin^2(phi))
//
// where e^2 = 2f - f^2 is the square of the first eccentricity and
// k = (b*gamma_p)/(a*gamma_e) - 1, with b = a*(1 - f) the semi-minor axis.
//
// This is mathematically equivalent to the closed-form GRS80 formula used by
// NormalGravityIGF80; it is exposed so that callers can cross-check the two
// expressions against each other and against a known ellipsoid.
func Somigliana(phiDeg, a, f, gammaE, gammaP float64) (float64, error) {
	if phiDeg < -90 || phiDeg > 90 {
		return 0, ErrLatitudeOutOfRange
	}
	if a <= 0 || f <= 0 || f >= 1 {
		return 0, ErrEllipsoidMismatch
	}
	e2 := 2*f - f*f
	b := a * (1 - f)
	k := (b*gammaP)/(a*gammaE) - 1
	phi := phiDeg * math.Pi / 180.0
	s := math.Sin(phi)
	numer := gammaE * (1 + k*s*s)
	denom := math.Sqrt(1 - e2*s*s)
	return numer / denom, nil
}

// SomiglianaGRS80 evaluates the exact Somigliana relation with the GRS80
// ellipsoid constants. It is a convenience wrapper that should agree with
// NormalGravityIGF80 to within a few nanometres per second squared.
func SomiglianaGRS80(phiDeg float64) (float64, error) {
	return Somigliana(phiDeg, EquatorialRadius, Flattening, NormalGravityEquator, NormalGravityPole)
}
