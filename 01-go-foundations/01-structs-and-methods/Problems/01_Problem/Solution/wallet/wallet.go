package wallet

import "fmt"

const DEPOSIT_LIMIT = 100000
const WITHDRAW_LIMIT = 200000

type Wallet struct {
	ownerName string
	balance   float64
}

func NewWallet(owner string, initialBalance float64) (*Wallet, error) {
	if initialBalance < 0 {
		return nil, fmt.Errorf("initial balance cannot be negative: %.2f", initialBalance)
	}

	return &Wallet{
		ownerName: owner,
		balance:   initialBalance,
	}, nil
}

func (w *Wallet) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than zero")
	}

	if amount > DEPOSIT_LIMIT {
		return fmt.Errorf(
			"deposit amount exceeds the maximum limit of %.2f",
			float64(DEPOSIT_LIMIT),
		)
	}

	w.balance += amount

	return nil
}

func (w *Wallet) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than zero")
	}

	if amount > WITHDRAW_LIMIT {
		return fmt.Errorf(
			"withdrawal amount exceeds the maximum limit of %.2f",
			float64(WITHDRAW_LIMIT),
		)
	}

	if w.balance < amount {
		return fmt.Errorf(
			"insufficient balance: available balance is %.2f, requested amount is %.2f",
			w.balance,
			amount,
		)
	}

	w.balance -= amount

	return nil
}

func (w *Wallet) Balance() float64 {
	return w.balance
}

func (w *Wallet) String() string {
	return fmt.Sprintf("%s's wallet:\n₹%.2f", w.ownerName, w.balance)
}
