package wallet

import "github.com/aptos-labs/aptos-go-sdk"

var Client aptos.AptosClient

func Init() {
	var err error
	Client, err = aptos.NewClient(aptos.DevnetConfig)
	if err != nil {
		panic(err)
	}
}
