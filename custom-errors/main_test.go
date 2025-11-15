package main

import (
	"testing"
)

// TestCustomError - Error personalizado
func TestCustomError(t *testing.T) {
	// Definir tipo de error personalizado
	type ValidationError struct {
		Field   string
		Value   interface{}
		Message string
	}

	// Implementar interfaz error
	errorString := func(e ValidationError) string {
		return e.Field + ": " + e.Message
	}

	// Crear error personalizado
	err := ValidationError{
		Field:   "age",
		Value:   -5,
		Message: "must be positive",
	}

	errorMsg := errorString(err)
	expected := "age: must be positive"

	if errorMsg != expected {
		t.Errorf("Error message: got %q, want %q", errorMsg, expected)
	}

	// Función que retorna error personalizado
	validateAge := func(age int) error {
		if age < 0 {
			return &ValidationError{
				Field:   "age",
				Value:   age,
				Message: "cannot be negative",
			}
		}
		if age > 150 {
			return &ValidationError{
				Field:   "age",
				Value:   age,
				Message: "unrealistic value",
			}
		}
		return nil
	}

	// Test casos válidos e inválidos
	if err := validateAge(25); err != nil {
		t.Errorf("Valid age should not return error: %v", err)
	}

	if err := validateAge(-5); err == nil {
		t.Error("Negative age should return error")
	}

	if err := validateAge(200); err == nil {
		t.Error("Unrealistic age should return error")
	}

	t.Logf("Custom error: %s", errorMsg)
	t.Log("✓ Error personalizado funciona correctamente")
}

// TestErrorWrapping - Envolver errores (simulado)
func TestErrorWrapping(t *testing.T) {
	// Simular wrapping de errores (sin fmt package)
	type WrappedError struct {
		Cause   error
		Context string
	}

	wrapError := func(err error, context string) error {
		if err == nil {
			return nil
		}
		return &WrappedError{
			Cause:   err,
			Context: context,
		}
	}

	errorString := func(e *WrappedError) string {
		if e.Cause != nil {
			return e.Context + ": " + e.Cause.Error()
		}
		return e.Context
	}

	// Error base
	type BaseError struct {
		msg string
	}

	baseErrorString := func(e *BaseError) string {
		return e.msg
	}

	originalErr := &BaseError{msg: "file not found"}

	// Envolver el error
	wrappedErr := wrapError(originalErr, "failed to read config").(*WrappedError)
	wrappedAgain := wrapError(wrappedErr, "application startup").(*WrappedError)

	// Verificar estructura
	if wrappedErr.Cause != originalErr {
		t.Error("Wrapped error should contain original error")
	}

	if wrappedAgain.Cause != wrappedErr {
		t.Error("Double wrapped error should contain wrapped error")
	}

	// Función para desenvolver
	unwrap := func(err error) error {
		if we, ok := err.(*WrappedError); ok {
			return we.Cause
		}
		return nil
	}

	// Test unwrapping
	unwrapped := unwrap(wrappedErr)
	if unwrapped != originalErr {
		t.Error("Unwrap should return original error")
	}

	t.Logf("Original: %s", baseErrorString(originalErr))
	t.Logf("Wrapped: %s", errorString(wrappedErr))
	t.Logf("Double wrapped: %s", errorString(wrappedAgain))
	t.Log("✓ Envolver errores funciona correctamente")
}

// TestErrorSentinel - Errores centinela
func TestErrorSentinel(t *testing.T) {
	// Definir errores centinela
	type SentinelError struct {
		msg string
	}

	sentinelErrorString := func(e *SentinelError) string {
		return e.msg
	}

	var (
		ErrNotFound     = &SentinelError{msg: "not found"}
		ErrUnauthorized = &SentinelError{msg: "unauthorized"}
		ErrInvalidInput = &SentinelError{msg: "invalid input"}
	)

	// Función que puede retornar diferentes errores centinela
	processRequest := func(userID int, action string) error {
		if userID <= 0 {
			return ErrInvalidInput
		}
		if userID == 999 {
			return ErrUnauthorized
		}
		if action == "delete" && userID != 1 {
			return ErrNotFound
		}
		return nil
	}

	// Test diferentes casos
	if err := processRequest(0, "read"); err != ErrInvalidInput {
		t.Errorf("Expected ErrInvalidInput, got %v", err)
	}

	if err := processRequest(999, "read"); err != ErrUnauthorized {
		t.Errorf("Expected ErrUnauthorized, got %v", err)
	}

	if err := processRequest(2, "delete"); err != ErrNotFound {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}

	if err := processRequest(1, "read"); err != nil {
		t.Errorf("Valid request should not return error, got %v", err)
	}

	// Función para verificar tipo de error
	isErrorType := func(err, target error) bool {
		return err == target
	}

	err := processRequest(999, "read")
	if !isErrorType(err, ErrUnauthorized) {
		t.Error("Should detect unauthorized error")
	}

	t.Logf("Sentinel errors defined: NotFound, Unauthorized, InvalidInput")
	t.Logf("Error matching works correctly")
	t.Log("✓ Errores centinela funcionan correctamente")
}

// TestErrorChaining - Cadena de errores
func TestErrorChaining(t *testing.T) {
	// Simular cadena de errores en diferentes capas
	type LayerError struct {
		Layer string
		Cause error
	}

	layerErrorString := func(e *LayerError) string {
		if e.Cause != nil {
			return e.Layer + ": " + e.Cause.Error()
		}
		return e.Layer + ": unknown error"
	}

	// Error en capa de base de datos
	dbError := &LayerError{
		Layer: "database",
		Cause: &SentinelError{msg: "connection timeout"},
	}

	// Error en capa de servicio
	serviceError := &LayerError{
		Layer: "service",
		Cause: dbError,
	}

	// Error en capa de API
	apiError := &LayerError{
		Layer: "api",
		Cause: serviceError,
	}

	// Función para encontrar error raíz
	findRootCause := func(err error) error {
		for {
			if le, ok := err.(*LayerError); ok && le.Cause != nil {
				err = le.Cause
			} else {
				break
			}
		}
		return err
	}

	rootCause := findRootCause(apiError)

	// El error raíz debe ser el SentinelError
	if se, ok := rootCause.(*SentinelError); !ok || se.msg != "connection timeout" {
		t.Errorf("Root cause should be connection timeout, got %v", rootCause)
	}

	// Función para verificar si error está en la cadena
	hasErrorInChain := func(err error, target string) bool {
		current := err
		for {
			if le, ok := current.(*LayerError); ok {
				if le.Layer == target {
					return true
				}
				current = le.Cause
			} else if se, ok := current.(*SentinelError); ok {
				return se.msg == target
			} else {
				break
			}
		}
		return false
	}

	if !hasErrorInChain(apiError, "database") {
		t.Error("Should find database layer in error chain")
	}

	if !hasErrorInChain(apiError, "connection timeout") {
		t.Error("Should find connection timeout in error chain")
	}

	t.Logf("Error chain: api -> service -> database -> connection timeout")
	t.Log("✓ Cadena de errores funciona correctamente")
}

// TestErrorRecovery - Recuperación de errores
func TestErrorRecovery(t *testing.T) {
	// Función que puede fallar pero tiene recuperación
	processWithRetry := func(attempts int, shouldFail bool) (result string, err error) {
		type ProcessError struct {
			attempt int
			msg     string
		}

		processErrorString := func(e *ProcessError) string {
			return e.msg
		}

		for i := 1; i <= attempts; i++ {
			// Simular procesamiento
			if shouldFail && i < attempts {
				// Fallar hasta el último intento
				err = &ProcessError{
					attempt: i,
					msg:     "temporary failure",
				}
				t.Logf("Attempt %d failed: %s", i, processErrorString(err.(*ProcessError)))
				continue
			}

			// Éxito en el último intento (o si no debe fallar)
			result = "success"
			err = nil
			t.Logf("Attempt %d succeeded", i)
			break
		}

		return result, err
	}

	// Test con recuperación exitosa
	result1, err1 := processWithRetry(3, true)
	if err1 != nil {
		t.Errorf("Should succeed after retries: %v", err1)
	}
	if result1 != "success" {
		t.Errorf("Result should be 'success', got %q", result1)
	}

	// Test sin necesidad de recuperación
	result2, err2 := processWithRetry(1, false)
	if err2 != nil {
		t.Errorf("Should succeed immediately: %v", err2)
	}
	if result2 != "success" {
		t.Errorf("Result should be 'success', got %q", result2)
	}

	// Test fallo completo
	result3, err3 := processWithRetry(2, true)
	if err3 == nil {
		t.Error("Should fail after all attempts")
	}
	if result3 != "" {
		t.Errorf("Failed result should be empty, got %q", result3)
	}

	t.Log("Recovery strategies:")
	t.Log("  - Retry with backoff: ✓")
	t.Log("  - Immediate success: ✓")
	t.Log("  - Complete failure: ✓")
	t.Log("✓ Recuperación de errores funciona correctamente")
}

type SentinelError struct {
	msg string
}

func (e *SentinelError) Error() string {
	return e.msg
}

// TestFileOperationErrors - Errores de operaciones de archivo
func TestFileOperationErrors(t *testing.T) {
	// Simular diferentes errores de archivo
	type FileOpError struct {
		Op   string
		Path string
		Err  error
	}

	fileOpErrorString := func(e *FileOpError) string {
		return e.Op + " " + e.Path + ": " + e.Err.Error()
	}

	// Función que simula operaciones de archivo
	readFile := func(path string) ([]byte, error) {
		// Simular diferentes errores
		if path == "" {
			return nil, &FileOpError{
				Op:   "read",
				Path: path,
				Err:  &SentinelError{msg: "invalid path"},
			}
		}

		if path == "/nonexistent/file.txt" {
			return nil, &FileOpError{
				Op:   "read",
				Path: path,
				Err:  &SentinelError{msg: "file not found"},
			}
		}

		if path == "/restricted/file.txt" {
			return nil, &FileOpError{
				Op:   "read",
				Path: path,
				Err:  &SentinelError{msg: "permission denied"},
			}
		}

		// Éxito simulado
		return []byte("file contents"), nil
	}

	// Test diferentes casos
	_, err1 := readFile("")
	if err1 == nil {
		t.Error("Empty path should return error")
	}

	_, err2 := readFile("/nonexistent/file.txt")
	if err2 == nil {
		t.Error("Nonexistent file should return error")
	}

	_, err3 := readFile("/restricted/file.txt")
	if err3 == nil {
		t.Error("Restricted file should return error")
	}

	data, err4 := readFile("/valid/file.txt")
	if err4 != nil {
		t.Errorf("Valid file should not return error: %v", err4)
	}
	if string(data) != "file contents" {
		t.Errorf("File contents: got %q, want %q", string(data), "file contents")
	}

	// Función para categorizar errores
	categorizeError := func(err error) string {
		if foe, ok := err.(*FileOpError); ok {
			if se, ok := foe.Err.(*SentinelError); ok {
				switch se.msg {
				case "file not found":
					return "NOT_FOUND"
				case "permission denied":
					return "ACCESS_DENIED"
				case "invalid path":
					return "INVALID_INPUT"
				}
			}
		}
		return "UNKNOWN"
	}

	category1 := categorizeError(err1)
	category2 := categorizeError(err2)
	category3 := categorizeError(err3)

	if category1 != "INVALID_INPUT" {
		t.Errorf("Error category 1: got %s, want INVALID_INPUT", category1)
	}
	if category2 != "NOT_FOUND" {
		t.Errorf("Error category 2: got %s, want NOT_FOUND", category2)
	}
	if category3 != "ACCESS_DENIED" {
		t.Errorf("Error category 3: got %s, want ACCESS_DENIED", category3)
	}

	t.Log("File operation errors:")
	t.Logf("  Empty path: %s", category1)
	t.Logf("  Nonexistent: %s", category2)
	t.Logf("  Restricted: %s", category3)
	t.Log("✓ Errores de operaciones de archivo funcionan correctamente")
}

// TestErrorContext - Contexto en errores
func TestErrorContext(t *testing.T) {
	// Error con contexto adicional
	type ContextualError struct {
		Operation string
		Context   map[string]interface{}
		Cause     error
	}

	contextualErrorString := func(e *ContextualError) string {
		msg := e.Operation
		if e.Cause != nil {
			msg += ": " + e.Cause.Error()
		}
		// Agregar contexto (simplificado)
		if e.Context != nil {
			msg += " [context available]"
		}
		return msg
	}

	// Función que agrega contexto a errores
	addContext := func(err error, operation string, context map[string]interface{}) error {
		if err == nil {
			return nil
		}
		return &ContextualError{
			Operation: operation,
			Context:   context,
			Cause:     err,
		}
	}

	// Simular error con contexto
	originalErr := &SentinelError{msg: "validation failed"}

	contextErr := addContext(originalErr, "user registration", map[string]interface{}{
		"user_id": 12345,
		"email":   "test@example.com",
		"ip":      "192.168.1.1",
	}).(*ContextualError)

	// Verificar estructura
	if contextErr.Operation != "user registration" {
		t.Errorf("Operation: got %s, want 'user registration'", contextErr.Operation)
	}

	if contextErr.Cause != originalErr {
		t.Error("Cause should be original error")
	}

	if contextErr.Context == nil {
		t.Error("Context should not be nil")
	}

	// Verificar algunos valores del contexto
	if userID, ok := contextErr.Context["user_id"].(int); !ok || userID != 12345 {
		t.Errorf("Context user_id: got %v, want 12345", contextErr.Context["user_id"])
	}

	errorMsg := contextualErrorString(contextErr)
	expectedParts := []string{"user registration", "validation failed", "context available"}

	for _, part := range expectedParts {
		found := false
		for i := 0; i <= len(errorMsg)-len(part); i++ {
			if errorMsg[i:i+len(part)] == part {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Error message should contain %q: %s", part, errorMsg)
		}
	}

	t.Logf("Contextual error: %s", errorMsg)
	t.Logf("Context keys: %d items", len(contextErr.Context))
	t.Log("✓ Contexto en errores funciona correctamente")
}
