package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

type contextKey string

var UserIDKey contextKey = "userID"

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

func processTruck(ctx context.Context, truck Truck) error {
	fmt.Printf("Started processing truck %+v \n", truck)

	ctx, cancel := context.WithTimeout(ctx, time.Second*2)

	defer cancel()

	delay := time.Second * 1

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		break
	}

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

func processFleet(ctx context.Context, trucks []Truck) error {
	var wg sync.WaitGroup

	for _, t := range trucks {
		wg.Add(1)
		go func(t Truck) {
			if err := processTruck(ctx, t); err != nil {
				log.Println(err)
			}

			wg.Done()
		}(t)
	}

	wg.Wait()

	return nil
}

func main() {
	ctx := context.Background()
	ctx = context.WithValue(ctx, UserIDKey, 3889)

	fleet := []Truck{
		&NormalTruck{id: "NT1", cargo: 0},
		&ElectricTruck{id: "ET1", cargo: 0, baterry: 100},
		&NormalTruck{id: "NT2", cargo: 0},
		&ElectricTruck{id: "ET2", cargo: 0, baterry: 100},
	}

	if err := processFleet(ctx, fleet); err != nil {
		log.Fatalf("Error processing truck: %s", err)
	}

	fmt.Println("All trucks processed successfully!")

}
