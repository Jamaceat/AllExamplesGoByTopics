package main

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

// TestBasicStatefulGoroutine - Gorrutina con estado básico
func TestBasicStatefulGoroutine(t *testing.T) {
	t.Run("Counter goroutine", func(t *testing.T) {
		// Canales para comunicación
		readCh := make(chan chan int)
		writeCh := make(chan int)
		done := make(chan bool)
		
		// Gorrutina que mantiene estado
		go func() {
			counter := 0
			for {
				select {
				case respCh := <-readCh:
					respCh <- counter
				case increment := <-writeCh:
					counter += increment
				case <-done:
					return
				}
			}
		}()
		
		// Test de escritura
		writeCh <- 5
		writeCh <- 3
		
		// Test de lectura
		respCh := make(chan int)
		readCh <- respCh
		result := <-respCh
		
		if result != 8 {
			t.Errorf("Expected 8, got %d", result)
		}
		
		// Más operaciones
		writeCh <- 2
		readCh <- respCh
		result = <-respCh
		
		if result != 10 {
			t.Errorf("Expected 10, got %d", result)
		}
		
		// Limpiar
		done <- true
		
		t.Logf("Counter goroutine final value: %d", result)
	})
	
	t.Run("Multi-operation goroutine", func(t *testing.T) {
		type Operation struct {
			Type   string
			Value  int
			Result chan int
		}
		
		opCh := make(chan Operation)
		done := make(chan bool)
		
		// Gorrutina con múltiples operaciones
		go func() {
			state := 0
			for {
				select {
				case op := <-opCh:
					switch op.Type {
					case "add":
						state += op.Value
						op.Result <- state
					case "multiply":
						state *= op.Value
						op.Result <- state
					case "get":
						op.Result <- state
					case "reset":
						state = 0
						op.Result <- state
					}
				case <-done:
					return
				}
			}
		}()
		
		// Test operaciones
		resultCh := make(chan int)
		
		// Add
		opCh <- Operation{Type: "add", Value: 5, Result: resultCh}
		result := <-resultCh
		if result != 5 {
			t.Errorf("Add failed: expected 5, got %d", result)
		}
		
		// Multiply
		opCh <- Operation{Type: "multiply", Value: 3, Result: resultCh}
		result = <-resultCh
		if result != 15 {
			t.Errorf("Multiply failed: expected 15, got %d", result)
		}
		
		// Get
		opCh <- Operation{Type: "get", Result: resultCh}
		result = <-resultCh
		if result != 15 {
			t.Errorf("Get failed: expected 15, got %d", result)
		}
		
		// Reset
		opCh <- Operation{Type: "reset", Result: resultCh}
		result = <-resultCh
		if result != 0 {
			t.Errorf("Reset failed: expected 0, got %d", result)
		}
		
		done <- true
		
		t.Log("Multi-operation goroutine works correctly")
	})
	
	t.Log("✓ Gorrutinas con estado básico funcionan correctamente")
}

// TestStatefulMap - Mapa con estado en gorrutina
func TestStatefulMap(t *testing.T) {
	type MapOperation struct {
		Type   string
		Key    string
		Value  interface{}
		Result chan interface{}
	}
	
	opCh := make(chan MapOperation)
	done := make(chan bool)
	
	// Gorrutina que mantiene un mapa
	go func() {
		data := make(map[string]interface{})
		
		for {
			select {
			case op := <-opCh:
				switch op.Type {
				case "set":
					data[op.Key] = op.Value
					op.Result <- nil
				case "get":
					value, exists := data[op.Key]
					if exists {
						op.Result <- value
					} else {
						op.Result <- nil
					}
				case "delete":
					delete(data, op.Key)
					op.Result <- nil
				case "exists":
					_, exists := data[op.Key]
					op.Result <- exists
				case "size":
					op.Result <- len(data)
				case "keys":
					keys := make([]string, 0, len(data))
					for k := range data {
						keys = append(keys, k)
					}
					op.Result <- keys
				}
			case <-done:
				return
			}
		}
	}()
	
	t.Run("Basic map operations", func(t *testing.T) {
		resultCh := make(chan interface{})
		
		// Set values
		opCh <- MapOperation{Type: "set", Key: "name", Value: "Alice", Result: resultCh}
		<-resultCh
		
		opCh <- MapOperation{Type: "set", Key: "age", Value: 30, Result: resultCh}
		<-resultCh
		
		// Get values
		opCh <- MapOperation{Type: "get", Key: "name", Result: resultCh}
		result := <-resultCh
		if result != "Alice" {
			t.Errorf("Expected 'Alice', got %v", result)
		}
		
		opCh <- MapOperation{Type: "get", Key: "age", Result: resultCh}
		result = <-resultCh
		if result != 30 {
			t.Errorf("Expected 30, got %v", result)
		}
		
		// Check size
		opCh <- MapOperation{Type: "size", Result: resultCh}
		size := <-resultCh
		if size != 2 {
			t.Errorf("Expected size 2, got %v", size)
		}
		
		t.Log("Basic map operations work correctly")
	})
	
	t.Run("Advanced map operations", func(t *testing.T) {
		resultCh := make(chan interface{})
		
		// Check existence
		opCh <- MapOperation{Type: "exists", Key: "name", Result: resultCh}
		exists := <-resultCh
		if exists != true {
			t.Error("Key 'name' should exist")
		}
		
		opCh <- MapOperation{Type: "exists", Key: "nonexistent", Result: resultCh}
		exists = <-resultCh
		if exists != false {
			t.Error("Key 'nonexistent' should not exist")
		}
		
		// Get keys
		opCh <- MapOperation{Type: "keys", Result: resultCh}
		keys := <-resultCh
		keysList := keys.([]string)
		if len(keysList) != 2 {
			t.Errorf("Expected 2 keys, got %d", len(keysList))
		}
		
		// Delete
		opCh <- MapOperation{Type: "delete", Key: "age", Result: resultCh}
		<-resultCh
		
		opCh <- MapOperation{Type: "size", Result: resultCh}
		size := <-resultCh
		if size != 1 {
			t.Errorf("Expected size 1 after delete, got %v", size)
		}
		
		t.Log("Advanced map operations work correctly")
	})
	
	done <- true
	t.Log("✓ Mapa con estado funciona correctamente")
}

// TestConcurrentAccess - Acceso concurrente a gorrutina con estado
func TestConcurrentAccess(t *testing.T) {
	type Request struct {
		ID     int
		Action string
		Value  int
		Result chan int
	}
	
	reqCh := make(chan Request)
	done := make(chan bool)
	
	// Gorrutina que maneja estado con acceso concurrente
	go func() {
		counter := 0
		processed := 0
		
		for {
			select {
			case req := <-reqCh:
				processed++
				switch req.Action {
				case "increment":
					counter += req.Value
					req.Result <- counter
				case "decrement":
					counter -= req.Value
					req.Result <- counter
				case "get":
					req.Result <- counter
				case "processed":
					req.Result <- processed
				}
			case <-done:
				return
			}
		}
	}()
	
	t.Run("Sequential access", func(t *testing.T) {
		// Acceso secuencial
		for i := 0; i < 10; i++ {
			resultCh := make(chan int)
			reqCh <- Request{ID: i, Action: "increment", Value: 1, Result: resultCh}
			result := <-resultCh
			
			expectedValue := i + 1
			if result != expectedValue {
				t.Errorf("Request %d: expected %d, got %d", i, expectedValue, result)
			}
		}
		
		t.Log("Sequential access works correctly")
	})
	
	t.Run("Concurrent access", func(t *testing.T) {
		numGoroutines := 100
		numOperations := 10
		
		var wg sync.WaitGroup
		
		// Lanzar múltiples gorrutinas que hacen operaciones
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				
				for j := 0; j < numOperations; j++ {
					resultCh := make(chan int)
					
					// Alternar entre incremento y decremento
					if (id+j)%2 == 0 {
						reqCh <- Request{ID: id*1000 + j, Action: "increment", Value: 1, Result: resultCh}
					} else {
						reqCh <- Request{ID: id*1000 + j, Action: "decrement", Value: 1, Result: resultCh}
					}
					
					// Esperar resultado
					<-resultCh
				}
			}(i)
		}
		
		// Esperar a que todas terminen
		wg.Wait()
		
		// Verificar estado final
		resultCh := make(chan int)
		reqCh <- Request{Action: "get", Result: resultCh}
		finalValue := <-resultCh
		
		reqCh <- Request{Action: "processed", Result: resultCh}
		totalProcessed := <-resultCh
		
		expectedProcessed := 10 + (numGoroutines * numOperations) // 10 del test anterior + operaciones concurrentes
		if totalProcessed != expectedProcessed {
			t.Errorf("Expected %d processed operations, got %d", expectedProcessed, totalProcessed)
		}
		
		t.Logf("Concurrent access: final value=%d, processed=%d", finalValue, totalProcessed)
	})
	
	done <- true
	t.Log("✓ Acceso concurrente funciona correctamente")
}

// TestStatefulCache - Cache con estado y TTL
func TestStatefulCache(t *testing.T) {
	type CacheItem struct {
		Value   interface{}
		Expires time.Time
	}
	
	type CacheOperation struct {
		Type   string
		Key    string
		Value  interface{}
		TTL    time.Duration
		Result chan interface{}
	}
	
	opCh := make(chan CacheOperation)
	done := make(chan bool)
	
	// Gorrutina que mantiene cache con TTL
	go func() {
		cache := make(map[string]CacheItem)
		
		// Ticker para limpiar elementos expirados
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		
		for {
			select {
			case op := <-opCh:
				now := time.Now()
				
				switch op.Type {
				case "set":
					expires := now.Add(op.TTL)
					cache[op.Key] = CacheItem{Value: op.Value, Expires: expires}
					op.Result <- nil
				
				case "get":
					item, exists := cache[op.Key]
					if exists && item.Expires.After(now) {
						op.Result <- item.Value
					} else {
						if exists {
							delete(cache, op.Key) // Limpiar expirado
						}
						op.Result <- nil
					}
				
				case "delete":
					delete(cache, op.Key)
					op.Result <- nil
				
				case "size":
					// Contar solo elementos no expirados
					count := 0
					for key, item := range cache {
						if item.Expires.After(now) {
							count++
						} else {
							delete(cache, key)
						}
					}
					op.Result <- count
				
				case "cleanup":
					// Limpiar elementos expirados
					cleaned := 0
					for key, item := range cache {
						if item.Expires.Before(now) {
							delete(cache, key)
							cleaned++
						}
					}
					op.Result <- cleaned
				}
			
			case <-ticker.C:
				// Limpieza automática periódica
				now := time.Now()
				for key, item := range cache {
					if item.Expires.Before(now) {
						delete(cache, key)
					}
				}
			
			case <-done:
				return
			}
		}
	}()
	
	t.Run("Basic cache operations", func(t *testing.T) {
		resultCh := make(chan interface{})
		
		// Set con TTL corto
		opCh <- CacheOperation{Type: "set", Key: "key1", Value: "value1", TTL: 200 * time.Millisecond, Result: resultCh}
		<-resultCh
		
		// Set con TTL largo
		opCh <- CacheOperation{Type: "set", Key: "key2", Value: "value2", TTL: 1 * time.Second, Result: resultCh}
		<-resultCh
		
		// Get inmediato
		opCh <- CacheOperation{Type: "get", Key: "key1", Result: resultCh}
		result := <-resultCh
		if result != "value1" {
			t.Errorf("Expected 'value1', got %v", result)
		}
		
		opCh <- CacheOperation{Type: "get", Key: "key2", Result: resultCh}
		result = <-resultCh
		if result != "value2" {
			t.Errorf("Expected 'value2', got %v", result)
		}
		
		// Verificar size
		opCh <- CacheOperation{Type: "size", Result: resultCh}
		size := <-resultCh
		if size != 2 {
			t.Errorf("Expected size 2, got %v", size)
		}
		
		t.Log("Basic cache operations work correctly")
	})
	
	t.Run("TTL expiration", func(t *testing.T) {
		resultCh := make(chan interface{})
		
		// Esperar a que key1 expire (TTL corto)
		time.Sleep(300 * time.Millisecond)
		
		// key1 debería haber expirado
		opCh <- CacheOperation{Type: "get", Key: "key1", Result: resultCh}
		result := <-resultCh
		if result != nil {
			t.Errorf("key1 should have expired, got %v", result)
		}
		
		// key2 debería seguir válida
		opCh <- CacheOperation{Type: "get", Key: "key2", Result: resultCh}
		result = <-resultCh
		if result != "value2" {
			t.Errorf("key2 should still be valid, got %v", result)
		}
		
		// Size debería ser 1
		opCh <- CacheOperation{Type: "size", Result: resultCh}
		size := <-resultCh
		if size != 1 {
			t.Errorf("Expected size 1 after expiration, got %v", size)
		}
		
		t.Log("TTL expiration works correctly")
	})
	
	t.Run("Manual cleanup", func(t *testing.T) {
		resultCh := make(chan interface{})
		
		// Agregar elementos que expiran rápidamente
		opCh <- CacheOperation{Type: "set", Key: "temp1", Value: "tempval1", TTL: 50 * time.Millisecond, Result: resultCh}
		<-resultCh
		opCh <- CacheOperation{Type: "set", Key: "temp2", Value: "tempval2", TTL: 50 * time.Millisecond, Result: resultCh}
		<-resultCh
		
		// Esperar expiración
		time.Sleep(100 * time.Millisecond)
		
		// Limpiar manualmente
		opCh <- CacheOperation{Type: "cleanup", Result: resultCh}
		cleaned := <-resultCh
		
		t.Logf("Cleaned %v expired items", cleaned)
		
		// Verificar size final
		opCh <- CacheOperation{Type: "size", Result: resultCh}
		size := <-resultCh
		
		t.Logf("Final cache size: %v", size)
	})
	
	done <- true
	t.Log("✓ Cache con estado y TTL funciona correctamente")
}

// TestStatefulWorkerPool - Pool de trabajadores con estado
func TestStatefulWorkerPool(t *testing.T) {
	type Task struct {
		ID     int
		Work   func() interface{}
		Result chan interface{}
	}
	
	type WorkerPool struct {
		taskCh   chan Task
		done     chan bool
		workers  int
		stats    chan map[string]int
	}
	
	createPool := func(numWorkers int) *WorkerPool {
		pool := &WorkerPool{
			taskCh:  make(chan Task, 100),
			done:    make(chan bool),
			workers: numWorkers,
			stats:   make(chan map[string]int),
		}
		
		// Estadísticas
		processed := 0
		active := 0
		
		// Gorrutina de estadísticas
		go func() {
			for {
				select {
				case pool.stats <- map[string]int{
					"processed": processed,
					"active":    active,
					"workers":   numWorkers,
				}:
				case <-pool.done:
					return
				}
			}
		}()
		
		// Workers
		for i := 0; i < numWorkers; i++ {
			go func(workerID int) {
				for {
					select {
					case task := <-pool.taskCh:
						active++
						result := task.Work()
						task.Result <- result
						active--
						processed++
					case <-pool.done:
						return
					}
				}
			}(i)
		}
		
		return pool
	}
	
	t.Run("Basic worker pool", func(t *testing.T) {
		pool := createPool(3)
		defer func() { pool.done <- true }()
		
		// Crear tareas
		numTasks := 10
		results := make([]chan interface{}, numTasks)
		
		for i := 0; i < numTasks; i++ {
			results[i] = make(chan interface{})
			taskID := i
			
			task := Task{
				ID: taskID,
				Work: func() interface{} {
					// Simular trabajo
					time.Sleep(10 * time.Millisecond)
					return fmt.Sprintf("Task %d completed", taskID)
				},
				Result: results[i],
			}
			
			pool.taskCh <- task
		}
		
		// Recoger resultados
		completedTasks := 0
		for i := 0; i < numTasks; i++ {
			select {
			case result := <-results[i]:
				t.Logf("Result: %v", result)
				completedTasks++
			case <-time.After(1 * time.Second):
				t.Error("Timeout waiting for task result")
			}
		}
		
		if completedTasks != numTasks {
			t.Errorf("Expected %d completed tasks, got %d", numTasks, completedTasks)
		}
		
		// Verificar estadísticas
		stats := <-pool.stats
		if stats["workers"] != 3 {
			t.Errorf("Expected 3 workers, got %d", stats["workers"])
		}
		
		t.Logf("Pool stats: %+v", stats)
	})
	
	t.Run("Concurrent task submission", func(t *testing.T) {
		pool := createPool(5)
		defer func() { pool.done <- true }()
		
		numGoroutines := 10
		tasksPerGoroutine := 5
		var wg sync.WaitGroup
		
		// Contador de tareas completadas
		completed := make(chan bool, numGoroutines*tasksPerGoroutine)
		
		// Lanzar gorrutinas que envían tareas
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(goroutineID int) {
				defer wg.Done()
				
				for j := 0; j < tasksPerGoroutine; j++ {
					resultCh := make(chan interface{})
					taskID := goroutineID*1000 + j
					
					task := Task{
						ID: taskID,
						Work: func() interface{} {
							// Trabajo con duración variable
							duration := time.Duration(rand.Intn(20)+5) * time.Millisecond
							time.Sleep(duration)
							return taskID
						},
						Result: resultCh,
					}
					
					pool.taskCh <- task
					
					// Esperar resultado
					<-resultCh
					completed <- true
				}
			}(i)
		}
		
		// Esperar todas las gorrutinas
		wg.Wait()
		
		// Contar tareas completadas
		totalCompleted := 0
		timeout := time.After(2 * time.Second)
		
		for {
			select {
			case <-completed:
				totalCompleted++
				if totalCompleted == numGoroutines*tasksPerGoroutine {
					goto done
				}
			case <-timeout:
				t.Errorf("Timeout: only %d/%d tasks completed", 
					totalCompleted, numGoroutines*tasksPerGoroutine)
				goto done
			}
		}
		
	done:
		expectedTotal := numGoroutines * tasksPerGoroutine
		if totalCompleted != expectedTotal {
			t.Errorf("Expected %d completed tasks, got %d", expectedTotal, totalCompleted)
		}
		
		// Estadísticas finales
		stats := <-pool.stats
		t.Logf("Final pool stats: %+v", stats)
		
		t.Log("Concurrent task submission works correctly")
	})
	
	t.Log("✓ Pool de trabajadores con estado funciona correctamente")
}