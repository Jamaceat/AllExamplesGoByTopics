package main

import (
	"testing"
)

// TestFunctions - Funciones en Go
func TestFunctions(t *testing.T) {
	// Función básica
	add := func(a, b int) int {
		return a + b
	}

	result := add(3, 5)
	expected := 8
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
	t.Logf("add(3, 5) = %d", result)

	// Función con múltiples parámetros del mismo tipo
	multiply := func(x, y, z int) int {
		return x * y * z
	}

	result2 := multiply(2, 3, 4)
	expected2 := 24
	if result2 != expected2 {
		t.Errorf("Expected %d, got %d", expected2, result2)
	}
	t.Logf("multiply(2, 3, 4) = %d", result2)

	t.Log("✓ Funciones básicas funcionan correctamente")
}

// TestMultipleReturnValues - Múltiples valores de retorno
func TestMultipleReturnValues(t *testing.T) {
	// Función que retorna múltiples valores
	divmod := func(a, b int) (int, int) {
		return a / b, a % b
	}

	quotient, remainder := divmod(13, 3)
	expectedQuotient := 4
	expectedRemainder := 1

	if quotient != expectedQuotient {
		t.Errorf("Expected quotient %d, got %d", expectedQuotient, quotient)
	}
	if remainder != expectedRemainder {
		t.Errorf("Expected remainder %d, got %d", expectedRemainder, remainder)
	}
	t.Logf("divmod(13, 3) = %d, %d", quotient, remainder)

	// Usar solo uno de los valores de retorno
	q, _ := divmod(15, 4)
	expectedQ := 3
	if q != expectedQ {
		t.Errorf("Expected %d, got %d", expectedQ, q)
	}
	t.Logf("divmod(15, 4) quotient only = %d", q)

	t.Log("✓ Múltiples valores de retorno funcionan correctamente")
}

// TestVariadicFunctions - Funciones variádicas
func TestVariadicFunctions(t *testing.T) {
	// Función variádica
	sum := func(nums ...int) int {
		total := 0
		for _, num := range nums {
			total += num
		}
		return total
	}

	// Llamar con diferentes cantidades de argumentos
	result1 := sum()
	if result1 != 0 {
		t.Errorf("Expected 0, got %d", result1)
	}
	t.Logf("sum() = %d", result1)

	result2 := sum(1, 2, 3)
	expected2 := 6
	if result2 != expected2 {
		t.Errorf("Expected %d, got %d", expected2, result2)
	}
	t.Logf("sum(1, 2, 3) = %d", result2)

	// Pasar slice con ...
	numbers := []int{1, 2, 3, 4, 5}
	result3 := sum(numbers...)
	expected3 := 15
	if result3 != expected3 {
		t.Errorf("Expected %d, got %d", expected3, result3)
	}
	t.Logf("sum(slice...) = %d", result3)

	t.Log("✓ Funciones variádicas funcionan correctamente")
}

// TestClosures - Closures
func TestClosures(t *testing.T) {
	// Closure que captura variable externa
	counter := 0
	increment := func() int {
		counter++
		return counter
	}

	// Llamar múltiples veces
	result1 := increment()
	if result1 != 1 {
		t.Errorf("Expected 1, got %d", result1)
	}

	result2 := increment()
	if result2 != 2 {
		t.Errorf("Expected 2, got %d", result2)
	}

	t.Logf("First increment: %d", result1)
	t.Logf("Second increment: %d", result2)

	// Factory de closures
	makeCounter := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}

	counter1 := makeCounter()
	counter2 := makeCounter()

	// Cada counter mantiene su propio estado
	c1First := counter1()
	c1Second := counter1()
	c2First := counter2()

	if c1First != 1 || c1Second != 2 || c2First != 1 {
		t.Errorf("Closure state error: got %d, %d, %d", c1First, c1Second, c2First)
	}

	t.Logf("Counter1: %d, %d", c1First, c1Second)
	t.Logf("Counter2: %d", c2First)

	t.Log("✓ Closures funcionan correctamente")
}

// TestNamedReturnValues - Valores de retorno con nombre
func TestNamedReturnValues(t *testing.T) {
	// Función con valores de retorno nombrados
	split := func(sum int) (x, y int) {
		x = sum * 4 / 9
		y = sum - x
		return // return desnudo
	}

	a, b := split(17)
	expectedA := 17 * 4 / 9     // 7
	expectedB := 17 - expectedA // 10

	if a != expectedA || b != expectedB {
		t.Errorf("Expected %d, %d, got %d, %d", expectedA, expectedB, a, b)
	}
	t.Logf("split(17) = %d, %d", a, b)

	t.Log("✓ Valores de retorno nombrados funcionan correctamente")
}

// TestRecursion - Recursión
func TestRecursion(t *testing.T) {
	// Función recursiva para factorial
	var factorial func(n int) int
	factorial = func(n int) int {
		if n <= 1 {
			return 1
		}
		return n * factorial(n-1)
	}

	result := factorial(5)
	expected := 120 // 5! = 5*4*3*2*1
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
	t.Logf("factorial(5) = %d", result)

	// Fibonacci recursivo
	var fibonacci func(n int) int
	fibonacci = func(n int) int {
		if n <= 1 {
			return n
		}
		return fibonacci(n-1) + fibonacci(n-2)
	}

	fib7 := fibonacci(7)
	expectedFib7 := 13 // 0,1,1,2,3,5,8,13
	if fib7 != expectedFib7 {
		t.Errorf("Expected fibonacci(7) = %d, got %d", expectedFib7, fib7)
	}
	t.Logf("fibonacci(7) = %d", fib7)

	t.Log("✓ Recursión funciona correctamente")
}
