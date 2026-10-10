package main

import (
	"errors"
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/04-errors/examples/bank"
)

func main() {
	b := bank.NewBank()

	if err := b.AddAccount("ac-1", "sagar", 1000); err != nil {
		fmt.Println(err)
	}
	if err := b.AddAccount("ac-2", "sourav", 2000); err != nil {
		fmt.Println(err)
	}

	display(b, []string{"ac-1", "ac-2"})

	if err := transfer(b, "ac-2", "ac-1", 500); err != nil {
		if errors.Is(err, bank.ErrAccountNotFound) {
			fmt.Println("Account not found:", err)
		}

		if errors.Is(err, bank.ErrInvalidAmount) {
			fmt.Println("Invalid amount:", err)
		}

		var insuffErr *bank.InsufficientFundsError
		if errors.As(err, &insuffErr) {
			fmt.Println(insuffErr.Error())
		}
	}

	display(b, []string{"ac-1", "ac-2"})

}

func transfer(b *bank.Bank, fromId string, toId string, amount float64) error {
	if err := b.Withdraw(fromId, amount); err != nil {
		return fmt.Errorf("transfer: withdraw from %s: %w", fromId, err)
	}

	if err := b.Deposit(toId, amount); err != nil {
		return fmt.Errorf("transfer: deposit to %s: %w", toId, err)
	}

	return nil
}

func display(b *bank.Bank, ids []string) {
	for _, id := range ids {
		res, _ := b.Display(id)
		fmt.Println(res)
	}
}
