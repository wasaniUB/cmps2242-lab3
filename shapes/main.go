package main

import (
	"fmt"
)

func main() {
	rect := Rectangle{Width: 4, Height: 5}
	circ := Circle{Radius: 3}
	tri := Triangle{Base: 4, Height: 5}

	fmt.Printf("Rectangle Area: %.2f\n", rect.Area())
	fmt.Printf("Circle Area: %.2f\n", circ.Area())
	fmt.Printf("Triangle Area: %.2f\n", tri.Area())

	fmt.Printf("Rectangle Perimeter: %.2f\n", rect.Perimeter())
	fmt.Printf("Circle Perimeter: %.2f\n", circ.Perimeter())
	fmt.Printf("Triangle Perimeter: %.2f\n", tri.Perimeter())

	rect.Scale(2)
	circ.Scale(2)
	tri.Scale(2)

	fmt.Printf("Scaled Rectangle Area: %.2f\n", rect.Area())
	fmt.Printf("Scaled Circle Area: %.2f\n", circ.Area())
	fmt.Printf("Scaled Triangle Area: %.2f\n", tri.Area())
}
