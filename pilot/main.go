package main

import "fmt"

// Pilot represents a pilot with personal and aircraft details.
type Pilot struct {
	Name     string
	Life     float32
	Age      int
	Aircraft int
}

// AIRCRAFT1 is a constant representing a specific aircraft type.
const AIRCRAFT1 = 1

func main() {
	var donnie Pilot
	donnie.Name = "Donnie"
	donnie.Life = 100.0
	donnie.Age = 24
	donnie.Aircraft = AIRCRAFT1

	fmt.Println(donnie)
}
