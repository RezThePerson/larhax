package stamp

import (
	"encoding/json"
	"net/http"

	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/aptos-labs/aptos-go-sdk/bcs"
	"tangled.org/sillyrez.tngl.sh/larhax/server/internal/wallet"
)

// POST API route to stamp a wallet
func Stamp(w http.ResponseWriter, r *http.Request) {

	// Getting data from POST request
	var stampDetails struct {
		WalletAddress  *aptos.Account `json:"walletAddress"`
		StamperAccount aptos.Account  `json:"stamperAccount"`
		EventName      string         `json:"eventName"`
	}
	json.NewDecoder(r.Body).Decode(&stampDetails)

	// Convert the user's Soulbound wallet address into BCS bytes
	walletAddressBytes, _ := bcs.Serialize(&stampDetails.WalletAddress.Address)

	// Create our text string, then convert it into BCS bytes
	ser := bcs.Serializer{}
	ser.WriteString(stampDetails.EventName)
	eventNameBytes := ser.ToBytes()

	// Build Payload
	payload := BuildPayload(walletAddressBytes, eventNameBytes)

	wallet.SubmitTxn(&stampDetails.StamperAccount, payload)
}
