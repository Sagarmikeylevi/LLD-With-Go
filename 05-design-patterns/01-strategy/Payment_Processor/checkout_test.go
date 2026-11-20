package paymentprocessor

import "testing"

func TestWalletPayment_InsufficientBalance(t *testing.T) {
	wallet := &WalletPayment{balance: 50}
	err := wallet.Pay(100)
	if err == nil {
		t.Error("expected error for insufficient balance, got nil")
	}
}

func TestWalletPayment_DeductsCorrectly(t *testing.T) {
	wallet := &WalletPayment{balance: 100}
	err := wallet.Pay(60)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if wallet.balance != 40 {
		t.Errorf("expected balance 40, got %.2f", wallet.balance)
	}
}

func TestCheckout_DelegatesToStrategy(t *testing.T) {
	wallet := &WalletPayment{balance: 100}
	checkout := Checkout{strategy: wallet}

	err := checkout.ProcessPayment(80)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if wallet.balance != 20 {
		t.Errorf("expected balance 20 after checkout, got %.2f", wallet.balance)
	}
}

func TestCheckout_ReturnsErrorFromStrategy(t *testing.T) {
	wallet := &WalletPayment{balance: 10}
	checkout := Checkout{strategy: wallet}

	err := checkout.ProcessPayment(50)
	if err == nil {
		t.Error("expected error when wallet balance insufficient, got nil")
	}
}
