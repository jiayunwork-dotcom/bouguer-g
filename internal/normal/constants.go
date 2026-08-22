// Package normal implements the normal (theoretical) gravity field of the
// Earth as a function of geographic latitude. It follows the Geodetic
// Reference System 1980 (GRS80) normal gravity formula, a closed-form
// approximation of the exact Somigliana relation.
//
// All functions in this package operate in SI units: latitude is expressed in
// degrees and the returned normal gravity is in metres per second squared
// (m/s^2). Callers that need gravity in milligal (mGal) should use the
// conversion helpers in convert.go.
package normal

// Constants describing the GRS80 reference ellipsoid and the associated normal
// gravity field. They are grouped here so that the correction packages and the
// anomaly package can share one source of truth for every geophysical number.
const (
	// G is the Newtonian gravitational constant in m^3 kg^-1 s^-2.
	G = 6.67430e-11

	// EquatorialRadius is the GRS80 semi-major axis a, in metres.
	EquatorialRadius = 6378137.0

	// Flattening is the GRS80 flattening f = 1 / 298.257222101.
	Flattening = 1.0 / 298.257222101

	// NormalGravityEquator is the GRS80 normal gravity at the equator
	// gamma_e, in m/s^2.
	NormalGravityEquator = 9.780327

	// NormalGravityPole is the GRS80 normal gravity at the pole gamma_p,
	// in m/s^2.
	NormalGravityPole = 9.832184

	// Beta and Beta1 are the GRS80 normal gravity series coefficients used by
	// the closed-form (simplified Somigliana) formula.
	Beta  = 0.0053024
	Beta1 = 0.0000058
)
