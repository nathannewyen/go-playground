package main

import (
	"fmt"

	"github.com/nathannewyen/go-playground/mathutil"
	"github.com/nathannewyen/go-playground/stringutil"
)

func main() {
	// Demonstrate string utilities
	greeting := "hello world"
	fmt.Println("Original:", greeting)
	fmt.Println("Reversed:", stringutil.Reverse(greeting))
	fmt.Println("Capitalized:", stringutil.Capitalize(greeting))

	// Demonstrate math utilities
	numbers := []float64{10, 20, 30, 40, 50}
	fmt.Println("Numbers:", numbers)
	fmt.Println("Sum:", mathutil.Sum(numbers))
	fmt.Println("Average:", mathutil.Average(numbers))
	fmt.Println("Min:", mathutil.Min(numbers))
	fmt.Println("Max:", mathutil.Max(numbers))
}
