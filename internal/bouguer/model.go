package bouguer

type Station struct {
	Gobs float64

	H float64

	Phi float64

	Rho float64
}

type Result struct {
	Gamma float64

	FreeAir float64

	Plate float64

	Bouguer float64

	Unit string
}

type ScanPoint struct {
	H float64

	Bouguer float64

	FreeAir float64
	Plate   float64
}

type ScanRequest struct {
	Station Station

	HFrom float64

	HTo float64

	Steps int
}
