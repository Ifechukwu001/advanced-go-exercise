package main

import (
	"errors"
	"sync"
)

var ErrTruckNotFound = errors.New("truck not found")

type FleetManager interface {
	AddTruck(id string, cargo int) error
	GetTruck(id string) (Truck, error)
	RemoveTruck(id string) error
	UpdateTruckCargo(id string, cargo int) error
}

type Truck struct {
	ID    string
	Cargo int
}

type truckManager struct {
	trucks map[string]*Truck
	sync.RWMutex
}

func (tm *truckManager) AddTruck(id string, cargo int) error {
	tm.Lock()
	defer tm.Unlock()

	truck := &Truck{ID: id, Cargo: cargo}
	tm.trucks[id] = truck

	return nil
}

func (tm *truckManager) GetTruck(id string) (Truck, error) {
	tm.RLock()
	defer tm.RUnlock()

	if truck, exists := tm.trucks[id]; !exists {
		return Truck{}, ErrTruckNotFound
	} else {
		return *truck, nil
	}
}

func (tm *truckManager) RemoveTruck(id string) error {
	tm.Lock()
	defer tm.Unlock()

	if _, exists := tm.trucks[id]; !exists {
		return ErrTruckNotFound
	} else {
		delete(tm.trucks, id)
		return nil
	}
}

func (tm *truckManager) UpdateTruckCargo(id string, cargo int) error {
	tm.Lock()
	defer tm.Unlock()

	if truck, exists := tm.trucks[id]; !exists {
		return ErrTruckNotFound
	} else {
		truck.Cargo = cargo
		return nil
	}
}

func NewTruckManager() truckManager {
	return truckManager{
		trucks: make(map[string]*Truck),
	}
}
