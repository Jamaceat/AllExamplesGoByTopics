package main

import (
	"testing"
	"time"
)

// TestBasicSelect - Select básico con canales
func TestBasicSelect(t *testing.T) {
	// Crear canales para testing
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	// Enviar datos a los canales
	ch1 <- "from ch1"
	ch2 <- "from ch2"

	// Test select con múltiples cases listos
	receivedMessages := make([]string, 0, 2)

	// Primera selección
	select {
	case msg1 := <-ch1:
		receivedMessages = append(receivedMessages, msg1)
		t.Logf("Received from ch1: %s", msg1)
	case msg2 := <-ch2:
		receivedMessages = append(receivedMessages, msg2)
		t.Logf("Received from ch2: %s", msg2)
	}

	// Segunda selección (el otro canal)
	select {
	case msg1 := <-ch1:
		receivedMessages = append(receivedMessages, msg1)
		t.Logf("Received from ch1: %s", msg1)
	case msg2 := <-ch2:
		receivedMessages = append(receivedMessages, msg2)
		t.Logf("Received from ch2: %s", msg2)
	default:
		t.Log("No messages available")
	}

	// Verificar que recibimos mensajes
	if len(receivedMessages) != 2 {
		t.Errorf("Expected 2 messages, got %d", len(receivedMessages))
	}

	// Verificar que recibimos los mensajes correctos (en cualquier orden)
	expectedMessages := map[string]bool{
		"from ch1": false,
		"from ch2": false,
	}

	for _, msg := range receivedMessages {
		if _, exists := expectedMessages[msg]; exists {
			expectedMessages[msg] = true
		} else {
			t.Errorf("Unexpected message: %s", msg)
		}
	}

	for msg, received := range expectedMessages {
		if !received {
			t.Errorf("Did not receive expected message: %s", msg)
		}
	}

	t.Logf("Received messages: %v", receivedMessages)
	t.Log("✓ Select básico funciona correctamente")
}

// TestSelectWithDefault - Select con case default
func TestSelectWithDefault(t *testing.T) {
	// Canal sin buffer y sin datos
	ch := make(chan string)

	// Test con default - no debería bloquear
	var result string
	var defaultExecuted bool

	select {
	case msg := <-ch:
		result = msg
		t.Log("Received message (unexpected)")
	default:
		result = "default case"
		defaultExecuted = true
		t.Log("Default case executed")
	}

	if !defaultExecuted {
		t.Error("Default case should have been executed")
	}

	if result != "default case" {
		t.Errorf("Expected 'default case', got '%s'", result)
	}

	// Test sin default - enviar dato y luego recibir
	go func() {
		ch <- "async message"
	}()

	// Ahora el select debería recibir el mensaje
	select {
	case msg := <-ch:
		if msg != "async message" {
			t.Errorf("Expected 'async message', got '%s'", msg)
		}
		t.Logf("Received async message: %s", msg)
	default:
		t.Error("Should not execute default case when message is available")
	}

	t.Logf("First result: %s", result)
	t.Logf("Default executed: %t", defaultExecuted)
	t.Log("✓ Select con default funciona correctamente")
}

// TestSelectWithTimeout - Select con timeout
func TestSelectWithTimeout(t *testing.T) {
	// Canal que nunca recibirá datos
	ch := make(chan string)

	// Test 1: Timeout rápido
	var timedOut bool
	var received bool

	select {
	case msg := <-ch:
		received = true
		t.Logf("Received message: %s", msg)
	case <-time.After(100 * time.Millisecond):
		timedOut = true
		t.Log("Timeout occurred")
	}

	if !timedOut {
		t.Error("Should have timed out")
	}

	if received {
		t.Error("Should not have received message")
	}

	// Test 2: Mensaje antes del timeout
	fastCh := make(chan string, 1)
	fastCh <- "fast message"

	var fastReceived bool
	var fastTimedOut bool

	select {
	case msg := <-fastCh:
		fastReceived = true
		if msg != "fast message" {
			t.Errorf("Expected 'fast message', got '%s'", msg)
		}
		t.Logf("Received fast message: %s", msg)
	case <-time.After(100 * time.Millisecond):
		fastTimedOut = true
		t.Log("Fast test timed out (unexpected)")
	}

	if !fastReceived {
		t.Error("Should have received fast message")
	}

	if fastTimedOut {
		t.Error("Should not have timed out for fast message")
	}

	t.Logf("Slow timeout: %t, fast received: %t", timedOut, fastReceived)
	t.Log("✓ Select con timeout funciona correctamente")
}

// TestSelectMultipleChannels - Select con múltiples canales
func TestSelectMultipleChannels(t *testing.T) {
	// Crear múltiples canales
	stringCh := make(chan string, 2)
	intCh := make(chan int, 2)
	boolCh := make(chan bool, 2)

	// Enviar datos a diferentes canales
	stringCh <- "hello"
	intCh <- 42
	boolCh <- true
	stringCh <- "world"

	// Recopilar mensajes usando select
	var results []interface{}
	messagesReceived := 0
	maxMessages := 4

	for messagesReceived < maxMessages {
		select {
		case str := <-stringCh:
			results = append(results, str)
			messagesReceived++
			t.Logf("Received string: %s", str)
		case num := <-intCh:
			results = append(results, num)
			messagesReceived++
			t.Logf("Received int: %d", num)
		case flag := <-boolCh:
			results = append(results, flag)
			messagesReceived++
			t.Logf("Received bool: %t", flag)
		default:
			// No hay más mensajes disponibles
			t.Log("No more messages available")
			break
		}
	}

	// Verificar que recibimos todos los mensajes
	if len(results) != maxMessages {
		t.Errorf("Expected %d results, got %d", maxMessages, len(results))
	}

	// Verificar tipos de datos recibidos
	stringCount := 0
	intCount := 0
	boolCount := 0

	for _, result := range results {
		switch result.(type) {
		case string:
			stringCount++
		case int:
			intCount++
		case bool:
			boolCount++
		}
	}

	if stringCount != 2 {
		t.Errorf("Expected 2 strings, got %d", stringCount)
	}
	if intCount != 1 {
		t.Errorf("Expected 1 int, got %d", intCount)
	}
	if boolCount != 1 {
		t.Errorf("Expected 1 bool, got %d", boolCount)
	}

	t.Logf("Results: %v", results)
	t.Logf("String count: %d, Int count: %d, Bool count: %d", stringCount, intCount, boolCount)
	t.Log("✓ Select con múltiples canales funciona correctamente")
}

// TestSelectSendAndReceive - Select con send y receive
func TestSelectSendAndReceive(t *testing.T) {
	// Canal con buffer limitado
	ch := make(chan string, 2)

	// Test 1: Send cuando hay espacio
	var sendSuccessful bool
	var receiveSuccessful bool

	select {
	case ch <- "first message":
		sendSuccessful = true
		t.Log("Successfully sent first message")
	default:
		t.Error("Should be able to send to buffered channel")
	}

	if !sendSuccessful {
		t.Error("Send should have been successful")
	}

	// Test 2: Receive el mensaje
	select {
	case msg := <-ch:
		receiveSuccessful = true
		if msg != "first message" {
			t.Errorf("Expected 'first message', got '%s'", msg)
		}
		t.Logf("Successfully received: %s", msg)
	default:
		t.Error("Should be able to receive from channel with message")
	}

	if !receiveSuccessful {
		t.Error("Receive should have been successful")
	}

	// Test 3: Llenar el buffer
	ch <- "msg1"
	ch <- "msg2"

	// Ahora el canal está lleno, send debería ir al default
	var sendBlocked bool

	select {
	case ch <- "msg3":
		t.Error("Should not be able to send to full channel")
	default:
		sendBlocked = true
		t.Log("Send blocked as expected")
	}

	if !sendBlocked {
		t.Error("Send should have been blocked")
	}

	// Test 4: Receive para hacer espacio y luego send
	select {
	case msg := <-ch:
		t.Logf("Made space by receiving: %s", msg)
	default:
		t.Error("Should be able to receive from non-empty channel")
	}

	// Ahora debería poder enviar
	select {
	case ch <- "msg3":
		t.Log("Successfully sent after making space")
	default:
		t.Error("Should be able to send after making space")
	}

	t.Logf("Send successful: %t, Receive successful: %t, Send blocked: %t",
		sendSuccessful, receiveSuccessful, sendBlocked)
	t.Log("✓ Select con send y receive funciona correctamente")
}

// TestSelectWithGoroutines - Select coordinando goroutines
func TestSelectWithGoroutines(t *testing.T) {
	// Canales para comunicación
	workCh := make(chan string, 5)
	resultCh := make(chan string, 5)
	doneCh := make(chan bool)

	// Enviar trabajo
	work := []string{"task1", "task2", "task3", "task4", "task5"}
	for _, task := range work {
		workCh <- task
	}
	close(workCh)

	// Worker goroutine
	go func() {
		for {
			select {
			case task, ok := <-workCh:
				if !ok {
					// Canal cerrado, enviar señal de done
					doneCh <- true
					return
				}
				// Simular trabajo
				time.Sleep(10 * time.Millisecond)
				result := "completed: " + task
				resultCh <- result
			}
		}
	}()

	// Recopilar resultados
	var results []string
	var workerDone bool

	for {
		select {
		case result := <-resultCh:
			results = append(results, result)
			t.Logf("Received result: %s", result)
		case <-doneCh:
			workerDone = true
			t.Log("Worker finished")
		case <-time.After(1 * time.Second):
			t.Error("Timeout waiting for results")
			break
		}

		if workerDone && len(results) == len(work) {
			break
		}
	}

	// Verificar resultados
	if len(results) != len(work) {
		t.Errorf("Expected %d results, got %d", len(work), len(results))
	}

	if !workerDone {
		t.Error("Worker should have finished")
	}

	// Verificar que todos los trabajos fueron completados
	for i, expectedTask := range work {
		expectedResult := "completed: " + expectedTask
		found := false
		for _, result := range results {
			if result == expectedResult {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Missing result for task %d: %s", i, expectedTask)
		}
	}

	t.Logf("Work tasks: %v", work)
	t.Logf("Results: %v", results)
	t.Logf("Worker done: %t", workerDone)
	t.Log("✓ Select coordinando goroutines funciona correctamente")
}

// TestSelectRandomChoice - Select con elección aleatoria
func TestSelectRandomChoice(t *testing.T) {
	// Múltiples canales con datos disponibles
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)
	ch3 := make(chan string, 1)

	// Llenar todos los canales
	ch1 <- "choice1"
	ch2 <- "choice2"
	ch3 <- "choice3"

	// Ejecutar select múltiples veces para ver aleatoriedad
	choices := make(map[string]int)
	iterations := 50

	for i := 0; i < iterations; i++ {
		// Rellenar canales para cada iteración
		select {
		case <-ch1:
		default:
		}
		select {
		case <-ch2:
		default:
		}
		select {
		case <-ch3:
		default:
		}

		ch1 <- "choice1"
		ch2 <- "choice2"
		ch3 <- "choice3"

		// Select debería elegir aleatoriamente
		select {
		case choice := <-ch1:
			choices[choice]++
		case choice := <-ch2:
			choices[choice]++
		case choice := <-ch3:
			choices[choice]++
		}
	}

	// Verificar que se hicieron elecciones de todos los canales
	if len(choices) != 3 {
		t.Errorf("Expected 3 different choices, got %d", len(choices))
	}

	// Verificar que el total es correcto
	total := 0
	for choice, count := range choices {
		total += count
		t.Logf("Choice '%s': %d times", choice, count)
	}

	if total != iterations {
		t.Errorf("Expected total of %d, got %d", iterations, total)
	}

	// Verificar que hay cierta distribución (no todas las elecciones en un solo canal)
	for choice, count := range choices {
		if count == 0 {
			t.Errorf("Choice '%s' was never selected", choice)
		}
		if count == iterations {
			t.Errorf("Choice '%s' was selected every time (not random)", choice)
		}
	}

	t.Logf("Choice distribution over %d iterations: %v", iterations, choices)
	t.Log("✓ Select con elección aleatoria funciona correctamente")
}

// TestSelectNilChannel - Select con canales nil
func TestSelectNilChannel(t *testing.T) {
	var nilCh chan string
	activeCh := make(chan string, 1)

	// Enviar dato al canal activo
	activeCh <- "active message"

	// Select debería ignorar el canal nil
	var received string
	var nilChannelSelected bool

	select {
	case msg := <-nilCh:
		// Esto nunca debería ejecutarse
		nilChannelSelected = true
		received = msg
		t.Error("Nil channel should never be selected")
	case msg := <-activeCh:
		received = msg
		t.Logf("Received from active channel: %s", msg)
	default:
		t.Error("Should have received from active channel")
	}

	if nilChannelSelected {
		t.Error("Nil channel should not have been selected")
	}

	if received != "active message" {
		t.Errorf("Expected 'active message', got '%s'", received)
	}

	// Test 2: Solo canal nil con default
	var defaultExecuted bool

	select {
	case <-nilCh:
		t.Error("Nil channel should never be ready")
	default:
		defaultExecuted = true
		t.Log("Default case executed with nil channel")
	}

	if !defaultExecuted {
		t.Error("Default should have been executed")
	}

	// Test 3: Cerrar canal y ponerlo nil para "deshabilitarlo"
	dynamicCh := make(chan string, 1)
	dynamicCh <- "before nil"

	// Recibir y luego hacer nil
	msg := <-dynamicCh
	if msg != "before nil" {
		t.Errorf("Expected 'before nil', got '%s'", msg)
	}

	dynamicCh = nil // "Deshabilitar" el canal

	var receivedAfterNil bool
	select {
	case <-dynamicCh:
		receivedAfterNil = true
		t.Error("Should not receive from nil channel")
	default:
		t.Log("Correctly ignored nil channel")
	}

	if receivedAfterNil {
		t.Error("Should not have received from nil channel")
	}

	t.Logf("Received message: %s", received)
	t.Logf("Default executed: %t", defaultExecuted)
	t.Logf("Nil channel selected: %t", nilChannelSelected)
	t.Log("✓ Select con canales nil funciona correctamente")
}
