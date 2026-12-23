package types

type PlanStatus string

const (
	StatusActive   PlanStatus = "active"
	StatusCanceled PlanStatus = "canceled"
)

type PlanName string

const (
	PlanBasic PlanName = "basic"
	PlanPro   PlanName = "pro"
	PlanUltra PlanName = "ultra"
)

type PaymentType string

const (
	PaymentMembership PaymentType = "membership"
	PaymentFine       PaymentType = "fine"
)
