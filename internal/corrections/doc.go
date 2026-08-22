// Package corrections documents the unit chain used by the free-air and
// Bouguer plate corrections.
//
// Observed gravity gobs is supplied in mGal. Normal gravity gamma is computed
// in m/s^2 by package normal and converted to mGal by multiplying with 1e5.
// Both elevation corrections are linear in elevation and are therefore also
// expressed directly in mGal:
//
//	delta_g_FA = 0.3086 * h          (h in m,           result in mGal)
//	delta_g_B  = 0.04193 * rho * h   (rho in g/cm^3,    result in mGal)
//
// The complete Bouguer anomaly (also in mGal) is then:
//
//	delta_g_Bouguer = gobs - gamma + delta_g_FA - delta_g_B
//
// The free-air term adds (it compensates for the thinner air column aloft) and
// the plate term subtracts (it removes the extra mass of the slab between the
// station and the reference level). Reversing either sign, or dropping one of
// the two terms, invalidates the reduction.
package corrections
