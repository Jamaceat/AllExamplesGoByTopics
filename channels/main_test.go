package main

import (
	"testing"
)

// TestBasicChannel - Canal básico
func TestBasicChannel(t *testing.T) {
	// Crear canal
	ch := make(chan string)

	// Goroutine que envía datos
	go func() {
		ch <- "Hello from goroutine!"
	}()

	// Recibir datos
	message := <-ch
	expected := "Hello from goroutine!"

	if message != expected {
		t.Errorf("Expected %q, got %q", expected, message)
	}

	t.Logf("Received message: %s", message)
	t.Log("✓ Canal básico funciona correctamente")
}

// TestBufferedChannel - Canal con buffer
func TestBufferedChannel(t *testing.T) {
	// Canal con buffer de 3 elementos
	ch := make(chan int, 3)

	// Enviar valores sin bloquear (hasta el límite del buffer)
	ch <- 1
	ch <- 2
	ch <- 3

	// Recibir valores
	val1 := <-ch
	val2 := <-ch
	val3 := <-ch

	if val1 != 1 || val2 != 2 || val3 != 3 {
		t.Errorf("Valores incorrectos: %d, %d, %d", val1, val2, val3)
	}

	t.Logf("Buffer channel values: %d, %d, %d", val1, val2, val3)
	t.Log("✓ Canal con buffer funciona correctamente")
}

// TestChannelDirection - Canales direccionales
func TestChannelDirection(t *testing.T) {
	// Canal bidireccional
	ch := make(chan string, 1)

	// Función que solo puede enviar
	sender := func(sendCh chan<- string, message string) {
		sendCh <- message
	}

	// Función que solo puede recibir
	receiver := func(recvCh <-chan string) string {
		return <-recvCh
	}

	// Test
	message := "Directional channel test"
	sender(ch, message)
	received := receiver(ch)

	if received != message {
		t.Errorf("Expected %q, got %q", message, received)
	}

	t.Logf("Sent: %s", message)
	t.Logf("Received: %s", received)
	t.Log("✓ Canales direccionales funcionan correctamente")
}

// TestChannelSelect - Select statement
func TestChannelSelect(t *testing.T) {
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	// Enviar a ch1
	ch1 <- "from channel 1"

	var received string
	var source int

	// Select - recibe del primer canal disponible
	select {
	case msg := <-ch1:
		received = msg
		source = 1
	case msg := <-ch2:
		received = msg
		source = 2
	default:
		received = "no channels ready"
		source = 0
	}

	if source != 1 {
		t.Errorf("Expected to receive from channel 1, got channel %d", source)
	}

	if received != "from channel 1" {
		t.Errorf("Expected 'from channel 1', got %q", received)
	}

	t.Logf("Received '%s' from channel %d", received, source)
	t.Log("✓ Select statement funciona correctamente")
}

// TestChannelClose - Cerrar canales
func TestChannelClose(t *testing.T) {
	ch := make(chan int, 3)

	// Enviar algunos valores
	ch <- 1
	ch <- 2
	ch <- 3

	// Cerrar canal
	close(ch)

	// Recibir todos los valores
	var values []int
	var totalReceived int

	for {
		val, ok := <-ch
		if !ok {
			break // Canal cerrado y vacío
		}
		values = append(values, val)
		totalReceived++
	}

	if totalReceived != 3 {
		t.Errorf("Expected 3 values, got %d", totalReceived)
	}

	expectedValues := []int{1, 2, 3}
	for i, val := range values {
		if val != expectedValues[i] {
			t.Errorf("Value %d: expected %d, got %d", i, expectedValues[i], val)
		}
	}

	t.Logf("Received values: %v", values)
	t.Log("✓ Cerrar canales funciona correctamente")
}

// TestChannelRange - Range sobre canal
func TestChannelRange(t *testing.T) {
	ch := make(chan int, 5)

	// Goroutine que envía valores y cierra el canal
	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	// Recibir usando range
	var received []int
	for val := range ch {
		received = append(received, val)
	}

	if len(received) != 5 {
		t.Errorf("Expected 5 values, got %d", len(received))
	}

	for i, val := range received {
		expected := i + 1
		if val != expected {
			t.Errorf("Position %d: expected %d, got %d", i, expected, val)
		}
	}

	t.Logf("Received via range: %v", received)
	t.Log("✓ Range sobre canal funciona correctamente")
}

// TestChannelWorkerPool - Pool de workers con canales
func TestChannelWorkerPool(t *testing.T) {
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	// Worker function
	worker := func(id int, jobs <-chan int, results chan<- int) {
		for job := range jobs {
			// Simular trabajo: duplicar el número
			result := job * 2
			results <- result
		}
	}

	// Iniciar 3 workers
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// Enviar trabajos
	numJobs := 5
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Recolectar resultados
	var allResults []int
	for r := 1; r <= numJobs; r++ {
		result := <-results
		allResults = append(allResults, result)
	}

	// Verificar que tenemos todos los resultados
	if len(allResults) != numJobs {
		t.Errorf("Expected %d results, got %d", numJobs, len(allResults))
	}

	// Verificar que todos los números fueron duplicados correctamente
	expectedSum := 0
	actualSum := 0
	for i := 1; i <= numJobs; i++ {
		expectedSum += i * 2
	}
	for _, result := range allResults {
		actualSum += result
	}

	if actualSum != expectedSum {
		t.Errorf("Sum mismatch: expected %d, got %d", expectedSum, actualSum)
	}

	t.Logf("Jobs processed: %d", numJobs)
	t.Logf("Results: %v", allResults)
	t.Logf("Sum verification: %d == %d", expectedSum, actualSum)
	t.Log("✓ Worker pool funciona correctamente")
}

// TestChannelTimeout - Timeout con canales
func TestChannelTimeout(t *testing.T) {
	ch := make(chan string, 1)

	// Función para simular timeout (sin usar time package)
	checkTimeout := func() bool {
		select {
		case msg := <-ch:
			t.Logf("Received: %s", msg)
			return false
		default:
			// No hay datos disponibles inmediatamente
			return true
		}
	}

	// Test 1: Canal vacío - debería timeout
	timedOut := checkTimeout()
	if !timedOut {
		t.Error("Expected timeout on empty channel")
	}

	// Test 2: Enviar dato y probar de nuevo
	ch <- "Hello timeout test"
	timedOut = checkTimeout()
	if timedOut {
		t.Error("Should not timeout when data is available")
	}

	t.Log("Timeout behavior:")
	t.Log("  - Empty channel: timeout ✓")
	t.Log("  - Channel with data: no timeout ✓")
	t.Log("✓ Timeout con canales funciona correctamente")
}

// TestChannelPingPong - Ping-pong entre goroutines
func TestChannelPingPong(t *testing.T) {
	ping := make(chan string, 1)
	pong := make(chan string, 1)

	// Función ping
	pingFunc := func() {
		ping <- "ping"
	}

	// Función pong
	pongFunc := func() {
		msg := <-ping
		if msg != "ping" {
			t.Errorf("Expected 'ping', got %q", msg)
		}
		pong <- "pong"
	}

	// Ejecutar
	go pingFunc()
	go pongFunc()

	// Recibir respuesta
	response := <-pong
	if response != "pong" {
		t.Errorf("Expected 'pong', got %q", response)
	}

	t.Log("Ping-pong sequence:")
	t.Log("  1. Sent 'ping'")
	t.Log("  2. Received 'pong'")
	t.Log("✓ Ping-pong entre goroutines funciona correctamente")
}

// TestChannelFanOut - Fan-out pattern
func TestChannelFanOut(t *testing.T) {
	source := make(chan int, 1)
	dest1 := make(chan int, 1)
	dest2 := make(chan int, 1)
	dest3 := make(chan int, 1)

	// Fan-out function
	fanOut := func() {
		value := <-source
		dest1 <- value
		dest2 <- value
		dest3 <- value
	}

	// Enviar valor
	testValue := 42
	source <- testValue

	// Ejecutar fan-out
	go fanOut()

	// Recibir de todos los destinos
	val1 := <-dest1
	val2 := <-dest2
	val3 := <-dest3

	if val1 != testValue || val2 != testValue || val3 != testValue {
		t.Errorf("Fan-out failed: got %d, %d, %d; expected %d, %d, %d", val1, val2, val3, testValue, testValue, testValue)
	}

	t.Logf("Fan-out: %d -> [%d, %d, %d]", testValue, val1, val2, val3)
	t.Log("✓ Fan-out pattern funciona correctamente")
}
