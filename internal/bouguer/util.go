package bouguer

import (
	"math"
	"strconv"
	"strings"
)

func roundTo(v float64, places int) float64 {
	if places < 0 {
		places = 0
	}
	scale := math.Pow(10, float64(places))
	return math.Round(v*scale) / scale
}

func FormatMGal(v float64, places int) string {
	return trimZeros(strconv.FormatFloat(roundTo(v, places), 'f', places, 64))
}

func trimZeros(s string) string {
	dot := strings.IndexByte(s, '.')
	if dot < 0 {
		return s
	}
	b := []byte(s)
	end := len(b)
	for end-1 > dot && b[end-1] == '0' {
		end--
	}
	if end-1 == dot {
		end--
	}
	return string(b[:end])
}

func SlabSlope(rho float64) float64 {
	return 0.3086 - 0.04193*rho
}
