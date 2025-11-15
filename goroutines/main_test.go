package main

import (
	"testing"
	"time"
)

// TestBasicGoroutines - Goroutines básicas
func TestBasicGoroutines(t *testing.T) {
	// Función para ejecutar en goroutine
	f := func(from string) {
		for i := 0; i < 3; i++ {
			t.Logf("%s: %d", from, i)
			time.Sleep(10 * time.Millisecond)
		}
	}

	// Llamada síncrona
	t.Log("=== Ejecución síncrona ===")
	start := time.Now()
	f("direct")
	syncTime := time.Since(start)

	// Llamadas con goroutines
	t.Log("=== Ejecución con goroutines ===")
	start = time.Now()
	go f("goroutine 1")
	go f("goroutine 2")

	// También se puede usar con funciones anónimas
	go func(msg string) {
		for i := 0; i < 3; i++ {
			t.Logf("%s: %d", msg, i)
			time.Sleep(10 * time.Millisecond)
		}
	}("goroutine 3")

	// Esperar a que terminen las goroutines
	time.Sleep(100 * time.Millisecond)
	asyncTime := time.Since(start)

	t.Logf("Tiempo síncrono: %v", syncTime)
	t.Logf("Tiempo con goroutines: %v", asyncTime)

	// Las goroutines deberían ser más rápidas que ejecución secuencial
	if asyncTime >= syncTime*3 {
		t.Errorf("Goroutines no están ejecutándose concurrentemente")
	}

	t.Log("✓ Goroutines básicas funcionan correctamente")
}

// TestGoroutineWithReturn - Goroutines con valores de retorno usando channels
func TestGoroutineWithReturn(t *testing.T) {
	// Channel para recibir resultado
	result := make(chan string)

	// Goroutine que calcula algo y envía resultado
	go func() {
		// Simular trabajo
		time.Sleep(50 * time.Millisecond)
		result <- "resultado calculado"
	}()

	// Recibir resultado
	res := <-result
	expected := "resultado calculado"
	if res != expected {
		t.Errorf("Expected '%s', got '%s'", expected, res)
	}

	t.Logf("Resultado recibido: %s", res)
	t.Log("✓ Goroutine con retorno funciona correctamente")
}
