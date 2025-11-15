package main

import (
	"flag"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestBasicCommandLineArguments - Argumentos básicos de línea de comandos
func TestBasicCommandLineArguments(t *testing.T) {
	// Simular os.Args para testing
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	// Test 1: Argumentos básicos
	os.Args = []string{"program", "arg1", "arg2", "arg3"}

	if len(os.Args) != 4 {
		t.Errorf("Expected 4 args, got %d", len(os.Args))
	}

	programName := os.Args[0]
	if programName != "program" {
		t.Errorf("Expected program name 'program', got '%s'", programName)
	}

	// Argumentos (sin incluir el nombre del programa)
	args := os.Args[1:]
	expectedArgs := []string{"arg1", "arg2", "arg3"}

	if len(args) != len(expectedArgs) {
		t.Errorf("Expected %d args, got %d", len(expectedArgs), len(args))
	}

	for i, arg := range args {
		if i < len(expectedArgs) && arg != expectedArgs[i] {
			t.Errorf("Arg %d: expected '%s', got '%s'", i, expectedArgs[i], arg)
		}
	}

	// Test 2: Sin argumentos adicionales
	os.Args = []string{"program"}
	argsOnly := os.Args[1:]

	if len(argsOnly) != 0 {
		t.Errorf("Expected 0 args when none provided, got %d", len(argsOnly))
	}

	t.Logf("Original os.Args: %v", []string{"program", "arg1", "arg2", "arg3"})
	t.Logf("Program name: %s", programName)
	t.Logf("Arguments: %v", expectedArgs)
	t.Log("✓ Argumentos básicos de línea de comandos funcionan correctamente")
}

// TestProcessingCommandLineArguments - Procesamiento de argumentos
func TestProcessingCommandLineArguments(t *testing.T) {
	// Simular argumentos para diferentes casos de uso
	testCases := []struct {
		name     string
		args     []string
		expected map[string]interface{}
	}{
		{
			name: "Numbers and strings",
			args: []string{"program", "42", "hello", "3.14", "true"},
			expected: map[string]interface{}{
				"count":  4,
				"first":  "42",
				"second": "hello",
			},
		},
		{
			name: "Mixed arguments",
			args: []string{"program", "--verbose", "input.txt", "--count", "10"},
			expected: map[string]interface{}{
				"count":       4,
				"has_verbose": true,
				"has_count":   true,
			},
		},
	}

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			os.Args = tc.args
			args := os.Args[1:] // Excluir nombre del programa

			// Procesar argumentos
			results := make(map[string]interface{})
			results["count"] = len(args)

			if len(args) > 0 {
				results["first"] = args[0]
			}
			if len(args) > 1 {
				results["second"] = args[1]
			}

			// Buscar flags específicos
			hasVerbose := false
			hasCount := false

			for _, arg := range args {
				if arg == "--verbose" {
					hasVerbose = true
				}
				if arg == "--count" {
					hasCount = true
				}
			}

			if hasVerbose {
				results["has_verbose"] = true
			}
			if hasCount {
				results["has_count"] = true
			}

			// Verificar resultados esperados
			for key, expectedValue := range tc.expected {
				actualValue, exists := results[key]
				if !exists {
					t.Errorf("Expected key '%s' not found", key)
					continue
				}

				if actualValue != expectedValue {
					t.Errorf("Key '%s': expected %v, got %v", key, expectedValue, actualValue)
				}
			}

			t.Logf("Test case: %s", tc.name)
			t.Logf("Args: %v", args)
			t.Logf("Results: %v", results)
		})
	}

	t.Log("✓ Procesamiento de argumentos funciona correctamente")
}

// TestArgumentValidation - Validación de argumentos
func TestArgumentValidation(t *testing.T) {
	// Función para validar argumentos
	validateArgs := func(args []string, minArgs int, maxArgs int) (bool, string) {
		if len(args) < minArgs {
			return false, "Not enough arguments"
		}
		if maxArgs > 0 && len(args) > maxArgs {
			return false, "Too many arguments"
		}
		return true, "Valid"
	}

	// Función para validar tipos de argumentos
	validateTypes := func(args []string) map[string]interface{} {
		results := make(map[string]interface{})

		for i, arg := range args {
			key := "arg" + strconv.Itoa(i)

			// Intentar convertir a número entero
			if intVal, err := strconv.Atoi(arg); err == nil {
				results[key] = intVal
				results[key+"_type"] = "int"
				continue
			}

			// Intentar convertir a número flotante
			if floatVal, err := strconv.ParseFloat(arg, 64); err == nil {
				results[key] = floatVal
				results[key+"_type"] = "float"
				continue
			}

			// Intentar convertir a boolean
			if boolVal, err := strconv.ParseBool(arg); err == nil {
				results[key] = boolVal
				results[key+"_type"] = "bool"
				continue
			}

			// Por defecto, tratar como string
			results[key] = arg
			results[key+"_type"] = "string"
		}

		return results
	}

	// Test cases para validación
	testCases := []struct {
		name        string
		args        []string
		minArgs     int
		maxArgs     int
		shouldPass  bool
		expectedMsg string
	}{
		{
			name:        "Valid argument count",
			args:        []string{"arg1", "arg2"},
			minArgs:     1,
			maxArgs:     3,
			shouldPass:  true,
			expectedMsg: "Valid",
		},
		{
			name:        "Too few arguments",
			args:        []string{"arg1"},
			minArgs:     2,
			maxArgs:     5,
			shouldPass:  false,
			expectedMsg: "Not enough arguments",
		},
		{
			name:        "Too many arguments",
			args:        []string{"arg1", "arg2", "arg3", "arg4"},
			minArgs:     1,
			maxArgs:     3,
			shouldPass:  false,
			expectedMsg: "Too many arguments",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			valid, msg := validateArgs(tc.args, tc.minArgs, tc.maxArgs)

			if valid != tc.shouldPass {
				t.Errorf("Expected validation to pass: %t, got: %t", tc.shouldPass, valid)
			}

			if msg != tc.expectedMsg {
				t.Errorf("Expected message '%s', got '%s'", tc.expectedMsg, msg)
			}

			// Test validación de tipos
			if valid {
				types := validateTypes(tc.args)
				t.Logf("Type validation results: %v", types)
			}

			t.Logf("Args: %v, Min: %d, Max: %d, Valid: %t, Message: %s",
				tc.args, tc.minArgs, tc.maxArgs, valid, msg)
		})
	}

	t.Log("✓ Validación de argumentos funciona correctamente")
}

// TestArgumentParsing - Parsing avanzado de argumentos
func TestArgumentParsing(t *testing.T) {
	// Función para parsear argumentos tipo key=value
	parseKeyValue := func(args []string) map[string]string {
		results := make(map[string]string)

		for _, arg := range args {
			if strings.Contains(arg, "=") {
				parts := strings.SplitN(arg, "=", 2)
				if len(parts) == 2 {
					key := strings.TrimSpace(parts[0])
					value := strings.TrimSpace(parts[1])
					results[key] = value
				}
			}
		}

		return results
	}

	// Función para parsear flags estilo --flag o -f
	parseFlags := func(args []string) (map[string]bool, []string) {
		flags := make(map[string]bool)
		var positional []string

		for _, arg := range args {
			if strings.HasPrefix(arg, "--") {
				flagName := arg[2:]
				flags[flagName] = true
			} else if strings.HasPrefix(arg, "-") && len(arg) > 1 {
				flagName := arg[1:]
				flags[flagName] = true
			} else {
				positional = append(positional, arg)
			}
		}

		return flags, positional
	}

	// Test key=value parsing
	t.Run("Key-Value parsing", func(t *testing.T) {
		args := []string{"name=John", "age=30", "city=New York", "debug=true"}

		parsed := parseKeyValue(args)

		expectedPairs := map[string]string{
			"name":  "John",
			"age":   "30",
			"city":  "New York",
			"debug": "true",
		}

		if len(parsed) != len(expectedPairs) {
			t.Errorf("Expected %d key-value pairs, got %d", len(expectedPairs), len(parsed))
		}

		for key, expectedValue := range expectedPairs {
			actualValue, exists := parsed[key]
			if !exists {
				t.Errorf("Expected key '%s' not found", key)
				continue
			}

			if actualValue != expectedValue {
				t.Errorf("Key '%s': expected '%s', got '%s'", key, expectedValue, actualValue)
			}
		}

		t.Logf("Key-value args: %v", args)
		t.Logf("Parsed pairs: %v", parsed)
	})

	// Test flag parsing
	t.Run("Flag parsing", func(t *testing.T) {
		args := []string{"--verbose", "-d", "--output", "file1.txt", "file2.txt", "-x"}

		flags, positional := parseFlags(args)

		expectedFlags := map[string]bool{
			"verbose": true,
			"d":       true,
			"output":  true,
			"x":       true,
		}

		expectedPositional := []string{"file1.txt", "file2.txt"}

		// Verificar flags
		if len(flags) != len(expectedFlags) {
			t.Errorf("Expected %d flags, got %d", len(expectedFlags), len(flags))
		}

		for flag, expected := range expectedFlags {
			if actual, exists := flags[flag]; !exists || actual != expected {
				t.Errorf("Flag '%s': expected %t, got %t (exists: %t)", flag, expected, actual, exists)
			}
		}

		// Verificar argumentos posicionales
		if len(positional) != len(expectedPositional) {
			t.Errorf("Expected %d positional args, got %d", len(expectedPositional), len(positional))
		}

		for i, expected := range expectedPositional {
			if i < len(positional) && positional[i] != expected {
				t.Errorf("Positional arg %d: expected '%s', got '%s'", i, expected, positional[i])
			}
		}

		t.Logf("Flag args: %v", args)
		t.Logf("Parsed flags: %v", flags)
		t.Logf("Positional args: %v", positional)
	})

	t.Log("✓ Parsing avanzado de argumentos funciona correctamente")
}

// TestUsingFlagPackage - Uso del paquete flag de Go
func TestUsingFlagPackage(t *testing.T) {
	// Esta función simula el uso del paquete flag
	simulateFlagUsage := func(args []string) map[string]interface{} {
		// Crear un nuevo FlagSet para testing (no usar el global)
		fs := flag.NewFlagSet("test", flag.ContinueOnError)

		// Definir flags
		var verbose bool
		var name string
		var count int
		var rate float64

		fs.BoolVar(&verbose, "verbose", false, "Enable verbose mode")
		fs.BoolVar(&verbose, "v", false, "Enable verbose mode (short)")
		fs.StringVar(&name, "name", "default", "Specify name")
		fs.IntVar(&count, "count", 10, "Specify count")
		fs.Float64Var(&rate, "rate", 1.0, "Specify rate")

		// Parse los argumentos simulados
		err := fs.Parse(args)
		if err != nil {
			t.Logf("Flag parse error: %v", err)
			return nil
		}

		// Recopilar resultados
		results := map[string]interface{}{
			"verbose": verbose,
			"name":    name,
			"count":   count,
			"rate":    rate,
			"args":    fs.Args(), // Argumentos no-flag
		}

		return results
	}

	// Test cases para flag package
	testCases := []struct {
		name     string
		args     []string
		expected map[string]interface{}
	}{
		{
			name: "Default values",
			args: []string{},
			expected: map[string]interface{}{
				"verbose": false,
				"name":    "default",
				"count":   10,
				"rate":    1.0,
			},
		},
		{
			name: "Set flags",
			args: []string{"-verbose", "-name=John", "-count=5", "-rate=2.5"},
			expected: map[string]interface{}{
				"verbose": true,
				"name":    "John",
				"count":   5,
				"rate":    2.5,
			},
		},
		{
			name: "Mixed flags and args",
			args: []string{"-v", "-name=Alice", "file1.txt", "file2.txt"},
			expected: map[string]interface{}{
				"verbose": true,
				"name":    "Alice",
				"count":   10,  // default
				"rate":    1.0, // default
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			results := simulateFlagUsage(tc.args)

			if results == nil {
				t.Error("Flag parsing failed")
				return
			}

			// Verificar valores esperados
			for key, expectedValue := range tc.expected {
				actualValue, exists := results[key]
				if !exists {
					t.Errorf("Expected key '%s' not found", key)
					continue
				}

				if actualValue != expectedValue {
					t.Errorf("Key '%s': expected %v, got %v", key, expectedValue, actualValue)
				}
			}

			// Verificar argumentos no-flag para el caso mixto
			if tc.name == "Mixed flags and args" {
				args, exists := results["args"]
				if !exists {
					t.Error("Args key not found")
				} else {
					argSlice, ok := args.([]string)
					if !ok {
						t.Error("Args should be []string")
					} else {
						expectedArgs := []string{"file1.txt", "file2.txt"}
						if len(argSlice) != len(expectedArgs) {
							t.Errorf("Expected %d non-flag args, got %d", len(expectedArgs), len(argSlice))
						} else {
							for i, expected := range expectedArgs {
								if argSlice[i] != expected {
									t.Errorf("Arg %d: expected '%s', got '%s'", i, expected, argSlice[i])
								}
							}
						}
					}
				}
			}

			t.Logf("Test args: %v", tc.args)
			t.Logf("Parsed results: %v", results)
		})
	}

	t.Log("✓ Uso del paquete flag funciona correctamente")
}

// TestCommandLinePatterns - Patrones comunes de línea de comandos
func TestCommandLinePatterns(t *testing.T) {
	// Patrón: Comando con subcomandos
	parseSubcommands := func(args []string) (string, []string, error) {
		if len(args) == 0 {
			return "", nil, nil
		}

		command := args[0]
		subArgs := args[1:]

		// Validar comandos conocidos
		validCommands := map[string]bool{
			"create": true,
			"list":   true,
			"delete": true,
			"update": true,
		}

		if !validCommands[command] {
			return "", nil, nil // comando no válido
		}

		return command, subArgs, nil
	}

	// Patrón: Help y version
	checkSpecialFlags := func(args []string) (bool, string) {
		for _, arg := range args {
			if arg == "--help" || arg == "-h" {
				return true, "help"
			}
			if arg == "--version" || arg == "-v" {
				return true, "version"
			}
		}
		return false, ""
	}

	// Test subcomandos
	t.Run("Subcommands", func(t *testing.T) {
		testCases := []struct {
			args        []string
			expectedCmd string
			expectedLen int
			shouldWork  bool
		}{
			{[]string{"create", "user", "john"}, "create", 2, true},
			{[]string{"list", "--all"}, "list", 1, true},
			{[]string{"delete", "user", "john", "--force"}, "delete", 3, true},
			{[]string{"invalid", "args"}, "", 0, false},
			{[]string{}, "", 0, true}, // comando vacío válido
		}

		for i, tc := range testCases {
			cmd, subArgs, err := parseSubcommands(tc.args)

			if tc.shouldWork {
				if err != nil {
					t.Errorf("Case %d: unexpected error: %v", i, err)
				}
				if cmd != tc.expectedCmd {
					t.Errorf("Case %d: expected command '%s', got '%s'", i, tc.expectedCmd, cmd)
				}
				if len(subArgs) != tc.expectedLen {
					t.Errorf("Case %d: expected %d sub-args, got %d", i, tc.expectedLen, len(subArgs))
				}
			} else {
				if err == nil && cmd != "" {
					t.Errorf("Case %d: should have failed but got command '%s'", i, cmd)
				}
			}

			t.Logf("Case %d: args=%v, cmd='%s', subArgs=%v, works=%t",
				i, tc.args, cmd, subArgs, tc.shouldWork)
		}
	})

	// Test special flags
	t.Run("Special flags", func(t *testing.T) {
		testCases := []struct {
			args         []string
			shouldHandle bool
			expectedType string
		}{
			{[]string{"--help"}, true, "help"},
			{[]string{"-h"}, true, "help"},
			{[]string{"--version"}, true, "version"},
			{[]string{"-v"}, true, "version"},
			{[]string{"create", "--help"}, true, "help"},
			{[]string{"normal", "args"}, false, ""},
		}

		for i, tc := range testCases {
			handled, flagType := checkSpecialFlags(tc.args)

			if handled != tc.shouldHandle {
				t.Errorf("Case %d: expected handled=%t, got %t", i, tc.shouldHandle, handled)
			}

			if flagType != tc.expectedType {
				t.Errorf("Case %d: expected type '%s', got '%s'", i, tc.expectedType, flagType)
			}

			t.Logf("Case %d: args=%v, handled=%t, type='%s'",
				i, tc.args, handled, flagType)
		}
	})

	t.Log("✓ Patrones comunes de línea de comandos funcionan correctamente")
}
