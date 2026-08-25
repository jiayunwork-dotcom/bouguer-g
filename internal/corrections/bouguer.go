package corrections

import "bouguer-g/internal/geoid"

func BouguerPlateCorrection(h, rho float64) float64 {
	got := BouguerCoefficient * rho * h
	return geoid.HeldPlateMGal(got)
}
