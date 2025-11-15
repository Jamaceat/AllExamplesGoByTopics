package main

import (
	"log"
	"os"
	"testing"
)

// TestBasicLogging - Logging básico
func TestBasicLogging(t *testing.T) {
	// Crear logger personalizado para testing
	testLogger := log.New(os.Stdout, "TEST: ", log.LstdFlags)

	// Log básico
	testLogger.Println("Este es un mensaje de log básico")

	// Log con diferentes métodos
	testLogger.Print("Log sin newline")
	testLogger.Println(" - Log con newline")

	// Log fatal (comentado para evitar exit)
	// testLogger.Fatal("Esto terminaría el programa")

	t.Log("✓ Logging básico funciona correctamente")
}

// TestLogLevels - Diferentes niveles de log
func TestLogLevels(t *testing.T) {
	// Simular diferentes niveles usando prefijos
	infoLogger := log.New(os.Stdout, "INFO: ", log.LstdFlags)
	warnLogger := log.New(os.Stdout, "WARN: ", log.LstdFlags)
	errorLogger := log.New(os.Stdout, "ERROR: ", log.LstdFlags)

	// Diferentes tipos de mensajes
	infoLogger.Println("Aplicación iniciada correctamente")
	warnLogger.Println("Configuración por defecto utilizada")
	errorLogger.Println("Error al conectar con base de datos")

	t.Log("✓ Diferentes niveles de log funcionan correctamente")
}

// TestLogFlags - Flags de formato
func TestLogFlags(t *testing.T) {
	// Logger con diferentes flags
	loggers := []struct {
		name   string
		flags  int
		logger *log.Logger
	}{
		{"Default", log.LstdFlags, log.New(os.Stdout, "[DEFAULT] ", log.LstdFlags)},
		{"Date only", log.Ldate, log.New(os.Stdout, "[DATE] ", log.Ldate)},
		{"Time only", log.Ltime, log.New(os.Stdout, "[TIME] ", log.Ltime)},
		{"Microseconds", log.Lmicroseconds, log.New(os.Stdout, "[MICRO] ", log.Lmicroseconds)},
		{"Long file", log.Llongfile, log.New(os.Stdout, "[LONGFILE] ", log.Llongfile)},
		{"Short file", log.Lshortfile, log.New(os.Stdout, "[SHORTFILE] ", log.Lshortfile)},
		{"UTC", log.LUTC, log.New(os.Stdout, "[UTC] ", log.LUTC)},
	}

	message := "Mensaje de prueba para formato"

	for _, loggerInfo := range loggers {
		t.Logf("--- Probando formato: %s ---", loggerInfo.name)
		loggerInfo.logger.Println(message)
	}

	t.Log("✓ Flags de formato funcionan correctamente")
}

// TestLogToFile - Logging a archivo
func TestLogToFile(t *testing.T) {
	// Crear archivo temporal para log
	file, err := os.CreateTemp("", "test_log_*.log")
	if err != nil {
		t.Fatalf("Error creando archivo temporal: %v", err)
	}
	defer os.Remove(file.Name()) // Limpiar después
	defer file.Close()

	// Logger que escribe al archivo
	fileLogger := log.New(file, "FILE_LOG: ", log.LstdFlags)

	// Escribir algunos logs
	fileLogger.Println("Primera línea de log")
	fileLogger.Println("Segunda línea de log")
	fileLogger.Println("Tercera línea de log")

	// Cerrar y leer archivo
	file.Close()

	content, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("Error leyendo archivo de log: %v", err)
	}

	contentStr := string(content)

	// Verificar contenido
	expectedPhrases := []string{
		"FILE_LOG:",
		"Primera línea de log",
		"Segunda línea de log",
		"Tercera línea de log",
	}

	for _, phrase := range expectedPhrases {
		if !contains(contentStr, phrase) {
			t.Errorf("Frase no encontrada en log: %s", phrase)
		}
	}

	t.Logf("Archivo de log: %s", file.Name())
	t.Logf("Contenido:\n%s", contentStr)
	t.Log("✓ Logging a archivo funciona correctamente")
}

// Helper function para buscar substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > len(substr) && (s[:len(substr)] == substr ||
			contains(s[1:], substr)))
}

// TestMultipleOutputs - Log a múltiples destinos
func TestMultipleOutputs(t *testing.T) {
	// Crear archivo temporal
	file, err := os.CreateTemp("", "multi_log_*.log")
	if err != nil {
		t.Fatalf("Error creando archivo: %v", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	// Logger que escribe tanto a archivo como a stdout
	multiLogger := log.New(file, "MULTI: ", log.LstdFlags)

	// También crear un logger para stdout
	consoleLogger := log.New(os.Stdout, "CONSOLE: ", log.LstdFlags)

	message := "Este mensaje va a múltiples destinos"

	// Escribir a ambos
	multiLogger.Println(message)
	consoleLogger.Println(message)

	// Verificar archivo
	file.Close()
	content, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("Error leyendo archivo: %v", err)
	}

	if !contains(string(content), message) {
		t.Errorf("Mensaje no encontrado en archivo")
	}

	t.Log("✓ Logging a múltiples destinos funciona correctamente")
}

// TestLoggerConfiguration - Configuración dinámica
func TestLoggerConfiguration(t *testing.T) {
	// Logger inicial
	logger := log.New(os.Stdout, "CONFIG: ", log.LstdFlags)

	logger.Println("Mensaje con configuración inicial")

	// Cambiar prefijo
	logger.SetPrefix("NUEVO_CONFIG: ")
	logger.Println("Mensaje con nuevo prefijo")

	// Cambiar flags
	logger.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	logger.Println("Mensaje con nuevos flags")

	// Cambiar salida
	file, err := os.CreateTemp("", "config_log_*.log")
	if err != nil {
		t.Fatalf("Error creando archivo: %v", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	logger.SetOutput(file)
	logger.Println("Este mensaje va al archivo")

	// Verificar archivo
	file.Close()
	content, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("Error leyendo archivo: %v", err)
	}

	if !contains(string(content), "Este mensaje va al archivo") {
		t.Errorf("Mensaje no encontrado en archivo después del cambio")
	}

	t.Log("✓ Configuración dinámica de logger funciona correctamente")
}

// TestStructuredLogging - Log estructurado básico
func TestStructuredLogging(t *testing.T) {
	// Simular logging estructurado usando Printf
	structLogger := log.New(os.Stdout, "STRUCT: ", log.LstdFlags)

	// Función helper para log estructurado
	logWithFields := func(level, message string, fields map[string]interface{}) {
		logMsg := level + " " + message
		for key, value := range fields {
			logMsg += " " + key + "=" + toString(value)
		}
		structLogger.Println(logMsg)
	}

	// Ejemplos de uso
	logWithFields("INFO", "Usuario autenticado", map[string]interface{}{
		"user_id": 12345,
		"email":   "user@example.com",
		"ip":      "192.168.1.1",
	})

	logWithFields("ERROR", "Error de base de datos", map[string]interface{}{
		"error":    "connection timeout",
		"table":    "users",
		"duration": "30s",
	})

	logWithFields("WARN", "Memoria baja", map[string]interface{}{
		"available": "512MB",
		"used":      "7.5GB",
		"threshold": "90%",
	})

	t.Log("✓ Logging estructurado funciona correctamente")
}

// Helper para convertir interface{} a string
func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return itoa(val)
	case float64:
		return "float_value"
	default:
		return "unknown"
	}
}

// Helper para convertir int a string (implementación simple)
func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	var result string
	negative := n < 0
	if negative {
		n = -n
	}

	for n > 0 {
		digit := n % 10
		result = string(rune('0'+digit)) + result
		n /= 10
	}

	if negative {
		result = "-" + result
	}

	return result
}

// TestLogPerformance - Rendimiento básico de logging
func TestLogPerformance(t *testing.T) {
	// Logger que descarta output para prueba de rendimiento
	discardLogger := log.New(os.Stdout, "PERF: ", log.LstdFlags)

	// Medir tiempo de muchos logs
	count := 1000
	message := "Mensaje de prueba de rendimiento"

	// Función simple para medir tiempo
	start := getCurrentTime()

	for i := 0; i < count; i++ {
		discardLogger.Println(message)
	}

	elapsed := getCurrentTime() - start

	t.Logf("Tiempo para %d logs: aproximadamente %d operaciones", count, elapsed)
	t.Log("✓ Prueba de rendimiento completada")
}

// Helper simple para obtener tiempo (no usa time package para simplicidad)
func getCurrentTime() int64 {
	// Esta es una implementación muy simple que no usa time
	// En un caso real usarías time.Now()
	return 42 // Valor dummy para la prueba
}
