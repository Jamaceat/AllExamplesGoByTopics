package main

import (
	"testing"
)

// TestPanicBasic - Panic básico
func TestPanicBasic(t *testing.T) {
	// Test con recover
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Logf("Recuperado del panic: %v", r)
			}
		}()

		panic("¡Algo salió mal!")
		t.Error("Esta línea no debería ejecutarse")
	}()

	t.Log("✓ Panic básico y recover funcionan correctamente")
}

// TestPanicWithTypes - Panic con diferentes tipos
func TestPanicWithTypes(t *testing.T) {
	testCases := []interface{}{
		"string panic",
		42,
		[]int{1, 2, 3},
		struct{ msg string }{"struct panic"},
	}

	for i, panicValue := range testCases {
		func() {
			defer func() {
				if r := recover(); r != nil {
					if r != panicValue {
						t.Errorf("Caso %d: valor de panic incorrecto", i)
					}
					t.Logf("Caso %d: recuperado %v ✓", i, r)
				}
			}()

			panic(panicValue)
		}()
	}

	t.Log("✓ Panic con diferentes tipos funciona correctamente")
}

// TestPanicInFunction - Panic en funciones
func TestPanicInFunction(t *testing.T) {
	riskyFunction := func(shouldPanic bool) (result string) {
		defer func() {
			if r := recover(); r != nil {
				result = "recovered from: " + r.(string)
			}
		}()

		if shouldPanic {
			panic("función falló")
		}
		return "éxito"
	}

	// Test caso normal
	result := riskyFunction(false)
	if result != "éxito" {
		t.Errorf("Resultado incorrecto: esperado 'éxito', obtenido '%s'", result)
	}

	// Test caso con panic
	result = riskyFunction(true)
	expected := "recovered from: función falló"
	if result != expected {
		t.Errorf("Recovery incorrecto: esperado '%s', obtenido '%s'", expected, result)
	}

	t.Logf("Resultado normal: %s", result)
	t.Log("✓ Panic en funciones funciona correctamente")
}
