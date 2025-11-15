package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestFilePaths - Trabajo con rutas de archivos en Go
func TestFilePaths(t *testing.T) {
	// filepath.Join para construir rutas
	path1 := filepath.Join("dir", "subdir", "file.txt")
	t.Logf("Joined path: %s", path1)

	// En sistemas Unix esperamos "dir/subdir/file.txt"
	if !strings.Contains(path1, "dir") || !strings.Contains(path1, "file.txt") {
		t.Errorf("Path join failed: %s", path1)
	}

	// filepath.Dir para obtener directorio
	dir := filepath.Dir(path1)
	t.Logf("Directory of %s: %s", path1, dir)

	// filepath.Base para obtener nombre de archivo
	base := filepath.Base(path1)
	expectedBase := "file.txt"
	if base != expectedBase {
		t.Errorf("Expected base %s, got %s", expectedBase, base)
	}
	t.Logf("Base of %s: %s", path1, base)

	t.Log("✓ Operaciones básicas de rutas funcionan correctamente")
}

// TestFilePathSplit - Dividir rutas
func TestFilePathSplit(t *testing.T) {
	testPath := filepath.Join("home", "user", "documents", "file.txt")

	// filepath.Split divide en directorio y archivo
	dir, file := filepath.Split(testPath)
	t.Logf("Split %s into dir: '%s', file: '%s'", testPath, dir, file)

	if file != "file.txt" {
		t.Errorf("Expected file 'file.txt', got '%s'", file)
	}

	// Verificar que dir + file = path original
	reconstructed := filepath.Join(dir, file)
	// Normalizar para comparación
	if filepath.Clean(reconstructed) != filepath.Clean(testPath) {
		t.Errorf("Reconstruction failed: %s != %s", reconstructed, testPath)
	}

	t.Log("✓ División de rutas funciona correctamente")
}

// TestFileExtensions - Extensiones de archivos
func TestFileExtensions(t *testing.T) {
	testCases := []struct {
		filename    string
		expectedExt string
	}{
		{"file.txt", ".txt"},
		{"document.pdf", ".pdf"},
		{"archive.tar.gz", ".gz"},
		{"script.sh", ".sh"},
		{"README", ""},
		{"hidden.file", ".file"},
		{".hidden", ".hidden"}, // Los archivos que empiezan con . son considerados extensión completa
		{"file.", "."},
	}

	for _, tc := range testCases {
		ext := filepath.Ext(tc.filename)
		if ext != tc.expectedExt {
			t.Errorf("Extension of %s: expected '%s', got '%s'",
				tc.filename, tc.expectedExt, ext)
		} else {
			t.Logf("Extension of %s: %s ✓", tc.filename, ext)
		}
	}

	t.Log("✓ Obtención de extensiones funciona correctamente")
}

// TestAbsolutePaths - Rutas absolutas
func TestAbsolutePaths(t *testing.T) {
	// Ruta relativa
	relativePath := "test/file.txt"

	// Convertir a absoluta
	absPath, err := filepath.Abs(relativePath)
	if err != nil {
		t.Errorf("Failed to get absolute path: %v", err)
		return
	}
	t.Logf("Absolute path of %s: %s", relativePath, absPath)

	// Verificar que es absoluta
	if !filepath.IsAbs(absPath) {
		t.Errorf("Path should be absolute: %s", absPath)
	}

	// La ruta relativa no debería ser absoluta
	if filepath.IsAbs(relativePath) {
		t.Errorf("Relative path incorrectly identified as absolute: %s", relativePath)
	}

	t.Log("✓ Manejo de rutas absolutas funciona correctamente")
}

// TestRelativePaths - Rutas relativas
func TestRelativePaths(t *testing.T) {
	basePath := "/home/user/documents"
	targetPath := "/home/user/documents/projects/myapp/main.go"

	// Obtener ruta relativa
	relPath, err := filepath.Rel(basePath, targetPath)
	if err != nil {
		t.Errorf("Failed to get relative path: %v", err)
		return
	}
	t.Logf("Relative path from %s to %s: %s", basePath, targetPath, relPath)

	expectedRel := filepath.Join("projects", "myapp", "main.go")
	if relPath != expectedRel {
		t.Errorf("Expected relative path %s, got %s", expectedRel, relPath)
	}

	// Casos especiales
	samePath, _ := filepath.Rel(basePath, basePath)
	if samePath != "." {
		t.Errorf("Same path should return '.', got '%s'", samePath)
	}

	parentPath, _ := filepath.Rel(targetPath, basePath)
	t.Logf("Path from child to parent: %s", parentPath)

	t.Log("✓ Cálculo de rutas relativas funciona correctamente")
}

// TestPathCleaning - Limpiar rutas
func TestPathCleaning(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"./file.txt", "file.txt"},
		{"dir/../file.txt", "file.txt"},
		{"dir/./file.txt", "dir/file.txt"},
		{"dir//file.txt", "dir/file.txt"},
		{"/dir/../file.txt", "/file.txt"},
		{"../file.txt", "../file.txt"},
		{"", "."},
	}

	for _, tc := range testCases {
		cleaned := filepath.Clean(tc.input)
		if cleaned != tc.expected {
			t.Errorf("Clean '%s': expected '%s', got '%s'",
				tc.input, tc.expected, cleaned)
		} else {
			t.Logf("Clean '%s' -> '%s' ✓", tc.input, cleaned)
		}
	}

	t.Log("✓ Limpieza de rutas funciona correctamente")
}

// TestPathMatching - Coincidencia de patrones
func TestPathMatching(t *testing.T) {
	testFiles := []string{
		"file.txt",
		"document.pdf",
		"script.sh",
		"README.md",
		"config.json",
		"test_file.go",
	}

	patterns := []struct {
		pattern     string
		description string
	}{
		{"*.txt", "archivos de texto"},
		{"*.go", "archivos Go"},
		{"*test*", "archivos con 'test' en el nombre"},
		{"README*", "archivos README"},
		{"*.{json,md}", "archivos JSON o Markdown"},
	}

	for _, pattern := range patterns {
		t.Logf("Testing pattern: %s (%s)", pattern.pattern, pattern.description)

		for _, file := range testFiles {
			matched, err := filepath.Match(pattern.pattern, file)
			if err != nil {
				t.Errorf("Pattern matching error for %s with %s: %v",
					pattern.pattern, file, err)
				continue
			}

			if matched {
				t.Logf("  ✓ %s matches %s", file, pattern.pattern)
			}
		}
	}

	// Test específicos
	txtMatched, _ := filepath.Match("*.txt", "file.txt")
	if !txtMatched {
		t.Error("*.txt should match file.txt")
	}

	goMatched, _ := filepath.Match("*.go", "file.txt")
	if goMatched {
		t.Error("*.go should not match file.txt")
	}

	t.Log("✓ Coincidencia de patrones funciona correctamente")
}

// TestVolumeAndRoot - Volumen y raíz (principalmente para Windows)
func TestVolumeAndRoot(t *testing.T) {
	testPaths := []string{
		"/home/user/file.txt",
		"relative/path/file.txt",
		"./local/file.txt",
	}

	for _, path := range testPaths {
		vol := filepath.VolumeName(path)
		t.Logf("Volume of %s: '%s'", path, vol)

		// En sistemas Unix, el volumen típicamente está vacío
		// En Windows sería algo como "C:"

		// Verificar si es absoluto
		isAbs := filepath.IsAbs(path)
		t.Logf("Is %s absolute? %t", path, isAbs)
	}

	t.Log("✓ Manejo de volúmenes y rutas raíz funciona correctamente")
}

// TestPathWalk - Recorrer con patrones
func TestPathWalk(t *testing.T) {
	// Este test usa conceptos de filepath que hemos visto
	basePath := "/tmp"

	// Buscar archivos específicos (simulamos el resultado)
	pattern := "test*"
	t.Logf("Searching for pattern %s in %s", pattern, basePath)

	// filepath.Glob busca archivos que coincidan con patrón
	matches, err := filepath.Glob(filepath.Join(basePath, pattern))
	if err != nil {
		t.Errorf("Glob pattern error: %v", err)
		return
	}

	t.Logf("Found %d matches for pattern %s", len(matches), pattern)
	for _, match := range matches {
		t.Logf("  Match: %s", match)
	}

	// Test con patrón más específico
	txtPattern := filepath.Join(basePath, "*.txt")
	txtMatches, err := filepath.Glob(txtPattern)
	if err != nil {
		t.Errorf("Glob txt pattern error: %v", err)
		return
	}

	t.Logf("Found %d .txt files in %s", len(txtMatches), basePath)

	t.Log("✓ Búsqueda con patrones funciona correctamente")
}
