package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/test/TrafficLightSystem/trafic"
	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/test/TrafficLightSystem/trafic/enums"
)

func main() {
	t := trafic.NewTraffic("area-1")

	if err := t.ChangeActiveLight(enums.Red); err != nil {
		fmt.Println(err)
	}

	if err := t.ChangeActiveLight(enums.TrafficLight(99)); err != nil {
		fmt.Println(err)
	}

	t.Grant(enums.Green, enums.PedestrianCross)
	t.Remove(enums.Red, enums.PedestrianCross)

	fmt.Println(t.ViewActiveTrafficLight())
	fmt.Println(t.ViewAll())
}
