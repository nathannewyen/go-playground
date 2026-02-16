package mathutil

import "testing"

func TestSum(t *testing.T) {
	result := Sum([]float64{1, 2, 3, 4, 5})
	if result != 15 {
		t.Errorf("Sum([1,2,3,4,5]) = %f, expected 15", result)
	}
}

func TestAverage(t *testing.T) {
	result := Average([]float64{10, 20, 30})
	if result != 20 {
		t.Errorf("Average([10,20,30]) = %f, expected 20", result)
	}
}

func TestAverageEmpty(t *testing.T) {
	result := Average([]float64{})
	if result != 0 {
		t.Errorf("Average([]) = %f, expected 0", result)
	}
}
