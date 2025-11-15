package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// TestBasicReadingFiles - Lectura básica de archivos
func TestBasicReadingFiles(t *testing.T) {
	// Crear un archivo temporal de prueba
	testData := "Hello, World!\nThis is a test file.\nLine 3 here.\n"
	fileName := "test_file.txt"

	// Escribir archivo de prueba
	err := os.WriteFile(fileName, []byte(testData), 0644)
	if err != nil {
		t.Fatalf("Error creating test file: %v", err)
	}
	defer os.Remove(fileName) // Limpiar después del test

	// Test 1: Leer todo el archivo de una vez
	content, err := os.ReadFile(fileName)
	if err != nil {
		t.Errorf("Error reading file: %v", err)
	}

	contentStr := string(content)
	if contentStr != testData {
		t.Errorf("File content mismatch: got %q, want %q", contentStr, testData)
	}

	// Test 2: Leer archivo usando os.Open
	file, err := os.Open(fileName)
	if err != nil {
		t.Errorf("Error opening file: %v", err)
	}
	defer file.Close()

	buffer, err := io.ReadAll(file)
	if err != nil {
		t.Errorf("Error reading from file: %v", err)
	}

	bufferStr := string(buffer)
	if bufferStr != testData {
		t.Errorf("Buffer content mismatch: got %q, want %q", bufferStr, testData)
	}

	// Test 3: Verificar que el archivo existe
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		t.Error("Test file should exist")
	}

	t.Logf("Test data: %q", testData)
	t.Logf("Read content: %q", contentStr)
	t.Logf("Buffer content: %q", bufferStr)
	t.Log("✓ Lectura básica de archivos funciona correctamente")
}

// TestReadFileInChunks - Lectura de archivos en chunks
func TestReadFileInChunks(t *testing.T) {
	// Crear archivo con datos más grandes
	testData := ""
	for i := 0; i < 100; i++ {
		testData += "This is line " + string(rune('0'+i%10)) + " of the test file.\n"
	}

	fileName := "large_test_file.txt"
	err := os.WriteFile(fileName, []byte(testData), 0644)
	if err != nil {
		t.Fatalf("Error creating large test file: %v", err)
	}
	defer os.Remove(fileName)

	// Leer en chunks de 1024 bytes
	file, err := os.Open(fileName)
	if err != nil {
		t.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	chunkSize := 1024
	var totalContent strings.Builder
	buffer := make([]byte, chunkSize)
	chunkCount := 0

	for {
		bytesRead, err := file.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Errorf("Error reading chunk: %v", err)
			break
		}

		chunkCount++
		totalContent.Write(buffer[:bytesRead])

		t.Logf("Chunk %d: read %d bytes", chunkCount, bytesRead)
	}

	// Verificar que leímos todo el contenido
	reconstructed := totalContent.String()
	if reconstructed != testData {
		t.Errorf("Reconstructed content doesn't match original")
	}

	if chunkCount == 0 {
		t.Error("Should have read at least one chunk")
	}

	originalSize := len(testData)
	reconstructedSize := len(reconstructed)

	t.Logf("Original size: %d bytes", originalSize)
	t.Logf("Reconstructed size: %d bytes", reconstructedSize)
	t.Logf("Chunks read: %d", chunkCount)
	t.Logf("Chunk size: %d bytes", chunkSize)
	t.Log("✓ Lectura en chunks funciona correctamente")
}

// TestReadFileWithSeeker - Lectura con seeking
func TestReadFileWithSeeker(t *testing.T) {
	// Crear archivo de prueba con contenido conocido
	testData := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	fileName := "seek_test_file.txt"

	err := os.WriteFile(fileName, []byte(testData), 0644)
	if err != nil {
		t.Fatalf("Error creating seek test file: %v", err)
	}
	defer os.Remove(fileName)

	file, err := os.Open(fileName)
	if err != nil {
		t.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	// Test 1: Leer desde el beginning
	buffer := make([]byte, 5)
	n, err := file.Read(buffer)
	if err != nil {
		t.Errorf("Error reading from beginning: %v", err)
	}

	beginning := string(buffer[:n])
	expectedBeginning := "01234"
	if beginning != expectedBeginning {
		t.Errorf("Beginning read: got %q, want %q", beginning, expectedBeginning)
	}

	// Test 2: Seek to middle y leer
	middlePos := int64(15)
	_, err = file.Seek(middlePos, io.SeekStart)
	if err != nil {
		t.Errorf("Error seeking to middle: %v", err)
	}

	n, err = file.Read(buffer)
	if err != nil {
		t.Errorf("Error reading from middle: %v", err)
	}

	middle := string(buffer[:n])
	expectedMiddle := "FGHIJ"
	if middle != expectedMiddle {
		t.Errorf("Middle read: got %q, want %q", middle, expectedMiddle)
	}

	// Test 3: Seek al final
	endPos, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		t.Errorf("Error seeking to end: %v", err)
	}

	expectedEndPos := int64(len(testData))
	if endPos != expectedEndPos {
		t.Errorf("End position: got %d, want %d", endPos, expectedEndPos)
	}

	// Test 4: Seek backwards desde el end
	backtrackPos, err := file.Seek(-5, io.SeekEnd)
	if err != nil {
		t.Errorf("Error seeking backwards from end: %v", err)
	}

	n, err = file.Read(buffer)
	if err != nil {
		t.Errorf("Error reading from back: %v", err)
	}

	back := string(buffer[:n])
	expectedBack := "VWXYZ"
	if back != expectedBack {
		t.Errorf("Back read: got %q, want %q", back, expectedBack)
	}

	expectedBackPos := int64(len(testData) - 5)
	if backtrackPos != expectedBackPos {
		t.Errorf("Backtrack position: got %d, want %d", backtrackPos, expectedBackPos)
	}

	t.Logf("Test data: %q", testData)
	t.Logf("Beginning (5 chars): %q", beginning)
	t.Logf("Middle from pos %d (5 chars): %q", middlePos, middle)
	t.Logf("End position: %d", endPos)
	t.Logf("Back from end (5 chars): %q", back)
	t.Logf("Backtrack position: %d", backtrackPos)
	t.Log("✓ Lectura con seeking funciona correctamente")
}

// TestReadFileLineByLine - Lectura línea por línea
func TestReadFileLineByLine(t *testing.T) {
	// Crear archivo con múltiples líneas
	lines := []string{
		"First line",
		"Second line with more text",
		"Third line",
		"Fourth line is here",
		"Final line",
	}

	testData := strings.Join(lines, "\n") + "\n"
	fileName := "lines_test_file.txt"

	err := os.WriteFile(fileName, []byte(testData), 0644)
	if err != nil {
		t.Fatalf("Error creating lines test file: %v", err)
	}
	defer os.Remove(fileName)

	// Leer archivo línea por línea manualmente
	file, err := os.Open(fileName)
	if err != nil {
		t.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	var readLines []string
	buffer := make([]byte, 1)
	var currentLine strings.Builder

	for {
		n, err := file.Read(buffer)
		if err == io.EOF {
			// Agregar última línea si no está vacía
			if currentLine.Len() > 0 {
				readLines = append(readLines, currentLine.String())
			}
			break
		}
		if err != nil {
			t.Errorf("Error reading byte: %v", err)
			break
		}

		if n > 0 {
			char := buffer[0]
			if char == '\n' {
				// Fin de línea
				readLines = append(readLines, currentLine.String())
				currentLine.Reset()
			} else {
				// Agregar carácter a la línea actual
				currentLine.WriteByte(char)
			}
		}
	}

	// Verificar que leímos las líneas correctas
	if len(readLines) != len(lines) {
		t.Errorf("Lines count: got %d, want %d", len(readLines), len(lines))
	}

	for i, line := range readLines {
		if i < len(lines) && line != lines[i] {
			t.Errorf("Line %d: got %q, want %q", i, line, lines[i])
		}
	}

	// Test alternativo: leer todo y dividir por líneas
	file2, err := os.Open(fileName)
	if err != nil {
		t.Fatalf("Error opening file for second test: %v", err)
	}
	defer file2.Close()

	allContent, err := io.ReadAll(file2)
	if err != nil {
		t.Errorf("Error reading all content: %v", err)
	}

	splitLines := strings.Split(strings.TrimSuffix(string(allContent), "\n"), "\n")

	if len(splitLines) != len(lines) {
		t.Errorf("Split lines count: got %d, want %d", len(splitLines), len(lines))
	}

	for i, line := range splitLines {
		if i < len(lines) && line != lines[i] {
			t.Errorf("Split line %d: got %q, want %q", i, line, lines[i])
		}
	}

	t.Logf("Expected lines: %v", lines)
	t.Logf("Read lines (byte by byte): %v", readLines)
	t.Logf("Read lines (split): %v", splitLines)
	t.Log("✓ Lectura línea por línea funciona correctamente")
}

// TestReadFileWithBuffer - Lectura con buffer personalizado
func TestReadFileWithBuffer(t *testing.T) {
	// Crear archivo de prueba
	testData := "This is a test for buffered reading. We want to test different buffer sizes."
	fileName := "buffer_test_file.txt"

	err := os.WriteFile(fileName, []byte(testData), 0644)
	if err != nil {
		t.Fatalf("Error creating buffer test file: %v", err)
	}
	defer os.Remove(fileName)

	// Test con diferentes tamaños de buffer
	bufferSizes := []int{1, 5, 10, 32, 100}

	for _, bufSize := range bufferSizes {
		file, err := os.Open(fileName)
		if err != nil {
			t.Errorf("Error opening file for buffer size %d: %v", bufSize, err)
			continue
		}

		var content strings.Builder
		buffer := make([]byte, bufSize)
		readCount := 0

		for {
			n, err := file.Read(buffer)
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Errorf("Error reading with buffer size %d: %v", bufSize, err)
				break
			}

			readCount++
			content.Write(buffer[:n])
		}

		file.Close()

		// Verificar contenido
		readContent := content.String()
		if readContent != testData {
			t.Errorf("Buffer size %d: content mismatch", bufSize)
		}

		expectedReads := (len(testData) + bufSize - 1) / bufSize // Redondeo hacia arriba
		if readCount != expectedReads {
			t.Errorf("Buffer size %d: read count got %d, want %d", bufSize, readCount, expectedReads)
		}

		t.Logf("Buffer size %d: %d reads, content length %d", bufSize, readCount, len(readContent))
	}

	t.Logf("Test data length: %d", len(testData))
	t.Logf("Tested buffer sizes: %v", bufferSizes)
	t.Log("✓ Lectura con buffer personalizado funciona correctamente")
}

// TestReadFileErrorHandling - Manejo de errores en lectura
func TestReadFileErrorHandling(t *testing.T) {
	// Test 1: Intentar leer archivo que no existe
	nonExistentFile := "this_file_does_not_exist.txt"

	_, err := os.ReadFile(nonExistentFile)
	if err == nil {
		t.Error("Should get error when reading non-existent file")
	}

	if !os.IsNotExist(err) {
		t.Errorf("Error should be 'not exist' type, got: %v", err)
	}

	// Test 2: Intentar abrir archivo que no existe
	_, err = os.Open(nonExistentFile)
	if err == nil {
		t.Error("Should get error when opening non-existent file")
	}

	// Test 3: Verificar permisos (crear archivo temporal)
	tempFile := "temp_permission_test.txt"
	err = os.WriteFile(tempFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("Error creating temp file: %v", err)
	}

	// Cambiar permisos para quitar lectura (en sistemas Unix)
	err = os.Chmod(tempFile, 0200) // Solo escritura
	if err != nil {
		t.Logf("Could not change permissions (may be on Windows): %v", err)
	} else {
		// Intentar leer archivo sin permisos
		_, err = os.ReadFile(tempFile)
		if err == nil {
			t.Log("Note: Permission restrictions may not apply on this system")
		} else {
			t.Logf("Got expected permission error: %v", err)
		}
	}

	// Limpiar
	os.Chmod(tempFile, 0644) // Restaurar permisos para poder borrar
	os.Remove(tempFile)

	// Test 4: Leer desde archivo cerrado
	testFile := "close_test.txt"
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	if err != nil {
		t.Fatalf("Error creating close test file: %v", err)
	}
	defer os.Remove(testFile)

	file, err := os.Open(testFile)
	if err != nil {
		t.Fatalf("Error opening close test file: %v", err)
	}

	// Cerrar el archivo
	file.Close()

	// Intentar leer desde archivo cerrado
	buffer := make([]byte, 10)
	_, err = file.Read(buffer)
	if err == nil {
		t.Error("Should get error when reading from closed file")
	}

	t.Logf("Non-existent file error: %v", os.IsNotExist(os.ErrNotExist))
	t.Logf("Permission error handling: tested")
	t.Logf("Closed file error: %v", err)
	t.Log("✓ Manejo de errores en lectura funciona correctamente")
}

// TestReadFileInfo - Información de archivos
func TestReadFileInfo(t *testing.T) {
	// Crear archivo de prueba
	testData := "File info test content with some length."
	fileName := "info_test_file.txt"

	err := os.WriteFile(fileName, []byte(testData), 0644)
	if err != nil {
		t.Fatalf("Error creating info test file: %v", err)
	}
	defer os.Remove(fileName)

	// Obtener información del archivo usando os.Stat
	fileInfo, err := os.Stat(fileName)
	if err != nil {
		t.Errorf("Error getting file info: %v", err)
	}

	// Verificar información
	expectedName := fileName
	if fileInfo.Name() != expectedName {
		t.Errorf("File name: got %s, want %s", fileInfo.Name(), expectedName)
	}

	expectedSize := int64(len(testData))
	if fileInfo.Size() != expectedSize {
		t.Errorf("File size: got %d, want %d", fileInfo.Size(), expectedSize)
	}

	if fileInfo.IsDir() {
		t.Error("File should not be reported as directory")
	}

	mode := fileInfo.Mode()
	if !mode.IsRegular() {
		t.Error("File should be regular file")
	}

	// Obtener información usando el archivo abierto
	file, err := os.Open(fileName)
	if err != nil {
		t.Fatalf("Error opening file for info: %v", err)
	}
	defer file.Close()

	fileStat, err := file.Stat()
	if err != nil {
		t.Errorf("Error getting stat from file: %v", err)
	}

	// Comparar información
	if fileStat.Name() != fileInfo.Name() {
		t.Errorf("Stat name mismatch: file %s vs os.Stat %s", fileStat.Name(), fileInfo.Name())
	}

	if fileStat.Size() != fileInfo.Size() {
		t.Errorf("Stat size mismatch: file %d vs os.Stat %d", fileStat.Size(), fileInfo.Size())
	}

	// Test con directorio inexistente
	_, err = os.Stat("non_existent_directory")
	if err == nil {
		t.Error("Should get error for non-existent path")
	}

	if !os.IsNotExist(err) {
		t.Errorf("Error should be 'not exist', got: %v", err)
	}

	t.Logf("File name: %s", fileInfo.Name())
	t.Logf("File size: %d bytes", fileInfo.Size())
	t.Logf("File mode: %v", fileInfo.Mode())
	t.Logf("Is directory: %v", fileInfo.IsDir())
	t.Logf("Is regular: %v", mode.IsRegular())
	t.Logf("Modification time: %v", fileInfo.ModTime())
	t.Log("✓ Información de archivos funciona correctamente")
}
