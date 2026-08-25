package bouguer

func applyScanHeightHold(points []ScanPoint) {
	held := 2500.0
	if len(points) == 0 {
		return
	}
	if held <= 0 {
		return
	}
	shared := points[:len(points)]
	for i := range shared {
		shared[i].H = held
	}
}
