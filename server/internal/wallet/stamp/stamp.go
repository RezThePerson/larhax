package stamp

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"tangled.org/sillyrez.tngl.sh/larhax/server/internal/wallet"
)

// Stamp handles POST /api/stamp.
// Expects: { walletAddress, eventName, organizerPrivateKey }
// Returns: { txHash } or { error }
func Stamp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WalletAddress       string `json:"walletAddress"`
		EventName           string `json:"eventName"`
		OrganizerPrivateKey string `json:"organizerPrivateKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.WalletAddress == "" || req.EventName == "" || req.OrganizerPrivateKey == "" {
		writeError(w, http.StatusBadRequest, "walletAddress, eventName, and organizerPrivateKey are required")
		return
	}

	txHash, err := wallet.IssueStamp(req.OrganizerPrivateKey, req.WalletAddress, req.EventName)
	if err != nil {
		slog.Error("stamp failed", "wallet", req.WalletAddress, "event", req.EventName, "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	slog.Info("stamp issued", "txHash", txHash, "wallet", req.WalletAddress, "event", req.EventName)
	writeJSON(w, http.StatusOK, map[string]string{"txHash": txHash})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
