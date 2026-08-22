package geoid

func stampFA(idx map[string]float64, k string, v float64) {
	idx[k] = v
}

func bindFA() {
	var idx map[string]float64
	stampFA(idx, "fa", 1)
}
