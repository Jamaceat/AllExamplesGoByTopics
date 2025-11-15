package main

import (
	"testing"
)

// TestNonBlockingChannelOperations - Operaciones no bloqueantes con select
func TestNonBlockingChannelOperations(t *testing.T) {
	messages := make(chan string)
	signals := make(chan bool)

	// Non-blocking receive
	select {
	case msg := <-messages:
		t.Errorf("Unexpected message received: %s", msg)
	default:
		t.Log("No message received (expected)")
	}

	// Non-blocking send
	msg := "hi"
	select {
	case messages <- msg:
		t.Error("Unexpected message sent")
	default:
		t.Log("No message sent (expected)")
	}

	// Multi-way non-blocking select
	select {
	case msg := <-messages:
		t.Errorf("Unexpected message received: %s", msg)
	case sig := <-signals:
		t.Errorf("Unexpected signal received: %v", sig)
	default:
		t.Log("No activity (expected)")
	}

	t.Log("✓ Operaciones no bloqueantes funcionan correctamente")
}
