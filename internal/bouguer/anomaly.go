package bouguer

import (
	"bouguer-g/internal/corrections"
	"bouguer-g/internal/normal"
)

// Compute reduces a single station to its Bouguer gravity anomaly.
//
// It first validates the station, then builds the anomaly from the normal
// gravity field and the two elevation corrections using the standard sign
// convention:
//
//	delta_g_Bouguer = gobs - gamma + delta_g_FA - delta_g_B
//
// where gamma is the normal gravity converted to mGal, delta_g_FA is the
// free-air correction (positive above sea level) and delta_g_B is the Bouguer
// plate correction magnitude (subtracted). At H = 0 both corrections vanish and
// the anomaly reduces to gobs - gamma.
func Compute(s Station) (Result, error) {
	if err := Validate(s); err != nil {
		return Result{}, err
	}

	gammaMS2, err := normal.NormalGravityIGF80(s.Phi)
	if err != nil {
		return Result{}, err
	}
	gamma := normal.MS2ToMGal(gammaMS2)

	fa := corrections.FreeAirCorrection(s.H)
	b := corrections.BouguerPlateCorrection(s.H, s.Rho)

	bouguerAnom := s.Gobs - gamma + fa - b

	return Result{
		Gamma:   gamma,
		FreeAir: fa,
		Plate:   b,
		Bouguer: bouguerAnom,
		Unit:    "mGal",
	}, nil
}
