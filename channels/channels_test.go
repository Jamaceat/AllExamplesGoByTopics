package main

import (
	"testing"
)

// TestBasicChannels - Channels básicos
func TestBasicChannels(t *testing.T) {
	// Canal básico
	messages := make(chan string)

	go func() {
		messages <- "ping"
	}()

	msg := <-messages
	if msg != "ping" {
		t.Errorf("Expected 'ping', got %s", msg)
	}
	t.Log("✓ Canal básico funciona correctamente")
}
