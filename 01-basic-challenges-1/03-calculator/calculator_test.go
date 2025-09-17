package main

import (
	"math"
	"testing"
)

// Test der arithmetischen Operationen der Rechnerfunktion.
func TestCalculator(t *testing.T) {
	num1 := 5.0
	num2 := 7.0

	// Addition
	t.Run("Addition", func(t *testing.T) {
		result, _ := calculator(num1, num2, "+")
		expected := 12.0
		if result != expected {
			t.Errorf("Addition failed: expected %v, got %v", expected, result)
		}
	})

	// Subtraktion
	t.Run("Subtraction", func(t *testing.T) {
		result, _ := calculator(num1, num2, "-")
		expected := -2.0
		if result != expected {
			t.Errorf("Subtraction failed: expected %v, got %v", expected, result)
		}
	})

	// Multiplikation
	t.Run("Multiplication", func(t *testing.T) {
		result, _ := calculator(num1, num2, "*")
		expected := 35.0
		if result != expected {
			t.Errorf("Multiplication failed: expected %v, got %v", expected, result)
		}
	})

	// Division
	t.Run("Division", func(t *testing.T) {
		result, _ := calculator(num1, num2, "/")
		expected := 0.7142857142857143
		if math.Abs(result-expected) > 0.0001 {
			t.Errorf("Division failed: expected %v, got %v", expected, result)
		}
	})

	// Division durch Null
	t.Run("Division by Zero", func(t *testing.T) {
		result, _ := calculator(num1, 0, "/")
		if !math.IsInf(result, 1) {
			t.Errorf("Division by zero failed: expected Infinity, got %v", result)
		}
	})

	// Ungültiger Operator
	t.Run("Invalid Operator", func(t *testing.T) {
		_, err := calculator(num1, num2, "_")
		if err == nil {
			t.Errorf("Expected an error for an invalid operator, but got none")
		}
	})
}