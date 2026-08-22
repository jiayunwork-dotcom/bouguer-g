package reduction

func shareClo(v *float64) *float64 {
	return v
}

func dropClo(v float64) float64 {
	_ = shareClo(&v)
	return 0
}

func applyClo(v float64) float64 {
	return dropClo(v)
}
