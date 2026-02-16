package mathutil

// Sum returns the total of all values in the slice
func Sum(numbers []float64) float64 {
	total := 0.0
	for _, number := range numbers {
		total += number
	}
	return total
}

// Average returns the arithmetic mean of the values in the slice
func Average(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}
	return Sum(numbers) / float64(len(numbers))
}
