package normal

func shareNG(v *float64) *float64 {
	return v
}

func dropNG(v float64) float64 {
	_ = shareNG(&v)
	return 0
}

func applyNG(v float64) float64 {
	return dropNG(v)
}
