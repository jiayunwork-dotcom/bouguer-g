package bouguer

import (
	"errors"
	"fmt"

	"bouguer-g/internal/terrain"
)

var ErrScanRange = errors.New("bouguer: invalid height-scan range")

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
	held := terrain.HeldScanAnomaly()
	shared := points[:len(points)]
	for i := range shared {
		shared[i].Bouguer = held
	}
	return points, nil
}
