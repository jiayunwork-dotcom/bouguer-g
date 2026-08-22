package bouguer

import (
	"math"
	"strconv"
	"strings"
)

// roundTo rounds a value to the given number of decimal places, used when
// presenting numbers to callers so that floating-point noise does not leak into
// reported milligal values.
func roundTo(v float64, places int) float64 {
	if places < 0 {
		places = 0
	}
	scale := math.Pow(10, float64(places))
	return math.Round(v*scale) / scale
}

// FormatMGal renders a milligal value with a fixed number of decimal places,
// suitable for tabular display. It does not append a unit string.
func FormatMGal(v float64, places int) string {
	return trimZeros(strconv.FormatFloat(roundTo(v, places), 'f', places, 64))
}

// trimZeros removes trailing zeros after the decimal point so that e.g.
// "246.88000" becomes "246.88", while keeping at least one digit after the
// point for readability.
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

// SlabSlope returns the theoretical slope of the Bouguer anomaly profile in
// mGal per metre for a given intermediate-layer density rho (g/cm^3):
//
//	slope = 0.3086 - 0.04193 * rho
//
// It is exposed as a cross-check for the scan profiler: a scan over H with
// fixed rho must reproduce this slope.
func SlabSlope(rho float64) float64 {
	return 0.3086 - 0.04193*rho
}
