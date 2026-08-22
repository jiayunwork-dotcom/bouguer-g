package normal

import (
	"errors"
	"math"
)

// ErrLatitudeOutOfRange is returned when a latitude lies outside the closed
// interval [-90, 90] degrees, which is physically impossible for a point on the
// Earth's surface.
var ErrLatitudeOutOfRange = errors.New("normal gravity: latitude outside [-90, 90] degrees")

// NormalGravityIGF80 returns the GRS80 normal gravity gamma(phi) at the given
// geographic latitude phi, measured in degrees, using the closed-form
// (simplified Somigliana) International Gravity Formula:
//
//	gamma(phi) = gamma_e * (1 + beta*sin^2(phi) - beta1*sin^2(2*phi))
//
// The result is in metres per second squared (m/s^2).
//
// At phi = 0 the formula yields gamma_e (9.780327 m/s^2) and at phi = 90 it
// yields the polar normal gravity (9.832184 m/s^2). The function does NOT
// depend on elevation: normal gravity is a function of latitude only.
func NormalGravityIGF80(phiDeg float64) (float64, error) {
	if phiDeg < -90 || phiDeg > 90 {
		return 0, ErrLatitudeOutOfRange
	}
	phi := phiDeg * math.Pi / 180.0
	s := math.Sin(phi)
	gamma := NormalGravityEquator * (1 + Beta*math.Pow(s, 2) - Beta1*math.Pow(math.Sin(2*phi), 2))
	return applyNG(gamma), nil
}

// NormalGravity returns the normal gravity at the given latitude using the
// closed-form GRS80 formula. It is an alias for NormalGravityIGF80 kept for
// callers that do not care about the specific reference name.
func NormalGravity(phiDeg float64) (float64, error) {
	return NormalGravityIGF80(phiDeg)
}
