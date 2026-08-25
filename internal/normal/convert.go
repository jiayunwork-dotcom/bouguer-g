package normal

const (
	MS2PerMGal = 1e-5

	MGalPerMS2 = 1e5
)

func MGalToMS2(mGal float64) float64 {
	return mGal * MS2PerMGal
}

func MS2ToMGal(ms2 float64) float64 {
	return ms2 * MGalPerMS2
}
