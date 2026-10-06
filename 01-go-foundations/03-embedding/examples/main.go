package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/03-embedding/examples/bank"
)

func main() {
	ca, err := bank.NewCurrentAccount("ac-1", "sagar das", 10000, 2000)
	if err != nil {
		fmt.Println(err)
	}

	if err := ca.Deposit(5000); err != nil {
		fmt.Println(err)
	}

	if err := ca.Withdraw(16000); err != nil {
		fmt.Println(err)
	}

	fmt.Println("Balance: ", ca.GetBalance())

	sa, err := bank.NewSavingAccount("ac-2", "sourav das", 100000, 8)
	if err != nil {
		fmt.Println(err)
	}

	if err := sa.Deposit(5000); err != nil {
		fmt.Println(err)
	}

	if err := sa.Withdraw(12000); err != nil {
		fmt.Println(err)
	}

	fmt.Println("Annual Interest: ", sa.CalculateInterest())
	sa.ApplyInterest()
	fmt.Println("Balance: ", sa.GetBalance())
}
