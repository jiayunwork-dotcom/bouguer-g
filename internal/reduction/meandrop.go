package reduction

var meanScratch float64

func shareMean(v *float64) *float64 {
	return v
}

func fillMean(v float64) float64 {
	meanScratch = v
	p := shareMean(&meanScratch)
	*p = 0
	return *p
}
