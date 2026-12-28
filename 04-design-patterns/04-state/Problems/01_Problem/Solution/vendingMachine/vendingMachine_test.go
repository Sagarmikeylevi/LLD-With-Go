package vendingmachine

import (
	"testing"
)

func TestHappyPath(t *testing.T) {
	vm := NewVendingMachine(3)

	if err := vm.InsertCoin(); err != nil {
		t.Fatalf("InsertCoin: unexpected error: %v", err)
	}
	if err := vm.SelectProduct(); err != nil {
		t.Fatalf("SelectProduct: unexpected error: %v", err)
	}
	if err := vm.Dispense(); err != nil {
		t.Fatalf("Dispense: unexpected error: %v", err)
	}

	if vm.Stock() != 2 {
		t.Errorf("expected stock 2, got %d", vm.Stock())
	}
}

func TestSelectProductWithoutCoin(t *testing.T) {
	vm := NewVendingMachine(3)

	if err := vm.SelectProduct(); err == nil {
		t.Error("expected error when selecting product without coin, got nil")
	}
}

func TestDispenseWithoutCoin(t *testing.T) {
	vm := NewVendingMachine(3)

	if err := vm.Dispense(); err == nil {
		t.Error("expected error when dispensing without coin, got nil")
	}
}

func TestDispenseWithoutSelectingProduct(t *testing.T) {
	vm := NewVendingMachine(3)

	vm.InsertCoin()
	if err := vm.Dispense(); err == nil {
		t.Error("expected error when dispensing without selecting product, got nil")
	}
}

func TestInsertCoinTwice(t *testing.T) {
	vm := NewVendingMachine(3)

	vm.InsertCoin()
	if err := vm.InsertCoin(); err == nil {
		t.Error("expected error when inserting coin twice, got nil")
	}
}

func TestOutOfStockAfterLastItem(t *testing.T) {
	vm := NewVendingMachine(1)

	vm.InsertCoin()
	vm.SelectProduct()
	vm.Dispense()

	if vm.Stock() != 0 {
		t.Errorf("expected stock 0, got %d", vm.Stock())
	}

	if err := vm.InsertCoin(); err == nil {
		t.Error("expected out of stock error, got nil")
	}
}

func TestMultipleCycles(t *testing.T) {
	vm := NewVendingMachine(3)

	for i := 3; i > 0; i-- {
		if err := vm.InsertCoin(); err != nil {
			t.Fatalf("cycle %d InsertCoin: unexpected error: %v", i, err)
		}
		if err := vm.SelectProduct(); err != nil {
			t.Fatalf("cycle %d SelectProduct: unexpected error: %v", i, err)
		}
		if err := vm.Dispense(); err != nil {
			t.Fatalf("cycle %d Dispense: unexpected error: %v", i, err)
		}
		if vm.Stock() != i-1 {
			t.Errorf("cycle %d: expected stock %d, got %d", i, i-1, vm.Stock())
		}
	}

	if err := vm.InsertCoin(); err == nil {
		t.Error("expected out of stock error after all items dispensed, got nil")
	}
}
