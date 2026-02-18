package converter

import (
	"math"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		celsius    float64
		fahrenheit float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
	}

	for _, testCase := range tests {
		result := CelsiusToFahrenheit(testCase.celsius)
		if math.Abs(result-testCase.fahrenheit) > 0.01 {
			t.Errorf("CelsiusToFahrenheit(%f) = %f, expected %f", testCase.celsius, result, testCase.fahrenheit)
		}
	}
}

func TestFahrenheitToCelsius(t *testing.T) {
	result := FahrenheitToCelsius(212)
	if math.Abs(result-100) > 0.01 {
		t.Errorf("FahrenheitToCelsius(212) = %f, expected 100", result)
	}
}
