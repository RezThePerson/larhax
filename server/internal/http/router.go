package http

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"

	"tangled.org/sillyrez.tngl.sh/larhax/server/internal/wallet"
	"tangled.org/sillyrez.tngl.sh/larhax/server/internal/wallet/stamp"
)

// InitRouter initialises the Aptos client, registers API routes, and starts
// the HTTP server. It blocks until the server exits.
func InitRouter() {
	// Initialise the Aptos node client before we start accepting requests.
	wallet.Init()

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

