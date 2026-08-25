package corrections

func BouguerPlateCorrection(h, rho float64) float64 {
	return BouguerCoefficient * rho * h
}
