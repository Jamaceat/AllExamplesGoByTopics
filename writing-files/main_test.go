package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestWritingFiles - Escritura de archivos en Go
func TestWritingFiles(t *testing.T) {
	testContent := "Hello, Go file writing!\nThis is a test."
	testFile := "/tmp/test_write.txt"

	// Escribir archivo completo con os.WriteFile
	err := os.WriteFile(testFile, []byte(testContent), 0644)
	if err != nil {
		t.Errorf("Failed to write file: %v", err)
		return
	}
	defer os.Remove(testFile) // Limpiar después del test

	// Verificar que se escribió correctamente
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Errorf("Failed to read back file: %v", err)
		return
	}

	readContent := string(data)
	if readContent != testContent {
		t.Errorf("Expected '%s', got '%s'", testContent, readContent)
	}
	t.Logf("Successfully wrote and verified: %s", readContent)

	t.Log("✓ Escritura básica de archivos funciona correctamente")
}

// TestWritingWithCreate - Escritura con os.Create y Write
func TestWritingWithCreate(t *testing.T) {
	testFile := "/tmp/test_create.txt"

	// Crear archivo
	file, err := os.Create(testFile)
	if err != nil {
		t.Errorf("Failed to create file: %v", err)
		return
	}
	defer file.Close()
	defer os.Remove(testFile)

	// Escribir contenido
	content := "Line 1\nLine 2\nLine 3"
	bytesWritten, err := file.WriteString(content)
	if err != nil {
		t.Errorf("Failed to write string: %v", err)
		return
	}

	expectedBytes := len(content)
	if bytesWritten != expectedBytes {
		t.Errorf("Expected to write %d bytes, wrote %d", expectedBytes, bytesWritten)
	}
	t.Logf("Wrote %d bytes", bytesWritten)

	// También se puede escribir bytes directamente
	additionalContent := "\nAdditional line"
	bytesWritten2, err := file.Write([]byte(additionalContent))
	if err != nil {
		t.Errorf("Failed to write bytes: %v", err)
		return
	}
	t.Logf("Wrote additional %d bytes", bytesWritten2)

	// Cerrar archivo antes de leer
	file.Close()

	// Verificar contenido completo
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
		return
	}

	expectedFull := content + additionalContent
	actualContent := string(data)
	if actualContent != expectedFull {
		t.Errorf("Expected '%s', got '%s'", expectedFull, actualContent)
	}

	t.Log("✓ Escritura con Create y Write funciona correctamente")
}

// TestWritingWithBufferedWriter - Escritura con buffer
func TestWritingWithBufferedWriter(t *testing.T) {
	testFile := "/tmp/test_buffered.txt"

	file, err := os.Create(testFile)
	if err != nil {
		t.Errorf("Failed to create file: %v", err)
		return
	}
	defer file.Close()
	defer os.Remove(testFile)

	// Crear buffered writer
	writer := bufio.NewWriter(file)

	// Escribir líneas
	lines := []string{
		"Primera línea con buffer",
		"Segunda línea con buffer",
		"Tercera línea con buffer",
	}

	for i, line := range lines {
		_, err := writer.WriteString(line)
		if err != nil {
			t.Errorf("Failed to write line %d: %v", i, err)
			return
		}

		if i < len(lines)-1 {
			writer.WriteByte('\n')
		}
	}

	// Importante: flush para asegurar que se escriba todo
	err = writer.Flush()
	if err != nil {
		t.Errorf("Failed to flush buffer: %v", err)
		return
	}

	file.Close()

	// Verificar contenido
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
		return
	}

	expectedContent := strings.Join(lines, "\n")
	actualContent := string(data)
	if actualContent != expectedContent {
		t.Errorf("Expected '%s', got '%s'", expectedContent, actualContent)
	}
	t.Logf("Buffered content: %s", actualContent)

	t.Log("✓ Escritura con buffer funciona correctamente")
}

// TestAppendingToFile - Agregar contenido a archivo existente
func TestAppendingToFile(t *testing.T) {
	testFile := "/tmp/test_append.txt"
	initialContent := "Initial content"

	// Crear archivo inicial
	err := os.WriteFile(testFile, []byte(initialContent), 0644)
	if err != nil {
		t.Errorf("Failed to create initial file: %v", err)
		return
	}
	defer os.Remove(testFile)

	// Abrir en modo append
	file, err := os.OpenFile(testFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Errorf("Failed to open file for append: %v", err)
		return
	}
	defer file.Close()

	// Agregar contenido
	appendContent := "\nAppended line 1\nAppended line 2"
	_, err = file.WriteString(appendContent)
	if err != nil {
		t.Errorf("Failed to append content: %v", err)
		return
	}

	file.Close()

	// Verificar contenido completo
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Errorf("Failed to read final file: %v", err)
		return
	}

	expectedFinal := initialContent + appendContent
	actualContent := string(data)
	if actualContent != expectedFinal {
		t.Errorf("Expected '%s', got '%s'", expectedFinal, actualContent)
	}
	t.Logf("Final content: %s", actualContent)

	t.Log("✓ Agregar contenido a archivo funciona correctamente")
}

// TestWritingWithPermissions - Escritura con permisos específicos
func TestWritingWithPermissions(t *testing.T) {
	testFile := "/tmp/test_permissions.txt"
	content := "File with specific permissions"

	// Escribir con permisos específicos
	err := os.WriteFile(testFile, []byte(content), 0600) // Solo owner read/write
	if err != nil {
		t.Errorf("Failed to write file with permissions: %v", err)
		return
	}
	defer os.Remove(testFile)

	// Verificar permisos
	fileInfo, err := os.Stat(testFile)
	if err != nil {
		t.Errorf("Failed to get file info: %v", err)
		return
	}

	mode := fileInfo.Mode()
	t.Logf("File mode: %v", mode)

	// En sistemas Unix, verificar permisos básicos
	// 0600 = -rw-------
	expectedMode := os.FileMode(0600)
	if mode.Perm() != expectedMode {
		t.Logf("Warning: Expected permissions %v, got %v (may vary by system)", expectedMode, mode.Perm())
	}

	// Verificar que el contenido se escribió correctamente
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
		return
	}

	if string(data) != content {
		t.Errorf("Content mismatch: expected '%s', got '%s'", content, string(data))
	}

	t.Log("✓ Escritura con permisos específicos funciona correctamente")
}

// TestWritingFormattedContent - Escritura con contenido formateado
func TestWritingFormattedContent(t *testing.T) {
	testFile := "/tmp/test_formatted.txt"

	file, err := os.Create(testFile)
	if err != nil {
		t.Errorf("Failed to create file: %v", err)
		return
	}
	defer file.Close()
	defer os.Remove(testFile)

	// Escribir contenido formateado usando fmt.Fprintf
	name := "Go"
	version := 1.21
	lines := 42

	_, err = fmt.Fprintf(file, "Language: %s\nVersion: %.2f\nLines of code: %d\n",
		name, version, lines)
	if err != nil {
		t.Errorf("Failed to write formatted content: %v", err)
		return
	}

	file.Close()

	// Leer y verificar
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
		return
	}

	content := string(data)
	expectedContent := "Language: Go\nVersion: 1.21\nLines of code: 42\n"

	if content != expectedContent {
		t.Errorf("Expected '%s', got '%s'", expectedContent, content)
	}
	t.Logf("Formatted content: %s", content)

	t.Log("✓ Escritura con contenido formateado funciona correctamente")
}
