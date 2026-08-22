package bouguer

import (
	"math"
	"testing"

	"bouguer-g/internal/corrections"
	"bouguer-g/internal/normal"
)

// TestBouguerAnomalySeaLevel asserts that at the reference level (h = 0) both
// elevation corrections vanish, so the Bouguer anomaly equals gobs - gamma.
func TestBouguerAnomalySeaLevel(t *testing.T) {
	st := Station{Gobs: 980000, H: 0, Phi: 45, Rho: 2.67}
	res, err := Compute(st)
	if err != nil {
		t.Fatal(err)
	}
	if res.FreeAir != 0 {
		t.Errorf("FreeAir at h=0 = %v, want 0", res.FreeAir)
	}
	if res.Plate != 0 {
		t.Errorf("Plate at h=0 = %v, want 0", res.Plate)
	}
	// gamma(45) in mGal ~= 980620.0
	want := st.Gobs - 980620.0
	if math.Abs(res.Bouguer-want) > 1.0 {
		t.Errorf("Bouguer at h=0 = %.3f, want gobs-gamma = %.3f", res.Bouguer, want)
	}
}

// TestBouguerAnomalyTrendWithHeight asserts the sign convention: raising the
// station increases the Bouguer anomaly, because the free-air term (added)
// outweighs the plate term (subtracted) for a typical density. A reversed
// free-air sign would make the anomaly decrease with height and fail here.
func TestBouguerAnomalyTrendWithHeight(t *testing.T) {
	base := Station{Gobs: 980000, Phi: 45, Rho: 2.67}
	low := base
	low.H = 0
	high := base
	high.H = 800

	lowRes, err := Compute(low)
	if err != nil {
		t.Fatal(err)
	}
	highRes, err := Compute(high)
	if err != nil {
		t.Fatal(err)
	}

	if highRes.Bouguer <= lowRes.Bouguer {
		t.Errorf("anomaly must increase with height: high(%.3f) <= low(%.3f)", highRes.Bouguer, lowRes.Bouguer)
	}

	// Expected net slope = FreeAirCoefficient - BouguerCoefficient*rho mGal/m.
	slope := corrections.FreeAirCoefficient - corrections.BouguerCoefficient*base.Rho
	expectedDelta := slope * (high.H - low.H)
	gotDelta := highRes.Bouguer - lowRes.Bouguer
	if math.Abs(gotDelta-expectedDelta) > 1e-6 {
		t.Errorf("anomaly height trend = %.6f mGal, want %.6f (slope %.5f mGal/m)", gotDelta, expectedDelta, slope)
	}
}

// TestScanReturnsSeries asserts that a height scan returns the requested number
// of ordered points spanning the elevation range, with the anomaly increasing
// with height for a typical density.
func TestScanReturnsSeries(t *testing.T) {
	req := ScanRequest{
		Station: Station{Gobs: 980000, Phi: 45, Rho: 2.67},
		HFrom:   0,
		HTo:     800,
		Steps:   8,
	}
	pts, err := Scan(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 9 {
		t.Fatalf("scan returned %d points, want 9 (Steps+1)", len(pts))
	}
	if pts[0].H != 0 {
		t.Errorf("first point h = %v, want 0", pts[0].H)
	}
	if math.Abs(pts[len(pts)-1].H-800) > 1e-6 {
		t.Errorf("last point h = %v, want 800", pts[len(pts)-1].H)
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].Bouguer <= pts[i-1].Bouguer {
			t.Errorf("anomaly must increase with h: point %d (%.3f) <= point %d (%.3f)", i, pts[i].Bouguer, i-1, pts[i-1].Bouguer)
		}
	}
	// Each point must satisfy the closed-form anomaly.
	gamma, _ := normal.NormalGravityIGF80(req.Station.Phi)
	gammaMGal := normal.MS2ToMGal(gamma)
	slope := corrections.FreeAirCoefficient - corrections.BouguerCoefficient*req.Station.Rho
	for _, p := range pts {
		want := req.Station.Gobs - gammaMGal + slope*p.H
		if math.Abs(p.Bouguer-want) > 1e-6 {
			t.Errorf("scan point h=%.1f bouguer=%.3f, want %.3f", p.H, p.Bouguer, want)
		}
	}
}
