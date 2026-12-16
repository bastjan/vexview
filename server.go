//go:generate env GOOS=js GOARCH=wasm go build -o public/main.wasm ./wasmmodule
//go:generate cp $GOROOT/lib/wasm/wasm_exec.js public/

package main

import (
	"io"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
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
	http.ListenAndServe(":8080", nil)
}
