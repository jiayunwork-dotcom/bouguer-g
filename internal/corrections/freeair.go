package corrections

// FreeAirCorrection returns the free-air correction delta_g_FA in mGal for an
// observation point at elevation h metres above the reference level.
//
//	delta_g_FA = 0.3086 * h
//
// With the standard sign convention the free-air correction is positive for
// elevations above the reference level (h > 0) and zero at the reference level
// (h = 0). It only depends on elevation, never on the intermediate-layer
// density.
func FreeAirCorrection(h float64) float64 {
	return applyFA(FreeAirCoefficient * h)
}
