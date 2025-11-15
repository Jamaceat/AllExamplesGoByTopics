package main

import (
	"fmt"
	"math"
	"testing"
)

// Interface básica
type Geometry interface {
	Area() float64
	Perim() float64
}

// Struct que implementa Geometry
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perim() float64 {
	return 2*r.Width + 2*r.Height
}

// Otra struct que implementa Geometry
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perim() float64 {
	return 2 * math.Pi * c.Radius
}

// Función que acepta interface
func Measure(g Geometry) (float64, float64) {
	return g.Area(), g.Perim()
}

// TestInterfaces - Interfaces en Go
func TestInterfaces(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	c := Circle{Radius: 5}

	// Llamar métodos directamente
	t.Logf("Rectangle area: %.2f", r.Area())
	t.Logf("Rectangle perimeter: %.2f", r.Perim())

	expectedRectArea := 12.0
	expectedRectPerim := 14.0

	if r.Area() != expectedRectArea {
		t.Errorf("Rectangle area: expected %.2f, got %.2f", expectedRectArea, r.Area())
	}

	if r.Perim() != expectedRectPerim {
		t.Errorf("Rectangle perimeter: expected %.2f, got %.2f", expectedRectPerim, r.Perim())
	}

	t.Logf("Circle area: %.2f", c.Area())
	t.Logf("Circle perimeter: %.2f", c.Perim())

	expectedCircleArea := math.Pi * 25     // π * r²
	expectedCirclePerim := 2 * math.Pi * 5 // 2πr

	if math.Abs(c.Area()-expectedCircleArea) > 0.01 {
		t.Errorf("Circle area: expected %.2f, got %.2f", expectedCircleArea, c.Area())
	}

	if math.Abs(c.Perim()-expectedCirclePerim) > 0.01 {
		t.Errorf("Circle perimeter: expected %.2f, got %.2f", expectedCirclePerim, c.Perim())
	}

	// Usar interface
	area1, perim1 := Measure(r)
	area2, perim2 := Measure(c)

	t.Logf("Rectangle via interface - Area: %.2f, Perimeter: %.2f", area1, perim1)
	t.Logf("Circle via interface - Area: %.2f, Perimeter: %.2f", area2, perim2)

	// Slice de interfaces
	geometries := []Geometry{r, c}

	t.Log("Iterando sobre slice de interfaces:")
	for i, g := range geometries {
		area, perim := Measure(g)
		t.Logf("  Shape %d - Area: %.2f, Perimeter: %.2f", i, area, perim)
	}

	t.Log("✓ Interfaces funcionan correctamente")
}

// Interface vacía
func TestEmptyInterface(t *testing.T) {
	// interface{} puede contener cualquier valor
	var i interface{}
	logFormat := "i = %v (type: %T)"

	i = 42
	t.Logf(logFormat, i, i)

	i = "hello"
	t.Logf(logFormat, i, i)

	i = true
	t.Logf(logFormat, i, i)

	// Type assertion
	i = "world"
	s, ok := i.(string)
	if !ok {
		t.Error("Type assertion failed")
	}
	t.Logf("String value: %s", s)

	// Type assertion que falla
	_, ok2 := i.(int)
	if ok2 {
		t.Error("Type assertion should have failed")
	}
	t.Logf("Int assertion failed as expected: %t", !ok2)

	// Type switch
	describe := func(i interface{}) string {
		switch v := i.(type) {
		case int:
			return fmt.Sprintf("Integer: %d", v)
		case string:
			return fmt.Sprintf("String: %s", v)
		case bool:
			return fmt.Sprintf("Boolean: %t", v)
		default:
			return fmt.Sprintf("Unknown type: %T", v)
		}
	}

	t.Logf("describe(42): %s", describe(42))
	t.Logf("describe(\"hello\"): %s", describe("hello"))
	t.Logf("describe(true): %s", describe(true))
	t.Logf("describe(3.14): %s", describe(3.14))

	t.Log("✓ Empty interface funciona correctamente")
}
