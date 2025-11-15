package main

import (
	"testing"
	"time"
)

// TestSwitch - Switch statements en Go
func TestSwitch(t *testing.T) {
	// Switch básico
	i := 2
	t.Log("Switch básico:")
	switch i {
	case 1:
		t.Error("Should not be 1")
	case 2:
		t.Log("i is 2")
	case 3:
		t.Error("Should not be 3")
	default:
		t.Error("Should not reach default")
	}

	// Switch con múltiples valores en case
	day := "Saturday"
	t.Log("Switch con múltiples valores:")
	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		t.Error("Should not be weekday")
	case "Saturday", "Sunday":
		t.Log("It's weekend!")
	default:
		t.Error("Unknown day")
	}

	// Switch sin expresión (como if-else)
	hour := 14
	t.Log("Switch sin expresión:")
	switch {
	case hour < 12:
		t.Error("Should not be morning")
	case hour < 17:
		t.Log("It's afternoon")
	default:
		t.Error("Should not be evening")
	}

	// Switch con inicialización
	t.Log("Switch con inicialización:")
	switch now := time.Now(); {
	case now.Hour() < 12:
		t.Log("Good morning!")
	case now.Hour() < 17:
		t.Log("Good afternoon!")
	default:
		t.Log("Good evening!")
	}

	t.Log("✓ Switch básico funciona correctamente")
}

// TestSwitchType - Type switch
func TestSwitchType(t *testing.T) {
	// Función que usa type switch
	whatAmI := func(i interface{}) string {
		switch i.(type) {
		case bool:
			return "I'm a bool"
		case int:
			return "I'm an int"
		case string:
			return "I'm a string"
		default:
			return "Don't know type"
		}
	}

	// Probar diferentes tipos
	errorFormat := "Expected '%s', got '%s'"

	result1 := whatAmI(true)
	expected1 := "I'm a bool"
	if result1 != expected1 {
		t.Errorf(errorFormat, expected1, result1)
	}
	t.Logf("whatAmI(true): %s", result1)

	result2 := whatAmI(1)
	expected2 := "I'm an int"
	if result2 != expected2 {
		t.Errorf(errorFormat, expected2, result2)
	}
	t.Logf("whatAmI(1): %s", result2)

	result3 := whatAmI("hey")
	expected3 := "I'm a string"
	if result3 != expected3 {
		t.Errorf(errorFormat, expected3, result3)
	}
	t.Logf("whatAmI(\"hey\"): %s", result3)

	t.Log("✓ Type switch funciona correctamente")
}

// TestSwitchFallthrough - Fallthrough en switch
func TestSwitchFallthrough(t *testing.T) {
	// Go no tiene fallthrough automático, pero se puede usar explícitamente
	results := []string{}

	grade := 'B'
	switch grade {
	case 'A':
		results = append(results, "Excellent!")
		fallthrough
	case 'B':
		results = append(results, "Good!")
		fallthrough
	case 'C':
		results = append(results, "Fair!")
		// No fallthrough aquí
	case 'D':
		results = append(results, "Poor!")
	default:
		results = append(results, "Invalid grade")
	}

	t.Logf("Grade B results: %v", results)

	// Verificar que se ejecutaron B y C debido al fallthrough
	expectedResults := []string{"Good!", "Fair!"}
	if len(results) != len(expectedResults) {
		t.Errorf("Expected %d results, got %d", len(expectedResults), len(results))
	}

	for i, expected := range expectedResults {
		if i >= len(results) || results[i] != expected {
			t.Errorf("Expected result[%d] = '%s', got '%s'", i, expected, results[i])
		}
	}

	t.Log("✓ Switch fallthrough funciona correctamente")
}

// TestSwitchWithFunctions - Switch con funciones
func TestSwitchWithFunctions(t *testing.T) {
	// Función que retorna valor para switch
	getOperation := func() string {
		return "add"
	}

	// Función que ejecuta operaciones
	calculate := func(a, b int, op string) int {
		switch op {
		case "add":
			return a + b
		case "subtract":
			return a - b
		case "multiply":
			return a * b
		case "divide":
			if b != 0 {
				return a / b
			}
			return 0
		default:
			return 0
		}
	}

	// Usar switch con función
	operation := getOperation()
	result := calculate(10, 5, operation)

	expectedResult := 15 // 10 + 5
	if result != expectedResult {
		t.Errorf("Expected %d, got %d", expectedResult, result)
	}
	t.Logf("calculate(10, 5, %s) = %d", operation, result)

	// Probar otras operaciones
	testCases := []struct {
		a, b     int
		op       string
		expected int
	}{
		{10, 3, "subtract", 7},
		{4, 5, "multiply", 20},
		{20, 4, "divide", 5},
		{10, 5, "unknown", 0},
	}

	for _, tc := range testCases {
		result := calculate(tc.a, tc.b, tc.op)
		if result != tc.expected {
			t.Errorf("calculate(%d, %d, %s): expected %d, got %d",
				tc.a, tc.b, tc.op, tc.expected, result)
		} else {
			t.Logf("calculate(%d, %d, %s) = %d ✓", tc.a, tc.b, tc.op, result)
		}
	}

	t.Log("✓ Switch con funciones funciona correctamente")
}
