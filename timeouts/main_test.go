package main

import (
	"testing"
	"time"
)

// TestChannelTimeouts - Timeouts con channels
func TestChannelTimeouts(t *testing.T) {
	// Timeout para operación rápida
	c1 := make(chan string, 1)
	go func() {
		c1 <- "result 1"
	}()

	select {
	case res := <-c1:
		if res != "result 1" {
			t.Errorf("Expected 'result 1', got %s", res)
		}
		t.Log("Received:", res)
	case <-time.After(1 * time.Millisecond):
		t.Error("timeout 1 - no debería pasar")
	}

	// Timeout para operación lenta
	c2 := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Millisecond)
		c2 <- "result 2"
	}()

	select {
	case res := <-c2:
		t.Errorf("Received unexpected result: %s", res)
	case <-time.After(1 * time.Millisecond):
		t.Log("timeout 2 - esperado")
	}

	t.Log("✓ Timeouts con canales funcionan correctamente")
}
