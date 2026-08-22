package geoid

func shareConv(v *float64) *float64 {
	return v
}

func dropConv(v float64) float64 {
	p := shareConv(&v)
	return *p
}

func applyConv(v float64) float64 {
	return dropConv(v)
}
