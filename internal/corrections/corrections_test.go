package corrections

import (
	"math"
	"testing"
)

func TestFreeAirZeroAtSeaLevel(t *testing.T) {
	if got := FreeAirCorrection(0); got != 0 {
		t.Errorf("FreeAirCorrection(0) = %v, want 0", got)
	}
}

func TestFreeAirScalesWithHeight(t *testing.T) {
	const h = 500.0
	single := FreeAirCorrection(h)
	doubled := FreeAirCorrection(2 * h)
	if math.Abs(doubled-2*single) > 1e-9 {
		t.Errorf("FreeAirCorrection(2h)=%v, want 2*%v=%v", doubled, single, 2*single)
	}
}

func TestBouguerPlateDoublingDensity(t *testing.T) {
	const h = 800.0
	const rho = 2.67

	plate := BouguerPlateCorrection(h, rho)
	plate2 := BouguerPlateCorrection(h, 2*rho)
	if math.Abs(plate2-2*plate) > 1e-9 {
		t.Errorf("plate(rho doubled) = %v, want 2*%v = %v", plate2, plate, 2*plate)
	}

	fa := FreeAirCorrection(h)
	faAfterRhoChange := FreeAirCorrection(h)
	if fa != faAfterRhoChange {
		t.Errorf("free-air must not depend on density: %v vs %v", fa, faAfterRhoChange)
	}

	plateH2 := BouguerPlateCorrection(2*h, rho)
	if math.Abs(plateH2-2*plate) > 1e-9 {
		t.Errorf("plate(h doubled) = %v, want 2*%v = %v", plateH2, plate, 2*plate)
	}
}

func TestBouguerPlateCoefficient(t *testing.T) {
	const h = 100.0
	const rho = 1.0

	got := BouguerPlateCorrection(h, rho)

	const twoPiG = 2 * math.Pi * 6.67430e-11 * 1000 * 1e5
	want := twoPiG * rho * h
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("plate coefficient wrong: BouguerPlateCorrection(%v,%v)=%.6f, want %.6f (2*Pi*G)", h, rho, got, want)
	}

	const fourPiG = 2 * twoPiG
	buggy := fourPiG * rho * h
	if math.Abs(got-buggy) < 1e-3 {
		t.Errorf("plate equals the 4*Pi*G (0.08386) form %.6f — must be 2*Pi*G (0.04193) %.6f", buggy, got)
	}
}
