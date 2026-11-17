package menu

import "fmt"

type menuRepository struct {
	menu map[string]MenuItem
}

func NewRepository() *menuRepository {
	return &menuRepository{
		menu: defaultMenu(),
	}
}

func (r *menuRepository) GetPrice(name string) (float64, error) {
	menuItem, exists := r.menu[name]
	if !exists {
		return 0, fmt.Errorf("item %s not on menu", name)
	}

	return menuItem.Price, nil
}

func defaultMenu() map[string]MenuItem {
	menuItem := map[string]float64{
		"burger": 8.99,
		"pizza":  12.99,
		"salad":  7.49,
		"soda":   2.49,
		"fries":  3.99,
	}

	menu := make(map[string]MenuItem)

	for name, price := range menuItem {
		menu[name] = MenuItem{
			Name:  name,
			Price: price,
		}
	}

	return menu
}
