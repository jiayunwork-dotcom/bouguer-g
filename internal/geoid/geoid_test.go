package geoid

import (
	"math"
	"testing"
)

func TestConvertMS2ToMGal(t *testing.T) {
	if math.Abs(ConvertMS2ToMGal(9.8)-9800) > 1e-6 {
		t.Fatal("9.8 m/s^2 = 9800 mGal")
	}
}

func TestDensityContrastSI(t *testing.T) {
	if DensityContrastSI(2.67) != 2670 {
		t.Fatal("2.67 g/cm^3 = 2670 kg/m^3")
	}
}

func TestFreeAirAnomaly(t *testing.T) {
	// gobs=981000, gamma=980000, fa=100 -> 981000-980000+100 = 1100
	if math.Abs(FreeAirAnomaly(981000, 980000, 100)-1100) > 1e-6 {
		t.Fatal("free-air anomaly = gobs - gamma + fa")
	}
}

func TestBouguerFromSpace(t *testing.T) {
	// space anomaly 981100, plate 100 -> 981000
	if math.Abs(BouguerFromSpace(981100, 100)-981000) > 1e-6 {
		t.Fatal("Bouguer = space - plate")
	}
}

func TestSimpleTerrainCorrection(t *testing.T) {
	got, err := SimpleTerrainCorrection(2.0, 100, 1000)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got <= 0 {
		t.Fatal("terrain correction must be positive")
	}
	if _, err := SimpleTerrainCorrection(0, 100, 1000); err == nil {
		t.Fatal("zero density must error")
	}
}

func TestGeoidRoundTrip(t *testing.T) {
	a := GeoidUndulationToAnomaly(10) // 3.086 mGal
	if math.Abs(a-3.086) > 1e-6 {
		t.Fatalf("anomaly = %v, want 3.086", a)
	}
	n := AnomalyToGeoidUndulation(a)
	if math.Abs(n-10) > 1e-6 {
		t.Fatalf("undulation back = %v, want 10", n)
	}
}

func TestCrustalAndIsostatic(t *testing.T) {
	if math.Abs(CrustalCorrection(2.67, 100)-0.04193*2.67*100) > 1e-6 {
		t.Fatal("crustal = 0.04193*rho*t")
	}
	if IsostaticCorrection(2.67, 100) >= 0 {
		t.Fatal("isostatic term is negative")
	}
}

func TestCombinedAnomaly(t *testing.T) {
	// 981000 - 980000 + 100 - 50 - 5 - 2 = 1043
	got := CombinedAnomaly(981000, 980000, 100, 50, 5, 2)
	if math.Abs(got-1043) > 1e-6 {
		t.Fatalf("combined = %v, want 1043", got)
	}
}

func TestPlateCorrectionExact(t *testing.T) {
	got := PlateCorrectionExact(100)
	want := 2 * 9.80665 * 100 / 6.371e6 * 1000.0
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("exact plate = %v", got)
	}
}

func TestFreeAirExact(t *testing.T) {
	got := FreeAirExact(100)
	if math.Abs(got-0.3078527703657197) > 1e-6 {
		t.Fatalf("exact FA = %v, want 0.30785", got)
	}
}

func TestNormalGravityDifference(t *testing.T) {
	const gammaEq = 9.780327
	got := NormalGravityDifference(90, gammaEq, 0.0053024)
	if math.Abs(got-5.3024) > 1e-6 {
		t.Fatalf("diff = %v, want 5.3024", got)
	}
}

func TestAttractionSphere(t *testing.T) {
	got, err := AttractionSphere(1000, 100, 200)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got <= 0 {
		t.Fatal("sphere attraction must be positive")
	}
	if _, err := AttractionSphere(0, 100, 200); err == nil {
		t.Fatal("zero contrast must error")
	}
}

func TestBouguerSlabThickness(t *testing.T) {
	got := BouguerSlabThickness(0.04193*2.5*100, 2.5)
	if math.Abs(got-100) > 1e-6 {
		t.Fatalf("thickness = %v, want 100", got)
	}
}

func TestLatitudeGradient(t *testing.T) {
	g := LatitudeGradient(45)
	if g <= 0 {
		t.Fatal("latitude gradient positive at 45 deg")
	}
	if math.Abs(LatitudeGradient(90)) > 1e-9 {
		t.Fatal("gradient is ~zero at pole")
	}
}

func TestFayeCorrection(t *testing.T) {
	// h=100: 0.3086*100 - 0.000068*10000 = 30.86 - 0.68 = 30.18
	if math.Abs(FayeCorrection(100)-(0.3086*100-0.000068*10000)) > 1e-6 {
		t.Fatal("Faye correction")
	}
}

func TestEotvosCorrection(t *testing.T) {
	// v=10, phi=0: 4.904*10*1 = 49.04
	if math.Abs(EotvosCorrection(10, 0)-49.04) > 1e-6 {
		t.Fatal("Eotvos at equator")
	}
	if math.Abs(EotvosCorrection(10, 90)) > 1e-9 {
		t.Fatal("Eotvos ~zero at pole")
	}
}

func TestBouguerAnomalySimple(t *testing.T) {
	got, err := BouguerAnomalySimple(981000, 45, 100, 2.67)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// compute expected with the same local formula used by the wrapper
	phi := 45.0 * math.Pi / 180.0
	gammaMS2 := 9.780327 * (1 + 0.0053024*math.Sin(phi)*math.Sin(phi) - 0.0000058*math.Pow(math.Sin(2*phi), 2))
	gamma := gammaMS2 * 1000.0
	fa := 0.3086 * 100
	plate := 0.04193 * 2.67 * 100
	want := 981000 - gamma + fa - plate
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("simple anomaly = %v, want %v", got, want)
	}
}

func TestNormalGravityAtHeight(t *testing.T) {
	got, err := NormalGravityAtHeight(0, 100)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	want := 9.780327 + 0.3086*100/1000.0
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("gamma at height = %v, want %v", got, want)
	}
}

func TestReduceToSeaLevel(t *testing.T) {
	if math.Abs(ReduceToSeaLevel(981000, 100)-(981000-30.86)) > 1e-6 {
		t.Fatal("reduce to sea level removes FA")
	}
}

func TestHorizontalGradientTensor(t *testing.T) {
	got := HorizontalGradientTensor(10, 5)
	if math.Abs(got-5e-5/1e-9) > 1 {
		t.Fatalf("tensor = %v", got)
	}
}

func TestSedimentThickness(t *testing.T) {
	got := SedimentThickness(23.0)
	if math.Abs(got-23.0/(0.04193*2.3)) > 1e-6 {
		t.Fatalf("sediment = %v", got)
	}
}

func TestNormalGravityDifferenceAt(t *testing.T) {
	got, err := NormalGravityDifferenceAt(0, 90)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(got+51.859) > 1e-2 {
		t.Fatalf("diff = %v, want ~-51.859", got)
	}
}

func TestAttractionCylinder(t *testing.T) {
	got, err := AttractionCylinder(1000, 50, 100)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got <= 0 {
		t.Fatal("cylinder attraction positive")
	}
	if _, err := AttractionCylinder(0, 50, 100); err == nil {
		t.Fatal("zero contrast must error")
	}
}

func TestBouguerVersusFreeAirOffset(t *testing.T) {
	got := BouguerVersusFreeAirOffset(100, 2.67)
	want := 0.04193*2.67*100 - 0.3086*100
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("offset = %v, want %v", got, want)
	}
}

func TestLithosphericCorrection(t *testing.T) {
	got, err := LithosphericCorrection(1000, 2.67, 3.3)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got <= 0 {
		t.Fatal("root attraction must be positive")
	}
}

func TestIsostaticAnomalySimple(t *testing.T) {
	got, err := IsostaticAnomalySimple(100, 1000, 2.67, 3.3)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	root, _ := LithosphericCorrection(1000, 2.67, 3.3)
	if math.Abs(got-(100-root)) > 1e-9 {
		t.Fatalf("isostatic = %v", got)
	}
}

func TestGravityPotentialU0(t *testing.T) {
	if GravityPotentialU0() != 62636856.0 {
		t.Fatal("U0 constant")
	}
}

func TestAnomalyTrendSlope(t *testing.T) {
	got, err := AnomalyTrendSlope([]float64{0, 2, 4, 6})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(got-2) > 1e-9 {
		t.Fatalf("slope = %v, want 2", got)
	}
}

func TestPointMassTensor(t *testing.T) {
	txx, tyy, txy, err := PointMassTensor(0, 0, 100, 1e9)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if math.Abs(txy) > 1e-6 {
		t.Fatalf("txy on axis should be 0, got %v", txy)
	}
	if txx <= 0 || tyy <= 0 {
		t.Fatalf("on-axis tensor components should be positive")
	}
}

func TestBouguerProfileAtDepth(t *testing.T) {
	layers := [][2]float64{{100, 2.67}, {50, 2.5}}
	got, err := BouguerProfileAtDepth(layers)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	want := 0.04193*2.67*100 + 0.04193*2.5*50
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("profile = %v, want %v", got, want)
	}
	if _, err := BouguerProfileAtDepth(nil); err == nil {
		t.Fatal("empty layers should error")
	}
}

func TestEotvosRate(t *testing.T) {
	if math.Abs(EotvosRate( 1, 0)-7.503) > 1e-9 {
		t.Fatalf("equator rate = %v, want 7.503", EotvosRate(1, 0))
	}
	if math.Abs(EotvosRate(0, 45)) > 1e-9 {
		t.Fatal("zero velocity gives zero rate")
	}
}
