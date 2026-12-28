package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/01-structs-and-methods/Problems/01_Problem/Solution/wallet"
)

func main() {
	wallet, err := wallet.NewWallet("Sagar", 10000)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Balance: ", wallet.Balance())

	if err := wallet.Deposit(-19); err != nil {
		fmt.Println(err)
	}

	if err := wallet.Deposit(2000000); err != nil {
		fmt.Println(err)
	}

	if err := wallet.Deposit(2000); err != nil {
		fmt.Println(err)
	}

	if err := wallet.Withdraw(20000); err != nil {
		fmt.Println(err)
	}

	if err := wallet.Withdraw(5000); err != nil {
		fmt.Println(err)
	}

	fmt.Println(wallet.String())

}
