package wallet

import (
	"fmt"
	"log/slog"

	"github.com/aptos-labs/aptos-go-sdk"
)

// SubmitTxn builds, signs, submits, and waits for a transaction on behalf of
// the given account. It returns the confirmed transaction hash, or an error if
// any step fails.
func SubmitTxn(account *aptos.Account, payload aptos.TransactionPayload) (string, error) {
	// BUILD THE TRANSACTION
	rawTxn, err := Client.BuildTransaction(account.Address, payload)
	if err != nil {
		return "", fmt.Errorf("build transaction: %w", err)
	}

	// SIGN THE TRANSACTION
	signedTxn, err := rawTxn.SignedTransaction(account)
	if err != nil {
		return "", fmt.Errorf("sign transaction: %w", err)
	}

	// SUBMIT TO THE BLOCKCHAIN
	res, err := Client.SubmitTransaction(signedTxn)
	if err != nil {
		return "", fmt.Errorf("submit transaction: %w", err)
	}

	// WAIT FOR CONFIRMATION
	_, err = Client.WaitForTransaction(res.Hash)
	if err != nil {
		return "", fmt.Errorf("wait for transaction: %w", err)
	}

	slog.Info("Transaction confirmed", "hash", res.Hash)
	return res.Hash, nil
}
