package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer() *Server {
	return &Server{WebDir: "../../web", ExampleDir: "../../example"}
}

func post(t *testing.T, h http.Handler, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestInputValidation is the single SIMPLE-difficulty test. It exercises the
// three single-rule validation failures called out for this project: a
// non-positive density, a latitude outside [-90, 90], and a missing elevation
// field. Each must surface as an HTTP 400 with a descriptive error.
func TestInputValidation(t *testing.T) {
	h := newTestServer().Handler()

	cases := []struct {
		name string
		body map[string]interface{}
		want string // substring expected in the error message
	}{
		{"negative density", map[string]interface{}{"gobs": 980000, "h": 800, "phi": 45, "rho": -1}, "density"},
		{"latitude 100", map[string]interface{}{"gobs": 980000, "h": 800, "phi": 100, "rho": 2.67}, "latitude"},
		{"missing elevation", map[string]interface{}{"gobs": 980000, "phi": 45, "rho": 2.67}, "h"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := post(t, h, RouteAnom, c.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: status = %d, want 400", c.name, rec.Code)
			}
			var er errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &er); err != nil {
				t.Fatalf("%s: bad error body: %v", c.name, err)
			}
			if !strings.Contains(strings.ToLower(er.Error), strings.ToLower(c.want)) {
				t.Errorf("%s: error %q does not mention %q", c.name, er.Error, c.want)
			}
		})
	}
}

// TestAPIAnomalyEndpoint checks that POST /api/anom returns the correct
// reduction for the bundled mid-latitude hill example.
func TestAPIAnomalyEndpoint(t *testing.T) {
	h := newTestServer().Handler()
	rec := post(t, h, RouteAnom, map[string]interface{}{"gobs": 980000, "h": 800, "phi": 45, "rho": 2.67})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	var r anomResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Unit != "mGal" {
		t.Errorf("unit = %q, want mGal", r.Unit)
	}
	if diff := r.Gamma - 980620.0; diff > 1.0 {
		t.Errorf("gamma = %.3f, want ~980620.0", r.Gamma)
	}
	if diff := r.FreeAir - 246.88; diff > 1e-6 {
		t.Errorf("free_air = %.3f, want 246.88", r.FreeAir)
	}
	if diff := r.Plate - 89.57500; diff > 1e-3 {
		t.Errorf("plate = %.3f, want ~89.575", r.Plate)
	}
	if diff := r.Bouguer - (-462.622); diff > 1.0 {
		t.Errorf("bouguer = %.3f, want ~-462.622", r.Bouguer)
	}
}

// TestAPIErrorEndpoint checks that an out-of-range latitude produces a 400
// error body (not a silent 200).
func TestAPIErrorEndpoint(t *testing.T) {
	h := newTestServer().Handler()
	rec := post(t, h, RouteAnom, map[string]interface{}{"gobs": 980000, "h": 800, "phi": 100, "rho": 2.67})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if !strings.Contains(string(body), "error") {
		t.Errorf("error body missing 'error' field: %s", body)
	}
}

// TestWebServesIndex checks that the root path serves the web console HTML.
func TestWebServesIndex(t *testing.T) {
	h := newTestServer().Handler()
	req := httptest.NewRequest(http.MethodGet, RouteRoot, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Errorf("content-type = %q, want text/html", rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Body.String(), "Bouguer") {
		t.Errorf("index body does not mention Bouguer")
	}
}

// TestExampleStaticServed checks that the bundled example file is served over
// HTTP so the web console can fetch real data.
func TestExampleStaticServed(t *testing.T) {
	h := newTestServer().Handler()
	req := httptest.NewRequest(http.MethodGet, RouteExample+"hill-800m.json", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %shill-800m.json status = %d, want 200", RouteExample, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "hill-800m") {
		t.Errorf("example body missing 'hill-800m'")
	}
}
