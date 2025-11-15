package main

import (
	"errors"
	"fmt"
	"testing"
)

// ValidationError - Error personalizado para validaciones
type ValidationError struct {
	Field string
	Value string
	Rule  string
}

// Error - Implementa la interfaz error
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validación falló en campo '%s': valor '%s' no cumple la regla '%s'",
		e.Field, e.Value, e.Rule)
}

// TemporaryError - Error temporal personalizado
type TemporaryError struct {
	message string
}

func (e TemporaryError) Error() string {
	return e.message
}

func (e TemporaryError) Temporary() bool {
	return true
}

// TestBasicErrors - Errores básicos en Go
func TestBasicErrors(t *testing.T) {
	// Función que puede devolver un error
	divide := func(a, b int) (int, error) {
		if b == 0 {
			return 0, errors.New("división por cero")
		}
		return a / b, nil
	}

	// Test caso exitoso
	result, err := divide(10, 2)
	if err != nil {
		t.Errorf("No debería haber error: %v", err)
	}
	if result != 5 {
		t.Errorf("Resultado incorrecto: esperado 5, obtenido %d", result)
	}
	t.Logf("División exitosa: 10/2 = %d", result)

	// Test caso con error
	_, err = divide(10, 0)
	if err == nil {
		t.Error("Debería haber un error para división por cero")
	}
	if err.Error() != "división por cero" {
		t.Errorf("Mensaje de error incorrecto: %v", err)
	}
	t.Logf("Error capturado correctamente: %v", err)

	t.Log("✓ Errores básicos funcionan correctamente")
}

// TestErrorFormatting - Formateo de errores
func TestErrorFormatting(t *testing.T) {
	// Crear errores con fmt.Errorf
	name := "archivo.txt"
	line := 42

	err1 := fmt.Errorf("no se pudo abrir el archivo: %s", name)
	err2 := fmt.Errorf("error de sintaxis en línea %d", line)
	err3 := fmt.Errorf("error envolviendo otro error: %w", err1)

	// Verificar mensajes
	if err1.Error() != "no se pudo abrir el archivo: archivo.txt" {
		t.Errorf("Error 1 incorrecto: %v", err1)
	}

	if err2.Error() != "error de sintaxis en línea 42" {
		t.Errorf("Error 2 incorrecto: %v", err2)
	}

	// Verificar error wrapping
	if !errors.Is(err3, err1) {
		t.Error("err3 debería contener err1")
	}

	t.Logf("Error 1: %v", err1)
	t.Logf("Error 2: %v", err2)
	t.Logf("Error 3 (wrapped): %v", err3)

	t.Log("✓ Formateo de errores funciona correctamente")
}

// TestCustomErrors - Errores personalizados
func TestCustomErrors(t *testing.T) {
	// Función que usa el error personalizado
	validateAge := func(age int) error {
		if age < 0 {
			return &ValidationError{
				Field: "age",
				Value: fmt.Sprintf("%d", age),
				Rule:  "debe ser no negativo",
			}
		}
		if age > 150 {
			return &ValidationError{
				Field: "age",
				Value: fmt.Sprintf("%d", age),
				Rule:  "debe ser menor a 150",
			}
		}
		return nil
	}

	// Test casos válidos
	err := validateAge(25)
	if err != nil {
		t.Errorf("No debería haber error para edad válida: %v", err)
	}

	// Test casos inválidos
	err = validateAge(-5)
	if err == nil {
		t.Error("Debería haber error para edad negativa")
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Error("El error debería ser de tipo ValidationError")
	} else {
		if validationErr.Field != "age" {
			t.Errorf("Campo incorrecto: esperado 'age', obtenido '%s'", validationErr.Field)
		}
		t.Logf("Error de validación capturado: %v", validationErr)
	}

	err = validateAge(200)
	if err == nil {
		t.Error("Debería haber error para edad muy alta")
	}
	t.Logf("Error para edad alta: %v", err)

	t.Log("✓ Errores personalizados funcionan correctamente")
}

// TestErrorWrapping - Wrapping y unwrapping de errores
func TestErrorWrapping(t *testing.T) {
	// Error base
	baseErr := errors.New("error de conexión a la base de datos")

	// Envolver errores
	wrappedErr := fmt.Errorf("error en la capa de servicio: %w", baseErr)
	doubleWrappedErr := fmt.Errorf("error en la capa de controlador: %w", wrappedErr)

	// Verificar que errors.Is funciona a través de los wrappers
	if !errors.Is(doubleWrappedErr, baseErr) {
		t.Error("errors.Is debería encontrar el error base")
	}

	if !errors.Is(doubleWrappedErr, wrappedErr) {
		t.Error("errors.Is debería encontrar el error wrapped")
	}

	// Verificar unwrapping manual
	unwrapped := errors.Unwrap(wrappedErr)
	if unwrapped != baseErr {
		t.Errorf("Unwrap incorrecto: esperado '%v', obtenido '%v'", baseErr, unwrapped)
	}

	t.Logf("Error base: %v", baseErr)
	t.Logf("Error wrapped: %v", wrappedErr)
	t.Logf("Error double wrapped: %v", doubleWrappedErr)

	t.Log("✓ Wrapping y unwrapping de errores funciona correctamente")
}

// TestErrorHandlingPatterns - Patrones comunes de manejo de errores
func TestErrorHandlingPatterns(t *testing.T) {
	// Patrón 1: Return early on error
	processData := func(data string) (string, error) {
		if data == "" {
			return "", errors.New("datos vacíos")
		}

		// Simular procesamiento que puede fallar
		if data == "invalid" {
			return "", errors.New("datos inválidos")
		}

		return "processed: " + data, nil
	}

	processStep1 := func() error {
		return nil // Simular éxito
	}

	processStep2 := func() error {
		return errors.New("error en paso 2")
	}

	// Patrón 2: Múltiples errores
	multipleOperations := func() error {
		if err := processStep1(); err != nil {
			return fmt.Errorf("falló paso 1: %w", err)
		}

		if err := processStep2(); err != nil {
			return fmt.Errorf("falló paso 2: %w", err)
		}

		return nil
	}

	// Test patrón 1
	result, err := processData("hello")
	if err != nil {
		t.Errorf("No debería fallar con datos válidos: %v", err)
	}
	if result != "processed: hello" {
		t.Errorf("Resultado incorrecto: %s", result)
	}

	_, err = processData("")
	if err == nil {
		t.Error("Debería fallar con datos vacíos")
	}

	_, err = processData("invalid")
	if err == nil {
		t.Error("Debería fallar con datos inválidos")
	}

	// Test patrón 2
	err = multipleOperations()
	if err == nil {
		t.Error("multipleOperations debería fallar")
	}
	if !errors.Is(err, errors.New("error en paso 2")) {
		t.Logf("Error de múltiples operaciones: %v", err)
	}

	t.Log("✓ Patrones de manejo de errores funcionan correctamente")
}

// TestErrorTypes - Diferentes tipos de errores
func TestErrorTypes(t *testing.T) {
	// Error simple
	simpleErr := errors.New("error simple")

	// Error con contexto
	contextErr := fmt.Errorf("error con contexto: operación=%s, id=%d", "delete", 123)

	// Error temporal (simulado)
	tempErr := TemporaryError{message: "error temporal de red"}

	// Verificar tipos
	if simpleErr.Error() != "error simple" {
		t.Errorf("Error simple incorrecto: %v", simpleErr)
	}

	if contextErr.Error() != "error con contexto: operación=delete, id=123" {
		t.Errorf("Error con contexto incorrecto: %v", contextErr)
	}

	// Verificar interfaz personalizada
	if !tempErr.Temporary() {
		t.Error("Error temporal debería reportar Temporary() == true")
	}

	t.Logf("Error simple: %v", simpleErr)
	t.Logf("Error con contexto: %v", contextErr)
	t.Logf("Error temporal: %v (es temporal: %t)", tempErr, tempErr.Temporary())

	t.Log("✓ Diferentes tipos de errores funcionan correctamente")
}
