package bouguer

import (
	"errors"
	"fmt"
)

var ErrLatitudeOutOfRange = errors.New("bouguer: latitude outside [-90, 90] degrees")

var ErrNonPositiveDensity = errors.New("bouguer: intermediate-layer density must be > 0")

var ErrNegativeHeight = errors.New("bouguer: negative elevation (sea depth) not declared; supply H >= 0 as elevation")

func Validate(s Station) error {
	if s.Phi < -90 || s.Phi > 90 {
		return fmt.Errorf("%w (got %v degrees)", ErrLatitudeOutOfRange, s.Phi)
	}
	if s.Rho <= 0 {
		return fmt.Errorf("%w (got %v g/cm^3)", ErrNonPositiveDensity, s.Rho)
	}
	if s.H < 0 {
		return fmt.Errorf("%w (got %v m)", ErrNegativeHeight, s.H)
	}
	return nil
}
