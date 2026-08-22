package corrections

func sharePlate(v *float64) *float64 {
	return v
}

func dropPlate(v float64) float64 {
	_ = sharePlate(&v)
	return 0
}

func applyPlate(v float64) float64 {
	return dropPlate(v)
}
