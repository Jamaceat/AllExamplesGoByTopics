package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestAtomicCounters - Contadores atómicos
func TestAtomicCounters(t *testing.T) {
	var counter int64
	var wg sync.WaitGroup
	numGoroutines := 100
	incrementsPerGoroutine := 1000

	// Función que incrementa usando operaciones atómicas
	atomicIncrement := func() {
		defer wg.Done()
		for i := 0; i < incrementsPerGoroutine; i++ {
			atomic.AddInt64(&counter, 1)
		}
	}

	// Iniciar goroutines
	wg.Add(numGoroutines)
	start := time.Now()

	for i := 0; i < numGoroutines; i++ {
		go atomicIncrement()
	}

	wg.Wait()
	elapsed := time.Since(start)

	finalValue := atomic.LoadInt64(&counter)
	expectedValue := int64(numGoroutines * incrementsPerGoroutine)

	t.Logf("Counter atómico: %d (esperado: %d)", finalValue, expectedValue)
	t.Logf("Tiempo transcurrido: %v", elapsed)

	if finalValue != expectedValue {
		t.Errorf("Atomic operations fallaron: expected %d, got %d", expectedValue, finalValue)
	}

	t.Log("✓ Atomic counters funcionan correctamente")
}

// TestAtomicOperations - Diferentes operaciones atómicas
func TestAtomicOperations(t *testing.T) {
	var value int64 = 100

	// Add
	result := atomic.AddInt64(&value, 50)
	if result != 150 {
		t.Errorf("AddInt64: expected 150, got %d", result)
	}
	t.Logf("After Add(50): %d", result)

	// Load
	loaded := atomic.LoadInt64(&value)
	if loaded != 150 {
		t.Errorf("LoadInt64: expected 150, got %d", loaded)
	}
	t.Logf("Loaded value: %d", loaded)

	// Store
	atomic.StoreInt64(&value, 200)
	stored := atomic.LoadInt64(&value)
	if stored != 200 {
		t.Errorf("StoreInt64: expected 200, got %d", stored)
	}
	t.Logf("After Store(200): %d", stored)

	// Swap
	old := atomic.SwapInt64(&value, 300)
	if old != 200 {
		t.Errorf("SwapInt64 old value: expected 200, got %d", old)
	}
	new := atomic.LoadInt64(&value)
	if new != 300 {
		t.Errorf("SwapInt64 new value: expected 300, got %d", new)
	}
	t.Logf("After Swap(300): old=%d, new=%d", old, new)

	// Compare and Swap
	swapped := atomic.CompareAndSwapInt64(&value, 300, 400)
	if !swapped {
		t.Error("CompareAndSwapInt64 should have succeeded")
	}
	final := atomic.LoadInt64(&value)
	if final != 400 {
		t.Errorf("After CAS: expected 400, got %d", final)
	}
	t.Logf("After CompareAndSwap(300->400): %d", final)

	// Compare and Swap que falla
	swapped2 := atomic.CompareAndSwapInt64(&value, 999, 500)
	if swapped2 {
		t.Error("CompareAndSwapInt64 should have failed")
	}
	unchanged := atomic.LoadInt64(&value)
	if unchanged != 400 {
		t.Errorf("Value should be unchanged: expected 400, got %d", unchanged)
	}
	t.Logf("Failed CAS - value unchanged: %d", unchanged)

	t.Log("✓ Operaciones atómicas funcionan correctamente")
}
