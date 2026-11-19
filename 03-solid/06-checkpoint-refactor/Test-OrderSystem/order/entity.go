package order

import "time"

type OrderStatus string

const (
	StatusPlaced    OrderStatus = "placed"
	StatusPreparing OrderStatus = "preparing"
	StatusReady     OrderStatus = "ready"
	StatusDelivered OrderStatus = "delivered"
	StatusCancelled OrderStatus = "cancelled"
)

type ReportType string

const (
	ReportSummary ReportType = "summary"
	ReportItems   ReportType = "items"
)

type Order struct {
	ID         string
	CustomerID string
	Items      []OrderItem
	Status     OrderStatus
	CreatedAt  time.Time
	Total      float64
	Tax        float64
	Discount   float64
	FinalTotal float64
	Coupon     Coupon
}

type OrderItem struct {
	Name     string
	Quantity int
	Price    float64
}

type Coupon struct {
	Code     string
	Discount float64
}
