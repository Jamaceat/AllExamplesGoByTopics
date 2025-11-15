package main

import (
	"testing"
)

// Función variádica que suma números
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

// Función variádica que encuentra el máximo
func max(nums ...int) int {
	if len(nums) == 0 {
		return 0
	}
	maximum := nums[0]
	for _, num := range nums {
		if num > maximum {
			maximum = num
		}
	}
	return maximum
}

// Función con parámetros normales y variádicos
func greet(greeting string, names ...string) string {
	result := greeting
	for _, name := range names {
		result += " " + name
	}
	return result
}

// TestVariadicFunctions - Funciones variádicas
func TestVariadicFunctions(t *testing.T) {
	// Llamar sin argumentos
	result1 := sum()
	if result1 != 0 {
		t.Errorf("sum() should return 0, got %d", result1)
	}
	t.Logf("sum() = %d", result1)

	// Llamar con un argumento
	result2 := sum(5)
	if result2 != 5 {
		t.Errorf("sum(5) should return 5, got %d", result2)
	}
	t.Logf("sum(5) = %d", result2)

	// Llamar con múltiples argumentos
	result3 := sum(1, 2, 3, 4, 5)
	expected3 := 15
	if result3 != expected3 {
		t.Errorf("sum(1,2,3,4,5) should return %d, got %d", expected3, result3)
	}
	t.Logf("sum(1,2,3,4,5) = %d", result3)

	// Usar slice con spread operator
	numbers := []int{10, 20, 30}
	result4 := sum(numbers...)
	expected4 := 60
	if result4 != expected4 {
		t.Errorf("sum(slice...) should return %d, got %d", expected4, result4)
	}
	t.Logf("sum(%v...) = %d", numbers, result4)

	t.Log("✓ Función sum variádica funciona correctamente")
}

// TestVariadicMax - Función variádica max
func TestVariadicMax(t *testing.T) {
	// Sin argumentos
	result1 := max()
	if result1 != 0 {
		t.Errorf("max() should return 0, got %d", result1)
	}
	t.Logf("max() = %d", result1)

	// Con argumentos
	result2 := max(3, 1, 4, 1, 5, 9, 2, 6)
	expected2 := 9
	if result2 != expected2 {
		t.Errorf("max should return %d, got %d", expected2, result2)
	}
	t.Logf("max(3,1,4,1,5,9,2,6) = %d", result2)

	// Con números negativos
	result3 := max(-5, -1, -10, -3)
	expected3 := -1
	if result3 != expected3 {
		t.Errorf("max of negatives should return %d, got %d", expected3, result3)
	}
	t.Logf("max(-5,-1,-10,-3) = %d", result3)

	t.Log("✓ Función max variádica funciona correctamente")
}

// TestVariadicMixed - Función con parámetros mixtos
func TestVariadicMixed(t *testing.T) {
	// Con un nombre
	result1 := greet("Hello", "Alice")
	expected1 := "Hello Alice"
	if result1 != expected1 {
		t.Errorf("Expected '%s', got '%s'", expected1, result1)
	}
	t.Logf("greet('Hello', 'Alice') = '%s'", result1)

	// Con múltiples nombres
	result2 := greet("Hi", "Bob", "Charlie", "Diana")
	expected2 := "Hi Bob Charlie Diana"
	if result2 != expected2 {
		t.Errorf("Expected '%s', got '%s'", expected2, result2)
	}
	t.Logf("greet('Hi', 'Bob', 'Charlie', 'Diana') = '%s'", result2)

	// Sin nombres adicionales
	result3 := greet("Welcome")
	expected3 := "Welcome"
	if result3 != expected3 {
		t.Errorf("Expected '%s', got '%s'", expected3, result3)
	}
	t.Logf("greet('Welcome') = '%s'", result3)

	// Con slice de nombres
	names := []string{"Eve", "Frank", "Grace"}
	result4 := greet("Good morning", names...)
	expected4 := "Good morning Eve Frank Grace"
	if result4 != expected4 {
		t.Errorf("Expected '%s', got '%s'", expected4, result4)
	}
	t.Logf("greet('Good morning', %v...) = '%s'", names, result4)

	t.Log("✓ Función greet con parámetros mixtos funciona correctamente")
}

// Función variádica que acepta diferentes tipos usando interface{}
func describe(items ...interface{}) []string {
	var descriptions []string
	for _, item := range items {
		switch v := item.(type) {
		case int:
			descriptions = append(descriptions, "integer")
		case string:
			descriptions = append(descriptions, "string")
		case bool:
			descriptions = append(descriptions, "boolean")
		case float64:
			descriptions = append(descriptions, "float")
		default:
			_ = v // avoid unused variable error
			descriptions = append(descriptions, "unknown")
		}
	}
	return descriptions
}

// TestVariadicInterface - Función variádica con interface{}
func TestVariadicInterface(t *testing.T) {
	results := describe(42, "hello", true, 3.14, []int{1, 2, 3})

	expected := []string{"integer", "string", "boolean", "float", "unknown"}

	if len(results) != len(expected) {
		t.Errorf("Expected %d results, got %d", len(expected), len(results))
	}

	for i, exp := range expected {
		if i >= len(results) || results[i] != exp {
			t.Errorf("Result[%d]: expected '%s', got '%s'", i, exp, results[i])
		}
	}

	t.Logf("describe(42, 'hello', true, 3.14, []int{1,2,3}) = %v", results)
	t.Log("✓ Función variádica con interface{} funciona correctamente")
}

// TestVariadicEdgeCases - Casos especiales
func TestVariadicEdgeCases(t *testing.T) {
	// Slice vacío
	emptySlice := []int{}
	result1 := sum(emptySlice...)
	if result1 != 0 {
		t.Errorf("sum of empty slice should be 0, got %d", result1)
	}
	t.Logf("sum(emptySlice...) = %d", result1)

	// Slice con un elemento
	singleSlice := []int{99}
	result2 := sum(singleSlice...)
	if result2 != 99 {
		t.Errorf("sum of single element should be 99, got %d", result2)
	}
	t.Logf("sum([]int{99}...) = %d", result2)

	// Combinar argumentos normales con slice
	// Esto NO es válido: sum(1, 2, slice...)
	// Debe ser: sum(append([]int{1, 2}, slice...)...)
	prefix := []int{1, 2}
	suffix := []int{3, 4, 5}
	combined := append(prefix, suffix...)
	result3 := sum(combined...)
	expected3 := 15 // 1+2+3+4+5
	if result3 != expected3 {
		t.Errorf("Combined sum should be %d, got %d", expected3, result3)
	}
	t.Logf("sum of combined slices = %d", result3)

	t.Log("✓ Casos especiales de funciones variádicas funcionan correctamente")
}
