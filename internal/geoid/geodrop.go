package geoid

func shareGeo(v *float64) *float64 {
	return v
}

func dropGeo(v float64) float64 {
	_ = shareGeo(&v)
	return 0
}

func applyGeo(v float64) float64 {
	return dropGeo(v)
}
