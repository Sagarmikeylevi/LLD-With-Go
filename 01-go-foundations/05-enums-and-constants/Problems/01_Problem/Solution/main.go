package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/Problems/01_Problem/Solution/traffic"
	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/Problems/01_Problem/Solution/traffic/enums"
)

func main() {
	t := traffic.NewTraffic("area-1")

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
