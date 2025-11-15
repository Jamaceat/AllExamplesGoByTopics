package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDirectories - Trabajo con directorios en Go
func TestDirectories(t *testing.T) {
	baseDir := "/tmp/test_dirs"
	subDir := filepath.Join(baseDir, "subdir")

	// Crear directorio
	err := os.Mkdir(baseDir, 0755)
	if err != nil {
		t.Errorf("Failed to create directory: %v", err)
		return
	}
	defer os.RemoveAll(baseDir) // Limpiar todo al final

	// Verificar que el directorio existe
	info, err := os.Stat(baseDir)
	if err != nil {
		t.Errorf("Failed to stat directory: %v", err)
		return
	}

	if !info.IsDir() {
		t.Error("Created path is not a directory")
	}
	t.Logf("Created directory: %s", baseDir)

	// Crear subdirectorio
	err = os.Mkdir(subDir, 0755)
	if err != nil {
		t.Errorf("Failed to create subdirectory: %v", err)
		return
	}
	t.Logf("Created subdirectory: %s", subDir)

	t.Log("✓ Creación de directorios funciona correctamente")
}

// TestDirectoryMkdirAll - Crear directorios recursivamente
func TestDirectoryMkdirAll(t *testing.T) {
	deepPath := "/tmp/test_deep/level1/level2/level3"

	// Crear todos los directorios en la ruta
	err := os.MkdirAll(deepPath, 0755)
	if err != nil {
		t.Errorf("Failed to create directory tree: %v", err)
		return
	}
	defer os.RemoveAll("/tmp/test_deep")

	// Verificar que todos los niveles existen
	levels := []string{
		"/tmp/test_deep",
		"/tmp/test_deep/level1",
		"/tmp/test_deep/level1/level2",
		"/tmp/test_deep/level1/level2/level3",
	}

	for _, level := range levels {
		info, err := os.Stat(level)
		if err != nil {
			t.Errorf("Level %s doesn't exist: %v", level, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("Level %s is not a directory", level)
		}
		t.Logf("Verified level: %s", level)
	}

	t.Log("✓ Creación recursiva de directorios funciona correctamente")
}

// TestListingDirectories - Listar contenidos de directorios
func TestListingDirectories(t *testing.T) {
	testDir := "/tmp/test_listing"

	// Crear directorio de prueba
	err := os.MkdirAll(testDir, 0755)
	if err != nil {
		t.Errorf("Failed to create test directory: %v", err)
		return
	}
	defer os.RemoveAll(testDir)

	// Crear algunos archivos y subdirectorios
	testFiles := []string{"file1.txt", "file2.txt", "file3.log"}
	testSubDirs := []string{"subdir1", "subdir2"}

	for _, filename := range testFiles {
		filePath := filepath.Join(testDir, filename)
		err := os.WriteFile(filePath, []byte("test content"), 0644)
		if err != nil {
			t.Errorf("Failed to create test file %s: %v", filename, err)
		}
	}

	for _, dirname := range testSubDirs {
		dirPath := filepath.Join(testDir, dirname)
		err := os.Mkdir(dirPath, 0755)
		if err != nil {
			t.Errorf("Failed to create test subdirectory %s: %v", dirname, err)
		}
	}

	// Listar contenidos con ReadDir
	entries, err := os.ReadDir(testDir)
	if err != nil {
		t.Errorf("Failed to read directory: %v", err)
		return
	}

	t.Logf("Directory contents of %s:", testDir)
	fileCount := 0
	dirCount := 0

	for _, entry := range entries {
		if entry.IsDir() {
			t.Logf("  [DIR]  %s", entry.Name())
			dirCount++
		} else {
			info, _ := entry.Info()
			t.Logf("  [FILE] %s (%d bytes)", entry.Name(), info.Size())
			fileCount++
		}
	}

	expectedFiles := len(testFiles)
	expectedDirs := len(testSubDirs)

	if fileCount != expectedFiles {
		t.Errorf("Expected %d files, found %d", expectedFiles, fileCount)
	}
	if dirCount != expectedDirs {
		t.Errorf("Expected %d directories, found %d", expectedDirs, dirCount)
	}

	t.Log("✓ Listado de directorios funciona correctamente")
}

// TestWalkingDirectories - Recorrer directorios recursivamente
func TestWalkingDirectories(t *testing.T) {
	testDir := "/tmp/test_walk"

	// Crear estructura de directorios
	structure := map[string][]string{
		testDir:                                {"root.txt"},
		filepath.Join(testDir, "dir1"):         {"file1.txt", "file2.txt"},
		filepath.Join(testDir, "dir1/subdir1"): {"subfile1.txt"},
		filepath.Join(testDir, "dir2"):         {"file3.txt"},
	}

	// Crear la estructura
	for dir, files := range structure {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			t.Errorf("Failed to create directory %s: %v", dir, err)
			continue
		}

		for _, file := range files {
			filePath := filepath.Join(dir, file)
			err := os.WriteFile(filePath, []byte("content"), 0644)
			if err != nil {
				t.Errorf("Failed to create file %s: %v", filePath, err)
			}
		}
	}
	defer os.RemoveAll(testDir)

	// Recorrer recursivamente con filepath.Walk
	var foundFiles []string
	var foundDirs []string

	err := filepath.Walk(testDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(testDir, path)
		if path == testDir {
			relPath = "."
		}

		if info.IsDir() {
			foundDirs = append(foundDirs, relPath)
			t.Logf("Found directory: %s", relPath)
		} else {
			foundFiles = append(foundFiles, relPath)
			t.Logf("Found file: %s (%d bytes)", relPath, info.Size())
		}

		return nil
	})

	if err != nil {
		t.Errorf("Failed to walk directory tree: %v", err)
		return
	}

	// Verificar que encontramos los elementos esperados
	expectedMinFiles := 5 // root.txt + file1.txt + file2.txt + subfile1.txt + file3.txt
	expectedMinDirs := 4  // . + dir1 + dir1/subdir1 + dir2

	if len(foundFiles) < expectedMinFiles {
		t.Errorf("Expected at least %d files, found %d", expectedMinFiles, len(foundFiles))
	}
	if len(foundDirs) < expectedMinDirs {
		t.Errorf("Expected at least %d directories, found %d", expectedMinDirs, len(foundDirs))
	}

	t.Log("✓ Recorrido recursivo de directorios funciona correctamente")
}

// TestRemovingDirectories - Eliminar directorios
func TestRemovingDirectories(t *testing.T) {
	testDir := "/tmp/test_remove"
	subDir := filepath.Join(testDir, "subdir")
	testFile := filepath.Join(subDir, "test.txt")

	// Crear estructura
	err := os.MkdirAll(subDir, 0755)
	if err != nil {
		t.Errorf("Failed to create directory structure: %v", err)
		return
	}

	err = os.WriteFile(testFile, []byte("test"), 0644)
	if err != nil {
		t.Errorf("Failed to create test file: %v", err)
		return
	}

	// Verificar que existe
	_, err = os.Stat(testDir)
	if err != nil {
		t.Errorf("Test directory should exist: %v", err)
		return
	}

	// Intentar remover directorio no vacío con Remove (debería fallar)
	err = os.Remove(testDir)
	if err == nil {
		t.Error("Remove should fail on non-empty directory")
	}
	t.Logf("Expected error for non-empty directory: %v", err)

	// Remover todo recursivamente con RemoveAll
	err = os.RemoveAll(testDir)
	if err != nil {
		t.Errorf("Failed to remove directory tree: %v", err)
		return
	}

	// Verificar que ya no existe
	_, err = os.Stat(testDir)
	if err == nil {
		t.Error("Directory should not exist after RemoveAll")
	}
	if !os.IsNotExist(err) {
		t.Errorf("Expected 'not exist' error, got: %v", err)
	}

	t.Log("✓ Eliminación de directorios funciona correctamente")
}

// TestWorkingDirectory - Directorio de trabajo
func TestWorkingDirectory(t *testing.T) {
	// Obtener directorio de trabajo actual
	originalWd, err := os.Getwd()
	if err != nil {
		t.Errorf("Failed to get working directory: %v", err)
		return
	}
	t.Logf("Original working directory: %s", originalWd)

	// Crear directorio temporal
	testDir := "/tmp/test_wd"
	err = os.MkdirAll(testDir, 0755)
	if err != nil {
		t.Errorf("Failed to create test directory: %v", err)
		return
	}
	defer os.RemoveAll(testDir)

	// Cambiar directorio de trabajo
	err = os.Chdir(testDir)
	if err != nil {
		t.Errorf("Failed to change working directory: %v", err)
		return
	}

	// Verificar cambio
	currentWd, err := os.Getwd()
	if err != nil {
		t.Errorf("Failed to get current working directory: %v", err)
		return
	}
	t.Logf("New working directory: %s", currentWd)

	if currentWd != testDir {
		t.Errorf("Working directory not changed correctly: expected %s, got %s", testDir, currentWd)
	}

	// Restaurar directorio original
	err = os.Chdir(originalWd)
	if err != nil {
		t.Errorf("Failed to restore working directory: %v", err)
		return
	}

	// Verificar restauración
	restoredWd, err := os.Getwd()
	if err != nil {
		t.Errorf("Failed to get restored working directory: %v", err)
		return
	}

	if restoredWd != originalWd {
		t.Errorf("Failed to restore working directory: expected %s, got %s", originalWd, restoredWd)
	}

	t.Log("✓ Manejo de directorio de trabajo funciona correctamente")
}
