package mathutil

// Min returns the smallest value in the slice
func Min(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}
	smallest := numbers[0]
	for _, number := range numbers[1:] {
		if number < smallest {
			smallest = number
		}
	}
	return smallest
}

// Max returns the largest value in the slice
func Max(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}
	largest := numbers[0]
	for _, number := range numbers[1:] {
		if number > largest {
			largest = number
		}
	}
	return largest
}
