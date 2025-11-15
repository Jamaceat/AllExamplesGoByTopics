package main

import (
	"testing"
)

// TestRangeOverChannels - Usar range con channels
func TestRangeOverChannels(t *testing.T) {
	queue := make(chan string, 2)
	queue <- "one"
	queue <- "two"
	close(queue)

	var received []string
	for elem := range queue {
		received = append(received, elem)
	}

	expected := []string{"one", "two"}
	if len(received) != len(expected) {
		t.Errorf("Expected %d elements, got %d", len(expected), len(received))
	}
	for i, v := range received {
		if v != expected[i] {
			t.Errorf("Expected %s at position %d, got %s", expected[i], i, v)
		}
	}
	t.Log("✓ Range sobre canales funciona correctamente")
}
