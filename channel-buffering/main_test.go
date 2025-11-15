package main

import (
	"testing"
)

// TestChannelBuffering - Channels con buffer
func TestChannelBuffering(t *testing.T) {
	// Canal con buffer de 2
	messages := make(chan string, 2)

	// Podemos enviar sin bloquear porque tiene buffer
	messages <- "buffered"
	messages <- "channel"

	// Recibir los valores
	msg1 := <-messages
	msg2 := <-messages

	if msg1 != "buffered" || msg2 != "channel" {
		t.Errorf("Expected 'buffered' and 'channel', got %s and %s", msg1, msg2)
	}
	t.Log("✓ Canal con buffer funciona correctamente")
}
