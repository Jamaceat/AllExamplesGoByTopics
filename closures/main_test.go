package main

import (
	"testing"
)

// TestBasicClosure - Closure básico
func TestBasicClosure(t *testing.T) {
	// Función que retorna una closure
	makeCounter := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}
	
	// Crear un contador
	counter := makeCounter()
	
	// Test de incremento
	if counter() != 1 {
		t.Errorf("Expected 1, got %d", counter())
	}
	if counter() != 2 {
		t.Errorf("Expected 2, got %d", counter())
	}
	if counter() != 3 {
		t.Errorf("Expected 3, got %d", counter())
	}
	
	// Crear otro contador independiente
	counter2 := makeCounter()
	if counter2() != 1 {
		t.Errorf("Second counter should start at 1, got %d", counter2())
	}
	
	// El primer contador debería mantener su estado
	if counter() != 4 {
		t.Errorf("First counter should be at 4, got %d", counter())
	}
	
	t.Log("Counter sequence: 1, 2, 3, 4")
	t.Log("Second counter independent: 1")
	t.Log("✓ Closure básico funciona correctamente")
}

// TestClosureWithParameters - Closure con parámetros
func TestClosureWithParameters(t *testing.T) {
	// Función que crea un multiplicador
	makeMultiplier := func(factor int) func(int) int {
		return func(n int) int {
			return n * factor
		}
	}
	
	// Crear diferentes multiplicadores
	double := makeMultiplier(2)
	triple := makeMultiplier(3)
	
	// Test multiplicador x2
	if double(5) != 10 {
		t.Errorf("double(5) = %d; want 10", double(5))
	}
	if double(7) != 14 {
		t.Errorf("double(7) = %d; want 14", double(7))
	}
	
	// Test multiplicador x3
	if triple(4) != 12 {
		t.Errorf("triple(4) = %d; want 12", triple(4))
	}
	if triple(6) != 18 {
		t.Errorf("triple(6) = %d; want 18", triple(6))
	}
	
	t.Logf("double(5) = %d", double(5))
	t.Logf("triple(4) = %d", triple(4))
	t.Log("✓ Closure con parámetros funciona correctamente")
}

// TestClosureModifyingState - Closure que modifica estado
func TestClosureModifyingState(t *testing.T) {
	// Función que crea un acumulador
	makeAccumulator := func(initial int) func(int) int {
		sum := initial
		return func(value int) int {
			sum += value
			return sum
		}
	}
	
	// Crear acumulador
	acc := makeAccumulator(10)
	
	// Test de acumulación
	if acc(5) != 15 {
		t.Errorf("acc(5) = %d; want 15", acc(5))
	}
	if acc(3) != 18 {
		t.Errorf("acc(3) = %d; want 18", acc(3))
	}
	if acc(-2) != 16 {
		t.Errorf("acc(-2) = %d; want 16", acc(-2))
	}
	
	t.Log("Accumulator progression: 10 -> 15 -> 18 -> 16")
	t.Log("✓ Closure que modifica estado funciona correctamente")
}

// TestClosureWithSlice - Closure que captura slice
func TestClosureWithSlice(t *testing.T) {
	// Función que crea un getter/setter para slice
	makeSliceHandler := func() (func(int) int, func(int, int)) {
		data := make([]int, 5)
		
		getter := func(index int) int {
			if index < 0 || index >= len(data) {
				return -1 // valor de error
			}
			return data[index]
		}
		
		setter := func(index, value int) {
			if index >= 0 && index < len(data) {
				data[index] = value
			}
		}
		
		return getter, setter
	}
	
	get, set := makeSliceHandler()
	
	// Test setter
	set(0, 100)
	set(2, 200)
	set(4, 300)
	
	// Test getter
	if get(0) != 100 {
		t.Errorf("get(0) = %d; want 100", get(0))
	}
	if get(1) != 0 {
		t.Errorf("get(1) = %d; want 0", get(1))
	}
	if get(2) != 200 {
		t.Errorf("get(2) = %d; want 200", get(2))
	}
	if get(4) != 300 {
		t.Errorf("get(4) = %d; want 300", get(4))
	}
	
	// Test índices fuera de rango
	if get(-1) != -1 {
		t.Errorf("get(-1) = %d; want -1", get(-1))
	}
	if get(10) != -1 {
		t.Errorf("get(10) = %d; want -1", get(10))
	}
	
	t.Log("Slice operations: set(0,100), set(2,200), set(4,300)")
	t.Logf("Values: [%d, %d, %d, %d, %d]", get(0), get(1), get(2), get(3), get(4))
	t.Log("✓ Closure con slice funciona correctamente")
}

// TestClosureInLoop - Closure en loop (problema común)
func TestClosureInLoop(t *testing.T) {
	// Problema común: capturar variable de loop
	// Versión incorrecta (todas las funciones capturan la misma variable)
	var badFuncs []func() int
	
	for i := 0; i < 3; i++ {
		badFuncs = append(badFuncs, func() int {
			return i // Problema: captura la variable i, no su valor
		})
	}
	
	// Todas devolverán 3 (el último valor de i)
	for j, fn := range badFuncs {
		result := fn()
		if result != 3 {
			t.Logf("badFuncs[%d]() = %d (expected 3 due to closure capture issue)", j, result)
		}
	}
	
	// Versión correcta: capturar el valor
	var goodFuncs []func() int
	
	for i := 0; i < 3; i++ {
		i := i // Crear nueva variable con el valor actual
		goodFuncs = append(goodFuncs, func() int {
			return i
		})
	}
	
	// Estas devolverán los valores correctos
	for j, fn := range goodFuncs {
		result := fn()
		if result != j {
			t.Errorf("goodFuncs[%d]() = %d; want %d", j, result, j)
		} else {
			t.Logf("goodFuncs[%d]() = %d ✓", j, result)
		}
	}
	
	t.Log("✓ Closure en loop (problema y solución) demostrado correctamente")
}

// TestClosureFactory - Factory de funciones usando closures
func TestClosureFactory(t *testing.T) {
	// Factory que crea diferentes tipos de operaciones
	makeOperation := func(op string) func(int, int) int {
		switch op {
		case "add":
			return func(a, b int) int { return a + b }
		case "multiply":
			return func(a, b int) int { return a * b }
		case "subtract":
			return func(a, b int) int { return a - b }
		default:
			return func(a, b int) int { return 0 }
		}
	}
	
	// Crear operaciones
	add := makeOperation("add")
	multiply := makeOperation("multiply")
	subtract := makeOperation("subtract")
	unknown := makeOperation("unknown")
	
	// Test operaciones
	if add(5, 3) != 8 {
		t.Errorf("add(5, 3) = %d; want 8", add(5, 3))
	}
	if multiply(4, 6) != 24 {
		t.Errorf("multiply(4, 6) = %d; want 24", multiply(4, 6))
	}
	if subtract(10, 4) != 6 {
		t.Errorf("subtract(10, 4) = %d; want 6", subtract(10, 4))
	}
	if unknown(5, 5) != 0 {
		t.Errorf("unknown(5, 5) = %d; want 0", unknown(5, 5))
	}
	
	t.Logf("Operations: add(5,3)=%d, multiply(4,6)=%d, subtract(10,4)=%d", 
		add(5, 3), multiply(4, 6), subtract(10, 4))
	t.Log("✓ Factory de funciones funciona correctamente")
}

// TestClosureChaining - Encadenamiento de closures
func TestClosureChaining(t *testing.T) {
	// Función que crea un pipeline de transformaciones
	makePipeline := func() func(int) func(int) func(int) int {
		return func(step1 int) func(int) func(int) int {
			return func(step2 int) func(int) int {
				return func(input int) int {
					return ((input + step1) * step2)
				}
			}
		}
	}
	
	// Crear pipeline: (x + 5) * 2
	pipeline := makePipeline()(5)(2)
	
	// Test pipeline
	if pipeline(10) != 30 {
		t.Errorf("pipeline(10) = %d; want 30", pipeline(10))
	}
	if pipeline(0) != 10 {
		t.Errorf("pipeline(0) = %d; want 10", pipeline(0))
	}
	
	// Crear otro pipeline: (x + 3) * 4
	pipeline2 := makePipeline()(3)(4)
	
	if pipeline2(2) != 20 {
		t.Errorf("pipeline2(2) = %d; want 20", pipeline2(2))
	}
	
	t.Log("Pipeline 1: (x + 5) * 2")
	t.Logf("  pipeline(10) = %d", pipeline(10))
	t.Logf("  pipeline(0) = %d", pipeline(0))
	t.Log("Pipeline 2: (x + 3) * 4")
	t.Logf("  pipeline2(2) = %d", pipeline2(2))
	t.Log("✓ Encadenamiento de closures funciona correctamente")
}

// TestClosureWithMap - Closure que maneja un map
func TestClosureWithMap(t *testing.T) {
	// Función que crea un cache con closures
	makeCache := func() (func(string, string), func(string) (string, bool)) {
		cache := make(map[string]string)
		
		set := func(key, value string) {
			cache[key] = value
		}
		
		get := func(key string) (string, bool) {
			value, exists := cache[key]
			return value, exists
		}
		
		return set, get
	}
	
	set, get := makeCache()
	
	// Test cache
	set("name", "Go")
	set("version", "1.20")
	
	// Test get existente
	if name, exists := get("name"); !exists || name != "Go" {
		t.Errorf("get('name') = (%q, %t); want ('Go', true)", name, exists)
	}
	
	if version, exists := get("version"); !exists || version != "1.20" {
		t.Errorf("get('version') = (%q, %t); want ('1.20', true)", version, exists)
	}
	
	// Test get no existente
	if value, exists := get("nonexistent"); exists || value != "" {
		t.Errorf("get('nonexistent') = (%q, %t); want ('', false)", value, exists)
	}
	
	t.Log("Cache operations:")
	t.Log("  set('name', 'Go')")
	t.Log("  set('version', '1.20')")
	t.Log("  get('name') = 'Go'")
	t.Log("  get('nonexistent') = not found")
	t.Log("✓ Closure con map funciona correctamente")
}