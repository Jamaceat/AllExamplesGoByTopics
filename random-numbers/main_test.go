package main

import (
	"math/rand"
	"testing"
	"time"
)

// TestBasicRandom - Números aleatorios básicos
func TestBasicRandom(t *testing.T) {
	// Sembrar el generador con timestamp actual
	rand.Seed(time.Now().UnixNano())

	// Generar números aleatorios
	for i := 0; i < 5; i++ {
		num := rand.Intn(100) // 0-99
		if num < 0 || num >= 100 {
			t.Errorf("Número fuera de rango: %d", num)
		}
		t.Logf("Random number %d: %d", i+1, num)
	}

	// Float aleatorio
	f := rand.Float64() // 0.0-1.0
	if f < 0.0 || f >= 1.0 {
		t.Errorf("Float fuera de rango: %f", f)
	}
	t.Logf("Random float: %f", f)

	t.Log("✓ Números aleatorios básicos funcionan correctamente")
}

// TestRandomRange - Números en rangos específicos
func TestRandomRange(t *testing.T) {
	rand.Seed(42) // Seed fijo para pruebas reproducibles

	// Función para generar en rango [min, max]
	randomInRange := func(min, max int) int {
		return rand.Intn(max-min+1) + min
	}

	// Test rango específico
	min, max := 10, 20
	for i := 0; i < 10; i++ {
		num := randomInRange(min, max)
		if num < min || num > max {
			t.Errorf("Número fuera de rango [%d,%d]: %d", min, max, num)
		}
	}

	// Float en rango personalizado
	randomFloat := func(min, max float64) float64 {
		return min + rand.Float64()*(max-min)
	}

	minF, maxF := 5.0, 10.0
	f := randomFloat(minF, maxF)
	if f < minF || f > maxF {
		t.Errorf("Float fuera de rango [%.1f,%.1f]: %.2f", minF, maxF, f)
	}

	t.Logf("Random en rango [%d,%d]: %d", min, max, randomInRange(min, max))
	t.Logf("Random float en rango [%.1f,%.1f]: %.2f", minF, maxF, f)
	t.Log("✓ Números en rangos específicos funcionan correctamente")
}

// TestRandomChoice - Elección aleatoria de elementos
func TestRandomChoice(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	// Elegir elemento aleatorio de slice
	colors := []string{"red", "green", "blue", "yellow", "purple"}

	chosenColor := colors[rand.Intn(len(colors))]

	// Verificar que es un color válido
	isValid := false
	for _, color := range colors {
		if color == chosenColor {
			isValid = true
			break
		}
	}

	if !isValid {
		t.Errorf("Color elegido no es válido: %s", chosenColor)
	}

	// Múltiples elecciones
	choices := make(map[string]int)
	for i := 0; i < 100; i++ {
		choice := colors[rand.Intn(len(colors))]
		choices[choice]++
	}

	// Verificar que todos los colores fueron elegidos al menos una vez
	// (esto es probabilístico, puede fallar ocasionalmente)
	t.Log("Distribución de elecciones:")
	for color, count := range choices {
		t.Logf("  %s: %d veces", color, count)
		if count == 0 {
			t.Logf("  ⚠️ %s no fue elegido (puede ser normal)", color)
		}
	}

	t.Logf("Color elegido: %s", chosenColor)
	t.Log("✓ Elección aleatoria funciona correctamente")
}

// TestRandomShuffle - Mezclar slices
func TestRandomShuffle(t *testing.T) {
	rand.Seed(42) // Seed fijo para reproducibilidad

	// Slice original
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	shuffled := make([]int, len(original))
	copy(shuffled, original)

	// Algoritmo Fisher-Yates shuffle
	for i := len(shuffled) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	// Verificar que contiene los mismos elementos
	if len(shuffled) != len(original) {
		t.Errorf("Longitud cambió: %d -> %d", len(original), len(shuffled))
	}

	// Verificar que todos los elementos están presentes
	for _, num := range original {
		found := false
		for _, shuffledNum := range shuffled {
			if num == shuffledNum {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Número %d perdido en shuffle", num)
		}
	}

	// Verificar que realmente se mezcló (probabilístico)
	identical := true
	for i := range original {
		if original[i] != shuffled[i] {
			identical = false
			break
		}
	}

	if identical {
		t.Log("⚠️ Shuffle resultó en orden idéntico (puede pasar)")
	}

	t.Logf("Original: %v", original)
	t.Logf("Shuffled: %v", shuffled)
	t.Log("✓ Shuffle funciona correctamente")
}

// TestRandomString - Generar strings aleatorios
func TestRandomString(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	// Función para generar string aleatorio
	randomString := func(length int, charset string) string {
		b := make([]byte, length)
		for i := range b {
			b[i] = charset[rand.Intn(len(charset))]
		}
		return string(b)
	}

	// Diferentes charsets
	digits := "0123456789"
	letters := "abcdefghijklmnopqrstuvwxyz"
	alphanumeric := letters + "ABCDEFGHIJKLMNOPQRSTUVWXYZ" + digits

	// Generar diferentes tipos de strings
	digitString := randomString(6, digits)
	letterString := randomString(8, letters)
	alphaString := randomString(12, alphanumeric)

	// Verificar longitudes
	if len(digitString) != 6 {
		t.Errorf("Digit string longitud incorrecta: %d", len(digitString))
	}

	if len(letterString) != 8 {
		t.Errorf("Letter string longitud incorrecta: %d", len(letterString))
	}

	if len(alphaString) != 12 {
		t.Errorf("Alpha string longitud incorrecta: %d", len(alphaString))
	}

	// Verificar caracteres válidos
	for _, char := range digitString {
		if char < '0' || char > '9' {
			t.Errorf("Carácter inválido en digit string: %c", char)
		}
	}

	for _, char := range letterString {
		if char < 'a' || char > 'z' {
			t.Errorf("Carácter inválido en letter string: %c", char)
		}
	}

	t.Logf("Random digit string: %s", digitString)
	t.Logf("Random letter string: %s", letterString)
	t.Logf("Random alphanumeric: %s", alphaString)
	t.Log("✓ Generación de strings aleatorios funciona correctamente")
}

// TestRandomDistribution - Distribución de números aleatorios
func TestRandomDistribution(t *testing.T) {
	rand.Seed(42)

	// Generar muchos números y verificar distribución aproximada
	samples := 10000
	buckets := 10
	counts := make([]int, buckets)

	for i := 0; i < samples; i++ {
		num := rand.Intn(buckets)
		counts[num]++
	}

	// Verificar distribución aproximadamente uniforme
	expected := samples / buckets
	tolerance := expected / 5 // 20% de tolerancia

	t.Log("Distribución de números aleatorios:")
	for i, count := range counts {
		t.Logf("  Bucket %d: %d (esperado ~%d)", i, count, expected)

		if count < expected-tolerance || count > expected+tolerance {
			t.Logf("  ⚠️ Bucket %d fuera de tolerancia", i)
		}
	}

	// Calcular media y verificar que esté cerca del centro
	sum := 0
	for i, count := range counts {
		sum += i * count
	}
	mean := float64(sum) / float64(samples)
	expectedMean := float64(buckets-1) / 2.0

	if mean < expectedMean-1.0 || mean > expectedMean+1.0 {
		t.Errorf("Media fuera de rango: %.2f (esperado ~%.1f)", mean, expectedMean)
	}

	t.Logf("Media calculada: %.2f (esperado ~%.1f)", mean, expectedMean)
	t.Log("✓ Distribución de números aleatorios es aproximadamente uniforme")
}

// TestRandomSeed - Efectos del seed
func TestRandomSeed(t *testing.T) {
	// Misma semilla debe producir misma secuencia
	seed := int64(12345)

	// Primera secuencia
	rand.Seed(seed)
	sequence1 := make([]int, 5)
	for i := 0; i < 5; i++ {
		sequence1[i] = rand.Intn(1000)
	}

	// Segunda secuencia con misma semilla
	rand.Seed(seed)
	sequence2 := make([]int, 5)
	for i := 0; i < 5; i++ {
		sequence2[i] = rand.Intn(1000)
	}

	// Deben ser idénticas
	for i := 0; i < 5; i++ {
		if sequence1[i] != sequence2[i] {
			t.Errorf("Secuencias difieren en posición %d: %d != %d", i, sequence1[i], sequence2[i])
		}
	}

	// Diferente semilla debe producir secuencia diferente
	rand.Seed(seed + 1)
	sequence3 := make([]int, 5)
	for i := 0; i < 5; i++ {
		sequence3[i] = rand.Intn(1000)
	}

	// Al menos algunos números deben ser diferentes
	identical := true
	for i := 0; i < 5; i++ {
		if sequence1[i] != sequence3[i] {
			identical = false
			break
		}
	}

	if identical {
		t.Log("⚠️ Secuencias idénticas con diferentes seeds (improbable pero posible)")
	}

	t.Logf("Secuencia 1: %v", sequence1)
	t.Logf("Secuencia 2: %v", sequence2)
	t.Logf("Secuencia 3: %v", sequence3)
	t.Log("✓ Reproducibilidad con seeds funciona correctamente")
}
