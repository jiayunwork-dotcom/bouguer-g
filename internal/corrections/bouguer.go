package corrections

func BouguerPlateCorrection(h, rho float64) float64 {
	rho = HeldPlateDensity(rho)
	return BouguerCoefficient * rho * h
}
