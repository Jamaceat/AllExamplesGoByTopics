package main

import (
	"testing"
)

// TestForLoops - Loops for en Go
func TestForLoops(t *testing.T) {
	// For básico
	sum := 0
	for i := 1; i <= 3; i++ {
		sum += i
	}
	expectedSum := 6 // 1+2+3
	if sum != expectedSum {
		t.Errorf("Expected sum %d, got %d", expectedSum, sum)
	}
	t.Logf("Sum 1-3: %d", sum)

	// For como while
	j := 1
	total := 0
	for j <= 3 {
		total += j
		j++
	}
	if total != expectedSum {
		t.Errorf("Expected total %d, got %d", expectedSum, total)
	}
	t.Logf("Total with while-style: %d", total)

	// For infinito con break
	count := 0
	for {
		count++
		if count > 5 {
			break
		}
	}
	expectedCount := 6
	if count != expectedCount {
		t.Errorf("Expected count %d, got %d", expectedCount, count)
	}
	t.Logf("Count with infinite loop: %d", count)

	// For con continue
	evenSum := 0
	for i := 1; i <= 10; i++ {
		if i%2 != 0 {
			continue // saltar números impares
		}
		evenSum += i
	}
	expectedEvenSum := 30 // 2+4+6+8+10
	if evenSum != expectedEvenSum {
		t.Errorf("Expected even sum %d, got %d", expectedEvenSum, evenSum)
	}
	t.Logf("Sum of even numbers 1-10: %d", evenSum)

	t.Log("✓ For loops funcionan correctamente")
}

// TestForRange - For con range
func TestForRange(t *testing.T) {
	// Range sobre slice
	numbers := []int{2, 3, 4}
	sum := 0

	for i, num := range numbers {
		t.Logf("Index %d: %d", i, num)
		sum += num
	}

	expectedSum := 9 // 2+3+4
	if sum != expectedSum {
		t.Errorf("Expected sum %d, got %d", expectedSum, sum)
	}

	// Range solo índices
	for i := range numbers {
		t.Logf("Index only: %d", i)
	}

	// Range solo valores
	product := 1
	for _, num := range numbers {
		product *= num
	}
	expectedProduct := 24 // 2*3*4
	if product != expectedProduct {
		t.Errorf("Expected product %d, got %d", expectedProduct, product)
	}
	t.Logf("Product: %d", product)

	// Range sobre map
	kvs := map[string]string{"a": "apple", "b": "banana"}
	for k, v := range kvs {
		t.Logf("Key: %s, Value: %s", k, v)
	}

	// Range sobre string
	str := "hello"
	for i, c := range str {
		t.Logf("Index %d: %c (rune: %d)", i, c, c)
	}

	t.Log("✓ For range funciona correctamente")
}

// TestNestedLoops - Loops anidados
func TestNestedLoops(t *testing.T) {
	// Tabla de multiplicar
	t.Log("Tabla de multiplicar 3x3:")
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			result := i * j
			t.Logf("%d x %d = %d", i, j, result)
		}
	}

	// Matriz
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	matrixSum := 0
	for i := range matrix {
		for j := range matrix[i] {
			matrixSum += matrix[i][j]
		}
	}

	expectedMatrixSum := 45 // 1+2+...+9
	if matrixSum != expectedMatrixSum {
		t.Errorf("Expected matrix sum %d, got %d", expectedMatrixSum, matrixSum)
	}
	t.Logf("Matrix sum: %d", matrixSum)

	t.Log("✓ Loops anidados funcionan correctamente")
}
