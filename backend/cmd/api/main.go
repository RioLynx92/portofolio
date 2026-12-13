// Command api is the entry point of the portfolio backend.
// Run it from the backend/ folder with:  go run ./cmd/api
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	// Read the port from the PORT environment variable, falling back to 8080.
	// (Like process.env.PORT || 8080 in Node.)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// A ServeMux is Go's built-in router: it maps "METHOD /path" to a handler function.
	// Since Go 1.22 the pattern can include the HTTP method and path params,
	// e.g. "GET /api/projects/{id}".
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)

	// "localhost:8080" only accepts connections from this computer,
	// which also avoids the Windows Firewall popup during development.
	addr := "localhost:" + port
	log.Printf("API listening on http://%s", addr)

	// ListenAndServe blocks forever while the server runs.
	// It only returns if something goes wrong (e.g. the port is already in use).
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// handleHealth answers GET /api/health so we can check the server is alive.
// Every Go HTTP handler has this shape:
//   - w is where we write the response (headers, status, body)
//   - r is the incoming request (URL, headers, body, ...)
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Encode a Go map as JSON and write it to the response: {"status":"ok"}
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
