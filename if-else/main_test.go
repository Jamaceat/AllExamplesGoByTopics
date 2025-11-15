package main

import (
	"testing"
)

// TestIfElse - Condicionales if-else en Go
func TestIfElse(t *testing.T) {
	// If básico
	if 7%2 == 0 {
		t.Error("7 should be odd")
	} else {
		t.Log("7 is odd")
	}

	// If sin else
	if 8%2 == 0 {
		t.Log("8 is even")
	} else {
		t.Error("8 should be even")
	}

	// If con inicialización de variable
	if num := 9; num < 0 {
		t.Logf("%d is negative", num)
	} else if num < 10 {
		t.Logf("%d has 1 digit", num)
	} else {
		t.Logf("%d has multiple digits", num)
	}

	// Variable del if no está disponible fuera
	// fmt.Println(num) // esto causaría error

	// If con múltiples condiciones
	x := 10
	y := 5

	if x > 5 && y > 3 {
		t.Log("Both conditions are true")
	} else {
		t.Error("Conditions should be true")
	}

	if x < 5 || y > 3 {
		t.Log("At least one condition is true")
	} else {
		t.Error("At least one condition should be true")
	}

	// If con negación
	flag := true
	if !flag {
		t.Error("Flag should be true")
	} else {
		t.Log("Flag is true")
	}

	t.Log("✓ If-else funcionan correctamente")
}

// TestIfWithFunctions - If con funciones
func TestIfWithFunctions(t *testing.T) {
	// Función que retorna bool
	isEven := func(n int) bool {
		return n%2 == 0
	}

	number := 4
	if isEven(number) {
		t.Logf("%d is even", number)
	} else {
		t.Errorf("%d should be even", number)
	}

	// If con función que retorna múltiples valores
	divide := func(a, b int) (int, bool) {
		if b == 0 {
			return 0, false
		}
		return a / b, true
	}

	if result, ok := divide(10, 2); ok {
		t.Logf("10/2 = %d", result)
		if result != 5 {
			t.Errorf("Expected 5, got %d", result)
		}
	} else {
		t.Error("Division should succeed")
	}

	if _, ok := divide(10, 0); !ok {
		t.Log("Division by zero handled correctly")
	} else {
		t.Error("Division by zero should fail")
	}

	t.Log("✓ If con funciones funciona correctamente")
}
