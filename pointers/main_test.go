package main

import (
	"testing"
)

// TestPointers - Punteros en Go
func TestPointers(t *testing.T) {
	i := 42
	t.Logf("Valor inicial de i: %d", i)

	// Puntero a i
	p := &i
	t.Logf("Dirección de i: %p", p)
	t.Logf("Valor a través del puntero: %d", *p)

	if *p != i {
		t.Errorf("Expected %d, got %d", i, *p)
	}

	// Modificar valor a través del puntero
	*p = 21
	t.Logf("Después de *p = 21, i = %d", i)

	if i != 21 {
		t.Errorf("Expected 21, got %d", i)
	}

	// Puntero cero
	var p2 *int
	t.Logf("Puntero cero: %v", p2)
	t.Log("Zero pointer is correctly nil")

	// Crear puntero con new
	p3 := new(int)
	t.Logf("Puntero con new: %p, valor: %d", p3, *p3)

	if *p3 != 0 {
		t.Errorf("Expected zero value, got %d", *p3)
	}

	*p3 = 100
	if *p3 != 100 {
		t.Errorf("Expected 100, got %d", *p3)
	}

	t.Log("✓ Punteros básicos funcionan correctamente")
}

// Función que toma valor por copia
func zeroval(ival int) {
	ival = 0
}

// Función que toma puntero
func zeroptr(iptr *int) {
	*iptr = 0
}

// TestPointerVsValue - Diferencia entre pasar por valor y por puntero
func TestPointerVsValue(t *testing.T) {
	i := 1
	t.Logf("Valor inicial: %d", i)

	// Pasar por valor - no modifica el original
	zeroval(i)
	t.Logf("Después de zeroval: %d", i)

	if i != 1 {
		t.Error("zeroval should not modify original value")
	}

	// Pasar por puntero - modifica el original
	zeroptr(&i)
	t.Logf("Después de zeroptr: %d", i)

	if i != 0 {
		t.Error("zeroptr should modify original value to 0")
	}

	t.Log("✓ Diferencia valor vs puntero demostrada correctamente")
}

// Struct para demostrar punteros con structs
type TestStruct struct {
	Value int
	Name  string
}

func (ts *TestStruct) UpdateValue(newValue int) {
	ts.Value = newValue
}

func (ts TestStruct) GetValueCopy() int {
	return ts.Value
}

// TestPointersWithStructs - Punteros con structs
func TestPointersWithStructs(t *testing.T) {
	// Struct por valor
	s1 := TestStruct{Value: 10, Name: "test"}
	t.Logf("Struct inicial: %+v", s1)

	// Puntero a struct
	s2 := &TestStruct{Value: 20, Name: "pointer"}
	t.Logf("Puntero a struct: %+v", s2)

	// Acceso directo vs puntero
	t.Logf("s1.Value: %d", s1.Value)
	t.Logf("s2.Value: %d", s2.Value) // Go automáticamente desreferencia

	// Método con receptor puntero
	s1.UpdateValue(15)
	t.Logf("Después de UpdateValue en s1: %+v", s1)

	if s1.Value != 15 {
		t.Errorf("Expected 15, got %d", s1.Value)
	}

	s2.UpdateValue(25)
	t.Logf("Después de UpdateValue en s2: %+v", s2)

	if s2.Value != 25 {
		t.Errorf("Expected 25, got %d", s2.Value)
	}

	// Método con receptor por valor
	val1 := s1.GetValueCopy()
	val2 := s2.GetValueCopy()

	if val1 != s1.Value || val2 != s2.Value {
		t.Error("GetValueCopy returned incorrect values")
	}

	t.Log("✓ Punteros con structs funcionan correctamente")
}
