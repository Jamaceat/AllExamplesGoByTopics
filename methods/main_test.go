package main

import (
	"fmt"
	"testing"
)

// Rectangle - Estructura para demostrar métodos
type Rectangle struct {
	width  float64
	height float64
}

// Area - Método con receptor por valor
func (r Rectangle) Area() float64 {
	return r.width * r.height
}

// Scale - Método con receptor por puntero
func (r *Rectangle) Scale(factor float64) {
	r.width *= factor
	r.height *= factor
}

// String - Método que retorna información
func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle: %.1fx%.1f", r.width, r.height)
}

// Shape - Interfaz para formas geométricas
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle - Estructura que implementa Shape
type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return 3.14159 * c.radius * c.radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.radius
}

// Square - Estructura que implementa Shape
type Square struct {
	side float64
}

func (s Square) Area() float64 {
	return s.side * s.side
}

func (s Square) Perimeter() float64 {
	return 4 * s.side
}

// Builder - Para demostrar method chaining
type Builder struct {
	content string
}

func (b *Builder) Add(s string) *Builder {
	b.content += s
	return b
}

func (b *Builder) AddSpace() *Builder {
	b.content += " "
	return b
}

func (b *Builder) Build() string {
	return b.content
}

// Calculator - Para demostrar diferentes tipos de métodos
type Calculator struct {
	value float64
}

func (c *Calculator) AddInt(x int) {
	c.value += float64(x)
}

func (c *Calculator) AddFloat(x float64) {
	c.value += x
}

func (c *Calculator) Reset() {
	c.value = 0
}

func (c Calculator) GetValue() float64 {
	return c.value
}

// TestBasicMethods - Métodos básicos en structs
func TestBasicMethods(t *testing.T) {
	// Crear instancia
	rect := Rectangle{width: 10, height: 5}

	// Test método con receptor por valor
	area := rect.Area()
	expectedArea := 50.0
	if area != expectedArea {
		t.Errorf("Área incorrecta: esperado %.1f, obtenido %.1f", expectedArea, area)
	}
	t.Logf("Área del rectángulo: %.1f", area)

	// Test método con receptor por puntero
	originalWidth := rect.width
	rect.Scale(2.0)
	expectedWidth := originalWidth * 2
	if rect.width != expectedWidth {
		t.Errorf("Width después de Scale: esperado %.1f, obtenido %.1f", expectedWidth, rect.width)
	}
	t.Logf("Después de Scale(2.0): %s", rect.String())

	// Verificar que el área cambió
	newArea := rect.Area()
	expectedNewArea := 200.0
	if newArea != expectedNewArea {
		t.Errorf("Nueva área incorrecta: esperado %.1f, obtenido %.1f", expectedNewArea, newArea)
	}

	t.Log("✓ Métodos básicos funcionan correctamente")
}

// TestMethodsWithInterfaces - Métodos con interfaces
func TestMethodsWithInterfaces(t *testing.T) {
	// Crear diferentes formas
	shapes := []Shape{
		Circle{radius: 5},
		Square{side: 4},
	}

	// Test polimorfismo
	for i, shape := range shapes {
		area := shape.Area()
		perimeter := shape.Perimeter()

		t.Logf("Shape %d: Area=%.2f, Perimeter=%.2f", i+1, area, perimeter)

		if area <= 0 {
			t.Errorf("Área debe ser positiva: %.2f", area)
		}

		if perimeter <= 0 {
			t.Errorf("Perímetro debe ser positivo: %.2f", perimeter)
		}
	}

	t.Log("✓ Métodos con interfaces funcionan correctamente")
}

// TestMethodChaining - Method chaining
func TestMethodChaining(t *testing.T) {
	builder := &Builder{}

	// Test method chaining
	result := builder.Add("Hello").AddSpace().Add("World").Build()
	expected := "Hello World"

	if result != expected {
		t.Errorf("Method chaining falló: esperado '%s', obtenido '%s'", expected, result)
	}
	t.Logf("Resultado del chaining: '%s'", result)

	t.Log("✓ Method chaining funciona correctamente")
}

// TestCalculatorMethods - Diferentes tipos de métodos
func TestCalculatorMethods(t *testing.T) {
	calc := &Calculator{}

	// Test AddInt
	calc.AddInt(5)
	if calc.GetValue() != 5.0 {
		t.Errorf("Después de AddInt(5): esperado 5.0, obtenido %.1f", calc.GetValue())
	}

	// Test AddFloat
	calc.AddFloat(2.5)
	if calc.GetValue() != 7.5 {
		t.Errorf("Después de AddFloat(2.5): esperado 7.5, obtenido %.1f", calc.GetValue())
	}

	// Test Reset
	calc.Reset()
	if calc.GetValue() != 0 {
		t.Errorf("Después de Reset(): esperado 0.0, obtenido %.1f", calc.GetValue())
	}

	t.Log("✓ Calculator methods funcionan correctamente")
}

// TestValueVsPointerReceivers - Diferencias entre value y pointer receivers
func TestValueVsPointerReceivers(t *testing.T) {
	// Test con value receiver
	rect1 := Rectangle{width: 10, height: 5}
	originalArea := rect1.Area()

	// Intentar modificar a través de value receiver (no funcionará)
	func(r Rectangle) {
		r.width = 20 // Esto no afecta el original
	}(rect1)

	if rect1.width != 10 {
		t.Error("Value receiver debería mantener el valor original")
	}

	// Test con pointer receiver
	rect1.Scale(2) // Esto sí modifica el original
	if rect1.width != 20 {
		t.Errorf("Pointer receiver debería modificar: esperado 20, obtenido %.1f", rect1.width)
	}

	newArea := rect1.Area()
	if newArea != originalArea*4 {
		t.Errorf("Nueva área incorrecta: esperado %.1f, obtenido %.1f", originalArea*4, newArea)
	}

	t.Log("✓ Value vs Pointer receivers funcionan correctamente")
}
