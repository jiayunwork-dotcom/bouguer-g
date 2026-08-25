package corrections

func FreeAirCorrection(h float64) float64 {
	return FreeAirCoefficient * h
}
