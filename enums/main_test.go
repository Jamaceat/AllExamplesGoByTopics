package main

import (
	"testing"
)

// Color enum usando iota
type Color int

const (
	Red Color = iota
	Green
	Blue
	Yellow
	Purple
)

// String method para Color (implementa Stringer)
func (c Color) String() string {
	switch c {
	case Red:
		return "Red"
	case Green:
		return "Green"
	case Blue:
		return "Blue"
	case Yellow:
		return "Yellow"
	case Purple:
		return "Purple"
	default:
		return "Unknown"
	}
}

// IsWarm - Check if color is warm
func (c Color) IsWarm() bool {
	return c == Red || c == Yellow
}

// IsCool - Check if color is cool
func (c Color) IsCool() bool {
	return c == Blue || c == Green || c == Purple
}

// RGB - Get RGB values for color
func (c Color) RGB() (int, int, int) {
	switch c {
	case Red:
		return 255, 0, 0
	case Green:
		return 0, 255, 0
	case Blue:
		return 0, 0, 255
	case Yellow:
		return 255, 255, 0
	case Purple:
		return 128, 0, 128
	default:
		return 0, 0, 0
	}
}

// Priority enum con valores específicos
type Priority int

const (
	Low      Priority = 1
	Medium   Priority = 5
	High     Priority = 10
	Critical Priority = 20
)

// Status enum con string backing
type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

// TestBasicEnums - Enums básicos con iota
func TestBasicEnums(t *testing.T) {
	// Test valores con iota
	if Red != 0 {
		t.Errorf("Red should be 0, got %d", Red)
	}
	if Green != 1 {
		t.Errorf("Green should be 1, got %d", Green)
	}
	if Blue != 2 {
		t.Errorf("Blue should be 2, got %d", Blue)
	}

	t.Logf("Color values: Red=%d, Green=%d, Blue=%d", Red, Green, Blue)

	// Test String method
	if Red.String() != "Red" {
		t.Errorf("Red.String() should be 'Red', got '%s'", Red.String())
	}

	// Test en switch
	color := Green
	var colorName string
	switch color {
	case Red:
		colorName = "rojo"
	case Green:
		colorName = "verde"
	case Blue:
		colorName = "azul"
	default:
		colorName = "desconocido"
	}

	if colorName != "verde" {
		t.Errorf("Expected 'verde', got '%s'", colorName)
	}

	t.Logf("Color %s en español: %s", color.String(), colorName)
	t.Log("✓ Enums básicos funcionan correctamente")
}

// TestEnumValues - Enums con valores específicos
func TestEnumValues(t *testing.T) {
	// Test valores específicos
	if Low != 1 {
		t.Errorf("Low priority should be 1, got %d", Low)
	}
	if High != 10 {
		t.Errorf("High priority should be 10, got %d", High)
	}

	// Función que usa enum
	processTask := func(p Priority) string {
		switch p {
		case Low:
			return "process later"
		case Medium:
			return "process normal"
		case High:
			return "process soon"
		case Critical:
			return "process immediately"
		default:
			return "unknown priority"
		}
	}

	result := processTask(High)
	if result != "process soon" {
		t.Errorf("Expected 'process soon', got '%s'", result)
	}

	// Test comparaciones
	if High <= Medium {
		t.Error("High should be greater than Medium")
	}

	if Critical <= High {
		t.Log("Critical > High ✓")
	}

	t.Logf("Priorities: Low=%d, Medium=%d, High=%d, Critical=%d", Low, Medium, High, Critical)
	t.Log("✓ Enums con valores específicos funcionan correctamente")
}

// TestStringEnums - Enums con string backing
func TestStringEnums(t *testing.T) {
	// Test string enums
	status := StatusRunning
	if string(status) != "running" {
		t.Errorf("StatusRunning should be 'running', got '%s'", string(status))
	}

	// Función que valida status
	isValidStatus := func(s Status) bool {
		switch s {
		case StatusPending, StatusRunning, StatusCompleted, StatusFailed:
			return true
		default:
			return false
		}
	}

	if !isValidStatus(StatusCompleted) {
		t.Error("StatusCompleted should be valid")
	}

	invalidStatus := Status("invalid")
	if isValidStatus(invalidStatus) {
		t.Error("Invalid status should not be valid")
	}

	// Test conversión desde string
	fromString := Status("pending")
	if fromString != StatusPending {
		t.Errorf("String conversion failed: expected %s, got %s", StatusPending, fromString)
	}

	t.Logf("Status values: %s, %s, %s, %s", StatusPending, StatusRunning, StatusCompleted, StatusFailed)
	t.Log("✓ String enums funcionan correctamente")
}

// TestEnumMethods - Métodos en enums
func TestEnumMethods(t *testing.T) {
	// Test métodos
	if !Red.IsWarm() {
		t.Error("Red should be warm")
	}

	if !Blue.IsCool() {
		t.Error("Blue should be cool")
	}

	if Yellow.IsCool() {
		t.Error("Yellow should not be cool")
	}

	// Test RGB values
	r, g, b := Red.RGB()
	if r != 255 || g != 0 || b != 0 {
		t.Errorf("Red RGB should be (255,0,0), got (%d,%d,%d)", r, g, b)
	}

	t.Logf("Red RGB: (%d,%d,%d)", r, g, b)
	t.Logf("Red is warm: %t", Red.IsWarm())
	t.Logf("Blue is cool: %t", Blue.IsCool())

	t.Log("✓ Métodos en enums funcionan correctamente")
}

// TestEnumSlices - Enums en slices y maps
func TestEnumSlices(t *testing.T) {
	// Slice de colores
	palette := []Color{Red, Green, Blue}

	if len(palette) != 3 {
		t.Errorf("Palette should have 3 colors, got %d", len(palette))
	}

	// Iterar sobre enums
	for i, color := range palette {
		t.Logf("Palette[%d]: %s", i, color.String())
	}

	// Map con enum como key
	colorHex := map[Color]string{
		Red:    "#FF0000",
		Green:  "#00FF00",
		Blue:   "#0000FF",
		Yellow: "#FFFF00",
	}

	if colorHex[Red] != "#FF0000" {
		t.Errorf("Red hex should be '#FF0000', got '%s'", colorHex[Red])
	}

	// Verificar todos los colores
	for color, hex := range colorHex {
		t.Logf("%s hex: %s", color.String(), hex)
	}

	t.Log("✓ Enums en slices y maps funcionan correctamente")
}
