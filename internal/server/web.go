package server

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
)

func spaFallback(fs http.Handler, webDir, index string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean(r.URL.Path)
		if clean == "/" || clean == "" {
			http.ServeFile(w, r, index)
			return
		}
		full := filepath.Join(webDir, clean)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, index)
	}
}
