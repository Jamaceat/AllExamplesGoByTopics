package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBasicTemporaryFiles - Archivos temporales básicos
func TestBasicTemporaryFiles(t *testing.T) {
	t.Run("Create temporary file", func(t *testing.T) {
		// Crear archivo temporal
		tmpFile, err := os.CreateTemp("", "test-*.txt")
		if err != nil {
			t.Fatalf("Failed to create temporary file: %v", err)
		}
		defer os.Remove(tmpFile.Name()) // Limpiar al final
		defer tmpFile.Close()
		
		// Verificar que existe
		if _, err := os.Stat(tmpFile.Name()); os.IsNotExist(err) {
			t.Errorf("Temporary file should exist: %s", tmpFile.Name())
		}
		
		// Verificar nombre
		fileName := filepath.Base(tmpFile.Name())
		if !strings.HasPrefix(fileName, "test-") || !strings.HasSuffix(fileName, ".txt") {
			t.Errorf("Unexpected file name pattern: %s", fileName)
		}
		
		t.Logf("Created temporary file: %s", tmpFile.Name())
	})
	
	t.Run("Write and read temporary file", func(t *testing.T) {
		// Crear y escribir archivo temporal
		tmpFile, err := os.CreateTemp("", "write-test-")
		if err != nil {
			t.Fatalf("Failed to create temporary file: %v", err)
		}
		defer os.Remove(tmpFile.Name())
		defer tmpFile.Close()
		
		// Escribir datos
		testData := "Hello, temporary file!\nThis is test data."
		n, err := tmpFile.WriteString(testData)
		if err != nil {
			t.Fatalf("Failed to write to temporary file: %v", err)
		}
		
		if n != len(testData) {
			t.Errorf("Expected to write %d bytes, wrote %d", len(testData), n)
		}
		
		// Cerrar para forzar flush
		tmpFile.Close()
		
		// Leer de vuelta
		readData, err := os.ReadFile(tmpFile.Name())
		if err != nil {
			t.Fatalf("Failed to read temporary file: %v", err)
		}
		
		if string(readData) != testData {
			t.Errorf("Data mismatch:\nExpected: %s\nGot: %s", testData, string(readData))
		}
		
		t.Logf("Successfully wrote and read %d bytes", len(readData))
	})
	
	t.Run("Temporary file in specific directory", func(t *testing.T) {
		// Crear directorio temporal primero
		tmpDir, err := os.MkdirTemp("", "temp-dir-")
		if err != nil {
			t.Fatalf("Failed to create temporary directory: %v", err)
		}
		defer os.RemoveAll(tmpDir)
		
		// Crear archivo en el directorio temporal
		tmpFile, err := os.CreateTemp(tmpDir, "file-in-dir-")
		if err != nil {
			t.Fatalf("Failed to create file in temp directory: %v", err)
		}
		defer tmpFile.Close()
		
		// Verificar que está en el directorio correcto
		if filepath.Dir(tmpFile.Name()) != tmpDir {
			t.Errorf("File should be in temp directory %s, got %s", 
				tmpDir, filepath.Dir(tmpFile.Name()))
		}
		
		t.Logf("Created file in temp directory: %s", tmpFile.Name())
	})
	
	t.Log("✓ Archivos temporales básicos funcionan correctamente")
}

// TestTemporaryDirectories - Directorios temporales
func TestTemporaryDirectories(t *testing.T) {
	t.Run("Create temporary directory", func(t *testing.T) {
		// Crear directorio temporal
		tmpDir, err := os.MkdirTemp("", "test-dir-")
		if err != nil {
			t.Fatalf("Failed to create temporary directory: %v", err)
		}
		defer os.RemoveAll(tmpDir) // Limpiar recursivamente
		
		// Verificar que existe y es un directorio
		info, err := os.Stat(tmpDir)
		if err != nil {
			t.Fatalf("Temporary directory should exist: %v", err)
		}
		
		if !info.IsDir() {
			t.Error("Should be a directory")
		}
		
		// Verificar permisos (debería ser accesible por el usuario)
		if info.Mode().Perm()&0700 == 0 {
			t.Error("Directory should have user permissions")
		}
		
		t.Logf("Created temporary directory: %s", tmpDir)
		t.Logf("Directory permissions: %v", info.Mode().Perm())
	})
	
	t.Run("Create files in temporary directory", func(t *testing.T) {
		tmpDir, err := os.MkdirTemp("", "files-test-")
		if err != nil {
			t.Fatalf("Failed to create temporary directory: %v", err)
		}
		defer os.RemoveAll(tmpDir)
		
		// Crear múltiples archivos
		fileNames := []string{"file1.txt", "file2.log", "data.json"}
		fileContents := []string{
			"Content of file 1",
			"Log entry 1\nLog entry 2",
			`{"key": "value", "number": 42}`,
		}
		
		for i, fileName := range fileNames {
			filePath := filepath.Join(tmpDir, fileName)
			
			err := os.WriteFile(filePath, []byte(fileContents[i]), 0644)
			if err != nil {
				t.Fatalf("Failed to create file %s: %v", fileName, err)
			}
		}
		
		// Leer directorio
		entries, err := os.ReadDir(tmpDir)
		if err != nil {
			t.Fatalf("Failed to read directory: %v", err)
		}
		
		if len(entries) != len(fileNames) {
			t.Errorf("Expected %d files, found %d", len(fileNames), len(entries))
		}
		
		// Verificar cada archivo
		for i, entry := range entries {
			if entry.IsDir() {
				t.Errorf("Entry %s should be a file, not directory", entry.Name())
			}
			
			expectedName := fileNames[i]
			if entry.Name() != expectedName {
				t.Errorf("Expected file name %s, got %s", expectedName, entry.Name())
			}
		}
		
		t.Logf("Created %d files in temporary directory", len(entries))
	})
	
	t.Run("Nested temporary directories", func(t *testing.T) {
		// Directorio raíz temporal
		rootDir, err := os.MkdirTemp("", "nested-test-")
		if err != nil {
			t.Fatalf("Failed to create root temp directory: %v", err)
		}
		defer os.RemoveAll(rootDir)
		
		// Crear estructura anidada
		subDir1 := filepath.Join(rootDir, "level1")
		subDir2 := filepath.Join(subDir1, "level2")
		subDir3 := filepath.Join(subDir2, "level3")
		
		err = os.MkdirAll(subDir3, 0755)
		if err != nil {
			t.Fatalf("Failed to create nested directories: %v", err)
		}
		
		// Crear archivos en diferentes niveles
		files := map[string]string{
			filepath.Join(rootDir, "root.txt"):    "Root level file",
			filepath.Join(subDir1, "level1.txt"):  "Level 1 file",
			filepath.Join(subDir2, "level2.txt"):  "Level 2 file",
			filepath.Join(subDir3, "level3.txt"):  "Level 3 file",
		}
		
		for filePath, content := range files {
			err := os.WriteFile(filePath, []byte(content), 0644)
			if err != nil {
				t.Fatalf("Failed to create file %s: %v", filePath, err)
			}
		}
		
		// Verificar estructura usando Walk
		var foundFiles []string
		err = filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			
			if !info.IsDir() {
				// Obtener ruta relativa para comparación
				relPath, _ := filepath.Rel(rootDir, path)
				foundFiles = append(foundFiles, relPath)
			}
			
			return nil
		})
		
		if err != nil {
			t.Fatalf("Failed to walk directory tree: %v", err)
		}
		
		expectedFiles := 4
		if len(foundFiles) != expectedFiles {
			t.Errorf("Expected %d files, found %d: %v", expectedFiles, len(foundFiles), foundFiles)
		}
		
		t.Logf("Created nested structure with files: %v", foundFiles)
	})
	
	t.Log("✓ Directorios temporales funcionan correctamente")
}

// TestTempFileOperations - Operaciones avanzadas con archivos temporales
func TestTempFileOperations(t *testing.T) {
	t.Run("Copy to temporary file", func(t *testing.T) {
		// Crear archivo fuente
		sourceData := "This is the source file content.\nIt has multiple lines.\nAnd some data."
		
		sourceFile, err := os.CreateTemp("", "source-")
		if err != nil {
			t.Fatalf("Failed to create source file: %v", err)
		}
		defer os.Remove(sourceFile.Name())
		
		_, err = sourceFile.WriteString(sourceData)
		if err != nil {
			t.Fatalf("Failed to write source data: %v", err)
		}
		sourceFile.Close()
		
		// Crear archivo destino temporal
		destFile, err := os.CreateTemp("", "dest-")
		if err != nil {
			t.Fatalf("Failed to create dest file: %v", err)
		}
		defer os.Remove(destFile.Name())
		defer destFile.Close()
		
		// Copiar contenido
		sourceFile, err = os.Open(sourceFile.Name())
		if err != nil {
			t.Fatalf("Failed to reopen source file: %v", err)
		}
		defer sourceFile.Close()
		
		copied, err := io.Copy(destFile, sourceFile)
		if err != nil {
			t.Fatalf("Failed to copy file: %v", err)
		}
		
		if copied != int64(len(sourceData)) {
			t.Errorf("Expected to copy %d bytes, copied %d", len(sourceData), copied)
		}
		
		destFile.Close()
		
		// Verificar contenido
		destData, err := os.ReadFile(destFile.Name())
		if err != nil {
			t.Fatalf("Failed to read dest file: %v", err)
		}
		
		if string(destData) != sourceData {
			t.Error("Copied content doesn't match source")
		}
		
		t.Logf("Successfully copied %d bytes", copied)
	})
	
	t.Run("Temporary file with custom permissions", func(t *testing.T) {
		// Crear archivo temporal
		tmpFile, err := os.CreateTemp("", "perm-test-")
		if err != nil {
			t.Fatalf("Failed to create temporary file: %v", err)
		}
		defer os.Remove(tmpFile.Name())
		defer tmpFile.Close()
		
		// Cambiar permisos
		err = os.Chmod(tmpFile.Name(), 0600) // Solo lectura/escritura para el propietario
		if err != nil {
			t.Fatalf("Failed to change permissions: %v", err)
		}
		
		// Verificar permisos
		info, err := os.Stat(tmpFile.Name())
		if err != nil {
			t.Fatalf("Failed to stat file: %v", err)
		}
		
		expectedPerm := os.FileMode(0600)
		if info.Mode().Perm() != expectedPerm {
			t.Errorf("Expected permissions %v, got %v", expectedPerm, info.Mode().Perm())
		}
		
		t.Logf("File permissions set correctly: %v", info.Mode().Perm())
	})
	
	t.Run("Atomic file operations", func(t *testing.T) {
		// Simular escritura atómica usando archivo temporal
		finalPath := filepath.Join(os.TempDir(), "atomic-test.txt")
		defer os.Remove(finalPath)
		
		// Crear archivo temporal en el mismo directorio
		tmpFile, err := os.CreateTemp(filepath.Dir(finalPath), "atomic-*.tmp")
		if err != nil {
			t.Fatalf("Failed to create temporary file: %v", err)
		}
		tmpName := tmpFile.Name()
		defer os.Remove(tmpName) // En caso de error
		
		// Escribir datos
		data := "This is atomic write data\nMultiple lines\nComplete content"
		_, err = tmpFile.WriteString(data)
		if err != nil {
			tmpFile.Close()
			t.Fatalf("Failed to write data: %v", err)
		}
		
		// Cerrar archivo antes de rename
		err = tmpFile.Close()
		if err != nil {
			t.Fatalf("Failed to close temp file: %v", err)
		}
		
		// Renombrar atomically (en la mayoría de los sistemas de archivos)
		err = os.Rename(tmpName, finalPath)
		if err != nil {
			t.Fatalf("Failed to rename file: %v", err)
		}
		
		// Verificar archivo final
		readData, err := os.ReadFile(finalPath)
		if err != nil {
			t.Fatalf("Failed to read final file: %v", err)
		}
		
		if string(readData) != data {
			t.Error("Final file content doesn't match expected data")
		}
		
		t.Logf("Atomic write successful, file size: %d bytes", len(readData))
	})
	
	t.Log("✓ Operaciones avanzadas con archivos temporales funcionan correctamente")
}

// TestTempFileCleanup - Limpieza de archivos temporales
func TestTempFileCleanup(t *testing.T) {
	t.Run("Manual cleanup", func(t *testing.T) {
		var tempFiles []string
		
		// Crear múltiples archivos temporales
		for i := 0; i < 5; i++ {
			tmpFile, err := os.CreateTemp("", "cleanup-test-")
			if err != nil {
				t.Fatalf("Failed to create temp file %d: %v", i, err)
			}
			
			tempFiles = append(tempFiles, tmpFile.Name())
			tmpFile.Close()
		}
		
		// Verificar que todos existen
		for i, fileName := range tempFiles {
			if _, err := os.Stat(fileName); os.IsNotExist(err) {
				t.Errorf("Temp file %d should exist: %s", i, fileName)
			}
		}
		
		// Limpiar manualmente
		for i, fileName := range tempFiles {
			err := os.Remove(fileName)
			if err != nil {
				t.Errorf("Failed to remove temp file %d: %v", i, err)
			}
		}
		
		// Verificar que fueron eliminados
		for i, fileName := range tempFiles {
			if _, err := os.Stat(fileName); !os.IsNotExist(err) {
				t.Errorf("Temp file %d should be deleted: %s", i, fileName)
			}
		}
		
		t.Logf("Successfully cleaned up %d temporary files", len(tempFiles))
	})
	
	t.Run("Defer cleanup pattern", func(t *testing.T) {
		var createdFiles []string
		
		// Función que crea archivo temporal con defer cleanup
		createTempWithDefer := func() string {
			tmpFile, err := os.CreateTemp("", "defer-cleanup-")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			
			fileName := tmpFile.Name()
			createdFiles = append(createdFiles, fileName)
			
			// Setup defer cleanup
			defer func() {
				tmpFile.Close()
				os.Remove(fileName)
			}()
			
			// Usar archivo
			_, err = tmpFile.WriteString("temporary data")
			if err != nil {
				t.Errorf("Failed to write to temp file: %v", err)
			}
			
			return fileName
		}
		
		// Crear varios archivos
		for i := 0; i < 3; i++ {
			fileName := createTempWithDefer()
			
			// En este punto el archivo debería estar limpio debido a defer
			if _, err := os.Stat(fileName); !os.IsNotExist(err) {
				t.Errorf("File should be cleaned up: %s", fileName)
			}
		}
		
		t.Log("Defer cleanup pattern works correctly")
	})
	
	t.Run("Directory cleanup with RemoveAll", func(t *testing.T) {
		// Crear directorio temporal con estructura compleja
		tmpDir, err := os.MkdirTemp("", "removeall-test-")
		if err != nil {
			t.Fatalf("Failed to create temp directory: %v", err)
		}
		
		// Crear estructura anidada
		structure := []string{
			"file1.txt",
			"subdir1/file2.txt",
			"subdir1/file3.txt", 
			"subdir1/subdir2/file4.txt",
			"subdir1/subdir2/subdir3/file5.txt",
		}
		
		for _, path := range structure {
			fullPath := filepath.Join(tmpDir, path)
			
			// Crear directorio padre si no existe
			err := os.MkdirAll(filepath.Dir(fullPath), 0755)
			if err != nil {
				t.Fatalf("Failed to create directory for %s: %v", path, err)
			}
			
			// Crear archivo
			err = os.WriteFile(fullPath, []byte("test content"), 0644)
			if err != nil {
				t.Fatalf("Failed to create file %s: %v", path, err)
			}
		}
		
		// Verificar que la estructura existe
		for _, path := range structure {
			fullPath := filepath.Join(tmpDir, path)
			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				t.Errorf("File should exist before cleanup: %s", path)
			}
		}
		
		// Limpiar todo recursivamente
		err = os.RemoveAll(tmpDir)
		if err != nil {
			t.Fatalf("Failed to remove directory tree: %v", err)
		}
		
		// Verificar que todo fue eliminado
		if _, err := os.Stat(tmpDir); !os.IsNotExist(err) {
			t.Error("Directory should be completely removed")
		}
		
		t.Logf("Successfully removed directory tree with %d files", len(structure))
	})
	
	t.Log("✓ Limpieza de archivos temporales funciona correctamente")
}

// TestTempFileErrors - Manejo de errores con archivos temporales
func TestTempFileErrors(t *testing.T) {
	t.Run("Invalid directory for temp file", func(t *testing.T) {
		// Intentar crear archivo temporal en directorio no existente
		_, err := os.CreateTemp("/nonexistent/directory", "test-")
		
		if err == nil {
			t.Error("Should fail when creating temp file in nonexistent directory")
		}
		
		t.Logf("Expected error: %v", err)
	})
	
	t.Run("Permission denied directory", func(t *testing.T) {
		// Este test puede no funcionar en todos los sistemas
		// Crear directorio temporal y quitar permisos de escritura
		tmpDir, err := os.MkdirTemp("", "noperm-")
		if err != nil {
			t.Fatalf("Failed to create temp directory: %v", err)
		}
		defer os.RemoveAll(tmpDir)
		
		// Quitar permisos de escritura (puede no funcionar en Windows)
		originalMode, err := os.Stat(tmpDir)
		if err != nil {
			t.Fatalf("Failed to stat directory: %v", err)
		}
		
		err = os.Chmod(tmpDir, 0555) // Solo lectura y ejecución
		if err != nil {
			t.Logf("Cannot change permissions (may be Windows): %v", err)
			return // Skip en Windows
		}
		
		// Restaurar permisos al final
		defer os.Chmod(tmpDir, originalMode.Mode())
		
		// Intentar crear archivo temporal
		_, err = os.CreateTemp(tmpDir, "test-")
		if err == nil {
			t.Error("Should fail when creating temp file in read-only directory")
		}
		
		t.Logf("Expected permission error: %v", err)
	})
	
	t.Run("Disk space simulation", func(t *testing.T) {
		// Crear archivo temporal
		tmpFile, err := os.CreateTemp("", "diskspace-")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		defer os.Remove(tmpFile.Name())
		defer tmpFile.Close()
		
		// Intentar escribir datos grandes (simular falta de espacio)
		// Esto no necesariamente fallará, pero demuestra el patrón
		largeData := make([]byte, 1024*1024) // 1MB
		for i := range largeData {
			largeData[i] = byte(i % 256)
		}
		
		written, err := tmpFile.Write(largeData)
		if err != nil {
			t.Logf("Write failed (possibly disk space): %v", err)
		} else {
			t.Logf("Successfully wrote %d bytes", written)
		}
		
		// Verificar sincronización
		err = tmpFile.Sync()
		if err != nil {
			t.Logf("Sync failed: %v", err)
		}
	})
	
	t.Log("✓ Manejo de errores con archivos temporales funciona correctamente")
}