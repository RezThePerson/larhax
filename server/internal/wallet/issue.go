package wallet

import (
	"fmt"
	"os"

	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/aptos-labs/aptos-go-sdk/bcs"
	"github.com/aptos-labs/aptos-go-sdk/crypto"
)

// IssueStamp derives the organizer's account from their private key, builds
// the stamp transaction, and submits it. Returns the confirmed tx hash.
func IssueStamp(privateKeyHex, walletAddress, eventName string) (string, error) {
	privKey := &crypto.Ed25519PrivateKey{}
	if err := privKey.FromHex(privateKeyHex); err != nil {
		return "", fmt.Errorf("invalid private key: %w", err)
	}

	organizer, err := aptos.NewAccountFromSigner(privKey)
	if err != nil {
		return "", fmt.Errorf("derive account: %w", err)
	}

	var walletAddr aptos.AccountAddress
	walletAddr.ParseStringRelaxed(walletAddress)

	walletAddrBytes, err := bcs.Serialize(&walletAddr)
	if err != nil {
		return "", fmt.Errorf("serialize wallet address: %w", err)
	}

	ser := bcs.Serializer{}
	ser.WriteString(eventName)

	return SubmitTxn(organizer, buildStampPayload(walletAddrBytes, ser.ToBytes()))
}

func buildStampPayload(walletBytes, eventNameBytes []byte) aptos.TransactionPayload {
	var contractAddr aptos.AccountAddress
	contractAddr.ParseStringRelaxed(os.Getenv("SMART_CONTACT_ADDRESS"))

	return aptos.TransactionPayload{
		Payload: &aptos.EntryFunction{
			Module:   aptos.ModuleId{Address: contractAddr, Name: "larhax"},
			Function: "stamp",
			ArgTypes: []aptos.TypeTag{},
			Args:     [][]byte{walletBytes, eventNameBytes},
		},
	}
}
