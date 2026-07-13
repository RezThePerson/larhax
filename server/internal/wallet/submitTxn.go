package wallet

import (
	"log/slog"

	"github.com/aptos-labs/aptos-go-sdk"
)

func SubmitTxn(account *aptos.Account, payload aptos.TransactionPayload) {
	// BUILD THE TRANSACTION
	rawTxn, err := Client.BuildTransaction(account.Address, payload)
	if err != nil {
		panic(err)
	}

	// SIGN THE TRANSACTION
	signedTxn, err := rawTxn.SignedTransaction(account)
	if err != nil {
		panic(err)
	}

	// SUBMIT TO THE BLOCKCHAIN
	res, err := Client.SubmitTransaction(signedTxn)
	if err != nil {
		panic(err)
	}

	// WAIT FOR CONFIRMATION
	_, err = Client.WaitForTransaction(res.Hash)
	if err != nil {
		panic(err)
	}

	slog.Info("Attendance recorded Transaction", "Status", "Success", "Hash", res.Hash)
}
