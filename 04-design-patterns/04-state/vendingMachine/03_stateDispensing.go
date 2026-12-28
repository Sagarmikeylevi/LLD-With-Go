package vendingmachine

import "errors"

type DispensingState struct{}

func (s *DispensingState) InsertCoin(v *VendingMachine) error {
	return errors.New("dispensing in progress")
}

func (s *DispensingState) SelectProduct(v *VendingMachine) error {
	return errors.New("product already selected")
}

func (s *DispensingState) Dispense(v *VendingMachine) error {
	v.stock--

	if v.Stock() <= 0 {
		v.SetState(&OutOfStockState{})
	} else {
		v.SetState(&IdleState{})
	}

	return nil
}
