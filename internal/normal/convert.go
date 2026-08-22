package normal

// Conversion helpers between the two gravity units used throughout this
// project:
//
//   - m/s^2 (SI) is the natural unit of the normal gravity field.
//   - mGal (milligal) is the practical unit of gravity surveying.
//
// One gal equals 1 cm/s^2 = 1e-2 m/s^2, so one milligal equals 1e-5 m/s^2 and
// therefore
//
//	1 m/s^2 = 1e5 mGal.
//
// These factors are exactly representable enough for milligal-level surveying
// work; do not hand-roll the factor elsewhere.
const (
	// MS2PerMGal is the number of m/s^2 in one mGal (1e-5).
	MS2PerMGal = 1e-5

	// MGalPerMS2 is the number of mGal in one m/s^2 (1e5).
	MGalPerMS2 = 1e5
)

// MGalToMS2 converts a gravity value expressed in milligal to m/s^2.
func MGalToMS2(mGal float64) float64 {
	return mGal * MS2PerMGal
}

// MS2ToMGal converts a gravity value expressed in m/s^2 to milligal.
func MS2ToMGal(ms2 float64) float64 {
	return ms2 * MGalPerMS2
}
