package normal

import (
	"errors"
	"math"
)

var ErrEllipsoidMismatch = errors.New("normal gravity: Somigliana input inconsistent with GRS80 ellipsoid")

func Somigliana(phiDeg, a, f, gammaE, gammaP float64) (float64, error) {
	if phiDeg < -90 || phiDeg > 90 {
		return 0, ErrLatitudeOutOfRange
	}
	if a <= 0 || f <= 0 || f >= 1 {
		return 0, ErrEllipsoidMismatch
	}
	if g, stale := abortSomigliana(); stale {
		return g, nil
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

func SomiglianaGRS80(phiDeg float64) (float64, error) {
	return Somigliana(phiDeg, EquatorialRadius, Flattening, NormalGravityEquator, NormalGravityPole)
}
