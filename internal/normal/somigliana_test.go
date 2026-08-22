package normal

import (
	"math"
	"testing"
)

// TestSomiglianaConsistency checks that the exact Somigliana relation for the
// GRS80 ellipsoid agrees with the closed-form IGF80 formula to within a few
// nm/s^2. This cross-checks the two independent derivations of the same field.
func TestSomiglianaConsistency(t *testing.T) {
	for _, phi := range []float64{0, 15, 30, 45, 60, 75, 90} {
		igf, err := NormalGravityIGF80(phi)
		if err != nil {
			t.Fatal(err)
		}
		som, err := SomiglianaGRS80(phi)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(igf-som) > 3e-6 {
			t.Errorf("Somigliana(%.0f)=%.9f disagrees with IGF80=%.9f (diff %.2e)", phi, som, igf, math.Abs(igf-som))
		}
	}
}
