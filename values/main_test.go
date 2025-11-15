package main

import (
	"testing"
)

// TestValues - Valores básicos en Go
func TestValues(t *testing.T) {
	// Strings
	t.Log("=== Strings ===")
	str1 := "golang"
	str2 := "is"
	str3 := "awesome"

	concatenated := str1 + " " + str2 + " " + str3
	expected := "golang is awesome"
	if concatenated != expected {
		t.Errorf("Expected '%s', got '%s'", expected, concatenated)
	}
	t.Logf("String concatenation: %s", concatenated)

	// Integers
	t.Log("=== Integers ===")
	a := 5
	b := 10
	sum := a + b
	difference := b - a
	product := a * b
	quotient := b / a
	remainder := b % a

	t.Logf("a = %d, b = %d", a, b)
	t.Logf("sum: %d, difference: %d, product: %d", sum, difference, product)
	t.Logf("quotient: %d, remainder: %d", quotient, remainder)

	if sum != 15 {
		t.Errorf("Expected sum 15, got %d", sum)
	}

	// Floats
	t.Log("=== Floats ===")
	f1 := 7.0
	f2 := 3.0
	division := f1 / f2
	t.Logf("7.0 / 3.0 = %f", division)

	if division < 2.3 || division > 2.4 {
		t.Errorf("Division result unexpected: %f", division)
	}

	// Booleans
	t.Log("=== Booleans ===")
	isTrue := true
	isFalse := false
	andResult := isTrue && isFalse
	orResult := isTrue || isFalse
	notResult := !isTrue

	t.Logf("true && false = %t", andResult)
	t.Logf("true || false = %t", orResult)
	t.Logf("!true = %t", notResult)

	if andResult != false || orResult != true || notResult != false {
		t.Error("Boolean operations incorrect")
	}

	t.Log("✓ Valores básicos funcionan correctamente")
}
