package vendingmachine

import "errors"

type OutOfStockState struct{}

func (s *OutOfStockState) InsertCoin(v *VendingMachine) error {
	return errors.New("out of stock")
}

func (s *OutOfStockState) SelectProduct(v *VendingMachine) error {
	return errors.New("out of stock")
}

func (s *OutOfStockState) Dispense(v *VendingMachine) error {
	return errors.New("out of stock")
}
