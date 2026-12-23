package entity

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/types"

type PlanType struct {
	ID          string
	Name        types.PlanName
	BorrowLimit int
	Price       float64
}
