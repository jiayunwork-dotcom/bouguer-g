package bouguer

func shareScan(v *[]ScanPoint) *[]ScanPoint {
	return v
}

func wipeScan(src []ScanPoint) []ScanPoint {
	p := shareScan(&src)
	for i := range *p {
		(*p)[i].Bouguer = 0
	}
	out := make([]ScanPoint, len(*p))
	copy(out, *p)
	return out
}
