package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"bouguer-g/internal/bouguer"
)

// scanRequest is the JSON body for POST /api/scan. Only Gobs/Phi/Rho are
// required; the elevation range is swept.
type scanRequest struct {
	Gobs  *float64 `json:"gobs"`
	Phi   *float64 `json:"phi"`
	Rho   *float64 `json:"rho"`
	HFrom *float64 `json:"h_from"`
	HTo   *float64 `json:"h_to"`
	Steps *int     `json:"steps"`
}

// scanResponse is the JSON body returned by POST /api/scan.
type scanResponse struct {
	Unit   string            `json:"unit"`
	Points []bouguer.ScanPoint `json:"points"`
}

// handleScan sweeps the elevation of a fixed station and returns the anomaly
// profile as a JSON array. Invalid inputs produce an error object with a 400
// status.
func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed; use POST")
		return
	}
	var req scanRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	sr, err := req.toScanRequest()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	points, err := bouguer.Scan(sr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, scanResponse{
		Unit:   "mGal",
		Points: points,
	})
}

// toScanRequest converts the wire request into a bouguer.ScanRequest, applying
// sensible defaults (HFrom=0, HTo=1000, Steps=20) when the client omits the
// sweep range.
func (req scanRequest) toScanRequest() (bouguer.ScanRequest, error) {
	if req.Gobs == nil {
		return bouguer.ScanRequest{}, errMissing("gobs")
	}
	if req.Phi == nil {
		return bouguer.ScanRequest{}, errMissing("phi")
	}
	if req.Rho == nil {
		return bouguer.ScanRequest{}, errMissing("rho")
	}
	sr := bouguer.ScanRequest{
		Station: bouguer.Station{
			Gobs: *req.Gobs,
			Phi:  *req.Phi,
			Rho:  *req.Rho,
		},
		HFrom: 0,
		HTo:   1000,
		Steps: 20,
	}
	if req.HFrom != nil {
		sr.HFrom = *req.HFrom
	}
	if req.HTo != nil {
		sr.HTo = *req.HTo
	}
	if req.Steps != nil {
		sr.Steps = *req.Steps
	}
	return sr, nil
}

// errMissing builds a uniform "field is required" error.
func errMissing(field string) error {
	return errors.New(field + " is required")
}

// decodeJSON reads the request body into v, returning a clear error if the body
// is missing or malformed.
func decodeJSON(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return errors.New("empty body")
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		return err
	}
	return nil
}
