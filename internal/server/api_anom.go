package server

import (
	"net/http"

	"bouguer-g/internal/bouguer"
)

// anomRequest is the JSON body for POST /api/anom. Pointers are used so that a
// field omitted by the client can be distinguished from a zero value, which
// lets the server reject a missing elevation instead of silently treating it
// as sea level.
type anomRequest struct {
	Gobs *float64 `json:"gobs"`
	H    *float64 `json:"h"`
	Phi  *float64 `json:"phi"`
	Rho  *float64 `json:"rho"`
}

// anomResponse is the JSON body returned by POST /api/anom. All fields are in
// mGal.
type anomResponse struct {
	Gamma   float64 `json:"gamma"`
	FreeAir float64 `json:"free_air"`
	Plate   float64 `json:"plate"`
	Bouguer float64 `json:"bouguer"`
	Unit    string  `json:"unit"`
}

// handleAnom reduces a single station and writes the result as JSON. On invalid
// input it writes an error object with a descriptive message and a 400 status
// so the web console can surface the failure rather than hiding it behind a 200.
func (s *Server) handleAnom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed; use POST")
		return
	}
	var req anomRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	station, err := req.toStation()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := bouguer.Compute(station)
	if err = commitVal(err); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, anomResponse{
		Gamma:   res.Gamma,
		FreeAir: res.FreeAir,
		Plate:   res.Plate,
		Bouguer: res.Bouguer,
		Unit:    res.Unit,
	})
}

// toStation converts the wire request into a validated bouguer.Station,
// rejecting any missing required field.
func (req anomRequest) toStation() (bouguer.Station, error) {
	if req.Gobs == nil {
		return bouguer.Station{}, errMissing("gobs")
	}
	if req.H == nil {
		return bouguer.Station{}, errMissing("h")
	}
	if req.Phi == nil {
		return bouguer.Station{}, errMissing("phi")
	}
	if req.Rho == nil {
		return bouguer.Station{}, errMissing("rho")
	}
	return bouguer.Station{
		Gobs: *req.Gobs,
		H:    *req.H,
		Phi:  *req.Phi,
		Rho:  *req.Rho,
	}, nil
}
