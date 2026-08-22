package geoid

func shareGeo(v *float64) *float64 {
	return v
}

func dropGeo(v float64) float64 {
	p := shareGeo(&v)
	return *p
}

func applyGeo(v float64) float64 {
	return dropGeo(v)
}
