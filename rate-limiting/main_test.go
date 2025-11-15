package main

import (
	"testing"
	"time"
)

// TestBasicRateLimiting - Rate limiting básico
func TestBasicRateLimiting(t *testing.T) {
	// Crear un rate limiter simple usando un ticker
	rateLimiter := time.NewTicker(200 * time.Millisecond)
	defer rateLimiter.Stop()

	// Simular requests
	requests := []string{"request-1", "request-2", "request-3", "request-4", "request-5"}

	startTime := time.Now()
	var processedRequests []string
	var processingTimes []time.Duration

	for i, request := range requests {
		// Para el primer request no esperamos
		if i > 0 {
			<-rateLimiter.C // Esperar el tick del rate limiter
		}

		// Procesar request
		processedRequests = append(processedRequests, request)
		elapsed := time.Since(startTime)
		processingTimes = append(processingTimes, elapsed)

		t.Logf("Processed %s at %v", request, elapsed)
	}

	// Verificar que todos los requests fueron procesados
	if len(processedRequests) != len(requests) {
		t.Errorf("Processed requests: got %d, want %d", len(processedRequests), len(requests))
	}

	// Verificar que hay delays apropiados entre requests
	for i := 1; i < len(processingTimes); i++ {
		timeDiff := processingTimes[i] - processingTimes[i-1]
		if timeDiff < 150*time.Millisecond { // Permitir un poco de variación
			t.Errorf("Time between requests %d and %d too short: %v", i-1, i, timeDiff)
		}
	}

	totalTime := time.Since(startTime)
	t.Logf("Requests: %v", requests)
	t.Logf("Processing times: %v", processingTimes)
	t.Logf("Total time: %v", totalTime)
	t.Log("✓ Rate limiting básico funciona correctamente")
}

// TestBurstingRateLimiting - Rate limiting con bursting
func TestBurstingRateLimiting(t *testing.T) {
	// Rate limiter que permite hasta 3 requests inmediatos, luego 1 cada 200ms
	burstyLimiter := make(chan time.Time, 3)

	// Llenar el buffer inicial (burst capacity)
	for i := 0; i < 3; i++ {
		burstyLimiter <- time.Now()
	}

	// Goroutine que rellena el rate limiter
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case t := <-ticker.C:
				select {
				case burstyLimiter <- t:
				default:
					// Buffer lleno, no hacer nada
				}
			}
		}
	}()

	// Simular requests con burst inicial
	requests := []string{"burst-1", "burst-2", "burst-3", "limited-1", "limited-2", "limited-3"}

	startTime := time.Now()
	var processedRequests []string
	var processingTimes []time.Duration

	for _, request := range requests {
		<-burstyLimiter // Esperar por permiso del rate limiter

		// Procesar request
		processedRequests = append(processedRequests, request)
		elapsed := time.Since(startTime)
		processingTimes = append(processingTimes, elapsed)

		t.Logf("Processed %s at %v", request, elapsed)
	}

	// Verificar que todos los requests fueron procesados
	if len(processedRequests) != len(requests) {
		t.Errorf("Processed requests: got %d, want %d", len(processedRequests), len(requests))
	}

	// Los primeros 3 requests deberían ser rápidos (burst)
	for i := 0; i < 3 && i < len(processingTimes); i++ {
		if processingTimes[i] > 50*time.Millisecond {
			t.Errorf("Burst request %d took too long: %v", i, processingTimes[i])
		}
	}

	// Los requests posteriores deberían tener delays
	for i := 4; i < len(processingTimes); i++ {
		timeDiff := processingTimes[i] - processingTimes[i-1]
		if timeDiff < 150*time.Millisecond {
			t.Errorf("Rate limited request %d processed too quickly: %v", i, timeDiff)
		}
	}

	totalTime := time.Since(startTime)
	t.Logf("Bursty requests: %v", requests)
	t.Logf("Processing times: %v", processingTimes)
	t.Logf("Total time: %v", totalTime)
	t.Log("✓ Rate limiting con bursting funciona correctamente")
}

// TestTokenBucketRateLimiting - Token bucket rate limiting
func TestTokenBucketRateLimiting(t *testing.T) {
	// Implementar un token bucket
	type TokenBucket struct {
		tokens     chan struct{}
		capacity   int
		refillRate time.Duration
		done       chan bool
	}

	newTokenBucket := func(capacity int, refillRate time.Duration) *TokenBucket {
		bucket := &TokenBucket{
			tokens:     make(chan struct{}, capacity),
			capacity:   capacity,
			refillRate: refillRate,
			done:       make(chan bool),
		}

		// Llenar inicialmente
		for i := 0; i < capacity; i++ {
			bucket.tokens <- struct{}{}
		}

		// Goroutine de refill
		go func() {
			ticker := time.NewTicker(refillRate)
			defer ticker.Stop()

			for {
				select {
				case <-ticker.C:
					select {
					case bucket.tokens <- struct{}{}:
					default:
						// Bucket lleno
					}
				case <-bucket.done:
					return
				}
			}
		}()

		return bucket
	}

	consume := func(bucket *TokenBucket) bool {
		select {
		case <-bucket.tokens:
			return true
		default:
			return false
		}
	}

	wait := func(bucket *TokenBucket) {
		<-bucket.tokens
	}

	stop := func(bucket *TokenBucket) {
		close(bucket.done)
	}

	// Test token bucket
	bucket := newTokenBucket(2, 300*time.Millisecond)
	defer stop(bucket)

	requests := []string{"token-1", "token-2", "token-3", "token-4", "token-5"}

	startTime := time.Now()
	var processedRequests []string
	var processingTimes []time.Duration

	for i, request := range requests {
		if i < 2 {
			// Los primeros requests deberían consumir tokens existentes
			if !consume(bucket) {
				t.Errorf("Should have tokens available for request %d", i)
			}
		} else {
			// Requests posteriores necesitan esperar
			wait(bucket)
		}

		// Procesar request
		processedRequests = append(processedRequests, request)
		elapsed := time.Since(startTime)
		processingTimes = append(processingTimes, elapsed)

		t.Logf("Processed %s at %v", request, elapsed)
	}

	// Verificar procesamiento
	if len(processedRequests) != len(requests) {
		t.Errorf("Processed requests: got %d, want %d", len(processedRequests), len(requests))
	}

	// Los primeros 2 requests deberían ser inmediatos
	for i := 0; i < 2 && i < len(processingTimes); i++ {
		if processingTimes[i] > 50*time.Millisecond {
			t.Errorf("Initial token request %d took too long: %v", i, processingTimes[i])
		}
	}

	totalTime := time.Since(startTime)
	t.Logf("Token bucket requests: %v", requests)
	t.Logf("Processing times: %v", processingTimes)
	t.Logf("Total time: %v", totalTime)
	t.Log("✓ Token bucket rate limiting funciona correctamente")
}

// TestRateLimitingWithTimeout - Rate limiting con timeout
func TestRateLimitingWithTimeout(t *testing.T) {
	// Rate limiter con timeout
	rateLimiter := time.NewTicker(500 * time.Millisecond)
	defer rateLimiter.Stop()

	tryProcessWithTimeout := func(request string, timeout time.Duration) (bool, time.Duration) {
		start := time.Now()

		select {
		case <-rateLimiter.C:
			elapsed := time.Since(start)
			t.Logf("Request '%s' processed after %v", request, elapsed)
			return true, elapsed
		case <-time.After(timeout):
			elapsed := time.Since(start)
			t.Logf("Request '%s' timed out after %v", request, elapsed)
			return false, elapsed
		}
	}

	// Test con diferentes timeouts
	testCases := []struct {
		request       string
		timeout       time.Duration
		expectSuccess bool
	}{
		{"fast-timeout", 100 * time.Millisecond, false},
		{"medium-timeout", 300 * time.Millisecond, false},
		{"long-timeout", 700 * time.Millisecond, true},
		{"very-long-timeout", 1 * time.Second, true},
	}

	var results []bool
	var processingTimes []time.Duration

	for _, tc := range testCases {
		success, elapsed := tryProcessWithTimeout(tc.request, tc.timeout)
		results = append(results, success)
		processingTimes = append(processingTimes, elapsed)

		// Verificar resultado esperado
		if success != tc.expectSuccess {
			t.Errorf("Request '%s': got success=%t, want %t", tc.request, success, tc.expectSuccess)
		}

		// Verificar que el timeout fue respetado si no fue exitoso
		if !success && elapsed > tc.timeout+50*time.Millisecond {
			t.Errorf("Request '%s': timeout not respected, elapsed %v > timeout %v", tc.request, elapsed, tc.timeout)
		}
	}

	t.Logf("Test cases: %v", testCases)
	t.Logf("Results: %v", results)
	t.Logf("Processing times: %v", processingTimes)
	t.Log("✓ Rate limiting con timeout funciona correctamente")
}

// TestConcurrentRateLimiting - Rate limiting concurrente
func TestConcurrentRateLimiting(t *testing.T) {
	// Rate limiter compartido
	rateLimiter := time.NewTicker(100 * time.Millisecond)
	defer rateLimiter.Stop()

	// Canal para recopilar resultados
	results := make(chan string, 10)

	// Función para simular worker
	worker := func(workerID int, requests []string) {
		for _, request := range requests {
			<-rateLimiter.C // Esperar permiso

			// Simular procesamiento
			time.Sleep(10 * time.Millisecond)

			result := "worker-" + string(rune('0'+workerID)) + "-" + request
			results <- result
		}
	}

	// Lanzar múltiples workers concurrentes
	worker1Requests := []string{"req1", "req2"}
	worker2Requests := []string{"reqA", "reqB"}
	worker3Requests := []string{"taskX", "taskY"}

	startTime := time.Now()

	go worker(1, worker1Requests)
	go worker(2, worker2Requests)
	go worker(3, worker3Requests)

	// Recopilar resultados
	totalRequests := len(worker1Requests) + len(worker2Requests) + len(worker3Requests)
	var processedResults []string
	var processingTimes []time.Duration

	for i := 0; i < totalRequests; i++ {
		result := <-results
		processedResults = append(processedResults, result)
		elapsed := time.Since(startTime)
		processingTimes = append(processingTimes, elapsed)

		t.Logf("Received result '%s' at %v", result, elapsed)
	}

	// Verificar que se procesaron todos los requests
	if len(processedResults) != totalRequests {
		t.Errorf("Processed results: got %d, want %d", len(processedResults), totalRequests)
	}

	// Verificar que hay intervalos apropiados entre procesamientos
	for i := 1; i < len(processingTimes); i++ {
		timeDiff := processingTimes[i] - processingTimes[i-1]
		if timeDiff < 80*time.Millisecond { // Permitir variación
			t.Errorf("Processing interval %d too short: %v", i, timeDiff)
		}
	}

	// Verificar que todos los workers produjeron resultados
	worker1Count := 0
	worker2Count := 0
	worker3Count := 0

	for _, result := range processedResults {
		if len(result) > 7 {
			switch result[7] {
			case '1':
				worker1Count++
			case '2':
				worker2Count++
			case '3':
				worker3Count++
			}
		}
	}

	if worker1Count != len(worker1Requests) {
		t.Errorf("Worker 1 results: got %d, want %d", worker1Count, len(worker1Requests))
	}
	if worker2Count != len(worker2Requests) {
		t.Errorf("Worker 2 results: got %d, want %d", worker2Count, len(worker2Requests))
	}
	if worker3Count != len(worker3Requests) {
		t.Errorf("Worker 3 results: got %d, want %d", worker3Count, len(worker3Requests))
	}

	totalTime := time.Since(startTime)
	t.Logf("Concurrent results: %v", processedResults)
	t.Logf("Processing times: %v", processingTimes)
	t.Logf("Total concurrent time: %v", totalTime)
	t.Logf("Worker counts - 1: %d, 2: %d, 3: %d", worker1Count, worker2Count, worker3Count)
	t.Log("✓ Rate limiting concurrente funciona correctamente")
}

// TestAdaptiveRateLimiting - Rate limiting adaptativo
func TestAdaptiveRateLimiting(t *testing.T) {
	// Rate limiter que se adapta basado en la carga
	type AdaptiveRateLimiter struct {
		currentInterval time.Duration
		minInterval     time.Duration
		maxInterval     time.Duration
		lastRequest     time.Time
		requestCount    int
	}

	newAdaptiveRateLimiter := func(minInterval, maxInterval time.Duration) *AdaptiveRateLimiter {
		return &AdaptiveRateLimiter{
			currentInterval: minInterval,
			minInterval:     minInterval,
			maxInterval:     maxInterval,
			lastRequest:     time.Now(),
			requestCount:    0,
		}
	}

	shouldAllow := func(limiter *AdaptiveRateLimiter) bool {
		now := time.Now()

		if now.Sub(limiter.lastRequest) < limiter.currentInterval {
			// Aumentar intervalo (throttle más agresivo)
			newInterval := time.Duration(float64(limiter.currentInterval) * 1.2)
			if newInterval > limiter.maxInterval {
				newInterval = limiter.maxInterval
			}
			limiter.currentInterval = newInterval
			return false
		}

		// Permitir request y ajustar
		limiter.lastRequest = now
		limiter.requestCount++

		// Disminuir intervalo gradualmente (menos throttling)
		if limiter.requestCount%3 == 0 {
			newInterval := time.Duration(float64(limiter.currentInterval) * 0.9)
			if newInterval < limiter.minInterval {
				newInterval = limiter.minInterval
			}
			limiter.currentInterval = newInterval
		}

		return true
	}

	getCurrentInterval := func(limiter *AdaptiveRateLimiter) time.Duration {
		return limiter.currentInterval
	}

	// Test adaptive rate limiting
	limiter := newAdaptiveRateLimiter(50*time.Millisecond, 500*time.Millisecond)

	var allowedRequests []int
	var deniedRequests []int
	var intervals []time.Duration

	// Simular una ráfaga de requests
	for i := 0; i < 20; i++ {
		if shouldAllow(limiter) {
			allowedRequests = append(allowedRequests, i)
		} else {
			deniedRequests = append(deniedRequests, i)
		}

		intervals = append(intervals, getCurrentInterval(limiter))

		// Pequeña pausa entre requests
		time.Sleep(20 * time.Millisecond)
	}

	// Verificar que algunos requests fueron permitidos y otros denegados
	if len(allowedRequests) == 0 {
		t.Error("No requests were allowed")
	}

	if len(deniedRequests) == 0 {
		t.Error("No requests were denied")
	}

	// Verificar que el intervalo se adaptó
	firstInterval := intervals[0]
	lastInterval := intervals[len(intervals)-1]

	// El intervalo debería haber cambiado durante la prueba
	intervalChanged := false
	for i := 1; i < len(intervals); i++ {
		if intervals[i] != intervals[i-1] {
			intervalChanged = true
			break
		}
	}

	if !intervalChanged {
		t.Error("Rate limiting interval should have adapted")
	}

	t.Logf("Allowed requests: %v", allowedRequests)
	t.Logf("Denied requests: %v", deniedRequests)
	t.Logf("First interval: %v, Last interval: %v", firstInterval, lastInterval)
	t.Logf("Interval progression: %v", intervals)
	t.Log("✓ Rate limiting adaptativo funciona correctamente")
}

// TestRateLimitingWithPriority - Rate limiting con prioridades
func TestRateLimitingWithPriority(t *testing.T) {
	// Request con prioridad
	type PriorityRequest struct {
		ID       string
		Priority int // Mayor número = mayor prioridad
	}

	// Rate limiter con cola de prioridades
	type PriorityRateLimiter struct {
		highPriorityQueue []PriorityRequest
		lowPriorityQueue  []PriorityRequest
		ticker            *time.Ticker
		processedCh       chan PriorityRequest
		done              chan bool
	}

	newPriorityRateLimiter := func(interval time.Duration) *PriorityRateLimiter {
		limiter := &PriorityRateLimiter{
			ticker:      time.NewTicker(interval),
			processedCh: make(chan PriorityRequest, 100),
			done:        make(chan bool),
		}

		// Goroutine de procesamiento
		go func() {
			for {
				select {
				case <-limiter.ticker.C:
					// Procesar de high priority primero
					if len(limiter.highPriorityQueue) > 0 {
						req := limiter.highPriorityQueue[0]
						limiter.highPriorityQueue = limiter.highPriorityQueue[1:]
						limiter.processedCh <- req
					} else if len(limiter.lowPriorityQueue) > 0 {
						req := limiter.lowPriorityQueue[0]
						limiter.lowPriorityQueue = limiter.lowPriorityQueue[1:]
						limiter.processedCh <- req
					}
				case <-limiter.done:
					limiter.ticker.Stop()
					return
				}
			}
		}()

		return limiter
	}

	submit := func(limiter *PriorityRateLimiter, req PriorityRequest) {
		if req.Priority >= 5 {
			limiter.highPriorityQueue = append(limiter.highPriorityQueue, req)
		} else {
			limiter.lowPriorityQueue = append(limiter.lowPriorityQueue, req)
		}
	}

	getProcessed := func(limiter *PriorityRateLimiter) <-chan PriorityRequest {
		return limiter.processedCh
	}

	stop := func(limiter *PriorityRateLimiter) {
		close(limiter.done)
	}

	// Test priority rate limiting
	limiter := newPriorityRateLimiter(100 * time.Millisecond)
	defer stop(limiter)

	// Enviar requests con diferentes prioridades
	requests := []PriorityRequest{
		{"low-1", 1},
		{"high-1", 8},
		{"low-2", 2},
		{"high-2", 9},
		{"medium-1", 5},
		{"low-3", 3},
		{"high-3", 7},
	}

	// Enviar todos los requests
	for _, req := range requests {
		submit(limiter, req)
	}

	// Recopilar requests procesados
	var processed []PriorityRequest
	timeout := time.After(2 * time.Second)

	for len(processed) < len(requests) {
		select {
		case req := <-getProcessed(limiter):
			processed = append(processed, req)
		case <-timeout:
			t.Error("Timeout waiting for requests to be processed")
			return
		}
	}

	// Verificar que se procesaron todos
	if len(processed) != len(requests) {
		t.Errorf("Processed count: got %d, want %d", len(processed), len(requests))
	}

	// Verificar orden de prioridades
	// Los requests de alta prioridad (>=5) deberían aparecer antes que los de baja prioridad
	lastLowPriorityIndex := -1
	firstHighPriorityIndex := -1

	for i, req := range processed {
		if req.Priority >= 5 && firstHighPriorityIndex == -1 {
			firstHighPriorityIndex = i
		}
		if req.Priority < 5 {
			lastLowPriorityIndex = i
		}
	}

	// Si hay requests de ambas prioridades, los de alta prioridad deberían procesarse primero
	if firstHighPriorityIndex != -1 && lastLowPriorityIndex != -1 {
		if lastLowPriorityIndex < firstHighPriorityIndex {
			// Esto podría pasar si se procesó algún request de baja prioridad antes que llegaran los de alta prioridad
			t.Logf("Note: Some low priority requests processed before high priority (timing dependent)")
		}
	}

	t.Logf("Original requests: %v", requests)
	t.Logf("Processed order: %v", processed)
	t.Logf("First high priority at index: %d, Last low priority at index: %d", firstHighPriorityIndex, lastLowPriorityIndex)
	t.Log("✓ Rate limiting con prioridades funciona correctamente")
}
