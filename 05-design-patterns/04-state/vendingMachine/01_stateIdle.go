package vendingmachine

import "errors"

type IdleState struct{}

func (s *IdleState) InsertCoin(v *VendingMachine) error {
	v.SetState(&HasCoinState{})
	return nil
}

func (s *IdleState) SelectProduct(v *VendingMachine) error {
	return errors.New("insert a coin before selecting a product")
}

func (s *IdleState) Dispense(v *VendingMachine) error {
	return errors.New("insert a coin and select a product before dispensing")
}
