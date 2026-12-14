package main

import "fmt"

// Product interface
type Transport interface {
    Deliver()
}

// Concrete Product: Truck
type Truck struct{}

func (t *Truck) Deliver() {
    fmt.Println("Delivering cargo by road.")
}

// Concrete Product: Ship
type Ship struct{}

func (s *Ship) Deliver() {
    fmt.Println("Delivering cargo by sea.")
}

// Concrete Product: Airplane
type Airplane struct{}

func (a *Airplane) Deliver() {
    fmt.Println("Delivering cargo by air.")
}

// Creator interface
type TransportFactory interface {
    CreateTransport() Transport
}

// Concrete Creator: Road
type RoadTransportFactory struct{}

func (f *RoadTransportFactory) CreateTransport() Transport {
    return &Truck{}
}

// Concrete Creator: Sea
type SeaTransportFactory struct{}

func (f *SeaTransportFactory) CreateTransport() Transport {
    return &Ship{}
}

// Concrete Creator: Air
type AirTransportFactory struct{}

func (f *AirTransportFactory) CreateTransport() Transport {
    return &Airplane{}
}

// Client code
func DeliverCargo(factory TransportFactory) {
    transport := factory.CreateTransport()
    transport.Deliver()
}

func main() {
    roadFactory := &RoadTransportFactory{}
    seaFactory := &SeaTransportFactory{}
    airFactory := &AirTransportFactory{}

    DeliverCargo(roadFactory)
    DeliverCargo(seaFactory)
    DeliverCargo(airFactory)
}
