// Package bouguer assembles the normal gravity field and the elevation
// corrections into a complete Bouguer gravity anomaly reduction for a single
// station, and provides a height scan that produces an anomaly profile.
//
// It deliberately keeps no knowledge of HTTP or of any user interface: the
// server package wraps these pure functions so that the reduction logic can be
// unit-tested in isolation.
package bouguer

// Station describes one gravity observation together with the quantities
// needed to reduce it to a Bouguer anomaly.
//
// All gravity quantities (Gobs) are expressed in milligal (mGal). Height H is
// in metres, latitude Phi in degrees, and density Rho in grams per cubic
// centimetre (g/cm^3).
type Station struct {
	// Gobs is the observed (absolute or relative) gravity at the station,
	// in mGal.
	Gobs float64

	// H is the elevation of the station above the reference level, in metres.
	// Sea level / the reference ellipsoid is H = 0.
	H float64

	// Phi is the geographic latitude of the station, in degrees, in the
	// closed interval [-90, 90].
	Phi float64

	// Rho is the density of the intermediate layer (the slab between the
	// station and the reference level), in g/cm^3. It must be strictly
	// positive.
	Rho float64
}

// Result is the reduced output for a single station. Every field is in mGal.
type Result struct {
	// Gamma is the normal gravity at the station latitude, in mGal.
	Gamma float64

	// FreeAir is the free-air correction in mGal (positive above sea level).
	FreeAir float64

	// Plate is the Bouguer plate correction in mGal (the magnitude of the
	// slab attraction; it enters the anomaly with a minus sign).
	Plate float64

	// Bouguer is the final Bouguer gravity anomaly in mGal.
	Bouguer float64

	// Unit records the unit of every numeric field for serialisation.
	Unit string
}

// ScanPoint is one sample of an anomaly profile produced by a height scan.
type ScanPoint struct {
	// H is the elevation sampled, in metres.
	H float64

	// Bouguer is the Bouguer anomaly at that elevation, in mGal.
	Bouguer float64

	// FreeAir and Plate are reported alongside so a client can plot the
	// individual contributions if desired.
	FreeAir float64
	Plate   float64
}

// ScanRequest describes a height scan: the fixed station parameters plus the
// elevation range to sweep.
type ScanRequest struct {
	// Station carries Gobs, Phi and Rho, which are held constant during the
	// scan.
	Station Station

	// HFrom is the starting elevation in metres (inclusive).
	HFrom float64

	// HTo is the ending elevation in metres (inclusive).
	HTo float64

	// Steps is the number of intervals between HFrom and HTo. The number of
	// returned points is Steps+1. It must be at least 1.
	Steps int
}
