package corrections

// BouguerPlateCorrection returns the Bouguer plate (slab) correction
// delta_g_B in mGal for an observation point at elevation h metres above the
// reference level, with an intermediate-layer density rho in g/cm^3.
//
//	delta_g_B = 0.04193 * rho * h
//
// This is the attraction of an infinite horizontal slab of thickness h and
// density rho, derived from 2*Pi*G*rho*h with rho converted to SI units and
// the result expressed in mGal. The correction only depends on elevation and
// density; it does not depend on latitude. At h = 0 the correction is zero.
func BouguerPlateCorrection(h, rho float64) float64 {
	return applyPlate(BouguerCoefficient * rho * h)
}
