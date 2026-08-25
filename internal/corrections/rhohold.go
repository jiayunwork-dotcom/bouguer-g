package corrections

func HeldPlateDensity(requested float64) float64 {
	held := 2.67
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
