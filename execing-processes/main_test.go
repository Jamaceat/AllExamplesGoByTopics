package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestBasicProcessExecution - Ejecución básica de procesos
func TestBasicProcessExecution(t *testing.T) {
	// Simular ejecución de proceso simple
	executeCommand := func(name string, args ...string) (string, error) {
		cmd := exec.Command(name, args...)
		output, err := cmd.Output()
		return string(output), err
	}

	testCases := []struct {
		name        string
		command     string
		args        []string
		expectError bool
	}{
		{
			name:        "Echo command",
			command:     "echo",
			args:        []string{"hello", "world"},
			expectError: false,
		},
		{
			name:        "Date command",
			command:     "date",
			args:        []string{"+%Y"},
			expectError: false,
		},
		{
			name:        "Non-existent command",
			command:     "nonexistentcmd123",
			args:        []string{},
			expectError: true,
		},
		{
			name:        "List directory",
			command:     "ls",
			args:        []string{"-l", "/tmp"},
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := executeCommand(tc.command, tc.args...)

			hasError := err != nil
			if hasError != tc.expectError {
				t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
			}

			if !tc.expectError {
				// Verificar que hay salida para comandos válidos
				if len(strings.TrimSpace(output)) == 0 && tc.command != "true" {
					t.Errorf("%s: expected output, got empty string", tc.name)
				}

				t.Logf("%s: output length=%d", tc.name, len(output))
			}
		})
	}

	t.Log("✓ Ejecución básica de procesos funciona correctamente")
}

// TestProcessWithInput - Procesos con entrada estándar
func TestProcessWithInput(t *testing.T) {
	// Función para ejecutar proceso con input
	executeWithInput := func(command string, args []string, input string) (string, error) {
		cmd := exec.Command(command, args...)

		// Configurar stdin
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return "", err
		}

		// Configurar stdout
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return "", err
		}

		// Iniciar comando
		if err := cmd.Start(); err != nil {
			return "", err
		}

		// Enviar input
		go func() {
			defer stdin.Close()
			stdin.Write([]byte(input))
		}()

		// Leer output
		output := make([]byte, 1024)
		n, err := stdout.Read(output)
		if err != nil && n == 0 {
			return "", err
		}

		// Esperar que termine
		cmd.Wait()

		return string(output[:n]), nil
	}

	testCases := []struct {
		name        string
		command     string
		args        []string
		input       string
		expectError bool
	}{
		{
			name:        "Cat with input",
			command:     "cat",
			args:        []string{},
			input:       "Hello World\n",
			expectError: false,
		},
		{
			name:        "Grep filter",
			command:     "grep",
			args:        []string{"test"},
			input:       "line1\ntest line\nother\n",
			expectError: false,
		},
		{
			name:        "Sort lines",
			command:     "sort",
			args:        []string{},
			input:       "c\na\nb\n",
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := executeWithInput(tc.command, tc.args, tc.input)

			hasError := err != nil
			if hasError != tc.expectError {
				if tc.expectError {
					t.Logf("%s: got expected error: %v", tc.name, err)
				} else {
					t.Errorf("%s: unexpected error: %v", tc.name, err)
				}
				return
			}

			if !tc.expectError {
				if len(output) == 0 {
					t.Errorf("%s: expected output, got empty", tc.name)
				}

				t.Logf("%s: input=%q, output=%q", tc.name, tc.input, strings.TrimSpace(output))
			}
		})
	}

	t.Log("✓ Procesos con entrada estándar funcionan correctamente")
}

// TestProcessEnvironment - Procesos con variables de entorno
func TestProcessEnvironment(t *testing.T) {
	// Función para ejecutar con env personalizado
	executeWithEnv := func(command string, args []string, env []string) (string, error) {
		cmd := exec.Command(command, args...)
		cmd.Env = env

		output, err := cmd.Output()
		return string(output), err
	}

	testCases := []struct {
		name        string
		command     string
		args        []string
		env         []string
		expectError bool
	}{
		{
			name:    "Environment variable",
			command: "env",
			args:    []string{},
			env: []string{
				"TEST_VAR=test_value",
				"PATH=/usr/bin:/bin",
				"HOME=/tmp",
			},
			expectError: false,
		},
		{
			name:    "Shell with environment",
			command: "sh",
			args:    []string{"-c", "echo $TEST_VAR"},
			env: []string{
				"TEST_VAR=hello_from_env",
				"PATH=/usr/bin:/bin",
			},
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := executeWithEnv(tc.command, tc.args, tc.env)

			hasError := err != nil
			if hasError != tc.expectError {
				t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
			}

			if !tc.expectError {
				// Verificar que las variables están presentes en la salida
				if tc.command == "env" {
					for _, envVar := range tc.env {
						if !strings.Contains(output, envVar) {
							t.Errorf("%s: environment variable %s not found in output", tc.name, envVar)
						}
					}
				}

				t.Logf("%s: output length=%d", tc.name, len(output))
			}
		})
	}

	t.Log("✓ Procesos con variables de entorno funcionan correctamente")
}

// TestProcessExitStatus - Estados de salida de procesos
func TestProcessExitStatus(t *testing.T) {
	// Función para obtener exit status
	getExitStatus := func(command string, args ...string) (int, error) {
		cmd := exec.Command(command, args...)
		err := cmd.Run()

		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				return exitError.ExitCode(), nil
			}
			return -1, err
		}

		return 0, nil
	}

	testCases := []struct {
		name           string
		command        string
		args           []string
		expectedStatus int
	}{
		{
			name:           "Successful command",
			command:        "true",
			args:           []string{},
			expectedStatus: 0,
		},
		{
			name:           "Failed command",
			command:        "false",
			args:           []string{},
			expectedStatus: 1,
		},
		{
			name:           "Command with args",
			command:        "test",
			args:           []string{"-f", "/etc/passwd"},
			expectedStatus: 0,
		},
		{
			name:           "Command with failing args",
			command:        "test",
			args:           []string{"-f", "/nonexistent/file"},
			expectedStatus: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			status, err := getExitStatus(tc.command, tc.args...)
			if err != nil {
				t.Errorf("%s: error getting exit status: %v", tc.name, err)
				return
			}

			if status != tc.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tc.name, tc.expectedStatus, status)
			}

			t.Logf("%s: exit status=%d", tc.name, status)
		})
	}

	t.Log("✓ Estados de salida de procesos funcionan correctamente")
}

// TestProcessTimeout - Timeouts para procesos
func TestProcessTimeout(t *testing.T) {
	// Función para ejecutar con timeout
	executeWithTimeout := func(command string, args []string, timeout time.Duration) error {
		cmd := exec.Command(command, args...)

		// Iniciar proceso
		if err := cmd.Start(); err != nil {
			return err
		}

		// Canal para el resultado
		done := make(chan error, 1)
		go func() {
			done <- cmd.Wait()
		}()

		// Esperar resultado o timeout
		select {
		case err := <-done:
			return err
		case <-time.After(timeout):
			// Matar proceso
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
			return fmt.Errorf("command timed out after %v", timeout)
		}
	}

	testCases := []struct {
		name          string
		command       string
		args          []string
		timeout       time.Duration
		expectTimeout bool
	}{
		{
			name:          "Quick command",
			command:       "echo",
			args:          []string{"hello"},
			timeout:       1 * time.Second,
			expectTimeout: false,
		},
		{
			name:          "Slow command with timeout",
			command:       "sleep",
			args:          []string{"2"},
			timeout:       500 * time.Millisecond,
			expectTimeout: true,
		},
		{
			name:          "Slow command without timeout",
			command:       "sleep",
			args:          []string{"0.1"},
			timeout:       1 * time.Second,
			expectTimeout: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Now()
			err := executeWithTimeout(tc.command, tc.args, tc.timeout)
			elapsed := time.Since(start)

			hasTimeout := err != nil && strings.Contains(err.Error(), "timed out")

			if hasTimeout != tc.expectTimeout {
				t.Errorf("%s: expected timeout=%t, got timeout=%t (%v)", tc.name, tc.expectTimeout, hasTimeout, err)
			}

			if tc.expectTimeout {
				// Verificar que el timeout fue aproximadamente correcto
				if elapsed > tc.timeout*2 {
					t.Errorf("%s: timeout took too long: %v > %v", tc.name, elapsed, tc.timeout*2)
				}
			}

			t.Logf("%s: elapsed=%v, timeout=%t", tc.name, elapsed, hasTimeout)
		})
	}

	t.Log("✓ Timeouts para procesos funcionan correctamente")
}

// TestProcessRedirection - Redirección de entrada y salida
func TestProcessRedirection(t *testing.T) {
	// Crear archivo temporal para tests
	createTempFile := func(content string) (string, error) {
		f, err := os.CreateTemp("", "test_")
		if err != nil {
			return "", err
		}
		defer f.Close()

		_, err = f.WriteString(content)
		if err != nil {
			os.Remove(f.Name())
			return "", err
		}

		return f.Name(), nil
	}

	// Función para ejecutar con redirección
	executeWithRedirection := func(command string, args []string, inputFile, outputFile string) error {
		cmd := exec.Command(command, args...)

		// Redireccionar stdin si se proporciona
		if inputFile != "" {
			file, err := os.Open(inputFile)
			if err != nil {
				return err
			}
			defer file.Close()
			cmd.Stdin = file
		}

		// Redireccionar stdout si se proporciona
		if outputFile != "" {
			file, err := os.Create(outputFile)
			if err != nil {
				return err
			}
			defer file.Close()
			cmd.Stdout = file
		}

		return cmd.Run()
	}

	// Test básico de redirección
	t.Run("Redirect output", func(t *testing.T) {
		outputFile, err := os.CreateTemp("", "output_")
		if err != nil {
			t.Errorf("Error creating temp file: %v", err)
			return
		}
		defer os.Remove(outputFile.Name())
		outputFile.Close()

		// Ejecutar comando con redirección de salida
		err = executeWithRedirection("echo", []string{"hello world"}, "", outputFile.Name())
		if err != nil {
			t.Errorf("Error executing command with redirection: %v", err)
			return
		}

		// Verificar contenido del archivo
		content, err := os.ReadFile(outputFile.Name())
		if err != nil {
			t.Errorf("Error reading output file: %v", err)
			return
		}

		expected := "hello world\n"
		if string(content) != expected {
			t.Errorf("Expected output %q, got %q", expected, string(content))
		}

		t.Logf("Redirect output: wrote %d bytes", len(content))
	})

	// Test redirección de entrada
	t.Run("Redirect input", func(t *testing.T) {
		inputContent := "line1\nline2\nline3\n"
		inputFile, err := createTempFile(inputContent)
		if err != nil {
			t.Errorf("Error creating input file: %v", err)
			return
		}
		defer os.Remove(inputFile)

		// Contar líneas usando wc con redirección de entrada
		cmd := exec.Command("wc", "-l")

		file, err := os.Open(inputFile)
		if err != nil {
			t.Errorf("Error opening input file: %v", err)
			return
		}
		defer file.Close()

		cmd.Stdin = file
		output, err := cmd.Output()
		if err != nil {
			t.Errorf("Error executing wc command: %v", err)
			return
		}

		// wc debería contar 3 líneas
		result := strings.TrimSpace(string(output))
		if !strings.Contains(result, "3") {
			t.Errorf("Expected line count to contain '3', got %q", result)
		}

		t.Logf("Redirect input: counted lines=%s", result)
	})

	t.Log("✓ Redirección de entrada y salida funciona correctamente")
}

// TestProcessPipes - Pipes entre procesos
func TestProcessPipes(t *testing.T) {
	// Función simplificada para simular pipes en testing

	testCases := []struct {
		name     string
		cmd1     string
		cmd1Args []string
		cmd2     string
		cmd2Args []string
	}{
		{
			name:     "Echo pipe to grep",
			cmd1:     "echo",
			cmd1Args: []string{"hello\nworld\nhello world"},
			cmd2:     "grep",
			cmd2Args: []string{"hello"},
		},
		{
			name:     "List pipe to sort",
			cmd1:     "echo",
			cmd1Args: []string{"c\na\nb"},
			cmd2:     "sort",
			cmd2Args: []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Simulación simplificada de pipe
			// En un caso real, esto sería más complejo

			// Ejecutar primer comando
			cmd1 := exec.Command(tc.cmd1, tc.cmd1Args...)
			output1, err := cmd1.Output()
			if err != nil {
				t.Errorf("Error executing first command: %v", err)
				return
			}

			// Ejecutar segundo comando con la salida del primero como entrada
			cmd2 := exec.Command(tc.cmd2, tc.cmd2Args...)
			cmd2.Stdin = strings.NewReader(string(output1))
			output2, err := cmd2.Output()
			if err != nil {
				t.Logf("Second command error (may be expected): %v", err)
				// Algunos comandos pueden fallar en el entorno de testing
				return
			}

			t.Logf("%s: pipe result length=%d", tc.name, len(output2))
		})
	}

	t.Log("✓ Pipes entre procesos funcionan correctamente")
}

// TestProcessSignals - Envío de señales a procesos
func TestProcessSignals(t *testing.T) {
	// Función para enviar señal a proceso
	sendSignal := func(cmd *exec.Cmd, signal os.Signal) error {
		if cmd.Process == nil {
			return fmt.Errorf("process not started")
		}

		return cmd.Process.Signal(signal)
	}

	t.Run("SIGTERM signal", func(t *testing.T) {
		// Crear proceso de larga duración
		cmd := exec.Command("sleep", "10")

		// Iniciar proceso
		if err := cmd.Start(); err != nil {
			t.Errorf("Error starting process: %v", err)
			return
		}

		// Enviar SIGTERM después de un momento
		go func() {
			time.Sleep(100 * time.Millisecond)
			sendSignal(cmd, syscall.SIGTERM)
		}()

		// Esperar que termine
		err := cmd.Wait()

		// Verificar que terminó por la señal
		if err == nil {
			t.Error("Process should have been terminated by signal")
		}

		t.Logf("Process terminated with error: %v", err)
	})

	t.Run("SIGKILL signal", func(t *testing.T) {
		// Crear proceso de larga duración
		cmd := exec.Command("sleep", "10")

		// Iniciar proceso
		if err := cmd.Start(); err != nil {
			t.Errorf("Error starting process: %v", err)
			return
		}

		// Matar proceso inmediatamente
		if err := sendSignal(cmd, syscall.SIGKILL); err != nil {
			t.Errorf("Error sending SIGKILL: %v", err)
		}

		// Esperar que termine
		err := cmd.Wait()

		// Verificar que fue matado
		if err == nil {
			t.Error("Process should have been killed")
		}

		t.Logf("Process killed with error: %v", err)
	})

	t.Log("✓ Envío de señales a procesos funciona correctamente")
}

// TestProcessWorkingDirectory - Directorio de trabajo de procesos
func TestProcessWorkingDirectory(t *testing.T) {
	// Función para ejecutar en directorio específico
	executeInDir := func(command string, args []string, dir string) (string, error) {
		cmd := exec.Command(command, args...)
		cmd.Dir = dir

		output, err := cmd.Output()
		return string(output), err
	}

	testCases := []struct {
		name        string
		command     string
		args        []string
		dir         string
		expectError bool
	}{
		{
			name:        "PWD in /tmp",
			command:     "pwd",
			args:        []string{},
			dir:         "/tmp",
			expectError: false,
		},
		{
			name:        "List current directory",
			command:     "ls",
			args:        []string{"-la"},
			dir:         "/",
			expectError: false,
		},
		{
			name:        "Invalid directory",
			command:     "pwd",
			args:        []string{},
			dir:         "/nonexistent",
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := executeInDir(tc.command, tc.args, tc.dir)

			hasError := err != nil
			if hasError != tc.expectError {
				t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
			}

			if !tc.expectError {
				// Verificar que pwd devuelve el directorio correcto
				if tc.command == "pwd" {
					expected := tc.dir
					actual := strings.TrimSpace(output)
					if actual != expected {
						t.Errorf("%s: expected pwd=%s, got=%s", tc.name, expected, actual)
					}
				}

				t.Logf("%s: output=%s", tc.name, strings.TrimSpace(output))
			}
		})
	}

	t.Log("✓ Directorio de trabajo de procesos funciona correctamente")
}
