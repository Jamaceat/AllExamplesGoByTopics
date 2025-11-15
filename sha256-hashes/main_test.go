package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// TestBasicSHA256 - Hash SHA256 básico
func TestBasicSHA256(t *testing.T) {
	data := "Hello, World!"
	
	// Calcular hash
	hash := sha256.Sum256([]byte(data))
	
	// Convertir a string hexadecimal
	hashString := fmt.Sprintf("%x", hash)
	
	// Hash conocido para "Hello, World!"
	expected := "dffd6021bb2bd5b0af676290809ec3a53191dd81c7f70a4b28688a362182986f"
	
	if hashString != expected {
		t.Errorf("SHA256 hash incorrect: got %s, want %s", hashString, expected)
	}
	
	t.Logf("Input: %s", data)
	t.Logf("SHA256: %s", hashString)
	t.Log("✓ Hash SHA256 básico funciona correctamente")
}

// TestSHA256EmptyString - Hash de string vacío
func TestSHA256EmptyString(t *testing.T) {
	data := ""
	
	hash := sha256.Sum256([]byte(data))
	hashString := fmt.Sprintf("%x", hash)
	
	// Hash conocido para string vacío
	expected := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	
	if hashString != expected {
		t.Errorf("SHA256 of empty string: got %s, want %s", hashString, expected)
	}
	
	t.Logf("Empty string SHA256: %s", hashString)
	t.Log("✓ Hash de string vacío funciona correctamente")
}

// TestSHA256DifferentInputs - Diferentes entradas producen hashes diferentes
func TestSHA256DifferentInputs(t *testing.T) {
	inputs := []string{
		"Hello",
		"hello",
		"Hello!",
		"Hello, World!",
		"The quick brown fox jumps over the lazy dog",
	}
	
	hashes := make(map[string]string)
	
	for _, input := range inputs {
		hash := sha256.Sum256([]byte(input))
		hashString := fmt.Sprintf("%x", hash)
		
		// Verificar que no hemos visto este hash antes
		for prevInput, prevHash := range hashes {
			if hashString == prevHash {
				t.Errorf("Collision detected: %q and %q have same hash %s", input, prevInput, hashString)
			}
		}
		
		hashes[input] = hashString
		t.Logf("'%s' -> %s", input, hashString)
	}
	
	t.Logf("Tested %d different inputs, all produced unique hashes", len(inputs))
	t.Log("✓ Diferentes entradas producen hashes únicos")
}

// TestSHA256Consistency - Consistencia del hash
func TestSHA256Consistency(t *testing.T) {
	data := "Consistency test data"
	
	// Calcular hash múltiples veces
	hashes := make([]string, 5)
	for i := 0; i < 5; i++ {
		hash := sha256.Sum256([]byte(data))
		hashes[i] = fmt.Sprintf("%x", hash)
	}
	
	// Verificar que todos son iguales
	firstHash := hashes[0]
	for i, hash := range hashes {
		if hash != firstHash {
			t.Errorf("Hash inconsistency at iteration %d: got %s, want %s", i, hash, firstHash)
		}
	}
	
	t.Logf("Input: %s", data)
	t.Logf("Consistent hash: %s", firstHash)
	t.Log("✓ Hash es consistente en múltiples cálculos")
}

// TestSHA256BinaryData - Hash de datos binarios
func TestSHA256BinaryData(t *testing.T) {
	// Crear datos binarios de prueba
	binaryData := make([]byte, 256)
	for i := 0; i < 256; i++ {
		binaryData[i] = byte(i)
	}
	
	hash := sha256.Sum256(binaryData)
	hashString := fmt.Sprintf("%x", hash)
	
	// Verificar que el hash tiene la longitud correcta (64 caracteres hex = 256 bits)
	if len(hashString) != 64 {
		t.Errorf("Hash length incorrect: got %d, want 64", len(hashString))
	}
	
	// Verificar que contiene solo caracteres hexadecimales válidos
	for i, char := range hashString {
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')) {
			t.Errorf("Invalid hex character at position %d: %c", i, char)
		}
	}
	
	t.Logf("Binary data size: %d bytes", len(binaryData))
	t.Logf("SHA256: %s", hashString)
	t.Logf("Hash length: %d characters", len(hashString))
	t.Log("✓ Hash de datos binarios funciona correctamente")
}

// TestSHA256LargeData - Hash de datos grandes
func TestSHA256LargeData(t *testing.T) {
	// Crear string grande
	var largeData string
	baseString := "This is a test string for large data hashing. "
	
	// Repetir para crear ~10KB de datos
	for i := 0; i < 200; i++ {
		largeData += baseString
	}
	
	hash := sha256.Sum256([]byte(largeData))
	hashString := fmt.Sprintf("%x", hash)
	
	// Verificar propiedades del hash
	if len(hashString) != 64 {
		t.Errorf("Large data hash length: got %d, want 64", len(hashString))
	}
	
	// Comparar con hash de datos pequeños para verificar que es diferente
	smallHash := sha256.Sum256([]byte("small"))
	smallHashString := fmt.Sprintf("%x", smallHash)
	
	if hashString == smallHashString {
		t.Error("Large data hash should be different from small data hash")
	}
	
	t.Logf("Large data size: %d bytes", len(largeData))
	t.Logf("Large data hash: %s", hashString)
	t.Logf("Small data hash: %s", smallHashString)
	t.Log("✓ Hash de datos grandes funciona correctamente")
}

// TestSHA256WithWriter - Usando sha256 con Writer interface
func TestSHA256WithWriter(t *testing.T) {
	// Usar sha256.New() para hash incremental
	hasher := sha256.New()
	
	// Escribir datos en chunks
	chunks := []string{
		"Hello, ",
		"this is ",
		"incremental ",
		"hashing!",
	}
	
	for _, chunk := range chunks {
		hasher.Write([]byte(chunk))
	}
	
	// Obtener hash final
	hash := hasher.Sum(nil)
	hashString := fmt.Sprintf("%x", hash)
	
	// Comparar con hash de string completa
	fullString := ""
	for _, chunk := range chunks {
		fullString += chunk
	}
	directHash := sha256.Sum256([]byte(fullString))
	directHashString := fmt.Sprintf("%x", directHash)
	
	if hashString != directHashString {
		t.Errorf("Incremental hash differs from direct hash: %s != %s", hashString, directHashString)
	}
	
	t.Logf("Chunks: %v", chunks)
	t.Logf("Full string: %s", fullString)
	t.Logf("Incremental hash: %s", hashString)
	t.Logf("Direct hash:     %s", directHashString)
	t.Log("✓ Hash incremental funciona correctamente")
}

// TestSHA256Properties - Propiedades del hash SHA256
func TestSHA256Properties(t *testing.T) {
	testData := "Test data for properties verification"
	hash := sha256.Sum256([]byte(testData))
	hashString := fmt.Sprintf("%x", hash)
	
	// Propiedad 1: Longitud fija (256 bits = 64 hex chars)
	if len(hashString) != 64 {
		t.Errorf("Hash length: got %d, want 64", len(hashString))
	}
	
	// Propiedad 2: Determinístico (mismo input, mismo output)
	hash2 := sha256.Sum256([]byte(testData))
	hashString2 := fmt.Sprintf("%x", hash2)
	if hashString != hashString2 {
		t.Error("Hash is not deterministic")
	}
	
	// Propiedad 3: Pequeño cambio en input produce hash muy diferente
	modifiedData := testData + "!"
	modifiedHash := sha256.Sum256([]byte(modifiedData))
	modifiedHashString := fmt.Sprintf("%x", modifiedHash)
	
	// Contar caracteres diferentes
	differentChars := 0
	for i := 0; i < 64; i++ {
		if hashString[i] != modifiedHashString[i] {
			differentChars++
		}
	}
	
	// Debería ser aproximadamente 50% diferente (avalanche effect)
	minDifferent := 20 // al menos 20 de 64 caracteres diferentes
	if differentChars < minDifferent {
		t.Errorf("Avalanche effect insufficient: only %d of 64 characters different", differentChars)
	}
	
	t.Logf("Original:  %s", hashString)
	t.Logf("Modified:  %s", modifiedHashString)
	t.Logf("Different characters: %d/64 (%.1f%%)", differentChars, float64(differentChars)/64*100)
	t.Log("✓ Propiedades de SHA256 verificadas")
}

// TestSHA256HexEncoding - Diferentes formatos de salida
func TestSHA256HexEncoding(t *testing.T) {
	data := "Hex encoding test"
	hash := sha256.Sum256([]byte(data))
	
	// Formato hexadecimal lowercase (estándar)
	hexLower := fmt.Sprintf("%x", hash)
	
	// Formato hexadecimal uppercase
	hexUpper := fmt.Sprintf("%X", hash)
	
	// Verificar que ambos tienen la misma longitud
	if len(hexLower) != len(hexUpper) {
		t.Errorf("Hex formats have different lengths: %d vs %d", len(hexLower), len(hexUpper))
	}
	
	// Verificar que son diferentes (uno en minúsculas, otro en mayúsculas)
	if hexLower == hexUpper {
		t.Error("Lowercase and uppercase hex should be different")
	}
	
	// Convertir manualmente a mayúsculas y verificar
	var expectedUpper string
	for _, char := range hexLower {
		if char >= 'a' && char <= 'f' {
			expectedUpper += string(char - 'a' + 'A')
		} else {
			expectedUpper += string(char)
		}
	}
	
	if hexUpper != expectedUpper {
		t.Errorf("Uppercase conversion mismatch: got %s, want %s", hexUpper, expectedUpper)
	}
	
	t.Logf("Input: %s", data)
	t.Logf("Hex (lower): %s", hexLower)
	t.Logf("Hex (upper): %s", hexUpper)
	t.Log("✓ Formatos hexadecimales funcionan correctamente")
}