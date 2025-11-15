package main

import (
	"testing"
)

// TestArrays - Arrays en Go
func TestArrays(t *testing.T) {
	// Array con longitud fija
	var a [5]int
	t.Logf("Array vacío: %v", a)

	// Los arrays se inicializan con valores cero
	for i := 0; i < len(a); i++ {
		if a[i] != 0 {
			t.Errorf("Expected zero value at index %d, got %d", i, a[i])
		}
	}

	// Asignar valores
	a[4] = 100
	t.Logf("Después de asignar a[4] = 100: %v", a)

	if a[4] != 100 {
		t.Errorf("Expected 100 at index 4, got %d", a[4])
	}

	// Array con inicialización
	b := [5]int{1, 2, 3, 4, 5}
	t.Logf("Array inicializado: %v", b)

	expectedSum := 15
	actualSum := 0
	for i := 0; i < len(b); i++ {
		actualSum += b[i]
	}

	if actualSum != expectedSum {
		t.Errorf("Expected sum %d, got %d", expectedSum, actualSum)
	}

	// Longitud del array
	length := len(a)
	expectedLength := 5
	if length != expectedLength {
		t.Errorf("Expected length %d, got %d", expectedLength, length)
	}
	t.Logf("Longitud del array: %d", length)

	// Array bidimensional
	var twoD [2][3]int
	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			twoD[i][j] = i + j
		}
	}
	t.Logf("Array 2D: %v", twoD)

	// Verificar valores del array 2D
	if twoD[0][0] != 0 || twoD[1][2] != 3 {
		t.Error("Array 2D values are incorrect")
	}

	t.Log("✓ Arrays funcionan correctamente")
}
