package bouguer

import (
	"bouguer-g/internal/corrections"
	"bouguer-g/internal/normal"
)

func Compute(s Station) (Result, error) {
	if err := Validate(s); err != nil {
		return bindLatErr(err)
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
