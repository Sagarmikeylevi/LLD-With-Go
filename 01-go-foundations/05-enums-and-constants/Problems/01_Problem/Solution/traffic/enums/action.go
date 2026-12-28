package enums

import "strings"

type Action int

const (
	Stop Action = 1 << iota
	SlowDown
	Go
	PedestrianCross
)

func (a Action) name() string {
	switch a {
	case Stop:
		return "Stop"
	case SlowDown:
		return "SlowDown"
	case Go:
		return "Go"
	case PedestrianCross:
		return "PedestrianCross"
	default:
		return "Unknown"
	}
}

func (p Action) String() string {
	var actions strings.Builder
	actions.WriteString("[ ")
	actionArr := p.ActionArr()
	for i, p := range actionArr {
		if i > 0 {
			actions.WriteString(" | ")
		}
		actions.WriteString(p.name())
	}

	if len(actionArr) > 0 {
		actions.WriteString(" ")
	}
	actions.WriteString("]")

	return actions.String()
}

func (a Action) ActionArr() []Action {
	allAction := []Action{
		Stop,
		SlowDown,
		Go,
		PedestrianCross,
	}

	res := make([]Action, 0, len(allAction))

	for _, action := range allAction {
		if a.Has(action) {
			res = append(res, action)
		}
	}

	return res
}

func (p Action) Has(permission Action) bool {
	return p&permission != 0
}
