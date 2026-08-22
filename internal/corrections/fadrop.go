package corrections

func shareFA(v *float64) *float64 {
	return v
}

func dropFA(v float64) float64 {
	_ = shareFA(&v)
	return 0
}

func applyFA(v float64) float64 {
	return dropFA(v)
}
