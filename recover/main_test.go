package main

import (
	"testing"
)

// TestBasicRecover - Recover básico
func TestBasicRecover(t *testing.T) {
	// Función que puede hacer panic
	riskyFunction := func() (result string, recovered bool) {
		defer func() {
			if r := recover(); r != nil {
				result = "recovered from panic"
				recovered = true
				t.Logf("Recovered from: %v", r)
			}
		}()
		
		// Simular panic
		panic("something went wrong")
		
		// Este código nunca se ejecutará
		return "normal execution", false
	}
	
	result, wasRecovered := riskyFunction()
	
	if !wasRecovered {
		t.Error("Function should have recovered from panic")
	}
	
	if result != "recovered from panic" {
		t.Errorf("Result: got %q, want %q", result, "recovered from panic")
	}
	
	t.Logf("Recovery result: %s", result)
	t.Log("✓ Recover básico funciona correctamente")
}

// TestRecoverWithCleanup - Recover con limpieza
func TestRecoverWithCleanup(t *testing.T) {
	// Simular recursos que necesitan limpieza
	var resourcesCleaned bool
	
	processWithCleanup := func(shouldPanic bool) (result string, panicked bool) {
		// Setup de recursos
		resource := "important resource"
		t.Logf("Resource allocated: %s", resource)
		
		defer func() {
			// Limpieza de recursos
			resourcesCleaned = true
			t.Log("Resources cleaned up")
			
			// Recover si hay panic
			if r := recover(); r != nil {
				panicked = true
				result = "panic recovered after cleanup"
				t.Logf("Panic recovered: %v", r)
			}
		}()
		
		if shouldPanic {
			panic("critical error occurred")
		}
		
		result = "normal completion"
		return result, false
	}
	
	// Test con panic
	result1, panicked1 := processWithCleanup(true)
	
	if !panicked1 {
		t.Error("Should have panicked and recovered")
	}
	
	if !resourcesCleaned {
		t.Error("Resources should have been cleaned up")
	}
	
	if result1 != "panic recovered after cleanup" {
		t.Errorf("Result after panic: got %q", result1)
	}
	
	// Reset para segundo test
	resourcesCleaned = false
	
	// Test sin panic
	result2, panicked2 := processWithCleanup(false)
	
	if panicked2 {
		t.Error("Should not have panicked")
	}
	
	if !resourcesCleaned {
		t.Error("Resources should still be cleaned up in normal case")
	}
	
	if result2 != "normal completion" {
		t.Errorf("Normal result: got %q", result2)
	}
	
	t.Log("Cleanup scenarios:")
	t.Logf("  With panic: %s", result1)
	t.Logf("  Normal: %s", result2)
	t.Log("✓ Recover con limpieza funciona correctamente")
}

// TestRecoverInGoroutine - Recover en goroutine
func TestRecoverInGoroutine(t *testing.T) {
	// Canal para comunicar resultados
	resultCh := make(chan string, 1)
	
	// Función que ejecuta en goroutine con recover
	safeGoroutine := func() {
		defer func() {
			if r := recover(); r != nil {
				resultCh <- "goroutine recovered"
				t.Logf("Goroutine recovered from: %v", r)
			}
		}()
		
		// Simular trabajo que puede fallar
		panic("goroutine panic")
		
		// Nunca se ejecuta
		resultCh <- "normal completion"
	}
	
	// Ejecutar goroutine
	go safeGoroutine()
	
	// Esperar resultado
	result := <-resultCh
	
	if result != "goroutine recovered" {
		t.Errorf("Goroutine result: got %q, want %q", result, "goroutine recovered")
	}
	
	t.Logf("Goroutine result: %s", result)
	t.Log("✓ Recover en goroutine funciona correctamente")
}

// TestRecoverPanicTypes - Diferentes tipos de panic
func TestRecoverPanicTypes(t *testing.T) {
	testCases := []struct {
		name      string
		panicVal  interface{}
		expected  string
	}{
		{"string panic", "error message", "string"},
		{"int panic", 42, "int"},
		{"bool panic", true, "bool"},
		{"nil panic", nil, "nil"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var recovered interface{}
			var panicType string
			
			func() {
				defer func() {
					if r := recover(); r != nil {
						recovered = r
						
						// Determinar tipo
						switch r.(type) {
						case string:
							panicType = "string"
						case int:
							panicType = "int"
						case bool:
							panicType = "bool"
						case nil:
							panicType = "nil"
						default:
							panicType = "unknown"
						}
					}
				}()
				
				panic(tc.panicVal)
			}()
			
			if recovered != tc.panicVal {
				t.Errorf("Recovered value: got %v, want %v", recovered, tc.panicVal)
			}
			
			if panicType != tc.expected {
				t.Errorf("Panic type: got %s, want %s", panicType, tc.expected)
			}
			
			t.Logf("Panic type %s: recovered %v", panicType, recovered)
		})
	}
	
	t.Log("✓ Diferentes tipos de panic funcionan correctamente")
}

// TestRecoverChain - Cadena de recover
func TestRecoverChain(t *testing.T) {
	var recoveryChain []string
	
	// Función nivel 3 (más profunda)
	level3 := func() {
		defer func() {
			if r := recover(); r != nil {
				recoveryChain = append(recoveryChain, "level3 recovered")
				t.Logf("Level 3 recovered: %v", r)
			}
		}()
		
		panic("deep panic")
	}
	
	// Función nivel 2
	level2 := func() {
		defer func() {
			if r := recover(); r != nil {
				recoveryChain = append(recoveryChain, "level2 recovered")
				t.Logf("Level 2 recovered: %v", r)
				// Re-panic para probar cadena
				panic("re-panic from level2")
			}
		}()
		
		level3()
	}
	
	// Función nivel 1 (top level)
	level1 := func() {
		defer func() {
			if r := recover(); r != nil {
				recoveryChain = append(recoveryChain, "level1 recovered")
				t.Logf("Level 1 recovered: %v", r)
			}
		}()
		
		level2()
	}
	
	// Ejecutar la cadena
	level1()
	
	// Verificar que solo level3 y level1 recuperaron
	expectedChain := []string{"level3 recovered", "level1 recovered"}
	
	if len(recoveryChain) != len(expectedChain) {
		t.Errorf("Recovery chain length: got %d, want %d", len(recoveryChain), len(expectedChain))
	}
	
	for i, step := range recoveryChain {
		if i < len(expectedChain) && step != expectedChain[i] {
			t.Errorf("Recovery step %d: got %s, want %s", i, step, expectedChain[i])
		}
	}
	
	t.Logf("Recovery chain: %v", recoveryChain)
	t.Log("✓ Cadena de recover funciona correctamente")
}

// TestRecoverWithReturnValues - Recover y valores de retorno
func TestRecoverWithReturnValues(t *testing.T) {
	// Función con valores de retorno nombrados
	processData := func(data string, shouldPanic bool) (result string, success bool, err error) {
		defer func() {
			if r := recover(); r != nil {
				result = ""
				success = false
				// Simular error (sin crear tipo Error complejo)
				err = &panicError{msg: "panic occurred"}
				t.Logf("Recovered in processData: %v", r)
			}
		}()
		
		if shouldPanic {
			panic("data processing failed")
		}
		
		result = "processed: " + data
		success = true
		err = nil
		return // retorna los valores nombrados
	}
	
	// Test con panic
	result1, success1, err1 := processData("test data", true)
	
	if result1 != "" {
		t.Errorf("Result after panic should be empty, got %q", result1)
	}
	
	if success1 {
		t.Error("Success should be false after panic")
	}
	
	if err1 == nil {
		t.Error("Error should not be nil after panic")
	}
	
	// Test sin panic
	result2, success2, err2 := processData("test data", false)
	
	if result2 != "processed: test data" {
		t.Errorf("Normal result: got %q", result2)
	}
	
	if !success2 {
		t.Error("Success should be true for normal execution")
	}
	
	if err2 != nil {
		t.Errorf("Error should be nil for normal execution: %v", err2)
	}
	
	t.Log("Return values with recover:")
	t.Logf("  Panic case: result=%q, success=%t, err=%v", result1, success1, err1)
	t.Logf("  Normal case: result=%q, success=%t, err=%v", result2, success2, err2)
	t.Log("✓ Recover con valores de retorno funciona correctamente")
}

// Tipo de error simple para el test
type panicError struct {
	msg string
}

func (e *panicError) Error() string {
	return "panic: " + e.msg
}

// TestRecoverConditional - Recover condicional
func TestRecoverConditional(t *testing.T) {
	// Función que solo recupera ciertos tipos de panic
	selectiveRecover := func(panicValue interface{}, shouldRecover bool) (result string, recovered bool) {
		defer func() {
			if r := recover(); r != nil {
				// Solo recuperar si es string y shouldRecover es true
				if strPanic, ok := r.(string); ok && shouldRecover {
					result = "recovered: " + strPanic
					recovered = true
					t.Logf("Selectively recovered: %s", strPanic)
				} else {
					// Re-panic si no queremos recuperar este tipo
					t.Logf("Re-panicking: %v", r)
					panic(r)
				}
			}
		}()
		
		panic(panicValue)
	}
	
	// Test recovery selectivo con string (debería recuperar)
	result1, recovered1 := selectiveRecover("string panic", true)
	
	if !recovered1 {
		t.Error("Should have recovered string panic")
	}
	
	if result1 != "recovered: string panic" {
		t.Errorf("Recovery result: got %q", result1)
	}
	
	// Test con recovery deshabilitado
	func() {
		defer func() {
			if r := recover(); r != nil {
				// Esperamos que re-panic llegue aquí
				if r != "string panic disabled" {
					t.Errorf("Re-panic value: got %v, want %s", r, "string panic disabled")
				}
				t.Log("Caught re-panic as expected")
			}
		}()
		
		selectiveRecover("string panic disabled", false)
	}()
	
	t.Logf("Selective recovery: %s", result1)
	t.Log("✓ Recover condicional funciona correctamente")
}

// TestRecoverWithDefer - Múltiples defer con recover
func TestRecoverWithDefer(t *testing.T) {
	var executionOrder []string
	
	multipleDefers := func(shouldPanic bool) (panicked bool) {
		defer func() {
			executionOrder = append(executionOrder, "defer 1")
			if r := recover(); r != nil {
				panicked = true
				executionOrder = append(executionOrder, "recovered in defer 1")
			}
		}()
		
		defer func() {
			executionOrder = append(executionOrder, "defer 2")
		}()
		
		defer func() {
			executionOrder = append(executionOrder, "defer 3")
		}()
		
		executionOrder = append(executionOrder, "main execution")
		
		if shouldPanic {
			panic("test panic")
		}
		
		return false
	}
	
	// Test con panic
	panicked1 := multipleDefers(true)
	
	if !panicked1 {
		t.Error("Should have detected panic")
	}
	
	expectedOrder := []string{
		"main execution",
		"defer 3",
		"defer 2", 
		"defer 1",
		"recovered in defer 1",
	}
	
	if len(executionOrder) != len(expectedOrder) {
		t.Errorf("Execution order length: got %d, want %d", len(executionOrder), len(expectedOrder))
	}
	
	for i, step := range executionOrder {
		if i < len(expectedOrder) && step != expectedOrder[i] {
			t.Errorf("Execution step %d: got %s, want %s", i, step, expectedOrder[i])
		}
	}
	
	t.Logf("Execution order: %v", executionOrder)
	t.Log("✓ Múltiples defer con recover funcionan correctamente")
}