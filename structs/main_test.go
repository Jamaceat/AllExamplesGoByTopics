package main

import (
	"testing"
)

// Person struct para testing
type Person struct {
	Name string
	Age  int
}

// Método para Person
func (p Person) Greet() string {
	return "Hello, I'm " + p.Name
}

// Método con puntero receptor
func (p *Person) Birthday() {
	p.Age++
}

// TestStructs - Structs en Go
func TestStructs(t *testing.T) {
	// Crear struct
	p1 := Person{"Alice", 30}
	t.Logf("Struct literal: %+v", p1)

	if p1.Name != "Alice" || p1.Age != 30 {
		t.Error("Struct values are incorrect")
	}

	// Crear con nombres de campo
	p2 := Person{Name: "Bob", Age: 25}
	t.Logf("Struct con nombres: %+v", p2)

	// Omitir campos (valores cero)
	p3 := Person{Name: "Charlie"}
	t.Logf("Struct con campo omitido: %+v", p3)

	if p3.Age != 0 {
		t.Errorf("Expected zero value for Age, got %d", p3.Age)
	}

	// Acceso a campos
	t.Logf("p1.Name: %s", p1.Name)
	t.Logf("p1.Age: %d", p1.Age)

	// Modificar campos
	p1.Age = 31
	if p1.Age != 31 {
		t.Error("Failed to modify struct field")
	}
	t.Logf("Después de modificar age: %+v", p1)

	// Punteros a structs
	p4 := &Person{Name: "Diana", Age: 28}
	t.Logf("Puntero a struct: %+v", p4)

	// Acceso automático de puntero
	t.Logf("p4.Name: %s", p4.Name) // Equivale a (*p4).Name

	// Llamar métodos
	greeting := p1.Greet()
	expected := "Hello, I'm Alice"
	if greeting != expected {
		t.Errorf("Expected '%s', got '%s'", expected, greeting)
	}
	t.Logf("Greeting: %s", greeting)

	// Método con puntero receptor
	oldAge := p1.Age
	p1.Birthday()
	if p1.Age != oldAge+1 {
		t.Error("Birthday method didn't increment age")
	}
	t.Logf("Después de Birthday(): %+v", p1)

	t.Log("✓ Structs funcionan correctamente")
}

// TestAnonymousStructs - Structs anónimos
func TestAnonymousStructs(t *testing.T) {
	// Struct anónimo
	dog := struct {
		Name string
		Age  int
	}{
		"Rex",
		5,
	}
	t.Logf("Struct anónimo: %+v", dog)

	if dog.Name != "Rex" || dog.Age != 5 {
		t.Error("Anonymous struct values are incorrect")
	}

	t.Log("✓ Structs anónimos funcionan correctamente")
}
