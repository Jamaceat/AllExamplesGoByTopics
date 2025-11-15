package main

import (
	"math"
	"testing"
)

// Constants globales
const globalString = "Go Programming"
const globalNumber = 42

// Bloque de constantes
const (
	statusActive   = "active"
	statusInactive = "inactive"
	maxRetries     = 3
)

// TestConstants - Constantes en Go
func TestConstants(t *testing.T) {
	// Constante local
	const localConstant = "local value"
	t.Logf("Local constant: %s", localConstant)

	// Usar constantes globales
	t.Logf("Global string: %s", globalString)
	t.Logf("Global number: %d", globalNumber)

	// Verificar valores
	if globalString != "Go Programming" {
		t.Errorf("Expected 'Go Programming', got '%s'", globalString)
	}
	if globalNumber != 42 {
		t.Errorf("Expected 42, got %d", globalNumber)
	}

	// Constantes del bloque
	t.Logf("Status active: %s", statusActive)
	t.Logf("Status inactive: %s", statusInactive)
	t.Logf("Max retries: %d", maxRetries)

	// Constante numérica (puede ser usada como diferentes tipos)
	const n = 500000000
	const d = 3e20 / n
	t.Logf("Large number: %d", n)
	t.Logf("Division result: %g", d)

	// Verificar que n puede usarse como int64
	var bigInt int64 = n
	if bigInt != 500000000 {
		t.Errorf("Expected 500000000, got %d", bigInt)
	}

	// Constante matemática
	const pi = 3.14159
	area := pi * 5 * 5 // área de círculo con radio 5
	t.Logf("Circle area (r=5): %f", area)

	expectedArea := pi * 25
	if math.Abs(area-expectedArea) > 0.001 {
		t.Errorf("Area calculation incorrect: expected %f, got %f", expectedArea, area)
	}

	t.Log("✓ Constantes funcionan correctamente")
}

// TestIota - Enumeraciones con iota
func TestIota(t *testing.T) {
	// Enum simple con iota
	const (
		Sunday = iota
		Monday
		Tuesday
		Wednesday
		Thursday
		Friday
		Saturday
	)

	t.Log("=== Days of week (iota) ===")
	t.Logf("Sunday: %d", Sunday)
	t.Logf("Monday: %d", Monday)
	t.Logf("Saturday: %d", Saturday)

	// Verificar valores
	if Sunday != 0 || Monday != 1 || Saturday != 6 {
		t.Error("Iota enumeration values incorrect")
	}

	// Enum con valores específicos
	const (
		_  = iota // skip 0
		KB = 1 << (10 * iota)
		MB
		GB
		TB
	)

	t.Log("=== File sizes (iota with bit shifting) ===")
	t.Logf("KB: %d", KB)
	t.Logf("MB: %d", MB)
	t.Logf("GB: %d", GB)
	t.Logf("TB: %d", TB)

	// Verificar potencias de 2
	expectedKB := 1024
	expectedMB := 1024 * 1024
	expectedGB := 1024 * 1024 * 1024

	if KB != expectedKB {
		t.Errorf("KB: expected %d, got %d", expectedKB, KB)
	}
	if MB != expectedMB {
		t.Errorf("MB: expected %d, got %d", expectedMB, MB)
	}
	if GB != expectedGB {
		t.Errorf("GB: expected %d, got %d", expectedGB, GB)
	}

	// Enum con strings
	type Color int
	const (
		Red Color = iota
		Green
		Blue
	)

	colorNames := map[Color]string{
		Red:   "Red",
		Green: "Green",
		Blue:  "Blue",
	}

	t.Log("=== Colors (typed iota) ===")
	for color, name := range colorNames {
		t.Logf("Color %d: %s", int(color), name)
	}

	if Red != 0 || Green != 1 || Blue != 2 {
		t.Error("Color enum values incorrect")
	}

	t.Log("✓ Iota funcionan correctamente")
}
