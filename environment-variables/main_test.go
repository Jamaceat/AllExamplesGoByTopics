package main

import (
	"os"
	"testing"
)

// TestGetEnvVar - Obtener variables de entorno
func TestGetEnvVar(t *testing.T) {
	// Obtener variable existente
	home := os.Getenv("HOME")
	if home == "" {
		// En algunos sistemas podría ser diferente
		user := os.Getenv("USER")
		t.Logf("HOME vacío, USER: %s", user)
	} else {
		t.Logf("HOME directory: %s", home)
	}

	// Obtener variable que no existe
	nonExistent := os.Getenv("NON_EXISTENT_VAR_12345")
	if nonExistent != "" {
		t.Errorf("Variable que no debería existir tiene valor: %s", nonExistent)
	}

	t.Log("✓ Obtener variables de entorno funciona correctamente")
}

// TestSetEnvVar - Establecer variables de entorno
func TestSetEnvVar(t *testing.T) {
	key := "TEST_VAR"
	value := "test_value"

	// Establecer variable
	err := os.Setenv(key, value)
	if err != nil {
		t.Fatalf("Error estableciendo variable: %v", err)
	}

	// Verificar que se estableció
	retrieved := os.Getenv(key)
	if retrieved != value {
		t.Errorf("Valor incorrecto: esperado %s, obtenido %s", value, retrieved)
	}

	// Limpiar después de la prueba
	defer os.Unsetenv(key)

	t.Logf("Variable %s establecida con valor: %s", key, retrieved)
	t.Log("✓ Establecer variables de entorno funciona correctamente")
}

// TestUnsetEnvVar - Eliminar variables de entorno
func TestUnsetEnvVar(t *testing.T) {
	key := "TEMP_TEST_VAR"
	value := "temporary_value"

	// Establecer variable temporal
	os.Setenv(key, value)

	// Verificar que existe
	if os.Getenv(key) != value {
		t.Fatalf("Variable temporal no se estableció correctamente")
	}

	// Eliminar variable
	err := os.Unsetenv(key)
	if err != nil {
		t.Fatalf("Error eliminando variable: %v", err)
	}

	// Verificar que se eliminó
	retrieved := os.Getenv(key)
	if retrieved != "" {
		t.Errorf("Variable no se eliminó correctamente, valor: %s", retrieved)
	}

	t.Logf("Variable %s eliminada correctamente", key)
	t.Log("✓ Eliminar variables de entorno funciona correctamente")
}

// TestLookupEnvVar - Verificar existencia de variables
func TestLookupEnvVar(t *testing.T) {
	// Variable que probablemente existe
	homeValue, homeExists := os.LookupEnv("HOME")
	if homeExists {
		t.Logf("HOME existe con valor: %s", homeValue)
	} else {
		t.Log("HOME no existe en este sistema")
	}

	// Variable que definitivamente no existe
	nonExistentValue, nonExistentExists := os.LookupEnv("DEFINITELY_NON_EXISTENT_VAR_123456")
	if nonExistentExists {
		t.Errorf("Variable que no debería existir fue encontrada: %s", nonExistentValue)
	}

	// Establecer variable vacía para probar diferencia con no existente
	key := "EMPTY_VAR_TEST"
	os.Setenv(key, "")
	defer os.Unsetenv(key)

	emptyValue, emptyExists := os.LookupEnv(key)
	if !emptyExists {
		t.Error("Variable vacía debería existir pero no fue encontrada")
	}
	if emptyValue != "" {
		t.Errorf("Variable vacía debería tener valor vacío, obtenido: %s", emptyValue)
	}

	t.Log("✓ Verificar existencia de variables funciona correctamente")
}

// TestEnvironList - Listar todas las variables
func TestEnvironList(t *testing.T) {
	// Obtener todas las variables de entorno
	envVars := os.Environ()

	if len(envVars) == 0 {
		t.Error("No se encontraron variables de entorno")
		return
	}

	t.Logf("Total de variables de entorno: %d", len(envVars))

	// Mostrar algunas variables comunes
	commonVars := []string{"PATH", "HOME", "USER", "SHELL", "PWD"}

	for _, varName := range commonVars {
		value := os.Getenv(varName)
		if value != "" {
			t.Logf("%s: %s", varName, value)
		} else {
			t.Logf("%s: (no definida)", varName)
		}
	}

	// Contar variables que empiezan con diferentes prefijos
	prefixes := map[string]int{
		"GO":   0,
		"PATH": 0,
		"LC_":  0,
		"XDG_": 0,
	}

	for _, env := range envVars {
		for prefix := range prefixes {
			if hasPrefix(env, prefix) {
				prefixes[prefix]++
			}
		}
	}

	t.Log("Variables por prefijo:")
	for prefix, count := range prefixes {
		t.Logf("  %s*: %d variables", prefix, count)
	}

	t.Log("✓ Listar variables de entorno funciona correctamente")
}

// Helper function para verificar si string tiene prefijo
func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// TestEnvVarExpansion - Expansión de variables
func TestEnvVarExpansion(t *testing.T) {
	// Establecer variables para prueba
	os.Setenv("TEST_BASE", "/tmp")
	os.Setenv("TEST_SUBDIR", "testdir")
	defer os.Unsetenv("TEST_BASE")
	defer os.Unsetenv("TEST_SUBDIR")

	// Función simple para expandir variables (sin usar os.ExpandEnv)
	expandVar := func(template string) string {
		// Implementación muy simple: solo reemplaza $TEST_BASE y $TEST_SUBDIR
		result := template
		if contains(result, "$TEST_BASE") {
			result = replace(result, "$TEST_BASE", os.Getenv("TEST_BASE"))
		}
		if contains(result, "$TEST_SUBDIR") {
			result = replace(result, "$TEST_SUBDIR", os.Getenv("TEST_SUBDIR"))
		}
		return result
	}

	// Probar expansión
	template := "$TEST_BASE/$TEST_SUBDIR/file.txt"
	expanded := expandVar(template)
	expected := "/tmp/testdir/file.txt"

	if expanded != expected {
		t.Errorf("Expansión incorrecta: esperado %s, obtenido %s", expected, expanded)
	}

	t.Logf("Template: %s", template)
	t.Logf("Expanded: %s", expanded)
	t.Log("✓ Expansión de variables funciona correctamente")
}

// Helper functions
func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func replace(s, old, new string) string {
	index := indexOf(s, old)
	if index == -1 {
		return s
	}
	return s[:index] + new + s[index+len(old):]
}

// TestEnvVarDefault - Valores por defecto
func TestEnvVarDefault(t *testing.T) {
	// Función helper para obtener variable con valor por defecto
	getEnvWithDefault := func(key, defaultValue string) string {
		if value := os.Getenv(key); value != "" {
			return value
		}
		return defaultValue
	}

	// Variable que no existe - debería usar default
	nonExistentVar := "NON_EXISTENT_VAR_FOR_DEFAULT_TEST"
	defaultValue := "default_value"
	result := getEnvWithDefault(nonExistentVar, defaultValue)

	if result != defaultValue {
		t.Errorf("Default no funcionó: esperado %s, obtenido %s", defaultValue, result)
	}

	// Variable que existe - debería usar valor real
	os.Setenv("EXISTING_VAR_TEST", "real_value")
	defer os.Unsetenv("EXISTING_VAR_TEST")

	realResult := getEnvWithDefault("EXISTING_VAR_TEST", "should_not_use_this")
	if realResult != "real_value" {
		t.Errorf("Variable existente no funcionó: esperado real_value, obtenido %s", realResult)
	}

	t.Logf("Variable no existente con default: %s", result)
	t.Logf("Variable existente: %s", realResult)
	t.Log("✓ Valores por defecto funcionan correctamente")
}

// TestEnvVarTypes - Diferentes tipos de datos en variables
func TestEnvVarTypes(t *testing.T) {
	// Establecer variables con diferentes tipos de datos
	testVars := map[string]string{
		"TEST_STRING":  "hello world",
		"TEST_NUMBER":  "12345",
		"TEST_FLOAT":   "3.14159",
		"TEST_BOOLEAN": "true",
		"TEST_EMPTY":   "",
		"TEST_SPACES":  "  value with spaces  ",
	}

	// Establecer todas las variables
	for key, value := range testVars {
		os.Setenv(key, value)
		defer os.Unsetenv(key)
	}

	// Funciones de conversión simples
	parseBool := func(s string) bool {
		return s == "true" || s == "TRUE" || s == "1"
	}

	parseInt := func(s string) (int, bool) {
		// Implementación simple de parsing de int
		if s == "" {
			return 0, false
		}

		result := 0
		for _, char := range s {
			if char < '0' || char > '9' {
				return 0, false
			}
			result = result*10 + int(char-'0')
		}
		return result, true
	}

	// Probar conversiones
	stringVar := os.Getenv("TEST_STRING")
	if stringVar != "hello world" {
		t.Errorf("String var incorrecta: %s", stringVar)
	}

	numberStr := os.Getenv("TEST_NUMBER")
	if number, ok := parseInt(numberStr); !ok || number != 12345 {
		t.Errorf("Number parsing falló: %s -> %d", numberStr, number)
	}

	boolStr := os.Getenv("TEST_BOOLEAN")
	if !parseBool(boolStr) {
		t.Errorf("Boolean parsing falló: %s", boolStr)
	}

	emptyVar := os.Getenv("TEST_EMPTY")
	if emptyVar != "" {
		t.Errorf("Empty var debería ser vacía: '%s'", emptyVar)
	}

	spacesVar := os.Getenv("TEST_SPACES")
	if spacesVar != "  value with spaces  " {
		t.Errorf("Spaces var incorrecta: '%s'", spacesVar)
	}

	t.Log("Valores recuperados:")
	for key := range testVars {
		t.Logf("  %s: '%s'", key, os.Getenv(key))
	}

	t.Log("✓ Diferentes tipos de datos funcionan correctamente")
}
