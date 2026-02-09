package main

import "fmt"

type Engine struct {
	HorsePower int
	Type       string
}
type car struct {
	Brand   string
	Model   string
	Year    int
	Engine1 Engine
	Engine2 Engine
}

func main() {
	car1 := car{
		Brand: "Toyota",
		Model: "supra",
		Year:  2022,
		Engine1: Engine{
			HorsePower: 335,
			Type:       "petrol",
		},
		Engine2: Engine{
			HorsePower: 330,
			Type:       "diesel",
		},
	}
	car2 := car{
		Brand: "Tesla",
		Model: "Model S",
		Year:  2023,
		Engine1: Engine{
			HorsePower: 1020,
			Type:       "Electric",
		},
	}
	fmt.Println("car Brand:", car1.Brand)
	fmt.Println("Model:", car1.Model)
	fmt.Println("Year:", car1.Year)
	fmt.Println("Engine Power:", car1.Engine1.HorsePower)
	fmt.Println("Engine Type:", car1.Engine1.Type)
	fmt.Println("Engine Power:", car1.Engine2.HorsePower)
	fmt.Println("Engine Type:", car1.Engine2.Type)

	fmt.Println("-----")

	// 🔹 Print car2 details
	fmt.Println("Car Brand:", car2.Brand)
	fmt.Println("Model:", car2.Model)
	fmt.Println("Year:", car2.Year)
	fmt.Println("Engine Power:", car2.Engine1.HorsePower)
	fmt.Println("Engine Type:", car2.Engine2.Type)

}
