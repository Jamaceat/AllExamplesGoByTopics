package main

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// Job representa un trabajo a procesar
type Job struct {
	ID   int
	Data string
}

// Result representa el resultado de un trabajo
type Result struct {
	JobID  int
	Output string
	Error  error
}

// TestWorkerPools - Worker pools para procesamiento concurrente
func TestWorkerPools(t *testing.T) {
	// Channels para jobs y results
	jobs := make(chan Job, 100)
	results := make(chan Result, 100)

	numWorkers := 5
	numJobs := 20

	// Worker function
	worker := func(id int, jobs <-chan Job, results chan<- Result) {
		for job := range jobs {
			// Simular trabajo
			time.Sleep(50 * time.Millisecond)

			output := fmt.Sprintf("Worker %d processed job %d: %s", id, job.ID, job.Data)
			results <- Result{
				JobID:  job.ID,
				Output: output,
				Error:  nil,
			}

			t.Logf("Worker %d finished job %d", id, job.ID)
		}
	}

	// Iniciar workers
	var wg sync.WaitGroup
	start := time.Now()

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(workerID, jobs, results)
		}(w)
	}

	// Enviar jobs
	go func() {
		for j := 1; j <= numJobs; j++ {
			jobs <- Job{
				ID:   j,
				Data: fmt.Sprintf("data for job %d", j),
			}
		}
		close(jobs)
	}()

	// Recolectar results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Procesar results
	processedJobs := make(map[int]string)
	for result := range results {
		if result.Error != nil {
			t.Errorf("Job %d failed: %v", result.JobID, result.Error)
		} else {
			processedJobs[result.JobID] = result.Output
		}
	}

	elapsed := time.Since(start)
	t.Logf("Procesados %d jobs con %d workers en %v", numJobs, numWorkers, elapsed)

	// Verificaciones
	if len(processedJobs) != numJobs {
		t.Errorf("Expected %d processed jobs, got %d", numJobs, len(processedJobs))
	}

	// Verificar que se ejecutó concurrentemente
	// Si fuera secuencial: 20 jobs * 50ms = 1000ms
	// Con 5 workers: ~200ms (aproximadamente)
	maxExpectedTime := 400 * time.Millisecond // Dar margen para variabilidad
	if elapsed > maxExpectedTime {
		t.Errorf("Worker pool no parece estar trabajando concurrentemente: %v > %v", elapsed, maxExpectedTime)
	}

	t.Logf("✓ Worker pool procesó todos los jobs correctamente")
}

// TestWorkerPoolWithBufferedChannels - Worker pool con channels buffereados
func TestWorkerPoolWithBufferedChannels(t *testing.T) {
	const numJobs = 10
	const numWorkers = 3

	// Channels buffereados
	jobs := make(chan int, numJobs)
	results := make(chan string, numJobs)

	// Llenar jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Worker simple
	worker := func(workerID int) {
		for job := range jobs {
			// Simular trabajo variable
			time.Sleep(time.Duration(job*10) * time.Millisecond)
			result := fmt.Sprintf("Worker-%d processed job-%d", workerID, job)
			results <- result
		}
	}

	// Iniciar workers
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker(id)
		}(w)
	}

	// Esperar workers y cerrar results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Recoger resultados
	resultCount := 0
	for result := range results {
		resultCount++
		t.Logf("Received: %s", result)
	}

	if resultCount != numJobs {
		t.Errorf("Expected %d results, got %d", numJobs, resultCount)
	}

	t.Log("✓ Worker pool con channels buffereados funciona correctamente")
}
