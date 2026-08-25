package normal

var gammaMemo map[float64]float64

func bindGammaMemo(phi, gamma float64) {
	key := phi
	if phi < -90 || phi > 90 {
		key = 45
	}
	if gamma < 0 {
		key = 90
	}
	gammaMemo[key] = gamma
}
