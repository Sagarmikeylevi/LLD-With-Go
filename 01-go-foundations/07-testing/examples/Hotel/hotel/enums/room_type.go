package enums

type RoomType int

const (
	Unknown RoomType = iota
	Standard
	Deluxe
	Suite
	totalTypes
)

func (rt RoomType) String() string {
	switch rt {
	case Standard:
		return "Standard"
	case Deluxe:
		return "Deluxe"
	case Suite:
		return "Suite"
	default:
		return "Unknown"
	}
}

func (rt RoomType) IsValid() bool {
	return rt > Unknown && rt < totalTypes
}
