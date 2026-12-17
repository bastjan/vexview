//go:generate go run ./pack

package main

import (
	"embed"
	"flag"
	"io"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
)

//go:embed embed/*
var files embed.FS

func main() {
	addr := flag.String("addr", ":8080", "HTTP network address")
	flag.Parse()

	embedded, err := fs.Sub(files, "embed")
	if err != nil {
		panic(err)
	}

	http.Handle("/", cacheMiddleware(http.FileServer(http.FS(embedded))))
	http.Handle("/proxy", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		url := r.URL.Query().Get("url")
		if url == "" {
			http.Error(w, "Missing 'url' query parameter", http.StatusBadRequest)
			return
		}
		resp, err := http.Get(url)
		if err != nil {
			http.Error(w, "Error making HTTP GET request: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			http.Error(w, "HTTP request failed with status: "+resp.Status, http.StatusInternalServerError)
			return
		}
		io.Copy(w, resp.Body)
	}))

	http.ListenAndServe(*addr, nil)
}

func cacheMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ext := strings.ToLower(filepath.Ext(r.URL.Path))

		switch ext {
		case ".js":
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		case ".wasm":
			w.Header().Set("Content-Encoding", "zstd")
			w.Header().Set("Content-Type", "application/wasm")
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			r.URL.Path += ".zst"
		default:
			w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		}

		next.ServeHTTP(w, r)
	})
}
