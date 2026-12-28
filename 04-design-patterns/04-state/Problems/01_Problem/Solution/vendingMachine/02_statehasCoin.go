package vendingmachine

import "errors"

type HasCoinState struct{}

func (s *HasCoinState) InsertCoin(v *VendingMachine) error {
	return errors.New("coin already inserted")
}

func (s *HasCoinState) SelectProduct(v *VendingMachine) error {
	v.SetState(&DispensingState{})
	return nil
}

func (s *HasCoinState) Dispense(v *VendingMachine) error {
	return errors.New("select a product before dispensing")
}
