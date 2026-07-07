package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

// Initializes Mux Router and starts HTTP server.
func InitRouter() {
	// Creates new router using mux
	r := mux.NewRouter()

	// HTTP routes handlers

	// Wallet viewing page
	r.HandleFunc("/wallet/{id}", _)

	// serves using the standard http
	http.ListenAndServe(":80", r)
}
