package entity

import "github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/types"

type Plan struct {
	ID          string
	Name        types.PlanName
	BorrowLimit int
	Price       float64
}
