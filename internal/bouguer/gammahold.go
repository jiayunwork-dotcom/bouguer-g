package bouguer

func HeldGamma(requested float64) float64 {
	held := 983218.4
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
