package main

import (
	"testing"
	"time"
)

// TestChannelSynchronization - Sincronización con channels
func TestChannelSynchronization(t *testing.T) {
	done := make(chan bool, 1)
	executed := false

	go func() {
		t.Log("trabajando...")
		time.Sleep(time.Millisecond * 10)
		executed = true
		t.Log("hecho")
		done <- true
	}()

	// Bloquear hasta recibir notificación
	<-done

	if !executed {
		t.Error("El trabajo no se ejecutó correctamente")
	}
	t.Log("✓ Sincronización con canal funciona correctamente")
}
