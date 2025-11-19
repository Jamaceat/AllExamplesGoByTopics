package main

import (
	"errors"
	"fmt"
	"testing"
)

// ValidationError - Error personalizado para validaciones
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// WrappedError - Error que envuelve otro error
type WrappedError struct {
	Cause   error
	Context string
}

func (e WrappedError) Error() string {
	return fmt.Sprintf("%s: %s", e.Context, e.Cause.Error())
}

// SentinelError - Error centinela
type SentinelError struct {
	Message string
}

func (e SentinelError) Error() string {
	return e.Message
}

// Errores centinela predefinidos
var (
	ErrInvalidInput = SentinelError{Message: "invalid input"}
	ErrUnauthorized = SentinelError{Message: "unauthorized access"}
	ErrNotFound     = SentinelError{Message: "resource not found"}
)

// LayerError - Error por capas
type LayerError struct {
	Layer   string
	Message string
	Cause   error
}

func (e LayerError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %s", e.Layer, e.Message, e.Cause.Error())
	}
	return fmt.Sprintf("[%s] %s", e.Layer, e.Message)
}

// TestCustomError - Error personalizado básico
func TestCustomError(t *testing.T) {
	// Crear error personalizado
	err := ValidationError{
		Field:   "age",
		Value:   -5,
		Message: "must be positive",
	}

	expected := "age: must be positive"
	if err.Error() != expected {
		t.Errorf("Error message: got %q, want %q", err.Error(), expected)
	}

	// Función que retorna error personalizado
	validateAge := func(age int) error {
		if age < 0 {
			return ValidationError{
				Field:   "age",
				Value:   age,
				Message: "cannot be negative",
			}
		}
		if age > 150 {
			return ValidationError{
				Field:   "age",
				Value:   age,
				Message: "unrealistic value",
			}
		}
		return nil
	}

	// Test casos válidos
	if err := validateAge(25); err != nil {
		t.Errorf("Valid age should not return error: %v", err)
	}

	// Test casos inválidos
	if err := validateAge(-5); err == nil {
		t.Error("Negative age should return error")
	}

	if err := validateAge(200); err == nil {
		t.Error("Unrealistic age should return error")
	}

	t.Log("✓ Custom error funciona correctamente")
}

// TestErrorWrapping - Error wrapping
func TestErrorWrapping(t *testing.T) {
	// Error base
	baseErr := errors.New("connection refused")
	
	// Función para envolver errores
	wrapError := func(err error, context string) error {
		return WrappedError{
			Cause:   err,
			Context: context,
		}
	}

	// Envolver error
	wrappedErr := wrapError(baseErr, "failed to read config")
	wrappedAgain := wrapError(wrappedErr, "application startup")

	// Verificar mensajes
	expectedWrapped := "failed to read config: connection refused"
	if wrappedErr.Error() != expectedWrapped {
		t.Errorf("Wrapped error: got %q, want %q", wrappedErr.Error(), expectedWrapped)
	}

	expectedDoubleWrapped := "application startup: failed to read config: connection refused"
	if wrappedAgain.Error() != expectedDoubleWrapped {
		t.Errorf("Double wrapped error: got %q, want %q", wrappedAgain.Error(), expectedDoubleWrapped)
	}

	// Función para desenvolver errores
	unwrap := func(err error) error {
		if we, ok := err.(WrappedError); ok {
			return we.Cause
		}
		return nil
	}

	// Test unwrapping
	unwrapped := unwrap(wrappedErr)
	if unwrapped != baseErr {
		t.Errorf("Unwrap failed: got %v, want %v", unwrapped, baseErr)
	}

	t.Log("✓ Error wrapping funciona correctamente")
}

// TestSentinelErrors - Errores centinela
func TestSentinelErrors(t *testing.T) {
	// Función que usa errores centinela
	processRequest := func(userID int, action string) error {
		if userID <= 0 {
			return ErrInvalidInput
		}
		if userID > 100 {
			return ErrUnauthorized
		}
		if action == "delete" {
			return ErrNotFound
		}
		return nil
	}

	// Test errores centinela
	if err := processRequest(0, "read"); err != ErrInvalidInput {
		t.Errorf("Expected ErrInvalidInput, got %v", err)
	}

	if err := processRequest(999, "read"); err != ErrUnauthorized {
		t.Errorf("Expected ErrUnauthorized, got %v", err)
	}

	if err := processRequest(2, "delete"); err != ErrNotFound {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}

	// Test caso exitoso
	if err := processRequest(50, "read"); err != nil {
		t.Errorf("Valid request should not return error: %v", err)
	}

	// Función para verificar tipo de error
	isErrorType := func(err, target error) bool {
		return err == target
	}

	err := processRequest(999, "read")
	if !isErrorType(err, ErrUnauthorized) {
		t.Error("Should detect error type correctly")
	}

	t.Log("✓ Sentinel errors funcionan correctamente")
}

// TestLayeredErrors - Errores por capas
func TestLayeredErrors(t *testing.T) {
	// Crear errores por capas
	dbErr := LayerError{
		Layer:   "database",
		Message: "connection timeout",
	}

	serviceErr := LayerError{
		Layer:   "service",
		Message: "user validation failed",
		Cause:   dbErr,
	}

	controllerErr := LayerError{
		Layer:   "controller",
		Message: "request processing failed",
		Cause:   serviceErr,
	}

	// Verificar mensajes por capa
	expectedDB := "[database] connection timeout"
	if dbErr.Error() != expectedDB {
		t.Errorf("DB error: got %q, want %q", dbErr.Error(), expectedDB)
	}

	expectedService := "[service] user validation failed: [database] connection timeout"
	if serviceErr.Error() != expectedService {
		t.Errorf("Service error: got %q, want %q", serviceErr.Error(), expectedService)
	}

	expectedController := "[controller] request processing failed: [service] user validation failed: [database] connection timeout"
	if controllerErr.Error() != expectedController {
		t.Errorf("Controller error: got %q, want %q", controllerErr.Error(), expectedController)
	}

	t.Log("✓ Layered errors funcionan correctamente")
}

// TestErrorTypes - Diferentes tipos de errores
func TestErrorTypes(t *testing.T) {
	errors := []error{
		ValidationError{Field: "email", Message: "invalid format"},
		WrappedError{Context: "API call", Cause: errors.New("timeout")},
		ErrNotFound,
		LayerError{Layer: "auth", Message: "token expired"},
	}

	expectedMessages := []string{
		"email: invalid format",
		"API call: timeout", 
		"resource not found",
		"[auth] token expired",
	}

	for i, err := range errors {
		if err.Error() != expectedMessages[i] {
			t.Errorf("Error %d: got %q, want %q", i, err.Error(), expectedMessages[i])
		}
	}

	// Test type assertions
	for i, err := range errors {
		switch e := err.(type) {
		case ValidationError:
			if e.Field == "" {
				t.Errorf("ValidationError %d should have field", i)
			}
		case WrappedError:
			if e.Cause == nil {
				t.Errorf("WrappedError %d should have cause", i)
			}
		case SentinelError:
			if e.Message == "" {
				t.Errorf("SentinelError %d should have message", i)
			}
		case LayerError:
			if e.Layer == "" {
				t.Errorf("LayerError %d should have layer", i)
			}
		}
	}

	t.Log("✓ Error types funcionan correctamente")
}

// TestErrorHandlingPatterns - Patrones de manejo de errores
func TestErrorHandlingPatterns(t *testing.T) {
	// Patrón 1: Error checking con early return
	processFile := func(filename string) error {
		if filename == "" {
			return ValidationError{Field: "filename", Message: "cannot be empty"}
		}
		if filename == "forbidden" {
			return ErrUnauthorized
		}
		// Simular éxito
		return nil
	}

	// Test patrón early return
	if err := processFile(""); err == nil {
		t.Error("Empty filename should return error")
	}

	if err := processFile("forbidden"); err != ErrUnauthorized {
		t.Errorf("Forbidden file should return ErrUnauthorized, got %v", err)
	}

	if err := processFile("valid.txt"); err != nil {
		t.Errorf("Valid filename should not return error: %v", err)
	}

	// Patrón 2: Error aggregation
	validateUser := func(name, email string, age int) []error {
		var errs []error

		if name == "" {
			errs = append(errs, ValidationError{Field: "name", Message: "required"})
		}
		if email == "" {
			errs = append(errs, ValidationError{Field: "email", Message: "required"})
		}
		if age < 0 {
			errs = append(errs, ValidationError{Field: "age", Message: "must be positive"})
		}

		return errs
	}

	// Test error aggregation
	errs := validateUser("", "", -1)
	if len(errs) != 3 {
		t.Errorf("Expected 3 errors, got %d", len(errs))
	}

	validErrs := validateUser("John", "john@example.com", 25)
	if len(validErrs) != 0 {
		t.Errorf("Valid user should have no errors, got %d", len(validErrs))
	}

	t.Log("✓ Error handling patterns funcionan correctamente")
}