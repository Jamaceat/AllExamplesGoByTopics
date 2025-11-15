package main

import (
	"testing"
)

// Generic function definitions (must be at package level)
func Min[T ~int | ~float64](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func GetKeys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Generic types
type Container[T any] struct {
	Value T
}

func (c *Container[T]) SetValue(value T) {
	c.Value = value
}

func (c *Container[T]) GetValue() T {
	return c.Value
}

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Add[T Number](a, b T) T {
	return a + b
}

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// TestGenericFunction - Función genérica básica
func TestGenericFunction(t *testing.T) {
	// Test con enteros
	result1 := Min(5, 3)
	if result1 != 3 {
		t.Errorf("Min(5, 3): expected 3, got %v", result1)
	}

	// Test con floats
	result2 := Min(2.5, 3.7)
	if result2 != 2.5 {
		t.Errorf("Min(2.5, 3.7): expected 2.5, got %v", result2)
	}

	t.Logf("Min(5, 3) = %v", result1)
	t.Logf("Min(2.5, 3.7) = %v", result2)
	t.Log("✓ Función genérica básica funciona correctamente")
}

// TestGenericSlice - Slice genérico
func TestGenericSlice(t *testing.T) {
	// Test con slice de enteros
	numbers := []int{1, 2, 3, 4, 5}

	if !Contains(numbers, 3) {
		t.Error("Contains should find 3 in numbers slice")
	}

	if Contains(numbers, 10) {
		t.Error("Contains should not find 10 in numbers slice")
	}

	// Test con slice de strings
	words := []string{"hello", "world", "go", "generics"}

	if !Contains(words, "go") {
		t.Error("Contains should find 'go' in words slice")
	}

	if Contains(words, "python") {
		t.Error("Contains should not find 'python' in words slice")
	}

	t.Logf("Numbers: %v", numbers)
	t.Logf("Words: %v", words)
	t.Log("✓ Slice genérico funciona correctamente")
}

// TestGenericMap - Map genérico
func TestGenericMap(t *testing.T) {
	// Test con map de string a int
	scores := map[string]int{
		"alice": 100,
		"bob":   85,
		"carol": 92,
	}

	keys := GetKeys(scores)
	if len(keys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(keys))
	}

	// Verificar que todas las keys esperadas están presentes
	expectedKeys := []string{"alice", "bob", "carol"}
	for _, expectedKey := range expectedKeys {
		found := Contains(keys, expectedKey)
		if !found {
			t.Errorf("Key %s not found in extracted keys", expectedKey)
		}
	}

	t.Logf("Scores: %v", scores)
	t.Logf("Extracted keys: %v", keys)
	t.Log("✓ Map genérico funciona correctamente")
}

// TestGenericStruct - Struct genérico
func TestGenericStruct(t *testing.T) {
	// Test con Container de int
	intContainer := &Container[int]{Value: 42}
	if intContainer.GetValue() != 42 {
		t.Errorf("Expected 42, got %v", intContainer.GetValue())
	}

	intContainer.SetValue(100)
	if intContainer.GetValue() != 100 {
		t.Errorf("Expected 100, got %v", intContainer.GetValue())
	}

	// Test con Container de string
	stringContainer := &Container[string]{Value: "hello"}
	if stringContainer.GetValue() != "hello" {
		t.Errorf("Expected 'hello', got %v", stringContainer.GetValue())
	}

	stringContainer.SetValue("world")
	if stringContainer.GetValue() != "world" {
		t.Errorf("Expected 'world', got %v", stringContainer.GetValue())
	}

	t.Logf("Int container value: %v", intContainer.GetValue())
	t.Logf("String container value: %v", stringContainer.GetValue())
	t.Log("✓ Struct genérico funciona correctamente")
}

// TestGenericConstraints - Constraints en generics
func TestGenericConstraints(t *testing.T) {
	// Test con diferentes tipos numéricos
	resultInt := Add(5, 3)
	if resultInt != 8 {
		t.Errorf("Add(5, 3): expected 8, got %v", resultInt)
	}

	resultFloat := Add(2.5, 3.5)
	if resultFloat != 6.0 {
		t.Errorf("Add(2.5, 3.5): expected 6.0, got %v", resultFloat)
	}

	t.Logf("Add(5, 3) = %v", resultInt)
	t.Logf("Add(2.5, 3.5) = %v", resultFloat)
	t.Log("✓ Constraints en generics funcionan correctamente")
}

// TestGenericStack - Stack genérico
func TestGenericStack(t *testing.T) {
	// Test stack de enteros
	intStack := &Stack[int]{}

	if !intStack.IsEmpty() {
		t.Error("New stack should be empty")
	}

	intStack.Push(10)
	intStack.Push(20)
	intStack.Push(30)

	if intStack.IsEmpty() {
		t.Error("Stack should not be empty after pushing items")
	}

	// Pop items and verify order (LIFO)
	val, ok := intStack.Pop()
	if !ok || val != 30 {
		t.Errorf("Expected (30, true), got (%v, %v)", val, ok)
	}

	val, ok = intStack.Pop()
	if !ok || val != 20 {
		t.Errorf("Expected (20, true), got (%v, %v)", val, ok)
	}

	val, ok = intStack.Pop()
	if !ok || val != 10 {
		t.Errorf("Expected (10, true), got (%v, %v)", val, ok)
	}

	// Stack should be empty now
	if !intStack.IsEmpty() {
		t.Error("Stack should be empty after popping all items")
	}

	// Pop from empty stack
	val, ok = intStack.Pop()
	if ok {
		t.Errorf("Pop from empty stack should return (zero, false), got (%v, %v)", val, ok)
	}

	t.Log("✓ Stack genérico funciona correctamente")
}
