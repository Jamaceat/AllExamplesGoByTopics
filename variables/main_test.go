package main

import (
	"testing"
)

// TestVariables - Variables en Go
func TestVariables(t *testing.T) {
	// Declaración explícita con var
	var a = "initial"
	t.Logf("var a = %s", a)

	// Múltiples variables
	var b, c int = 1, 2
	t.Logf("var b, c int = %d, %d", b, c)

	// Valor cero
	var d int
	t.Logf("var d int = %d (zero value)", d)
	if d != 0 {
		t.Errorf("Expected zero value 0, got %d", d)
	}

	// Declaración corta
	f := "apple"
	t.Logf("f := %s", f)

	// Múltiples con declaración corta
	x, y := 10, 20
	t.Logf("x, y := %d, %d", x, y)

	// Reasignación
	a = "modified"
	t.Logf("a modified to: %s", a)

	// Diferentes tipos
	var (
		name     = "Go"
		age      = 13
		isActive = true
	)
	t.Logf("name: %s, age: %d, isActive: %t", name, age, isActive)

	// Verificaciones
	if name != "Go" {
		t.Errorf("Expected name 'Go', got '%s'", name)
	}
	if age != 13 {
		t.Errorf("Expected age 13, got %d", age)
	}
	if !isActive {
		t.Error("Expected isActive to be true")
	}

	t.Log("✓ Variables funcionan correctamente")
}
