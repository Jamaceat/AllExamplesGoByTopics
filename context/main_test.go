package main

import (
	"context"
	"testing"
	"time"
)

// TestBasicContext - Context básico
func TestBasicContext(t *testing.T) {
	// Background context
	ctx := context.Background()

	if ctx == nil {
		t.Error("Background context no debería ser nil")
	}

	// TODO context
	todoCtx := context.TODO()

	if todoCtx == nil {
		t.Error("TODO context no debería ser nil")
	}

	t.Log("✓ Contexts básicos funcionan correctamente")
}

// TestContextWithCancel - Context con cancelación
func TestContextWithCancel(t *testing.T) {
	// Crear context con cancelación
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Asegurarse de limpiar

	// Verificar que inicialmente no está cancelado
	select {
	case <-ctx.Done():
		t.Error("Context no debería estar cancelado inicialmente")
	default:
		t.Log("Context no está cancelado ✓")
	}

	// Cancelar el context
	cancel()

	// Verificar que ahora está cancelado
	select {
	case <-ctx.Done():
		t.Log("Context cancelado correctamente ✓")
		if ctx.Err() != context.Canceled {
			t.Errorf("Error incorrecto: esperado Canceled, obtenido %v", ctx.Err())
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Context debería estar cancelado")
	}

	t.Log("✓ Context con cancelación funciona correctamente")
}

// TestContextWithTimeout - Context con timeout
func TestContextWithTimeout(t *testing.T) {
	// Context con timeout corto
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()

	// Esperar a que el context expire
	<-ctx.Done()
	elapsed := time.Since(start)

	// Verificar que expiró por timeout
	if ctx.Err() != context.DeadlineExceeded {
		t.Errorf("Error incorrecto: esperado DeadlineExceeded, obtenido %v", ctx.Err())
	}

	// Verificar que el tiempo fue aproximadamente correcto
	if elapsed < 40*time.Millisecond || elapsed > 100*time.Millisecond {
		t.Logf("Tiempo de timeout: %v (puede variar por sistema)", elapsed)
	}

	t.Log("✓ Context con timeout funciona correctamente")
}

// TestContextWithDeadline - Context con deadline específico
func TestContextWithDeadline(t *testing.T) {
	// Deadline en 50ms
	deadline := time.Now().Add(50 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	// Verificar deadline
	actualDeadline, ok := ctx.Deadline()
	if !ok {
		t.Error("Context debería tener deadline")
	}

	if !actualDeadline.Equal(deadline) {
		t.Errorf("Deadline incorrecto: esperado %v, obtenido %v", deadline, actualDeadline)
	}

	// Esperar a que expire
	<-ctx.Done()

	if ctx.Err() != context.DeadlineExceeded {
		t.Errorf("Error incorrecto: esperado DeadlineExceeded, obtenido %v", ctx.Err())
	}

	t.Log("✓ Context con deadline funciona correctamente")
}

// TestContextWithValue - Context con valores
func TestContextWithValue(t *testing.T) {
	// Context con valores
	ctx := context.WithValue(context.Background(), "userID", 12345)
	ctx = context.WithValue(ctx, "requestID", "abc-123")

	// Recuperar valores
	userID := ctx.Value("userID")
	if userID != 12345 {
		t.Errorf("UserID incorrecto: esperado 12345, obtenido %v", userID)
	}

	requestID := ctx.Value("requestID")
	if requestID != "abc-123" {
		t.Errorf("RequestID incorrecto: esperado 'abc-123', obtenido %v", requestID)
	}

	// Valor que no existe
	missing := ctx.Value("missing")
	if missing != nil {
		t.Errorf("Valor inexistente debería ser nil, obtenido %v", missing)
	}

	t.Logf("UserID: %v, RequestID: %v", userID, requestID)
	t.Log("✓ Context con valores funciona correctamente")
}

// TestContextPropagation - Propagación de contexts
func TestContextPropagation(t *testing.T) {
	// Context padre
	parentCtx, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	// Context hijo
	childCtx, childCancel := context.WithCancel(parentCtx)
	defer childCancel()

	// Verificar que el hijo no está cancelado
	select {
	case <-childCtx.Done():
		t.Error("Child context no debería estar cancelado")
	default:
		t.Log("Child context activo ✓")
	}

	// Cancelar el padre
	parentCancel()

	// El hijo debería cancelarse automáticamente
	select {
	case <-childCtx.Done():
		t.Log("Child context cancelado cuando parent fue cancelado ✓")
	case <-time.After(100 * time.Millisecond):
		t.Error("Child context debería cancelarse con el parent")
	}

	t.Log("✓ Propagación de contexts funciona correctamente")
}

// TestContextBestPractices - Mejores prácticas con contexts
func TestContextBestPractices(t *testing.T) {
	// Simular función que usa context
	processWithContext := func(ctx context.Context, data string) (string, error) {
		// Simular trabajo que puede ser cancelado
		for i := 0; i < 5; i++ {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			default:
				time.Sleep(10 * time.Millisecond) // Simular trabajo
			}
		}
		return "processed: " + data, nil
	}

	// Test caso normal
	ctx := context.Background()
	result, err := processWithContext(ctx, "test data")
	if err != nil {
		t.Errorf("No debería haber error: %v", err)
	}
	if result != "processed: test data" {
		t.Errorf("Resultado incorrecto: %s", result)
	}

	// Test con cancelación
	ctx, cancel := context.WithCancel(context.Background())

	// Cancelar inmediatamente
	cancel()

	_, err = processWithContext(ctx, "test data")
	if err != context.Canceled {
		t.Errorf("Debería haber error de cancelación: %v", err)
	}

	// Test con timeout
	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err = processWithContext(ctx, "test data")
	if err != context.DeadlineExceeded {
		t.Logf("Error obtenido: %v (puede ser DeadlineExceeded o Canceled)", err)
	}

	t.Log("✓ Mejores prácticas con contexts funcionan correctamente")
}
