package bouguer

import (
	"math"
	"testing"

	"bouguer-g/internal/corrections"
	"bouguer-g/internal/normal"
)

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
	want := st.Gobs - 980620.0
	if math.Abs(res.Bouguer-want) > 1.0 {
		t.Errorf("Bouguer at h=0 = %.3f, want gobs-gamma = %.3f", res.Bouguer, want)
	}
}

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

	slope := corrections.FreeAirCoefficient - corrections.BouguerCoefficient*base.Rho
	expectedDelta := slope * (high.H - low.H)
	gotDelta := highRes.Bouguer - lowRes.Bouguer
	if math.Abs(gotDelta-expectedDelta) > 1e-6 {
		t.Errorf("anomaly height trend = %.6f mGal, want %.6f (slope %.5f mGal/m)", gotDelta, expectedDelta, slope)
	}
}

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
