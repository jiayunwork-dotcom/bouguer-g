// Package server exposes the Bouguer reduction through a small HTTP API and a
// static web console. It depends only on the pure bouguer package, so the
// reduction logic remains testable without a network.
//
// Routes:
//
//	POST /api/anom   reduce one station, returns gamma/FA/plate/Bouguer
//	POST /api/scan   sweep elevation, returns an anomaly profile
//	GET  /example/   serves the bundled example JSON files
//	GET  /           serves the web console (web/index.html)
package server

import (
	"net/http"
)

// Route path constants. They are referenced by both the router and the tests
// so the wire format and the documentation cannot drift apart.
const (
	// RouteAnom is the single-station reduction endpoint.
	RouteAnom = "/api/anom"

	// RouteScan is the elevation-profile endpoint.
	RouteScan = "/api/scan"

	// RouteExample is the prefix under which the bundled example files are
	// served.
	RouteExample = "/example/"

	// RouteRoot serves the web console.
	RouteRoot = "/"
)

// Server wires the API handlers and the static file servers. It holds no
// business logic of its own.
type Server struct {
	// WebDir is the directory containing the web console (index.html, ...).
	WebDir string

	// ExampleDir is the directory containing the example input files.
	ExampleDir string
}

// New builds a Server with the default directory layout used by the module:
// web/ for the console and example/ for the bundled inputs.
func New() *Server {
	return &Server{
		WebDir:     "web",
		ExampleDir: "example",
	}
}

// Handler builds the HTTP handler with all routes registered. It is separated
// from Run so that tests can exercise the routes with httptest.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc(RouteAnom, s.handleAnom)
	mux.HandleFunc(RouteAnom+"/", s.handleAnom)
	mux.HandleFunc(RouteScan, s.handleScan)
	mux.HandleFunc(RouteScan+"/", s.handleScan)

	// Bundled example inputs, served so the web console can fetch real data
	// instead of embedding faked numbers.
	mux.Handle(RouteExample, http.StripPrefix(RouteExample, http.FileServer(http.Dir(s.ExampleDir))))

	// Web console: every unknown path falls back to index.html so the
	// single-page console can be reloaded directly.
	webFS := http.FileServer(http.Dir(s.WebDir))
	mux.Handle(RouteRoot, spaFallback(webFS, s.WebDir, s.WebDir+"/index.html"))

	return mux
}

// Run starts the HTTP server on addr (e.g. ":8080").
func (s *Server) Run(addr string) error {
	return http.ListenAndServe(addr, s.Handler())
}
