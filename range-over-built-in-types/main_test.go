package main

import (
	"testing"
)

// TestRangeOverSlice - Range sobre slice
func TestRangeOverSlice(t *testing.T) {
	numbers := []int{10, 20, 30, 40, 50}
	
	// Range con índice y valor
	var indices []int
	var values []int
	
	for i, v := range numbers {
		indices = append(indices, i)
		values = append(values, v)
	}
	
	// Verificar índices
	expectedIndices := []int{0, 1, 2, 3, 4}
	if len(indices) != len(expectedIndices) {
		t.Errorf("Indices length: got %d, want %d", len(indices), len(expectedIndices))
	}
	for i, idx := range indices {
		if idx != expectedIndices[i] {
			t.Errorf("Index %d: got %d, want %d", i, idx, expectedIndices[i])
		}
	}
	
	// Verificar valores
	if len(values) != len(numbers) {
		t.Errorf("Values length: got %d, want %d", len(values), len(numbers))
	}
	for i, val := range values {
		if val != numbers[i] {
			t.Errorf("Value %d: got %d, want %d", i, val, numbers[i])
		}
	}
	
	// Range solo con valor (ignorando índice)
	sum := 0
	for _, v := range numbers {
		sum += v
	}
	expectedSum := 150
	if sum != expectedSum {
		t.Errorf("Sum: got %d, want %d", sum, expectedSum)
	}
	
	t.Logf("Slice: %v", numbers)
	t.Logf("Indices: %v", indices)
	t.Logf("Values: %v", values)
	t.Logf("Sum: %d", sum)
	t.Log("✓ Range sobre slice funciona correctamente")
}

// TestRangeOverArray - Range sobre array
func TestRangeOverArray(t *testing.T) {
	arr := [5]string{"a", "b", "c", "d", "e"}
	
	// Range sobre array
	var result []string
	for i, v := range arr {
		result = append(result, v)
		t.Logf("arr[%d] = %s", i, v)
	}
	
	// Verificar que obtenemos todos los elementos
	if len(result) != len(arr) {
		t.Errorf("Result length: got %d, want %d", len(result), len(arr))
	}
	
	for i, val := range result {
		if val != arr[i] {
			t.Errorf("Element %d: got %s, want %s", i, val, arr[i])
		}
	}
	
	t.Logf("Array: %v", arr)
	t.Logf("Result: %v", result)
	t.Log("✓ Range sobre array funciona correctamente")
}

// TestRangeOverMap - Range sobre map
func TestRangeOverMap(t *testing.T) {
	m := map[string]int{
		"apple":  5,
		"banana": 3,
		"cherry": 8,
	}
	
	// Range sobre map
	keys := make([]string, 0, len(m))
	values := make([]int, 0, len(m))
	sum := 0
	
	for k, v := range m {
		keys = append(keys, k)
		values = append(values, v)
		sum += v
		t.Logf("m[%s] = %d", k, v)
	}
	
	// Verificar que obtuvimos todas las claves y valores
	if len(keys) != len(m) {
		t.Errorf("Keys length: got %d, want %d", len(keys), len(m))
	}
	if len(values) != len(m) {
		t.Errorf("Values length: got %d, want %d", len(values), len(m))
	}
	
	// Verificar que cada clave existe en el map original
	for _, key := range keys {
		if _, exists := m[key]; !exists {
			t.Errorf("Key %s should exist in original map", key)
		}
	}
	
	// La suma debería ser 5 + 3 + 8 = 16
	expectedSum := 16
	if sum != expectedSum {
		t.Errorf("Sum: got %d, want %d", sum, expectedSum)
	}
	
	t.Logf("Map: %v", m)
	t.Logf("Keys: %v", keys)
	t.Logf("Values: %v", values)
	t.Logf("Sum: %d", sum)
	t.Log("✓ Range sobre map funciona correctamente")
}

// TestRangeOverString - Range sobre string (caracteres)
func TestRangeOverString(t *testing.T) {
	s := "Hello, 世界"
	
	// Range sobre string obtiene índice de byte y rune
	var indices []int
	var runes []rune
	var chars []string
	
	for i, r := range s {
		indices = append(indices, i)
		runes = append(runes, r)
		chars = append(chars, string(r))
		t.Logf("s[%d] = %c (rune: %d)", i, r, r)
	}
	
	// Verificar algunos caracteres específicos
	expectedChars := []string{"H", "e", "l", "l", "o", ",", " ", "世", "界"}
	if len(chars) != len(expectedChars) {
		t.Errorf("Chars length: got %d, want %d", len(chars), len(expectedChars))
	}
	
	for i, char := range chars {
		if i < len(expectedChars) && char != expectedChars[i] {
			t.Errorf("Char %d: got %s, want %s", i, char, expectedChars[i])
		}
	}
	
	// Los índices no son consecutivos debido a UTF-8
	// "世" y "界" ocupan 3 bytes cada uno
	t.Logf("String: %s", s)
	t.Logf("Byte indices: %v", indices)
	t.Logf("Characters: %v", chars)
	t.Log("✓ Range sobre string funciona correctamente")
}

// TestRangeBreakContinue - Break y continue en range
func TestRangeBreakContinue(t *testing.T) {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	
	// Test con break - buscar primer número > 5
	var firstGreaterThanFive int
	for _, v := range numbers {
		if v > 5 {
			firstGreaterThanFive = v
			break
		}
	}
	
	if firstGreaterThanFive != 6 {
		t.Errorf("First > 5: got %d, want 6", firstGreaterThanFive)
	}
	
	// Test con continue - sumar solo números pares
	evenSum := 0
	for _, v := range numbers {
		if v%2 != 0 {
			continue // saltar números impares
		}
		evenSum += v
	}
	
	// Números pares: 2, 4, 6, 8, 10 = 30
	expectedEvenSum := 30
	if evenSum != expectedEvenSum {
		t.Errorf("Even sum: got %d, want %d", evenSum, expectedEvenSum)
	}
	
	// Test con break en range sobre map
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
	var foundKey string
	var foundValue int
	
	for k, v := range m {
		if v == 3 {
			foundKey = k
			foundValue = v
			break
		}
	}
	
	if foundKey != "c" || foundValue != 3 {
		t.Errorf("Found in map: got %s=%d, want c=3", foundKey, foundValue)
	}
	
	t.Logf("Numbers: %v", numbers)
	t.Logf("First > 5: %d", firstGreaterThanFive)
	t.Logf("Even sum: %d", evenSum)
	t.Logf("Found in map: %s=%d", foundKey, foundValue)
	t.Log("✓ Break y continue en range funcionan correctamente")
}

// TestRangeModifySlice - Modificar slice durante range
func TestRangeModifySlice(t *testing.T) {
	// IMPORTANTE: modificar el slice durante range puede tener efectos inesperados
	original := []int{1, 2, 3, 4, 5}
	
	// Crear copia para modificar de forma segura
	numbers := make([]int, len(original))
	copy(numbers, original)
	
	// Incrementar cada elemento (modificando a través del índice)
	for i := range numbers {
		numbers[i] *= 2
	}
	
	expected := []int{2, 4, 6, 8, 10}
	if len(numbers) != len(expected) {
		t.Errorf("Modified slice length: got %d, want %d", len(numbers), len(expected))
	}
	
	for i, val := range numbers {
		if val != expected[i] {
			t.Errorf("Modified[%d]: got %d, want %d", i, val, expected[i])
		}
	}
	
	// Range con puntero para modificar durante iteración
	values := []int{10, 20, 30}
	for i, v := range values {
		if v == 20 {
			values[i] = 200 // modificar elemento actual
		}
	}
	
	if values[1] != 200 {
		t.Errorf("Modified value: got %d, want 200", values[1])
	}
	
	t.Logf("Original: %v", original)
	t.Logf("Doubled: %v", numbers)
	t.Logf("Modified values: %v", values)
	t.Log("✓ Modificar slice durante range funciona correctamente")
}

// TestRangeOverNestedStructures - Range sobre estructuras anidadas
func TestRangeOverNestedStructures(t *testing.T) {
	// Slice de maps
	data := []map[string]int{
		{"x": 1, "y": 2},
		{"x": 3, "y": 4},
		{"x": 5, "y": 6},
	}
	
	totalX := 0
	totalY := 0
	
	for i, m := range data {
		t.Logf("Map %d:", i)
		for k, v := range m {
			t.Logf("  %s: %d", k, v)
			if k == "x" {
				totalX += v
			} else if k == "y" {
				totalY += v
			}
		}
	}
	
	expectedTotalX := 9  // 1 + 3 + 5
	expectedTotalY := 12 // 2 + 4 + 6
	
	if totalX != expectedTotalX {
		t.Errorf("Total X: got %d, want %d", totalX, expectedTotalX)
	}
	if totalY != expectedTotalY {
		t.Errorf("Total Y: got %d, want %d", totalY, expectedTotalY)
	}
	
	// Map de slices
	groups := map[string][]int{
		"even": {2, 4, 6, 8},
		"odd":  {1, 3, 5, 7, 9},
	}
	
	for groupName, nums := range groups {
		sum := 0
		for _, num := range nums {
			sum += num
		}
		t.Logf("Group %s: %v, sum: %d", groupName, nums, sum)
	}
	
	t.Logf("Nested data processed: totalX=%d, totalY=%d", totalX, totalY)
	t.Log("✓ Range sobre estructuras anidadas funciona correctamente")
}

// TestRangeEmptyCollections - Range sobre colecciones vacías
func TestRangeEmptyCollections(t *testing.T) {
	// Slice vacío
	var emptySlice []int
	count := 0
	for range emptySlice {
		count++
	}
	if count != 0 {
		t.Errorf("Empty slice iterations: got %d, want 0", count)
	}
	
	// Array vacío (técnicamente tiene tamaño 0)
	var emptyArray [0]string
	count = 0
	for range emptyArray {
		count++
	}
	if count != 0 {
		t.Errorf("Empty array iterations: got %d, want 0", count)
	}
	
	// Map vacío
	emptyMap := make(map[string]int)
	count = 0
	for range emptyMap {
		count++
	}
	if count != 0 {
		t.Errorf("Empty map iterations: got %d, want 0", count)
	}
	
	// String vacío
	emptyString := ""
	count = 0
	for range emptyString {
		count++
	}
	if count != 0 {
		t.Errorf("Empty string iterations: got %d, want 0", count)
	}
	
	t.Log("Empty collections:")
	t.Log("  - Empty slice: 0 iterations")
	t.Log("  - Empty array: 0 iterations")
	t.Log("  - Empty map: 0 iterations")
	t.Log("  - Empty string: 0 iterations")
	t.Log("✓ Range sobre colecciones vacías funciona correctamente")
}

// TestRangeOnlyIndex - Range usando solo índice
func TestRangeOnlyIndex(t *testing.T) {
	data := []string{"a", "b", "c", "d", "e"}
	
	// Usar solo el índice, ignorar el valor
	var indices []int
	for i := range data {
		indices = append(indices, i)
	}
	
	expectedIndices := []int{0, 1, 2, 3, 4}
	if len(indices) != len(expectedIndices) {
		t.Errorf("Indices length: got %d, want %d", len(indices), len(expectedIndices))
	}
	
	for i, idx := range indices {
		if idx != expectedIndices[i] {
			t.Errorf("Index %d: got %d, want %d", i, idx, expectedIndices[i])
		}
	}
	
	// Lo mismo con map - solo claves
	m := map[string]int{"x": 1, "y": 2, "z": 3}
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	
	if len(keys) != len(m) {
		t.Errorf("Keys length: got %d, want %d", len(keys), len(m))
	}
	
	// Verificar que todas las claves existen en el map
	for _, key := range keys {
		if _, exists := m[key]; !exists {
			t.Errorf("Key %s should exist in map", key)
		}
	}
	
	t.Logf("Data: %v", data)
	t.Logf("Indices only: %v", indices)
	t.Logf("Map: %v", m)
	t.Logf("Keys only: %v", keys)
	t.Log("✓ Range usando solo índice funciona correctamente")
}