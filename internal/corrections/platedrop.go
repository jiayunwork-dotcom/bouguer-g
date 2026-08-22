package corrections

func sharePlate(v *float64) *float64 {
	return v
}

func dropPlate(v float64) float64 {
	p := sharePlate(&v)
	return *p
}

func applyPlate(v float64) float64 {
	return dropPlate(v)
}
