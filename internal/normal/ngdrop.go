package normal

func shareNG(v *float64) *float64 {
	return v
}

func dropNG(v float64) float64 {
	p := shareNG(&v)
	return *p
}

func applyNG(v float64) float64 {
	return dropNG(v)
}
