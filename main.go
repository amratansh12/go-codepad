package main

import "fmt"

type car struct {
	company string
	model string
	engine struct {
		horsepower int
		torque int
	}
}

func (c car) printHpAndTorque() string {
	return fmt.Sprintf("Horsepower: %d and Torque: %d", c.engine.horsepower, c.engine.torque)
}

func main() {
	car := car{
		company: "honda",
		model: "cb",
		engine: struct{horsepower int; torque int}{
			horsepower: 200,
			torque: 400,
		},
	}
	result := car.printHpAndTorque()
	fmt.Println(result)
}