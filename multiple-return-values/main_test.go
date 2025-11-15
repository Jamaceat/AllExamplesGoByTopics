package main

import (
	"testing"
)

// TestMultipleReturnBasic - Retornos múltiples básicos
func TestMultipleReturnBasic(t *testing.T) {
	// Función que retorna múltiples valores
	divide := func(a, b int) (int, int, error) {
		if b == 0 {
			return 0, 0, &customError{"division by zero"}
		}
		quotient := a / b
		remainder := a % b
		return quotient, remainder, nil
	}

	// Test división normal
	q, r, err := divide(10, 3)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if q != 3 {
		t.Errorf("Quotient: got %d, want 3", q)
	}
	if r != 1 {
		t.Errorf("Remainder: got %d, want 1", r)
	}

	// Test división por cero
	q2, r2, err2 := divide(5, 0)
	if err2 == nil {
		t.Error("Expected error for division by zero")
	}
	if q2 != 0 || r2 != 0 {
		t.Errorf("Expected zero values on error, got q=%d, r=%d", q2, r2)
	}

	t.Logf("divide(10, 3) = %d, %d, %v", q, r, err)
	t.Logf("divide(5, 0) = %d, %d, %v", q2, r2, err2)
	t.Log("✓ Retornos múltiples básicos funcionan correctamente")
}

// Helper type para error personalizado
type customError struct {
	msg string
}

func (e *customError) Error() string {
	return e.msg
}

// TestNamedReturns - Retornos con nombre
func TestNamedReturns(t *testing.T) {
	// Función con retornos nombrados
	calculateStats := func(numbers []int) (sum, count int, average float64) {
		count = len(numbers)
		if count == 0 {
			return // retorna valores zero automáticamente
		}

		for _, num := range numbers {
			sum += num
		}
		average = float64(sum) / float64(count)
		return // retorna sum, count, average automáticamente
	}

	// Test con slice vacío
	sum1, count1, avg1 := calculateStats([]int{})
	if sum1 != 0 || count1 != 0 || avg1 != 0.0 {
		t.Errorf("Empty slice: got sum=%d, count=%d, avg=%f; want 0, 0, 0.0", sum1, count1, avg1)
	}

	// Test con números
	numbers := []int{1, 2, 3, 4, 5}
	sum2, count2, avg2 := calculateStats(numbers)
	expectedSum := 15
	expectedCount := 5
	expectedAvg := 3.0

	if sum2 != expectedSum {
		t.Errorf("Sum: got %d, want %d", sum2, expectedSum)
	}
	if count2 != expectedCount {
		t.Errorf("Count: got %d, want %d", count2, expectedCount)
	}
	if avg2 != expectedAvg {
		t.Errorf("Average: got %f, want %f", avg2, expectedAvg)
	}

	t.Logf("calculateStats(%v) = sum:%d, count:%d, avg:%.1f", numbers, sum2, count2, avg2)
	t.Log("✓ Retornos nombrados funcionan correctamente")
}

// TestIgnoringReturns - Ignorar valores de retorno
func TestIgnoringReturns(t *testing.T) {
	// Función que retorna múltiples valores
	getInfo := func() (string, int, bool) {
		return "golang", 42, true
	}

	// Ignorar algunos valores usando _
	name, _, _ := getInfo()
	if name != "golang" {
		t.Errorf("Name: got %q, want %q", name, "golang")
	}

	// Ignorar primeros valores
	_, number, _ := getInfo()
	if number != 42 {
		t.Errorf("Number: got %d, want 42", number)
	}

	// Ignorar valores intermedios
	name2, _, flag := getInfo()
	if name2 != "golang" {
		t.Errorf("Name2: got %q, want %q", name2, "golang")
	}
	if !flag {
		t.Errorf("Flag: got %t, want true", flag)
	}

	// Ignorar todos excepto uno
	_, _, flag2 := getInfo()
	if !flag2 {
		t.Errorf("Flag2: got %t, want true", flag2)
	}

	t.Logf("Selective returns: name=%q, number=%d, flag=%t", name2, number, flag2)
	t.Log("✓ Ignorar valores de retorno funciona correctamente")
}

// TestErrorHandlingPattern - Patrón de manejo de errores
func TestErrorHandlingPattern(t *testing.T) {
	// Función que puede fallar
	safeDivide := func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, &customError{"cannot divide by zero"}
		}
		return a / b, nil
	}

	// Test caso exitoso
	result1, err1 := safeDivide(10.0, 2.0)
	if err1 != nil {
		t.Errorf("Unexpected error: %v", err1)
	}
	expected1 := 5.0
	if result1 != expected1 {
		t.Errorf("Result1: got %f, want %f", result1, expected1)
	}

	// Test caso de error
	result2, err2 := safeDivide(10.0, 0.0)
	if err2 == nil {
		t.Error("Expected error for division by zero")
	}
	if result2 != 0.0 {
		t.Errorf("Expected zero result on error, got %f", result2)
	}

	t.Logf("safeDivide(10.0, 2.0) = %f, %v", result1, err1)
	t.Logf("safeDivide(10.0, 0.0) = %f, %v", result2, err2)
	t.Log("✓ Patrón de manejo de errores funciona correctamente")
}

// TestSwapValues - Intercambio de valores
func TestSwapValues(t *testing.T) {
	// Función swap usando retornos múltiples
	swap := func(a, b int) (int, int) {
		return b, a
	}

	// Test intercambio
	x, y := 10, 20
	x, y = swap(x, y)

	if x != 20 {
		t.Errorf("After swap x: got %d, want 20", x)
	}
	if y != 10 {
		t.Errorf("After swap y: got %d, want 10", y)
	}

	// Función swap para strings
	swapStrings := func(a, b string) (string, string) {
		return b, a
	}

	s1, s2 := "hello", "world"
	s1, s2 = swapStrings(s1, s2)

	if s1 != "world" {
		t.Errorf("After swap s1: got %q, want %q", s1, "world")
	}
	if s2 != "hello" {
		t.Errorf("After swap s2: got %q, want %q", s2, "hello")
	}

	t.Logf("Swapped integers: x=%d, y=%d", x, y)
	t.Logf("Swapped strings: s1=%q, s2=%q", s1, s2)
	t.Log("✓ Intercambio de valores funciona correctamente")
}

// TestMinMax - Función que retorna mínimo y máximo
func TestMinMax(t *testing.T) {
	// Función que encuentra min y max en un slice
	minMax := func(numbers []int) (min, max int, err error) {
		if len(numbers) == 0 {
			return 0, 0, &customError{"empty slice"}
		}

		min = numbers[0]
		max = numbers[0]

		for _, num := range numbers[1:] {
			if num < min {
				min = num
			}
			if num > max {
				max = num
			}
		}

		return min, max, nil
	}

	// Test con slice vacío
	_, _, err1 := minMax([]int{})
	if err1 == nil {
		t.Error("Expected error for empty slice")
	}

	// Test con un elemento
	min2, max2, err2 := minMax([]int{42})
	if err2 != nil {
		t.Errorf("Unexpected error: %v", err2)
	}
	if min2 != 42 || max2 != 42 {
		t.Errorf("Single element: got min=%d, max=%d; want 42, 42", min2, max2)
	}

	// Test con múltiples elementos
	numbers := []int{3, 7, 1, 9, 2, 8}
	min3, max3, err3 := minMax(numbers)
	if err3 != nil {
		t.Errorf("Unexpected error: %v", err3)
	}
	if min3 != 1 {
		t.Errorf("Min: got %d, want 1", min3)
	}
	if max3 != 9 {
		t.Errorf("Max: got %d, want 9", max3)
	}

	t.Logf("minMax(%v) = min:%d, max:%d", numbers, min3, max3)
	t.Log("✓ Función min/max funciona correctamente")
}

// TestParseValue - Parsing con validación
func TestParseValue(t *testing.T) {
	// Función que parsea y valida un valor
	parsePositiveInt := func(s string) (value int, valid bool) {
		// Implementación simple de parsing sin strconv
		if s == "" {
			return 0, false
		}

		value = 0
		for _, char := range s {
			if char < '0' || char > '9' {
				return 0, false
			}
			value = value*10 + int(char-'0')
		}

		return value, value > 0
	}

	tests := []struct {
		input       string
		expectedVal int
		expectedOk  bool
	}{
		{"123", 123, true},
		{"0", 0, false},   // not positive
		{"", 0, false},    // empty
		{"abc", 0, false}, // not numeric
		{"12a", 0, false}, // mixed
		{"456", 456, true},
	}

	for _, test := range tests {
		val, ok := parsePositiveInt(test.input)
		if val != test.expectedVal {
			t.Errorf("parsePositiveInt(%q) value: got %d, want %d", test.input, val, test.expectedVal)
		}
		if ok != test.expectedOk {
			t.Errorf("parsePositiveInt(%q) valid: got %t, want %t", test.input, ok, test.expectedOk)
		}

		t.Logf("parsePositiveInt(%q) = %d, %t", test.input, val, ok)
	}

	t.Log("✓ Parsing con validación funciona correctamente")
}

// TestCoordinates - Trabajar con coordenadas
func TestCoordinates(t *testing.T) {
	// Función que calcula distancia y ángulo entre dos puntos
	calculateVector := func(x1, y1, x2, y2 float64) (distance, angle float64) {
		dx := x2 - x1
		dy := y2 - y1

		// Distancia euclidiana simplificada (sin sqrt para simplicidad)
		distance = dx*dx + dy*dy

		// Ángulo simplificado (solo signos para cuadrante)
		if dx >= 0 && dy >= 0 {
			angle = 1 // primer cuadrante
		} else if dx < 0 && dy >= 0 {
			angle = 2 // segundo cuadrante
		} else if dx < 0 && dy < 0 {
			angle = 3 // tercer cuadrante
		} else {
			angle = 4 // cuarto cuadrante
		}

		return distance, angle
	}

	tests := []struct {
		x1, y1, x2, y2 float64
		expectedQuad   float64
	}{
		{0, 0, 1, 1, 1},   // primer cuadrante
		{0, 0, -1, 1, 2},  // segundo cuadrante
		{0, 0, -1, -1, 3}, // tercer cuadrante
		{0, 0, 1, -1, 4},  // cuarto cuadrante
	}

	for _, test := range tests {
		dist, quad := calculateVector(test.x1, test.y1, test.x2, test.y2)

		if quad != test.expectedQuad {
			t.Errorf("Quadrant for (%g,%g)->(%g,%g): got %g, want %g",
				test.x1, test.y1, test.x2, test.y2, quad, test.expectedQuad)
		}

		t.Logf("Vector (%g,%g)->(%g,%g): distance²=%g, quadrant=%g",
			test.x1, test.y1, test.x2, test.y2, dist, quad)
	}

	t.Log("✓ Cálculos de coordenadas funcionan correctamente")
}

// TestMultipleAssignment - Asignación múltiple
func TestMultipleAssignment(t *testing.T) {
	// Función que retorna 3 valores
	getValues := func() (int, string, bool) {
		return 42, "hello", true
	}

	// Asignación múltiple
	a, b, c := getValues()

	if a != 42 {
		t.Errorf("a: got %d, want 42", a)
	}
	if b != "hello" {
		t.Errorf("b: got %q, want %q", b, "hello")
	}
	if c != true {
		t.Errorf("c: got %t, want true", c)
	}

	// Reasignación múltiple
	a, b, c = 100, "world", false

	if a != 100 {
		t.Errorf("After reassignment a: got %d, want 100", a)
	}
	if b != "world" {
		t.Errorf("After reassignment b: got %q, want %q", b, "world")
	}
	if c != false {
		t.Errorf("After reassignment c: got %t, want false", c)
	}

	t.Logf("Initial assignment: a=%d, b=%q, c=%t", 42, "hello", true)
	t.Logf("After reassignment: a=%d, b=%q, c=%t", a, b, c)
	t.Log("✓ Asignación múltiple funciona correctamente")
}
