package server

import (
	"net/http"
)

const (
	RouteAnom = "/api/anom"

	RouteScan = "/api/scan"

	RouteExample = "/example/"

	RouteRoot = "/"
)

type Server struct {
	WebDir string

	ExampleDir string
}

func New() *Server {
	return &Server{
		WebDir:     "web",
		ExampleDir: "example",
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc(RouteAnom, s.handleAnom)
	mux.HandleFunc(RouteAnom+"/", s.handleAnom)
	mux.HandleFunc(RouteScan, s.handleScan)
	mux.HandleFunc(RouteScan+"/", s.handleScan)

	mux.Handle(RouteExample, http.StripPrefix(RouteExample, http.FileServer(http.Dir(s.ExampleDir))))

	webFS := http.FileServer(http.Dir(s.WebDir))
	mux.Handle(RouteRoot, spaFallback(webFS, s.WebDir, s.WebDir+"/index.html"))

	return mux
}

func (s *Server) Run(addr string) error {
	return http.ListenAndServe(addr, s.Handler())
}
