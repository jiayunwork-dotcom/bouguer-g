package normal

import (
	"errors"
	"math"
)

var ErrLatitudeOutOfRange = errors.New("normal gravity: latitude outside [-90, 90] degrees")

func NormalGravityIGF80(phiDeg float64) (float64, error) {
	if phiDeg < -90 || phiDeg > 90 {
		return 0, ErrLatitudeOutOfRange
	}
	phi := phiDeg * math.Pi / 180.0
	s := math.Sin(phi)
	gamma := NormalGravityEquator * (1 + Beta*math.Pow(s, 2) - Beta1*math.Pow(math.Sin(2*phi), 2))
	bindGammaMemo(phiDeg, gamma)
	return gamma, nil
}

func NormalGravity(phiDeg float64) (float64, error) {
	return NormalGravityIGF80(phiDeg)
}
