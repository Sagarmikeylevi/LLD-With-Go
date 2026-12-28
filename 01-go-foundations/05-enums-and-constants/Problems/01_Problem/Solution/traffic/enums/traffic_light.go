package enums

type TrafficLight int

const (
	Unknown TrafficLight = iota
	Red
	Yellow
	Green
	totalCount
)

func (tl TrafficLight) String() string {
	switch tl {
	case Red:
		return "Red"
	case Yellow:
		return "Yellow"
	case Green:
		return "Green"
	default:
		return "Unknown"
	}
}

func (tl TrafficLight) IsValid() bool {
	return tl > Unknown && tl < totalCount
}
