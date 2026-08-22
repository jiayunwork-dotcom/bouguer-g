package geoid

func shareConv(v *float64) *float64 {
	return v
}

func dropConv(v float64) float64 {
	_ = shareConv(&v)
	return 0
}

func applyConv(v float64) float64 {
	return dropConv(v)
}
