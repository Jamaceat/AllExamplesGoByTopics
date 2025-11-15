package main

import (
	"reflect"
	"testing"
)

// TestSlices - Slices en Go
func TestSlices(t *testing.T) {
	// Slice vacío
	var s []string
	t.Logf("Slice vacío: %v, len=%d, cap=%d", s, len(s), cap(s))
	t.Log("Slice vacío inicializado correctamente")

	// Crear slice con make
	s = make([]string, 3)
	t.Logf("Slice con make(3): %v, len=%d, cap=%d", s, len(s), cap(s))

	// Asignar valores
	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	t.Logf("Después de asignar: %v", s)

	// Append
	s = append(s, "d")
	s = append(s, "e", "f")
	t.Logf("Después de append: %v, len=%d, cap=%d", s, len(s), cap(s))

	expectedLen := 6
	if len(s) != expectedLen {
		t.Errorf("Expected length %d, got %d", expectedLen, len(s))
	}

	// Slice literal
	t2 := []string{"g", "h", "i"}
	t.Logf("Slice literal: %v", t2)

	// Concatenar slices
	s = append(s, t2...)
	t.Logf("Después de concatenar: %v, len=%d", s, len(s))

	// Slicing
	l := s[2:5]
	t.Logf("s[2:5]: %v", l)

	expected := []string{"c", "d", "e"}
	if !reflect.DeepEqual(l, expected) {
		t.Errorf("Expected %v, got %v", expected, l)
	}

	l2 := s[:5]
	t.Logf("s[:5]: %v", l2)

	l3 := s[2:]
	t.Logf("s[2:]: %v", l3)

	// Copy slice
	c := make([]string, len(s))
	copy(c, s)
	t.Logf("Copia: %v", c)

	if !reflect.DeepEqual(c, s) {
		t.Error("La copia no es igual al slice original")
	}

	// Slice 2D
	twoD := make([][]int, 3)
	for i := 0; i < 3; i++ {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := 0; j < innerLen; j++ {
			twoD[i][j] = i + j
		}
	}
	t.Logf("Slice 2D: %v", twoD)

	t.Log("✓ Slices funcionan correctamente")
}
