package main

import (
	"fmt"
	"log"
	"sync"
	"time"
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
	fmt.Printf("Started processing truck %+v \n", truck)

	time.Sleep(time.Second)

	err := truck.LoadCargo()
	if err != nil {
		return fmt.Errorf("Error loading cargo: %w", err)
	}

	err = truck.UnLoadCargo()

	if err != nil {
		return fmt.Errorf("Error unloading cargo: %w", err)
	}

	fmt.Printf("Finished processing truck %+v \n", truck)
	return nil
}

func processFleet(trucks []Truck) error {
	var wg sync.WaitGroup

	for _, t := range trucks {
		wg.Add(1)
		go func(t Truck) {
			processTruck(t)
			wg.Done()
		}(t)
	}

	wg.Wait()

	return nil
}

func main() {

	fleet := []Truck{
		&NormalTruck{id: "NT1", cargo: 0},
		&ElectricTruck{id: "ET1", cargo: 0, baterry: 100},
		&NormalTruck{id: "NT2", cargo: 0},
		&ElectricTruck{id: "ET2", cargo: 0, baterry: 100},
	}

	if err := processFleet(fleet); err != nil {
		log.Fatalf("Error processing truck: %s", err)
	}

	fmt.Println("All trucks processed successfully!")

}
