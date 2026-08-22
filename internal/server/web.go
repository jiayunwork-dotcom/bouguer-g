package server

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
)

// spaFallback wraps a static file server so that any request that does not map
// to an existing file is served index.html instead. This lets the single-page
// web console be reloaded at any sub-path without a 404.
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
		// Unknown path: serve the SPA entry point so the console boots.
		http.ServeFile(w, r, index)
	}
}
