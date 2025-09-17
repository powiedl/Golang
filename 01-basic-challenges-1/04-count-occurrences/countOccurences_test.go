package main

import (
	"testing"
)

// TestCountOccurrences testet die Funktion mit den spezifischen Testfällen aus dem JEST-Beispiel.
func TestCountOccurrences(t *testing.T) {
	// Testfall 1: "hello" und "l"
	t.Run("count 'l' in 'hello'", func(t *testing.T) {
		input := "hello"
		char := 'l'
		expected := 2
		result := countOccurrences(input, char)
		if result != expected {
			t.Errorf("Für '%s' und '%c' erwartet: %d, erhalten: %d", input, char, expected, result)
		}
	})

	// Testfall 2: "programming" und "m"
	t.Run("count 'm' in 'programming'", func(t *testing.T) {
		input := "programming"
		char := 'm'
		expected := 2
		result := countOccurrences(input, char)
		if result != expected {
			t.Errorf("Für '%s' und '%c' erwartet: %d, erhalten: %d", input, char, expected, result)
		}
	})

	// Testfall 3: "banana" und "a"
	t.Run("count 'a' in 'banana'", func(t *testing.T) {
		input := "banana"
		char := 'a'
		expected := 3
		result := countOccurrences(input, char)
		if result != expected {
			t.Errorf("Für '%s' und '%c' erwartet: %d, erhalten: %d", input, char, expected, result)
		}
	})
}