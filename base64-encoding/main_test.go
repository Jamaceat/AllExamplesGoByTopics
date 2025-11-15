package main

import (
	"encoding/base64"
	"testing"
)

// TestBase64StdEncoding - Codificación estándar base64
func TestBase64StdEncoding(t *testing.T) {
	originalData := "Hello, World! This is a test message."

	// Codificar
	encoded := base64.StdEncoding.EncodeToString([]byte(originalData))

	// Decodificar
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("Error decodificando: %v", err)
	}

	// Verificar que los datos son iguales
	decodedStr := string(decoded)
	if decodedStr != originalData {
		t.Errorf("Datos no coinciden: esperado %q, obtenido %q", originalData, decodedStr)
	}

	t.Logf("Original: %s", originalData)
	t.Logf("Encoded:  %s", encoded)
	t.Logf("Decoded:  %s", decodedStr)
	t.Log("✓ Codificación estándar base64 funciona correctamente")
}

// TestBase64URLEncoding - Codificación URL-safe base64
func TestBase64URLEncoding(t *testing.T) {
	// Datos que podrían causar caracteres problemáticos en URLs
	originalData := "url?param=value&other=data+with/special/chars"

	// Codificar con URL encoding (sin padding)
	encoded := base64.URLEncoding.EncodeToString([]byte(originalData))

	// Decodificar
	decoded, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("Error decodificando URL encoding: %v", err)
	}

	decodedStr := string(decoded)
	if decodedStr != originalData {
		t.Errorf("URL encoding falló: esperado %q, obtenido %q", originalData, decodedStr)
	}

	// Verificar que no contiene caracteres problemáticos para URL
	hasProblematicChars := false
	for _, char := range encoded {
		if char == '+' || char == '/' {
			hasProblematicChars = true
			break
		}
	}

	if hasProblematicChars {
		t.Error("URL encoding contiene caracteres problemáticos (+ o /)")
	}

	t.Logf("Original: %s", originalData)
	t.Logf("URL Encoded: %s", encoded)
	t.Logf("Decoded: %s", decodedStr)
	t.Log("✓ Codificación URL-safe base64 funciona correctamente")
}

// TestBase64RawEncoding - Codificación sin padding
func TestBase64RawEncoding(t *testing.T) {
	testCases := []string{
		"A",     // 1 byte - normalmente requiere padding
		"AB",    // 2 bytes - normalmente requiere padding
		"ABC",   // 3 bytes - no requiere padding
		"ABCD",  // 4 bytes - normalmente requiere padding
		"Hello", // 5 bytes
	}

	for _, originalData := range testCases {
		// Codificar sin padding
		encoded := base64.RawStdEncoding.EncodeToString([]byte(originalData))

		// Verificar que no hay padding
		if len(encoded) > 0 && encoded[len(encoded)-1] == '=' {
			t.Errorf("Raw encoding no debería tener padding, pero found '=' en: %s", encoded)
		}

		// Decodificar
		decoded, err := base64.RawStdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatalf("Error decodificando raw encoding para %q: %v", originalData, err)
		}

		decodedStr := string(decoded)
		if decodedStr != originalData {
			t.Errorf("Raw encoding falló para %q: esperado %q, obtenido %q", originalData, originalData, decodedStr)
		}

		t.Logf("Original: %q, Raw Encoded: %q, Length: %d", originalData, encoded, len(encoded))
	}

	t.Log("✓ Codificación sin padding funciona correctamente")
}

// TestBase64CustomEncoding - Codificación personalizada
func TestBase64CustomEncoding(t *testing.T) {
	// Crear encoding personalizado con alfabeto diferente
	customAlphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	customEncoding := base64.NewEncoding(customAlphabet)

	originalData := "Custom encoding test data!"

	// Codificar con encoding personalizado
	encoded := customEncoding.EncodeToString([]byte(originalData))

	// Decodificar con el mismo encoding
	decoded, err := customEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("Error decodificando custom encoding: %v", err)
	}

	decodedStr := string(decoded)
	if decodedStr != originalData {
		t.Errorf("Custom encoding falló: esperado %q, obtenido %q", originalData, decodedStr)
	}

	// Comparar con encoding estándar para ver diferencia
	standardEncoded := base64.StdEncoding.EncodeToString([]byte(originalData))

	t.Logf("Original: %s", originalData)
	t.Logf("Custom encoded: %s", encoded)
	t.Logf("Standard encoded: %s", standardEncoded)
	t.Logf("Are different: %t", encoded != standardEncoded)
	t.Log("✓ Codificación personalizada funciona correctamente")
}

// TestBase64BinaryData - Codificar datos binarios
func TestBase64BinaryData(t *testing.T) {
	// Crear datos binarios de prueba
	binaryData := make([]byte, 256)
	for i := 0; i < 256; i++ {
		binaryData[i] = byte(i)
	}

	// Codificar datos binarios
	encoded := base64.StdEncoding.EncodeToString(binaryData)

	// Decodificar
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("Error decodificando datos binarios: %v", err)
	}

	// Verificar longitud
	if len(decoded) != len(binaryData) {
		t.Errorf("Longitud incorrecta: esperado %d, obtenido %d", len(binaryData), len(decoded))
	}

	// Verificar que todos los bytes son iguales
	for i, b := range decoded {
		if b != binaryData[i] {
			t.Errorf("Byte %d incorrecto: esperado %d, obtenido %d", i, binaryData[i], b)
		}
	}

	t.Logf("Datos binarios: %d bytes", len(binaryData))
	t.Logf("Encoded length: %d characters", len(encoded))
	t.Logf("Compression ratio: %.2f%%", float64(len(encoded))/float64(len(binaryData))*100)
	t.Log("✓ Codificación de datos binarios funciona correctamente")
}

// TestBase64InvalidData - Manejo de datos inválidos
func TestBase64InvalidData(t *testing.T) {
	invalidCases := []string{
		"Invalid!Characters", // caracteres no válidos
		"A",                  // longitud incorrecta
		"AB",                 // longitud incorrecta
		"ABC",                // longitud incorrecta (sin padding cuando se necesita)
		"====",               // solo padding
		"SGVsbG8gV29ybGQ@",   // carácter inválido @
	}

	for _, invalidData := range invalidCases {
		_, err := base64.StdEncoding.DecodeString(invalidData)
		if err == nil {
			t.Errorf("Debería haber error para datos inválidos: %q", invalidData)
		} else {
			t.Logf("Error esperado para %q: %v", invalidData, err)
		}
	}

	t.Log("✓ Manejo de datos inválidos funciona correctamente")
}

// TestBase64Performance - Rendimiento básico
func TestBase64Performance(t *testing.T) {
	// Datos de prueba de diferentes tamaños
	testSizes := []int{100, 1000, 10000}

	for _, size := range testSizes {
		data := make([]byte, size)
		for i := 0; i < size; i++ {
			data[i] = byte(i % 256)
		}

		// Medir codificación (simulado - no usamos time)
		encoded := base64.StdEncoding.EncodeToString(data)

		// Medir decodificación
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatalf("Error en performance test para size %d: %v", size, err)
		}

		// Verificar integridad
		if len(decoded) != len(data) {
			t.Errorf("Performance test falló para size %d: longitud incorrecta", size)
		}

		encodedSize := len(encoded)
		overhead := float64(encodedSize-size) / float64(size) * 100

		t.Logf("Size: %d bytes, Encoded: %d bytes, Overhead: %.1f%%", size, encodedSize, overhead)
	}

	t.Log("✓ Pruebas de rendimiento completadas")
}

// TestBase64StreamingEncoding - Codificación por bloques
func TestBase64StreamingEncoding(t *testing.T) {
	// Simular codificación por bloques para datos grandes
	originalData := "This is a very long string that we will encode in chunks to simulate streaming encoding for large data sets that don't fit in memory all at once."

	chunkSize := 10
	var encodedParts []string

	// Codificar en chunks
	for i := 0; i < len(originalData); i += chunkSize {
		end := i + chunkSize
		if end > len(originalData) {
			end = len(originalData)
		}

		chunk := originalData[i:end]
		encodedChunk := base64.StdEncoding.EncodeToString([]byte(chunk))
		encodedParts = append(encodedParts, encodedChunk)
	}

	// Decodificar chunks y reconstruir
	var decodedParts []string
	for _, encodedChunk := range encodedParts {
		decodedChunk, err := base64.StdEncoding.DecodeString(encodedChunk)
		if err != nil {
			t.Fatalf("Error decodificando chunk: %v", err)
		}
		decodedParts = append(decodedParts, string(decodedChunk))
	}

	// Unir todas las partes
	reconstructed := ""
	for _, part := range decodedParts {
		reconstructed += part
	}

	// Verificar que la reconstrucción es correcta
	if reconstructed != originalData {
		t.Errorf("Streaming encoding falló: esperado %q, obtenido %q", originalData, reconstructed)
	}

	t.Logf("Original length: %d", len(originalData))
	t.Logf("Number of chunks: %d", len(encodedParts))
	t.Logf("Chunk size: %d", chunkSize)
	t.Logf("Reconstructed correctly: %t", reconstructed == originalData)
	t.Log("✓ Codificación por bloques funciona correctamente")
}
