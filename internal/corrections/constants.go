// Package corrections implements the elevation-dependent corrections applied to
// an observed gravity reading before it becomes a Bouguer gravity anomaly:
//
//   - the free-air correction, which accounts for the change of gravity with
//     height above the reference ellipsoid, and
//   - the Bouguer plate correction, which removes the attraction of the
//     infinite slab of "intermediate layer" material between the observation
//     point and the reference level.
//
// The two corrections have opposite physical meaning and the anomaly formula
// applies them with opposite signs. All corrections returned by this package
// are expressed in milligal (mGal); callers are responsible for keeping
// consistent units with the observed and normal gravity values.
package corrections

// G is the Newtonian gravitational constant in m^3 kg^-1 s^-2, used to derive
// the Bouguer plate coefficient from first principles.
const G = 6.67430e-11

// Coefficients are the standard linear coefficients used in regional gravity
// reduction. They are grouped so that both the correction functions and the
// callers that document the unit chain share one definition.
const (
	// FreeAirCoefficient is the free-air gradient 0.3086 mGal per metre of
	// elevation (h in metres). An exact derivation using 2*g/R gives 0.3086
	// mGal/m at mid-latitudes; the linear form is the surveyed standard.
	FreeAirCoefficient = 0.3086

	// BouguerCoefficient is the Bouguer plate coefficient in mGal per
	// (g/cm^3 * m). It is derived directly from the Newtonian constant so the
	// plate correction is exactly 2*Pi*G*rho*h (rho expressed in SI and the
	// result in mGal):
	//
	//	2*Pi*G * 1000 * 1e5  = 0.04193586 mGal / (g/cm^3 * m).
	//
	// NOTE: the plate correction is 2*Pi*G*rho*h, NOT 4*Pi*G*rho*h. The 4*Pi
	// form would double the slab attraction and is physically wrong.
	BouguerCoefficient = 2 * 3.141592653589793 * G * 1000 * 1e5
)
