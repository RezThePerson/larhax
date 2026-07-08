package http

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"

	"tangled.org/sillyrez.tngl.sh/larhax/backend/internal/wallet/stamp"
)

// Initializes the Mux router, registers API routes, and starts the HTTP server.
func InitRouter() {
	slog.Info("Initializing router and registering routes...")
	r := mux.NewRouter()

	// API Routes
	r.HandleFunc("/api/stamp", stamp.Stamp).Methods("POST")

	// Start the server
	slog.Info("HTTP server starting", "port", "80")
	err := http.ListenAndServe(":80", r)
	if err != nil {
		slog.Error("Failed to start HTTP server", "error", err)
	}
}
