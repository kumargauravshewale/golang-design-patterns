# Factory Method Pattern

The Factory Method pattern creates objects through an interface without coupling the client code to concrete classes.

## Example

This example creates a transport object for road, sea, or air cargo delivery.

- `Transport` is the product interface.
- `Truck`, `Ship`, and `Airplane` are concrete products.
- `TransportFactory` declares the object creation method.
- `RoadTransportFactory`, `SeaTransportFactory`, and `AirTransportFactory` are concrete creators.

The client calls `DeliverCargo` with a selected factory and does not need to know which concrete transport object is created.

## Run

Make sure you have Go installed, then run from this directory:

```bash
go run main.go
```

Expected output:

```text
Delivering cargo by road.
Delivering cargo by sea.
Delivering cargo by air.
```
