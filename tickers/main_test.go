package main

import (
	"testing"
	"time"
)

// TestTickers - Tickers en Go
func TestTickers(t *testing.T) {
	ticker := time.NewTicker(100 * time.Millisecond)
	done := make(chan bool)
	count := 0

	go func() {
		for {
			select {
			case <-done:
				ticker.Stop()
				return
			case tick := <-ticker.C:
				count++
				t.Logf("Tick at %v, count: %d", tick, count)
				if count >= 3 {
					done <- true
				}
			}
		}
	}()

	// Esperar a que se completen los ticks
	select {
	case <-done:
		t.Log("✓ Ticker completado después de 3 ticks")
	case <-time.After(1 * time.Second):
		t.Error("Ticker timeout - no se completaron los ticks esperados")
	}

	if count < 3 {
		t.Errorf("Expected at least 3 ticks, got %d", count)
	}
}
