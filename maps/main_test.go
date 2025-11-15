package main

import (
	"testing"
)

// TestMaps - Maps en Go
func TestMaps(t *testing.T) {
	// Crear map con make
	m := make(map[string]int)
	t.Logf("Map vacío: %v, len=%d", m, len(m))

	// Asignar valores
	m["k1"] = 7
	m["k2"] = 13
	t.Logf("Después de asignar: %v", m)

	// Obtener valores
	v1 := m["k1"]
	if v1 != 7 {
		t.Errorf("Expected 7, got %d", v1)
	}
	t.Logf("k1: %d", v1)

	// Verificar longitud
	expectedLen := 2
	if len(m) != expectedLen {
		t.Errorf("Expected length %d, got %d", expectedLen, len(m))
	}

	// Eliminar elemento
	delete(m, "k2")
	t.Logf("Después de delete k2: %v", m)

	if len(m) != 1 {
		t.Error("Expected length 1 after delete")
	}

	// Verificar existencia de clave
	_, ok := m["k2"]
	if ok {
		t.Error("k2 should not exist after delete")
	}
	t.Logf("k2 exists: %t", ok)

	_, ok2 := m["k1"]
	if !ok2 {
		t.Error("k1 should exist")
	}
	t.Logf("k1 exists: %t", ok2)

	// Map literal
	n := map[string]int{"foo": 1, "bar": 2}
	t.Logf("Map literal: %v", n)

	// Verificar valores del map literal
	if n["foo"] != 1 || n["bar"] != 2 {
		t.Error("Map literal values are incorrect")
	}

	// Iterar sobre map
	t.Log("Iterando sobre map:")
	for k, v := range n {
		t.Logf("  %s: %d", k, v)
	}

	// Map con valores más complejos
	users := map[string]map[string]string{
		"user1": {
			"name": "Alice",
			"age":  "30",
		},
		"user2": {
			"name": "Bob",
			"age":  "25",
		},
	}
	t.Logf("Map anidado: %v", users)

	// Verificar acceso anidado
	if users["user1"]["name"] != "Alice" {
		t.Error("Nested map access failed")
	}

	t.Log("✓ Maps funcionan correctamente")
}
