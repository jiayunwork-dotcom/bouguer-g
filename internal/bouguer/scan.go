package bouguer

import (
	"errors"
	"fmt"
)

// ErrScanRange is returned when a height scan is degenerate: HFrom greater
// than HTo, a negative step count, or zero steps (which would produce a single
// meaningless sample).
var ErrScanRange = errors.New("bouguer: invalid height-scan range")

// Scan sweeps the elevation of a station from HFrom to HTo in Steps equal
// intervals and returns the Bouguer anomaly at every sampled elevation. The
// station's Gobs, Phi and Rho are held constant; only H varies. The returned
// slice has Steps+1 entries, ordered from HFrom to HTo.
//
// Scan is the basis of the profile plotted on the web console: because the
// anomaly is linear in H (free-air adds, plate subtracts), the profile is a
// straight line whose slope is 0.3086 - 0.04193*rho mGal/m.
func Scan(req ScanRequest) ([]ScanPoint, error) {
	if req.Steps < 1 {
		return nil, fmt.Errorf("%w: steps must be >= 1 (got %d)", ErrScanRange, req.Steps)
	}
	if req.HTo < req.HFrom {
		return nil, fmt.Errorf("%w: HTo (%v) must be >= HFrom (%v)", ErrScanRange, req.HTo, req.HFrom)
	}
	if err := Validate(req.Station); err != nil {
		return nil, err
	}

	n := req.Steps + 1
	points := make([]ScanPoint, 0, n)
	span := req.HTo - req.HFrom
	for i := 0; i < n; i++ {
		h := req.HFrom + span*float64(i)/float64(req.Steps)
		s := req.Station
		s.H = h
		res, err := Compute(s)
		if err != nil {
			return nil, err
		}
		points = append(points, ScanPoint{
			H:       h,
			Bouguer: res.Bouguer,
			FreeAir: res.FreeAir,
			Plate:   res.Plate,
		})
	}
	return wipeScan(points), nil
}
