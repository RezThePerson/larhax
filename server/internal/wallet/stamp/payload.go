package stamp

import (
	"os"

	"github.com/aptos-labs/aptos-go-sdk"
)

func BuildPayload(
	walletBytes []byte,
	eventNameBytes []byte,
) aptos.TransactionPayload {

	var contactAddressStr = os.Getenv("SMART_CONTACT_ADDRESS")
	var contactAddress aptos.AccountAddress
	contactAddress.ParseStringRelaxed(contactAddressStr)

	payload := aptos.TransactionPayload{
		Payload: &aptos.EntryFunction{
			Module: aptos.ModuleId{
				Address: contactAddress,
				Name:    "larhax",
			},
			Function: "stamp",
			ArgTypes: []aptos.TypeTag{},
			Args: [][]byte{
				walletBytes,
				eventNameBytes,
			},
		},
	}

	return payload
}
