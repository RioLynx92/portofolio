// Command api is the entry point of the portfolio backend.
// Run it from the backend/ folder with:  go run ./cmd/api
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RioLynx92/portofolio/backend/internal/config"
	"github.com/RioLynx92/portofolio/backend/internal/database"
)

func main() {
	// 1. Read settings (PORT, DATABASE_URL) from the environment / ../.env.
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// 2. Connect to Postgres. If the DB is down, stop here with a clear error.
	pool, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	// Close the pool when main returns. (Proper shutdown handling, e.g. on
	// Ctrl+C, comes later; for now this documents who owns the pool.)
	defer pool.Close()
	log.Println("Connected to PostgreSQL")

	// 3. Routes.
	// A ServeMux is Go's built-in router: it maps "METHOD /path" to a handler function.
	// Since Go 1.22 the pattern can include the HTTP method and path params,
	// e.g. "GET /api/projects/{id}".
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth(pool))

	// "localhost:8080" only accepts connections from this computer,
	// which also avoids the Windows Firewall popup during development.
	addr := "localhost:" + cfg.Port
	log.Printf("API listening on http://%s", addr)

	// ListenAndServe blocks forever while the server runs.
	// It only returns if something goes wrong (e.g. the port is already in use).
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// handleHealth answers GET /api/health so we can check the server and the
// database are alive.
//
// It's a function that *returns* the handler. The inner function "remembers"
// the pool: it's a closure, the same idea as in JavaScript. This is how
// handlers get access to shared things like the DB without global variables.
//
// Every Go HTTP handler has this shape:
//   - w is where we write the response (headers, status, body)
//   - r is the incoming request (URL, headers, body, ...)
func handleHealth(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Don't let a stuck database make the health check hang.
		// r.Context() is also cancelled if the client disconnects.
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")

		if err := pool.Ping(ctx); err != nil {
			// Log the real error for us, but don't send internal details
			// to the client. 503 = "Service Unavailable".
			log.Printf("health check: database ping failed: %v", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"status": "error", "database": "unreachable"})
			return
		}

		// Encode a Go map as JSON and write it: {"database":"ok","status":"ok"}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "database": "ok"})
	}
}
