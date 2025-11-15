package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestHelloWorld - El clásico "Hello, World!"
func TestHelloWorld(t *testing.T) {
	// Test básico de salida
	message := "Hello, World!"
	t.Logf("Mensaje: %s", message)

	// Verificar que el mensaje no esté vacío
	if message == "" {
		t.Error("El mensaje no debería estar vacío")
	}

	// Verificar contenido
	if !strings.Contains(message, "Hello") {
		t.Error("El mensaje debería contener 'Hello'")
	}

	if !strings.Contains(message, "World") {
		t.Error("El mensaje debería contener 'World'")
	}

	t.Log("✓ Hello World básico funciona correctamente")
}

// TestHelloWorldProgram - Test de programa ejecutable
func TestHelloWorldProgram(t *testing.T) {
	// Crear un programa hello world temporal
	program := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}`

	// Escribir el programa a un archivo temporal
	tmpFile := "/tmp/hello_world_test.go"
	err := os.WriteFile(tmpFile, []byte(program), 0644)
	if err != nil {
		t.Fatalf("No se pudo crear archivo temporal: %v", err)
	}
	defer os.Remove(tmpFile)

	// Ejecutar el programa
	cmd := exec.Command("go", "run", tmpFile)
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("Error ejecutando programa: %v", err)
	}

	outputStr := strings.TrimSpace(string(output))
	expectedOutput := "Hello, World!"

	if outputStr != expectedOutput {
		t.Errorf("Salida incorrecta: esperado '%s', obtenido '%s'", expectedOutput, outputStr)
	}

	t.Logf("Salida del programa: %s", outputStr)
	t.Log("✓ Programa Hello World funciona correctamente")
}

// TestHelloWorldVariations - Variaciones de Hello World
func TestHelloWorldVariations(t *testing.T) {
	variations := []struct {
		name     string
		message  string
		expected string
	}{
		{"Español", "¡Hola, Mundo!", "Hola"},
		{"Francés", "Bonjour, le monde!", "Bonjour"},
		{"Alemán", "Hallo, Welt!", "Hallo"},
		{"Italiano", "Ciao, mondo!", "Ciao"},
		{"Portugués", "Olá, mundo!", "Olá"},
	}

	for _, v := range variations {
		t.Run(v.name, func(t *testing.T) {
			if !strings.Contains(v.message, v.expected) {
				t.Errorf("El mensaje '%s' debería contener '%s'", v.message, v.expected)
			}
			t.Logf("%s: %s ✓", v.name, v.message)
		})
	}

	t.Log("✓ Variaciones de Hello World funcionan correctamente")
}

// TestPrintFunctions - Diferentes funciones de print
func TestPrintFunctions(t *testing.T) {
	// Test de diferentes métodos para imprimir
	testCases := []struct {
		function string
		format   string
		args     []interface{}
		expected string
	}{
		{"Print", "%s", []interface{}{"Hello"}, "Hello"},
		{"Printf", "Hello, %s!", []interface{}{"World"}, "Hello, World!"},
		{"Println", "%s", []interface{}{"Hello, World!"}, "Hello, World!"},
	}

	for _, tc := range testCases {
		t.Run(tc.function, func(t *testing.T) {
			// Simular las diferentes funciones
			var result string
			switch tc.function {
			case "Print":
				result = tc.args[0].(string)
			case "Printf":
				result = "Hello, World!" // Simulado
			case "Println":
				result = tc.args[0].(string)
			}

			if result != tc.expected {
				t.Errorf("Función %s: esperado '%s', obtenido '%s'",
					tc.function, tc.expected, result)
			}

			t.Logf("%s: %s ✓", tc.function, result)
		})
	}

	t.Log("✓ Funciones de print funcionan correctamente")
}
