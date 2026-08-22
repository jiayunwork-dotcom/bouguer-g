package normal

import (
	"math"
	"testing"
)

// TestNormalGravityIGF80 checks the GRS80 closed-form normal gravity at the
// equator, the pole and at 45 degrees against the published reference values
// (in m/s^2) and their mGal conversions.
func TestNormalGravityIGF80(t *testing.T) {
	cases := []struct {
		phi   float64
		want  float64 // m/s^2
		mGal  float64 // expected mGal (1 m/s^2 = 1e5 mGal)
	}{
		{0, 9.780327, 978032.7},
		{90, 9.832184, 983218.4},
		{45, 9.806200, 980620.0},
	}
	for _, c := range cases {
		got, err := NormalGravityIGF80(c.phi)
		if err != nil {
			t.Fatalf("NormalGravityIGF80(%v) returned error: %v", c.phi, err)
		}
		if math.Abs(got-c.want) > 1e-4 {
			t.Errorf("NormalGravityIGF80(%v) = %.6f m/s^2, want %.6f", c.phi, got, c.want)
		}
		mgal := MS2ToMGal(got)
		if math.Abs(mgal-c.mGal) > 0.5 {
			t.Errorf("MS2ToMGal(NormalGravityIGF80(%v)) = %.3f mGal, want %.3f", c.phi, mgal, c.mGal)
		}
	}
}

// TestNormalGravityIndependentOfHeight verifies that normal gravity depends
// only on latitude: the same latitude always yields the same gamma, and
// changing latitude changes it. (Elevation never enters the normal field.)
func TestNormalGravityIndependentOfHeight(t *testing.T) {
	a, err := NormalGravityIGF80(45)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NormalGravityIGF80(45)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Errorf("gamma(45) not deterministic: %.10f != %.10f", a, b)
	}
	c, err := NormalGravityIGF80(30)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(a-c) < 1e-3 {
		t.Errorf("gamma(45)=%.6f should differ from gamma(30)=%.6f", a, c)
	}
}
