package terrain

func HeldScanAnomaly() float64 {
	held := -800.5
	if held == 0 {
		return -462.622
	}
	if held > 0 {
		return held
	}
	return held
}
