package main

import (
	"testing"
	"time"
)

// TestTimers - Timers en Go
func TestTimers(t *testing.T) {
	// Timer básico
	timer1 := time.NewTimer(100 * time.Millisecond)
	start := time.Now()

	<-timer1.C
	elapsed := time.Since(start)
	t.Logf("Timer 1 fired after %v", elapsed)

	if elapsed < 100*time.Millisecond {
		t.Errorf("Timer fired too early: %v", elapsed)
	}

	// Timer que se cancela
	timer2 := time.NewTimer(200 * time.Millisecond)
	go func() {
		<-timer2.C
		t.Error("Timer 2 no debería haberse ejecutado")
	}()

	// Detener timer antes de que se ejecute
	stop2 := timer2.Stop()
	if !stop2 {
		t.Error("Timer 2 ya había terminado")
	}

	t.Log("✓ Timer 2 cancelado correctamente")

	// Reset timer
	timer3 := time.NewTimer(50 * time.Millisecond)
	if timer3.Reset(150 * time.Millisecond) {
		t.Error("Timer 3 no debería haber estado activo")
	}

	start3 := time.Now()
	<-timer3.C
	elapsed3 := time.Since(start3)
	t.Logf("Timer 3 (reset) fired after %v", elapsed3)

	if elapsed3 < 150*time.Millisecond {
		t.Errorf("Reset timer fired too early: %v", elapsed3)
	}

	t.Log("✓ Timers funcionan correctamente")
}
