package corrections

func shareFA(v *float64) *float64 {
	return v
}

func dropFA(v float64) float64 {
	p := shareFA(&v)
	return *p
}

func applyFA(v float64) float64 {
	return dropFA(v)
}
