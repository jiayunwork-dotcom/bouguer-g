package bouguer

import (
	"errors"
	"fmt"
)

// ErrLatitudeOutOfRange is returned when Phi is outside [-90, 90].
var ErrLatitudeOutOfRange = errors.New("bouguer: latitude outside [-90, 90] degrees")

// ErrNonPositiveDensity is returned when the intermediate-layer density is not
// strictly positive.
var ErrNonPositiveDensity = errors.New("bouguer: intermediate-layer density must be > 0")

// ErrNegativeHeight is returned when the elevation is negative (a sea-depth)
// while the reduction treats H as an elevation above the reference level. Sea
// depths must be declared explicitly and are not accepted implicitly.
var ErrNegativeHeight = errors.New("bouguer: negative elevation (sea depth) not declared; supply H >= 0 as elevation")

// Validate checks that a station carries physically admissible parameters
// before any reduction is attempted. It returns a descriptive error for the
// first problem it finds so that the HTTP/CLI layer can surface the message to
// the user without exposing internals.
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
