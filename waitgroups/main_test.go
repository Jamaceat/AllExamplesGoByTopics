package main

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// TestWaitGroups - WaitGroups para sincronización
func TestWaitGroups(t *testing.T) {
	var wg sync.WaitGroup
	results := make([]string, 0)
	var mu sync.Mutex

	// Función worker
	worker := func(id int) {
		defer wg.Done() // Decrementar contador al terminar

		// Simular trabajo
		time.Sleep(time.Duration(id*10) * time.Millisecond)

		// Agregar resultado de forma segura
		mu.Lock()
		results = append(results, fmt.Sprintf("Worker %d completed", id))
		mu.Unlock()

		t.Logf("Worker %d finished", id)
	}

	// Iniciar varios workers
	numWorkers := 5
	wg.Add(numWorkers) // Incrementar contador

	start := time.Now()
	for i := 1; i <= numWorkers; i++ {
		go worker(i)
	}

	// Esperar a que todos terminen
	wg.Wait()
	elapsed := time.Since(start)

	t.Logf("Todos los workers terminaron en %v", elapsed)
	t.Logf("Resultados: %v", results)

	// Verificar que todos los workers terminaron
	if len(results) != numWorkers {
		t.Errorf("Expected %d results, got %d", numWorkers, len(results))
	}

	// Verificar que se ejecutaron concurrentemente (no secuencialmente)
	// Si fuera secuencial tomaría al menos 150ms (10+20+30+40+50)
	expectedMinSequential := 150 * time.Millisecond
	if elapsed >= expectedMinSequential {
		t.Errorf("Workers parecen ejecutarse secuencialmente: %v >= %v", elapsed, expectedMinSequential)
	}

	t.Log("✓ WaitGroups funcionan correctamente")
}
