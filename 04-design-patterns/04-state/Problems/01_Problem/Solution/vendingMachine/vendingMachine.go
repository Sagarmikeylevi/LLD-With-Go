package vendingmachine

type VendingMachineState interface {
	InsertCoin(v *VendingMachine) error
	SelectProduct(v *VendingMachine) error
	Dispense(v *VendingMachine) error
}

type VendingMachine struct {
	state VendingMachineState
	stock int
}

func NewVendingMachine(stock int) *VendingMachine {
	return &VendingMachine{
		state: &IdleState{},
		stock: stock,
	}
}

func (vm *VendingMachine) SetState(s VendingMachineState) {
	vm.state = s
}

func (vm *VendingMachine) Stock() int {
	return vm.stock
}

func (vm *VendingMachine) InsertCoin() error {
	return vm.state.InsertCoin(vm)
}

func (vm *VendingMachine) SelectProduct() error {
	return vm.state.SelectProduct(vm)
}

func (vm *VendingMachine) Dispense() error {
	return vm.state.Dispense(vm)
}
