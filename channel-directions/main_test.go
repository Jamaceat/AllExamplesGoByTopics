package main

import (
	"testing"
	"time"
)

// TestChannelDirections - Direcciones de channels (send-only, receive-only)
func TestChannelDirections(t *testing.T) {
	messages := make(chan string, 1)

	// Función que solo puede enviar
	go func(pings chan<- string) {
		pings <- "passed message"
	}(messages)

	// Función que solo puede recibir
	go func(pongs <-chan string) {
		msg := <-pongs
		if msg != "passed message" {
			t.Errorf("Expected 'passed message', got %s", msg)
		}
	}(messages)

	time.Sleep(time.Millisecond * 100)
	t.Log("✓ Direcciones de canal funcionan correctamente")
}
