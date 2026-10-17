package trafic

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/test/TrafficLightSystem/trafic/enums"
)

type Traffic struct {
	Area          string
	trafficAction map[enums.TrafficLight]enums.Action
	activeLight   enums.TrafficLight
}

func NewTraffic(area string) *Traffic {
	traficAction := make(map[enums.TrafficLight]enums.Action)
	traficAction[enums.Red] = enums.Stop | enums.PedestrianCross
	traficAction[enums.Green] = enums.Go
	traficAction[enums.Yellow] = enums.SlowDown
	return &Traffic{
		Area:          area,
		trafficAction: traficAction,
	}
}

func (t *Traffic) ChangeActiveLight(light enums.TrafficLight) error {
	if !light.IsValid() {
		return errors.New("invalid light")
	}

	t.activeLight = light
	return nil
}

func (t *Traffic) ViewActiveTrafficLight() string {
	return fmt.Sprintf("Area: %s\nActive Light: %s\nActive Actions: %s", t.Area, t.activeLight.String(), t.trafficAction[t.activeLight])
}

func (t *Traffic) ViewAll() string {
	var res strings.Builder
	fmt.Fprintf(&res, "Trafic Control System Area: %s\nActive Light: %s\n", t.Area, t.activeLight)

	for tl, a := range t.trafficAction {
		fmt.Fprintf(&res, "Light: %s (Action: %s)\n", tl, a)
	}

	return res.String()
}

func (t *Traffic) Grant(light enums.TrafficLight, action enums.Action) error {
	if !light.IsValid() {
		return errors.New("invalid light")
	}

	t.trafficAction[light] = t.trafficAction[light] | action
	return nil
}

func (t *Traffic) Remove(light enums.TrafficLight, action enums.Action) error {
	if !light.IsValid() {
		return errors.New("invalid light")
	}

	t.trafficAction[light] = t.trafficAction[light] &^ action
	return nil
}
