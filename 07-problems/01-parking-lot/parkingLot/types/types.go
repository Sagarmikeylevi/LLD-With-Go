package types

type Size int

const (
	SizeSmall Size = iota
	SizeMedium
	SizeLarge
	SizeCount
)

func (s Size) String() string {
	switch s {
	case SizeSmall:
		return "small"
	case SizeMedium:
		return "medium"
	case SizeLarge:
		return "large"
	default:
		return "unknown"
	}
}

type TicketStatus string

const (
	UnPaid TicketStatus = "unpaid"
	Paid   TicketStatus = "paid"
)
