package main

import (
	"testing"
)

// TestDefer - Defer statements básico
func TestDefer(t *testing.T) {
	// Variable para rastrear el orden de ejecución
	var order []string

	func() {
		order = append(order, "start")

		defer func() {
			order = append(order, "defer 1")
		}()

		defer func() {
			order = append(order, "defer 2")
		}()

		order = append(order, "middle")

		defer func() {
			order = append(order, "defer 3")
		}()

		order = append(order, "end")
	}()

	// Los defer se ejecutan en orden LIFO (Last In, First Out)
	expected := []string{"start", "middle", "end", "defer 3", "defer 2", "defer 1"}

	if len(order) != len(expected) {
		t.Errorf("Longitud incorrecta: esperado %d, obtenido %d", len(expected), len(order))
	}

	for i, v := range expected {
		if i >= len(order) || order[i] != v {
			t.Errorf("En posición %d: esperado '%s', obtenido '%s'", i, v, order[i])
		}
	}

	t.Logf("Orden de ejecución: %v", order)
	t.Log("✓ Defer básico funciona correctamente")
}

// TestDeferWithReturn - Defer con valores de retorno
func TestDeferWithReturn(t *testing.T) {
	// Función que modifica el valor de retorno con defer
	getValue := func() (result int) {
		defer func() {
			result *= 2
		}()

		defer func() {
			result += 10
		}()

		return 5
	}

	result := getValue()
	// Ejecución: return 5 -> defer result += 10 (result = 15) -> defer result *= 2 (result = 30)
	expected := 30

	if result != expected {
		t.Errorf("Resultado incorrecto: esperado %d, obtenido %d", expected, result)
	}

	t.Logf("Resultado con defer modificando retorno: %d", result)
	t.Log("✓ Defer con modificación de retorno funciona correctamente")
}

// TestDeferWithPanic - Defer con panic
func TestDeferWithPanic(t *testing.T) {
	var cleanup bool

	func() {
		defer func() {
			if r := recover(); r != nil {
				cleanup = true
				t.Logf("Recuperado del panic: %v", r)
			}
		}()

		defer func() {
			t.Log("Defer ejecutado antes del recover")
		}()

		panic("¡Algo salió mal!")
	}()

	if !cleanup {
		t.Error("El cleanup no se ejecutó después del panic")
	}

	t.Log("✓ Defer con panic y recover funciona correctamente")
}

// TestDeferResourceCleanup - Defer para cleanup de recursos
func TestDeferResourceCleanup(t *testing.T) {
	// Simular manejo de recursos con defer
	type Resource struct {
		name   string
		closed bool
	}

	openResource := func(name string) *Resource {
		t.Logf("Abriendo recurso: %s", name)
		return &Resource{name: name, closed: false}
	}

	closeResource := func(r *Resource) {
		r.closed = true
		t.Logf("Cerrando recurso: %s", r.name)
	}

	var resources []*Resource

	func() {
		// Abrir múltiples recursos con defer para cleanup
		file1 := openResource("archivo1.txt")
		defer closeResource(file1)
		resources = append(resources, file1)

		file2 := openResource("archivo2.txt")
		defer closeResource(file2)
		resources = append(resources, file2)

		conn := openResource("database_connection")
		defer closeResource(conn)
		resources = append(resources, conn)

		// Simular trabajo con los recursos
		t.Log("Trabajando con los recursos...")

		// Los defer se ejecutarán automáticamente al salir de la función
	}()

	// Verificar que todos los recursos fueron cerrados
	for _, r := range resources {
		if !r.closed {
			t.Errorf("El recurso %s no fue cerrado", r.name)
		}
	}

	t.Logf("Todos los %d recursos fueron cerrados correctamente", len(resources))
	t.Log("✓ Defer para cleanup de recursos funciona correctamente")
}

// TestDeferInLoop - Defer en loops (comportamiento importante)
func TestDeferInLoop(t *testing.T) {
	// Problema común: defer en loop
	var results []int

	// Problema: todos los defer se ejecutan al final de la función
	func() {
		for i := 0; i < 3; i++ {
			defer func() {
				results = append(results, i) // ¡Captura la variable i!
			}()
		}
	}()

	// Todos capturan i=3 (valor final)
	expected := []int{3, 3, 3}

	if len(results) != len(expected) {
		t.Errorf("Longitud incorrecta: esperado %d, obtenido %d", len(expected), len(results))
	}

	for idx, v := range expected {
		if idx >= len(results) || results[idx] != v {
			t.Errorf("En posición %d: esperado %d, obtenido %d", idx, v, results[idx])
		}
	}

	t.Logf("Resultados problemáticos: %v", results)

	// Solución: capturar el valor correctamente
	var correctResults []int

	func() {
		for i := 0; i < 3; i++ {
			defer func(val int) {
				correctResults = append(correctResults, val)
			}(i) // Pasar i como argumento
		}
	}()

	expectedCorrect := []int{2, 1, 0} // Orden inverso por LIFO

	if len(correctResults) != len(expectedCorrect) {
		t.Errorf("Longitud incorrecta en solución: esperado %d, obtenido %d",
			len(expectedCorrect), len(correctResults))
	}

	for idx, v := range expectedCorrect {
		if idx >= len(correctResults) || correctResults[idx] != v {
			t.Errorf("En posición %d (solución): esperado %d, obtenido %d",
				idx, v, correctResults[idx])
		}
	}

	t.Logf("Resultados correctos: %v", correctResults)
	t.Log("✓ Defer en loops (problema y solución) demostrado correctamente")
}

// TestDeferPerformance - Consideraciones de rendimiento con defer
func TestDeferPerformance(t *testing.T) {
	// Medir tiempo sin defer
	iterations := 1000

	// Función simple sin defer
	simpleFunc := func() {
		x := 1
		x++
		_ = x
	}

	// Función con defer
	deferFunc := func() {
		defer func() {
			// Trabajo mínimo en defer
		}()
		x := 1
		x++
		_ = x
	}

	// Ejecutar ambas funciones
	for i := 0; i < iterations; i++ {
		simpleFunc()
	}

	for i := 0; i < iterations; i++ {
		deferFunc()
	}

	t.Logf("Ejecutadas %d iteraciones de cada función", iterations)
	t.Log("Nota: defer tiene un pequeño overhead, usar solo cuando sea necesario")
	t.Log("✓ Consideraciones de rendimiento con defer demostradas")
}

// TestMultipleDefers - Múltiples defer statements
func TestMultipleDefers(t *testing.T) {
	var executionOrder []string

	func() {
		defer func() { executionOrder = append(executionOrder, "cleanup 1") }()
		t.Log("Ejecutando paso 1")

		defer func() { executionOrder = append(executionOrder, "cleanup 2") }()
		t.Log("Ejecutando paso 2")

		defer func() { executionOrder = append(executionOrder, "cleanup 3") }()
		t.Log("Ejecutando paso 3")

		t.Log("Función principal completada")
	}()

	// Verificar orden LIFO
	expected := []string{"cleanup 3", "cleanup 2", "cleanup 1"}

	if len(executionOrder) != len(expected) {
		t.Errorf("Longitud incorrecta: esperado %d, obtenido %d",
			len(expected), len(executionOrder))
	}

	for i, v := range expected {
		if i >= len(executionOrder) || executionOrder[i] != v {
			t.Errorf("En posición %d: esperado '%s', obtenido '%s'",
				i, v, executionOrder[i])
		}
	}

	t.Logf("Orden de cleanup: %v", executionOrder)
	t.Log("✓ Múltiples defer statements funcionan correctamente")
}
