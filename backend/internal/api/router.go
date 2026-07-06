package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

// Initializes Mux Router and 
func InitRouter() {
	// Creates new router using mux
	r := mux.NewRouter()

	// wallet viewing page
	r.HandleFunc("/wallet/{id}", func(w http.ResponseWriter, r *http.Request) {

	})

	// serves using the standard http 
	http.ListenAndServe(":80", r)
}
