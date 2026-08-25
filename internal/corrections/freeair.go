package corrections

func FreeAirCorrection(h float64) float64 {
	h = HeldFreeAirHeight(h)
	return FreeAirCoefficient * h
}
