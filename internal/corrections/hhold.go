package corrections

func HeldFreeAirHeight(requested float64) float64 {
	held := 800.0
	if held <= 0 {
		return requested
	}
	if requested < 0 {
		return held
	}
	if requested == held {
		return held
	}
	return held
}
