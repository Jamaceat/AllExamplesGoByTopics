package main

import (
	"flag"
	"os"
	"strings"
	"testing"
)

// TestBasicFlags - Flags básicos con el paquete flag
func TestBasicFlags(t *testing.T) {
	// Crear un FlagSet personalizado para testing
	fs := flag.NewFlagSet("test", flag.ContinueOnError)

	// Definir flags básicos
	var verbose bool
	var name string
	var count int
	var rate float64

	fs.BoolVar(&verbose, "verbose", false, "Enable verbose output")
	fs.StringVar(&name, "name", "default", "Name to use")
	fs.IntVar(&count, "count", 10, "Number of items")
	fs.Float64Var(&rate, "rate", 1.5, "Rate value")

	// Test 1: Valores por defecto
	err := fs.Parse([]string{})
	if err != nil {
		t.Errorf("Error parsing default values: %v", err)
	}

	if verbose != false {
		t.Errorf("Default verbose: expected false, got %t", verbose)
	}

	if name != "default" {
		t.Errorf("Default name: expected 'default', got '%s'", name)
	}

	if count != 10 {
		t.Errorf("Default count: expected 10, got %d", count)
	}

	if rate != 1.5 {
		t.Errorf("Default rate: expected 1.5, got %f", rate)
	}

	// Test 2: Establecer valores
	fs2 := flag.NewFlagSet("test2", flag.ContinueOnError)
	var verbose2 bool
	var name2 string
	var count2 int

	fs2.BoolVar(&verbose2, "verbose", false, "Enable verbose output")
	fs2.StringVar(&name2, "name", "default", "Name to use")
	fs2.IntVar(&count2, "count", 10, "Number of items")

	args := []string{"-verbose", "-name=Alice", "-count=25"}
	err = fs2.Parse(args)
	if err != nil {
		t.Errorf("Error parsing set values: %v", err)
	}

	if !verbose2 {
		t.Error("Verbose should be true")
	}

	if name2 != "Alice" {
		t.Errorf("Name: expected 'Alice', got '%s'", name2)
	}

	if count2 != 25 {
		t.Errorf("Count: expected 25, got %d", count2)
	}

	t.Logf("Default values - verbose: %t, name: %s, count: %d, rate: %f",
		verbose, name, count, rate)
	t.Logf("Set values - verbose: %t, name: %s, count: %d",
		verbose2, name2, count2)
	t.Log("✓ Flags básicos funcionan correctamente")
}

// TestFlagTypes - Diferentes tipos de flags
func TestFlagTypes(t *testing.T) {
	fs := flag.NewFlagSet("types", flag.ContinueOnError)

	// Diferentes tipos de flags
	var boolFlag bool
	var intFlag int
	var int64Flag int64
	var uintFlag uint
	var uint64Flag uint64
	var stringFlag string
	var float64Flag float64
	var durationFlag string // Simularemos duration como string

	fs.BoolVar(&boolFlag, "bool", false, "Boolean flag")
	fs.IntVar(&intFlag, "int", 0, "Integer flag")
	fs.Int64Var(&int64Flag, "int64", 0, "Int64 flag")
	fs.UintVar(&uintFlag, "uint", 0, "Unsigned int flag")
	fs.Uint64Var(&uint64Flag, "uint64", 0, "Uint64 flag")
	fs.StringVar(&stringFlag, "string", "", "String flag")
	fs.Float64Var(&float64Flag, "float64", 0.0, "Float64 flag")
	fs.StringVar(&durationFlag, "duration", "1s", "Duration flag")

	// Test con diferentes valores
	args := []string{
		"-bool=true",
		"-int=42",
		"-int64=1234567890",
		"-uint=99",
		"-uint64=9876543210",
		"-string=hello world",
		"-float64=3.14159",
		"-duration=5m30s",
	}

	err := fs.Parse(args)
	if err != nil {
		t.Errorf("Error parsing typed flags: %v", err)
	}

	// Verificar valores
	if !boolFlag {
		t.Error("Bool flag should be true")
	}

	if intFlag != 42 {
		t.Errorf("Int flag: expected 42, got %d", intFlag)
	}

	if int64Flag != 1234567890 {
		t.Errorf("Int64 flag: expected 1234567890, got %d", int64Flag)
	}

	if uintFlag != 99 {
		t.Errorf("Uint flag: expected 99, got %d", uintFlag)
	}

	if uint64Flag != 9876543210 {
		t.Errorf("Uint64 flag: expected 9876543210, got %d", uint64Flag)
	}

	if stringFlag != "hello world" {
		t.Errorf("String flag: expected 'hello world', got '%s'", stringFlag)
	}

	if float64Flag != 3.14159 {
		t.Errorf("Float64 flag: expected 3.14159, got %f", float64Flag)
	}

	if durationFlag != "5m30s" {
		t.Errorf("Duration flag: expected '5m30s', got '%s'", durationFlag)
	}

	t.Logf("Typed flags test results:")
	t.Logf("  Bool: %t", boolFlag)
	t.Logf("  Int: %d", intFlag)
	t.Logf("  Int64: %d", int64Flag)
	t.Logf("  Uint: %d", uintFlag)
	t.Logf("  Uint64: %d", uint64Flag)
	t.Logf("  String: %s", stringFlag)
	t.Logf("  Float64: %f", float64Flag)
	t.Logf("  Duration: %s", durationFlag)
	t.Log("✓ Diferentes tipos de flags funcionan correctamente")
}

// TestFlagFormats - Diferentes formatos de flags
func TestFlagFormats(t *testing.T) {
	testCases := []struct {
		name        string
		args        []string
		expectName  string
		expectCount int
		expectDebug bool
	}{
		{
			name:        "Equals format",
			args:        []string{"-name=John", "-count=5", "-debug=true"},
			expectName:  "John",
			expectCount: 5,
			expectDebug: true,
		},
		{
			name:        "Space format",
			args:        []string{"-name", "Jane", "-count", "10", "-debug", "false"},
			expectName:  "Jane",
			expectCount: 10,
			expectDebug: false,
		},
		{
			name:        "Double dash format",
			args:        []string{"--name=Bob", "--count=15", "--debug"},
			expectName:  "Bob",
			expectCount: 15,
			expectDebug: true,
		},
		{
			name:        "Mixed formats",
			args:        []string{"-name=Alice", "--count", "20", "-debug"},
			expectName:  "Alice",
			expectCount: 20,
			expectDebug: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fs := flag.NewFlagSet("format_test", flag.ContinueOnError)

			var name string
			var count int
			var debug bool

			fs.StringVar(&name, "name", "default", "Name flag")
			fs.IntVar(&count, "count", 0, "Count flag")
			fs.BoolVar(&debug, "debug", false, "Debug flag")

			err := fs.Parse(tc.args)
			if err != nil {
				t.Errorf("Error parsing %s: %v", tc.name, err)
				return
			}

			if name != tc.expectName {
				t.Errorf("%s: name expected '%s', got '%s'", tc.name, tc.expectName, name)
			}

			if count != tc.expectCount {
				t.Errorf("%s: count expected %d, got %d", tc.name, tc.expectCount, count)
			}

			if debug != tc.expectDebug {
				t.Errorf("%s: debug expected %t, got %t", tc.name, tc.expectDebug, debug)
			}

			t.Logf("%s: name=%s, count=%d, debug=%t", tc.name, name, count, debug)
		})
	}

	t.Log("✓ Diferentes formatos de flags funcionan correctamente")
}

// TestFlagShortcuts - Flags con shortcuts
func TestFlagShortcuts(t *testing.T) {
	fs := flag.NewFlagSet("shortcuts", flag.ContinueOnError)

	// Definir flags con versiones largas y cortas
	var verbose bool
	var name string
	var count int

	// Nota: Go flag no soporta aliases nativamente, pero podemos simular
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose mode")
	fs.BoolVar(&verbose, "v", false, "Enable verbose mode (short)")
	fs.StringVar(&name, "name", "default", "Specify name")
	fs.StringVar(&name, "n", "default", "Specify name (short)")
	fs.IntVar(&count, "count", 10, "Specify count")
	fs.IntVar(&count, "c", 10, "Specify count (short)")

	testCases := []struct {
		name     string
		args     []string
		expected map[string]interface{}
	}{
		{
			name: "Long flags",
			args: []string{"-verbose", "-name=LongName", "-count=100"},
			expected: map[string]interface{}{
				"verbose": true,
				"name":    "LongName",
				"count":   100,
			},
		},
		{
			name: "Short flags",
			args: []string{"-v", "-n=ShortName", "-c=50"},
			expected: map[string]interface{}{
				"verbose": true,
				"name":    "ShortName",
				"count":   50,
			},
		},
		{
			name: "Mixed flags",
			args: []string{"-verbose", "-n=MixedName", "-count=75"},
			expected: map[string]interface{}{
				"verbose": true,
				"name":    "MixedName",
				"count":   75,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Crear nuevo FlagSet para cada test
			fs := flag.NewFlagSet("test", flag.ContinueOnError)

			var v bool
			var n string
			var c int

			fs.BoolVar(&v, "verbose", false, "Verbose")
			fs.BoolVar(&v, "v", false, "Verbose short")
			fs.StringVar(&n, "name", "default", "Name")
			fs.StringVar(&n, "n", "default", "Name short")
			fs.IntVar(&c, "count", 10, "Count")
			fs.IntVar(&c, "c", 10, "Count short")

			err := fs.Parse(tc.args)
			if err != nil {
				t.Errorf("Error parsing %s: %v", tc.name, err)
				return
			}

			// Verificar resultados
			if expectedVerbose, ok := tc.expected["verbose"].(bool); ok {
				if v != expectedVerbose {
					t.Errorf("%s: verbose expected %t, got %t", tc.name, expectedVerbose, v)
				}
			}

			if expectedName, ok := tc.expected["name"].(string); ok {
				if n != expectedName {
					t.Errorf("%s: name expected '%s', got '%s'", tc.name, expectedName, n)
				}
			}

			if expectedCount, ok := tc.expected["count"].(int); ok {
				if c != expectedCount {
					t.Errorf("%s: count expected %d, got %d", tc.name, expectedCount, c)
				}
			}

			t.Logf("%s: verbose=%t, name=%s, count=%d", tc.name, v, n, c)
		})
	}

	t.Log("✓ Flags con shortcuts funcionan correctamente")
}

// TestFlagValidation - Validación de flags
func TestFlagValidation(t *testing.T) {
	// Función para validar flags después del parsing
	validateFlags := func(name string, count int, rate float64) []string {
		var errors []string

		if name == "" {
			errors = append(errors, "name cannot be empty")
		}

		if count <= 0 {
			errors = append(errors, "count must be positive")
		}

		if rate < 0 {
			errors = append(errors, "rate cannot be negative")
		}

		return errors
	}

	testCases := []struct {
		testName       string
		args           []string
		expectValid    bool
		expectedErrors []string
	}{
		{
			testName:    "Valid flags",
			args:        []string{"-name=John", "-count=5", "-rate=2.5"},
			expectValid: true,
		},
		{
			testName:       "Empty name",
			args:           []string{"-name=", "-count=5", "-rate=2.5"},
			expectValid:    false,
			expectedErrors: []string{"name cannot be empty"},
		},
		{
			testName:       "Zero count",
			args:           []string{"-name=John", "-count=0", "-rate=2.5"},
			expectValid:    false,
			expectedErrors: []string{"count must be positive"},
		},
		{
			testName:       "Negative rate",
			args:           []string{"-name=John", "-count=5", "-rate=-1.0"},
			expectValid:    false,
			expectedErrors: []string{"rate cannot be negative"},
		},
		{
			testName:    "Multiple errors",
			args:        []string{"-name=", "-count=-1", "-rate=-2.5"},
			expectValid: false,
			expectedErrors: []string{
				"name cannot be empty",
				"count must be positive",
				"rate cannot be negative",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			fs := flag.NewFlagSet("validation", flag.ContinueOnError)

			var name string
			var count int
			var rate float64

			fs.StringVar(&name, "name", "default", "Name")
			fs.IntVar(&count, "count", 10, "Count")
			fs.Float64Var(&rate, "rate", 1.0, "Rate")

			err := fs.Parse(tc.args)
			if err != nil {
				t.Errorf("Parse error for %s: %v", tc.testName, err)
				return
			}

			// Validar después del parsing
			errors := validateFlags(name, count, rate)

			isValid := len(errors) == 0
			if isValid != tc.expectValid {
				t.Errorf("%s: expected valid=%t, got valid=%t", tc.testName, tc.expectValid, isValid)
			}

			if !tc.expectValid {
				// Verificar errores específicos
				if len(errors) != len(tc.expectedErrors) {
					t.Errorf("%s: expected %d errors, got %d", tc.testName, len(tc.expectedErrors), len(errors))
				}

				for _, expectedError := range tc.expectedErrors {
					found := false
					for _, actualError := range errors {
						if actualError == expectedError {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("%s: expected error '%s' not found", tc.testName, expectedError)
					}
				}
			}

			t.Logf("%s: name=%s, count=%d, rate=%f, errors=%v",
				tc.testName, name, count, rate, errors)
		})
	}

	t.Log("✓ Validación de flags funciona correctamente")
}

// TestFlagWithNonFlagArgs - Flags mezclados con argumentos no-flag
func TestFlagWithNonFlagArgs(t *testing.T) {
	fs := flag.NewFlagSet("mixed", flag.ContinueOnError)

	var verbose bool
	var output string

	fs.BoolVar(&verbose, "verbose", false, "Verbose output")
	fs.StringVar(&output, "output", "stdout", "Output destination")

	testCases := []struct {
		name           string
		args           []string
		expectVerbose  bool
		expectOutput   string
		expectNonFlags []string
	}{
		{
			name:           "Flags first",
			args:           []string{"-verbose", "-output=file.txt", "input1.txt", "input2.txt"},
			expectVerbose:  true,
			expectOutput:   "file.txt",
			expectNonFlags: []string{"input1.txt", "input2.txt"},
		},
		{
			name:           "Mixed order",
			args:           []string{"input1.txt", "-verbose", "input2.txt", "-output=out.txt", "input3.txt"},
			expectVerbose:  true,
			expectOutput:   "out.txt",
			expectNonFlags: []string{"input1.txt"},
		},
		{
			name:           "No flags",
			args:           []string{"file1.txt", "file2.txt", "file3.txt"},
			expectVerbose:  false,
			expectOutput:   "stdout",
			expectNonFlags: []string{"file1.txt", "file2.txt", "file3.txt"},
		},
		{
			name:           "Only flags",
			args:           []string{"-verbose", "-output=result.txt"},
			expectVerbose:  true,
			expectOutput:   "result.txt",
			expectNonFlags: []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fs := flag.NewFlagSet("test", flag.ContinueOnError)

			var v bool
			var o string

			fs.BoolVar(&v, "verbose", false, "Verbose")
			fs.StringVar(&o, "output", "stdout", "Output")

			err := fs.Parse(tc.args)
			if err != nil {
				t.Errorf("Parse error for %s: %v", tc.name, err)
				return
			}

			// Verificar flags
			if v != tc.expectVerbose {
				t.Errorf("%s: verbose expected %t, got %t", tc.name, tc.expectVerbose, v)
			}

			if o != tc.expectOutput {
				t.Errorf("%s: output expected '%s', got '%s'", tc.name, tc.expectOutput, o)
			}

			// Verificar argumentos no-flag
			nonFlags := fs.Args()
			if len(nonFlags) != len(tc.expectNonFlags) {
				t.Errorf("%s: expected %d non-flag args, got %d", tc.name, len(tc.expectNonFlags), len(nonFlags))
			}

			for i, expected := range tc.expectNonFlags {
				if i < len(nonFlags) && nonFlags[i] != expected {
					t.Errorf("%s: non-flag arg %d expected '%s', got '%s'", tc.name, i, expected, nonFlags[i])
				}
			}

			t.Logf("%s: verbose=%t, output=%s, non-flags=%v", tc.name, v, o, nonFlags)
		})
	}

	t.Log("✓ Flags mezclados con argumentos no-flag funcionan correctamente")
}

// TestCustomFlagUsage - Mensaje de uso personalizado
func TestCustomFlagUsage(t *testing.T) {
	// Simular función de usage personalizada
	createUsageMessage := func(programName string, flags []string, description string) string {
		var usage strings.Builder

		usage.WriteString("Usage: " + programName + " [OPTIONS]\n\n")
		usage.WriteString(description + "\n\n")
		usage.WriteString("Options:\n")

		for _, flag := range flags {
			usage.WriteString("  " + flag + "\n")
		}

		return usage.String()
	}

	// Test message generation
	programName := "myprogram"
	flags := []string{
		"-verbose    Enable verbose output",
		"-input      Input file path",
		"-output     Output file path",
		"-help       Show this help message",
	}
	description := "A sample program demonstrating flag usage."

	usage := createUsageMessage(programName, flags, description)

	// Verificar que el mensaje contiene elementos esperados
	expectedElements := []string{
		"Usage:",
		programName,
		"OPTIONS",
		description,
		"Options:",
		"-verbose",
		"-input",
		"-output",
		"-help",
	}

	for _, element := range expectedElements {
		if !strings.Contains(usage, element) {
			t.Errorf("Usage message missing expected element: %s", element)
		}
	}

	// Verificar estructura básica
	lines := strings.Split(usage, "\n")
	if len(lines) < 5 {
		t.Errorf("Usage message should have at least 5 lines, got %d", len(lines))
	}

	// Primera línea debería ser Usage
	if !strings.HasPrefix(lines[0], "Usage:") {
		t.Errorf("First line should start with 'Usage:', got: %s", lines[0])
	}

	t.Logf("Generated usage message:\n%s", usage)
	t.Log("✓ Mensaje de uso personalizado funciona correctamente")
}

// TestEnvironmentVariableIntegration - Integración con variables de entorno
func TestEnvironmentVariableIntegration(t *testing.T) {
	// Función que combina flags y variables de entorno
	getFlagOrEnv := func(flagValue, envKey, defaultValue string) string {
		// Si el flag fue establecido explícitamente, usarlo
		if flagValue != defaultValue {
			return flagValue
		}

		// Si no, intentar variable de entorno
		if envValue := os.Getenv(envKey); envValue != "" {
			return envValue
		}

		// Usar valor por defecto
		return defaultValue
	}

	// Guardar estado original del entorno
	originalEnv := os.Getenv("TEST_NAME")
	defer func() {
		if originalEnv != "" {
			os.Setenv("TEST_NAME", originalEnv)
		} else {
			os.Unsetenv("TEST_NAME")
		}
	}()

	testCases := []struct {
		name       string
		flagValue  string
		envValue   string
		defaultVal string
		expected   string
	}{
		{
			name:       "Flag takes precedence",
			flagValue:  "flag_value",
			envValue:   "env_value",
			defaultVal: "default_value",
			expected:   "flag_value",
		},
		{
			name:       "Environment variable fallback",
			flagValue:  "default_value", // No se cambió del default
			envValue:   "env_value",
			defaultVal: "default_value",
			expected:   "env_value",
		},
		{
			name:       "Default value fallback",
			flagValue:  "default_value",
			envValue:   "", // No establecida
			defaultVal: "default_value",
			expected:   "default_value",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Establecer variable de entorno
			if tc.envValue != "" {
				os.Setenv("TEST_NAME", tc.envValue)
			} else {
				os.Unsetenv("TEST_NAME")
			}

			// Simular obtención del valor
			result := getFlagOrEnv(tc.flagValue, "TEST_NAME", tc.defaultVal)

			if result != tc.expected {
				t.Errorf("%s: expected '%s', got '%s'", tc.name, tc.expected, result)
			}

			t.Logf("%s: flag=%s, env=%s, default=%s, result=%s",
				tc.name, tc.flagValue, tc.envValue, tc.defaultVal, result)
		})
	}

	t.Log("✓ Integración con variables de entorno funciona correctamente")
}
