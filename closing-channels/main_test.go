package main

import (
	"testing"
)

// TestClosingChannels - Cerrar channels
func TestClosingChannels(t *testing.T) {
	jobs := make(chan int, 5)
	done := make(chan bool)

	go func() {
		for {
			j, more := <-jobs
			if more {
				t.Logf("Received job %d", j)
			} else {
				t.Log("Received all jobs")
				done <- true
				return
			}
		}
	}()

	// Enviar trabajos
	for j := 1; j <= 3; j++ {
		jobs <- j
		t.Logf("Sent job %d", j)
	}
	close(jobs) // Cerrar el canal
	t.Log("Sent all jobs")

	<-done
	t.Log("✓ Cerrar canales funciona correctamente")
}
