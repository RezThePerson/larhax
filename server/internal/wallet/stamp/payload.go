package stamp

import (
	"fmt"
	"log/slog"

	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/aptos-labs/aptos-go-sdk/bcs"
)

// RecordAttendanceFlow is a step-by-step guide to minting an attendance token.
func RecordAttendanceFlow(
	client *aptos.Client,
	moduleAddress aptos.AccountAddress,
	walletAddress aptos.AccountAddress,
	account *aptos.Account,
	event string,
) {
	// =====================================================================
	// STEP 1: PREPARE THE DATA (Serialization)
	// The blockchain only understands raw bytes. We need to translate our
	// human-readable Go variables into a machine format called BCS
	// (Binary Canonical Serialization).
	// =====================================================================

	// Convert the user's Soulbound wallet address into BCS bytes
	walletBytes, err := bcs.Serialize(&walletAddress)
	if err != nil {
		panic(err)
	}

	// Create our text string, then convert it into BCS bytes
	attendanceData := fmt.Sprintf("ATTENDED:%s", event)
	stringBytes, err := bcs.Serialize(&attendanceData)
	if err != nil {
		panic(err)
	}

	// =====================================================================
	// STEP 2: DEFINE THE PAYLOAD (What are we asking the blockchain to do?)
	// This payload points exactly to your deployed Move smart contract,
	// specifies the function to run, and hands it the bytes we just made.
	// =====================================================================

	payload := aptos.TransactionPayload{
		Payload: &aptos.EntryFunction{
			Module: aptos.ModuleId{
				Address: moduleAddress,       // The address where your Move contract lives
				Name:    "attendance_module", // The name of your Move module
			},
			Function: "mint_attendance", // The specific function inside the module
			ArgTypes: []aptos.TypeTag{}, // Leave blank unless using Move generics
			Args: [][]byte{
				walletBytes, // Argument 1: The wallet receiving the token
				stringBytes, // Argument 2: The attendance string
			},
		},
	}

	// =====================================================================
	// STEP 3: BUILD THE TRANSACTION (The Envelope)
	// We put our payload into a digital envelope addressed from our account.
	// The SDK automatically fetches our account sequence number and calculates
	// maximum gas settings for us behind the scenes here.
	// =====================================================================

	rawTxn, err := client.BuildTransaction(account.Address, payload)
	if err != nil {
		panic(err)
	}

	// SIGN THE TRANSACTION
	signedTxn, err := rawTxn.SignedTransaction(account)
	if err != nil {
		panic(err)
	}

	// SUBMIT TO THE BLOCKCHAIN
	res, err := client.SubmitTransaction(signedTxn)
	if err != nil {
		panic(err)
	}

	// WAIT FOR CONFIRMATION
	_, err = client.WaitForTransaction(res.Hash)
	if err != nil {
		panic(err)
	}

	slog.Info("Attendance recorded Transaction", "Status", "Success", "Hash", res.Hash)
}
