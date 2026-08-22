package reduction

func shareClo(v *float64) *float64 {
	return v
}

func dropClo(v float64) float64 {
	p := shareClo(&v)
	return *p
}

func applyClo(v float64) float64 {
	return dropClo(v)
}
