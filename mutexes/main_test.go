package main

import (
	"sync"
	"testing"
	"time"
)

// TestMutex - Mutexes para acceso exclusivo
func TestMutex(t *testing.T) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	counter := 0
	numGoroutines := 100
	incrementsPerGoroutine := 100

	// Función que incrementa counter de forma segura
	safeIncrement := func() {
		defer wg.Done()
		for i := 0; i < incrementsPerGoroutine; i++ {
			mu.Lock()
			counter++
			mu.Unlock()
		}
	}

	// Iniciar goroutines
	wg.Add(numGoroutines)
	start := time.Now()

	for i := 0; i < numGoroutines; i++ {
		go safeIncrement()
	}

	wg.Wait()
	elapsed := time.Since(start)

	expectedValue := numGoroutines * incrementsPerGoroutine
	t.Logf("Counter final: %d (esperado: %d)", counter, expectedValue)
	t.Logf("Tiempo transcurrido: %v", elapsed)

	if counter != expectedValue {
		t.Errorf("Race condition detectada: expected %d, got %d", expectedValue, counter)
	}

	t.Log("✓ Mutex funciona correctamente - no race conditions")
}

// TestMutexWithoutLock - Demostrar race condition sin mutex
func TestMutexWithoutLock(t *testing.T) {
	var wg sync.WaitGroup
	unsafeCounter := 0
	numGoroutines := 50
	incrementsPerGoroutine := 50

	// Función que incrementa sin protección (race condition)
	unsafeIncrement := func() {
		defer wg.Done()
		for i := 0; i < incrementsPerGoroutine; i++ {
			// NO hay mutex aquí - race condition
			temp := unsafeCounter
			temp++
			unsafeCounter = temp
		}
	}

	// Iniciar goroutines
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go unsafeIncrement()
	}

	wg.Wait()

	expectedValue := numGoroutines * incrementsPerGoroutine
	t.Logf("Counter sin mutex: %d (esperado: %d)", unsafeCounter, expectedValue)

	// Es muy probable que haya race condition y el valor sea menor
	if unsafeCounter == expectedValue {
		t.Logf("⚠️  Nota: No se detectó race condition esta vez (puede variar)")
	} else {
		t.Logf("✓ Race condition demostrada: %d != %d", unsafeCounter, expectedValue)
	}
}
