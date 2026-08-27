package main

import (
	"fmt"
	"log"
)

type Truck interface {
	LoadCargo() error
	UnLoadCargo() error
}

type NormalTruck struct {
	id    string
	cargo int
}

type ElectricTruck struct {
	id      string
	cargo   int
	baterry float64
}

func (t *NormalTruck) LoadCargo() error {
	t.cargo += 1

	return nil
}

func (t *NormalTruck) UnLoadCargo() error {

	t.cargo = 0
	return nil
}

func (e *ElectricTruck) LoadCargo() error {
	e.cargo += -1
	e.baterry += -1
	return nil
}

func (e *ElectricTruck) UnLoadCargo() error {
	e.cargo = 0
	e.baterry += -1
	return nil
}

func processTruck(truck Truck) error {
	fmt.Printf("processing truck %+v \n", truck)

	err := truck.LoadCargo()
	if err != nil {
		return fmt.Errorf("Error loading cargo: %w", err)
	}

	err = truck.UnLoadCargo()

	if err != nil {
		return fmt.Errorf("Error unloading cargo: %w", err)
	}

	return nil
}

func main() {

	nt := &NormalTruck{
		id: "1",
	}

	err := processTruck(nt)
	if err != nil {
		log.Fatalf("Error processing truck: %s", err)
	}

	et := &ElectricTruck{
		id: "2",
	}

	err = processTruck(et)

	if err != nil {
		log.Fatalf("Error processing truck: %s", err)
	}

	log.Println(nt.cargo)
	log.Println(et.baterry)

}
