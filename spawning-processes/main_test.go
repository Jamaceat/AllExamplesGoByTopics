package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestBasicProcessSpawning - Creación básica de procesos
func TestBasicProcessSpawning(t *testing.T) {
	t.Run("Execute simple command", func(t *testing.T) {
		// Ejecutar comando simple
		cmd := exec.Command("echo", "Hello, World!")
		
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("Failed to execute command: %v", err)
		}
		
		expectedOutput := "Hello, World!\n"
		if string(output) != expectedOutput {
			t.Errorf("Expected %q, got %q", expectedOutput, string(output))
		}
		
		t.Logf("Command output: %s", string(output))
	})
	
	t.Run("Execute command with arguments", func(t *testing.T) {
		// Comando con múltiples argumentos
		cmd := exec.Command("ls", "-la", "/tmp")
		
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("Failed to execute ls command: %v", err)
		}
		
		// Verificar que contiene información típica de ls -la
		outputStr := string(output)
		if !strings.Contains(outputStr, "total") {
			t.Error("Output doesn't look like ls -la output")
		}
		
		t.Logf("ls output length: %d bytes", len(output))
	})
	
	t.Run("Check command existence", func(t *testing.T) {
		// Verificar si un comando existe
		_, err := exec.LookPath("ls")
		if err != nil {
			t.Errorf("ls command not found: %v", err)
		}
		
		// Intentar encontrar un comando que no existe
		_, err = exec.LookPath("nonexistent_command_12345")
		if err == nil {
			t.Error("Expected error for nonexistent command")
		}
		
		t.Log("Command existence check works correctly")
	})
	
	t.Run("Execute with working directory", func(t *testing.T) {
		// Crear directorio temporal
		tmpDir := t.TempDir()
		
		// Crear un archivo en el directorio temporal
		testFile := filepath.Join(tmpDir, "test.txt")
		err := os.WriteFile(testFile, []byte("test content"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		
		// Ejecutar ls en el directorio temporal
		cmd := exec.Command("ls")
		cmd.Dir = tmpDir
		
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("Failed to execute command: %v", err)
		}
		
		if !strings.Contains(string(output), "test.txt") {
			t.Errorf("Expected to find test.txt in output: %s", string(output))
		}
		
		t.Logf("Working directory test passed")
	})
	
	t.Log("✓ Creación básica de procesos funciona correctamente")
}

// TestProcessInputOutput - Manejo de entrada y salida de procesos
func TestProcessInputOutput(t *testing.T) {
	t.Run("Pipe input to process", func(t *testing.T) {
		// Usar cat para leer stdin
		cmd := exec.Command("cat")
		
		// Configurar stdin
		stdin, err := cmd.StdinPipe()
		if err != nil {
			t.Fatalf("Failed to create stdin pipe: %v", err)
		}
		
		// Configurar stdout
		var output bytes.Buffer
		cmd.Stdout = &output
		
		// Iniciar el proceso
		err = cmd.Start()
		if err != nil {
			t.Fatalf("Failed to start command: %v", err)
		}
		
		// Escribir datos al stdin
		testData := "Hello from stdin!\n"
		_, err = stdin.Write([]byte(testData))
		if err != nil {
			t.Fatalf("Failed to write to stdin: %v", err)
		}
		
		// Cerrar stdin para indicar EOF
		stdin.Close()
		
		// Esperar a que termine
		err = cmd.Wait()
		if err != nil {
			t.Fatalf("Command failed: %v", err)
		}
		
		// Verificar output
		if output.String() != testData {
			t.Errorf("Expected %q, got %q", testData, output.String())
		}
		
		t.Logf("Input/Output test passed")
	})
	
	t.Run("Capture stderr separately", func(t *testing.T) {
		// Comando que escribe a stderr
		cmd := exec.Command("sh", "-c", "echo 'stdout message'; echo 'stderr message' >&2")
		
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		
		err := cmd.Run()
		if err != nil {
			t.Fatalf("Failed to run command: %v", err)
		}
		
		expectedStdout := "stdout message\n"
		expectedStderr := "stderr message\n"
		
		if stdout.String() != expectedStdout {
			t.Errorf("Stdout: expected %q, got %q", expectedStdout, stdout.String())
		}
		
		if stderr.String() != expectedStderr {
			t.Errorf("Stderr: expected %q, got %q", expectedStderr, stderr.String())
		}
		
		t.Logf("Separate stdout/stderr capture works")
	})
	
	t.Run("Combined output", func(t *testing.T) {
		// Comando que escribe tanto a stdout como stderr
		cmd := exec.Command("sh", "-c", "echo 'line1'; echo 'error1' >&2; echo 'line2'")
		
		// CombinedOutput captura tanto stdout como stderr
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Failed to run command: %v", err)
		}
		
		outputStr := string(output)
		
		// Debe contener ambos tipos de salida
		if !strings.Contains(outputStr, "line1") {
			t.Error("Combined output missing stdout content")
		}
		
		if !strings.Contains(outputStr, "error1") {
			t.Error("Combined output missing stderr content")
		}
		
		t.Logf("Combined output: %s", outputStr)
	})
	
	t.Log("✓ Manejo de entrada y salida funciona correctamente")
}

// TestProcessEnvironment - Variables de entorno para procesos
func TestProcessEnvironment(t *testing.T) {
	t.Run("Default environment", func(t *testing.T) {
		// Por defecto, hereda el entorno del proceso padre
		cmd := exec.Command("env")
		
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("Failed to run env command: %v", err)
		}
		
		outputStr := string(output)
		
		// Debe contener variables típicas del sistema
		if !strings.Contains(outputStr, "PATH=") {
			t.Error("Environment should contain PATH variable")
		}
		
		t.Logf("Default environment contains %d lines", 
			len(strings.Split(strings.TrimSpace(outputStr), "\n")))
	})
	
	t.Run("Custom environment", func(t *testing.T) {
		cmd := exec.Command("env")
		
		// Establecer entorno personalizado
		cmd.Env = []string{
			"CUSTOM_VAR=custom_value",
			"ANOTHER_VAR=another_value",
			"PATH=/usr/bin:/bin", // Incluir PATH mínimo
		}
		
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("Failed to run env command: %v", err)
		}
		
		outputStr := string(output)
		
		// Verificar variables personalizadas
		if !strings.Contains(outputStr, "CUSTOM_VAR=custom_value") {
			t.Error("Custom environment variable not found")
		}
		
		if !strings.Contains(outputStr, "ANOTHER_VAR=another_value") {
			t.Error("Another custom variable not found")
		}
		
		t.Logf("Custom environment set correctly")
	})
	
	t.Run("Inherit and extend environment", func(t *testing.T) {
		cmd := exec.Command("env")
		
		// Heredar entorno actual y agregar variables
		cmd.Env = append(os.Environ(), 
			"TEST_VAR=test_value",
			"GO_TEST=running",
		)
		
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("Failed to run env command: %v", err)
		}
		
		outputStr := string(output)
		
		// Debe tener variables del sistema y las nuevas
		if !strings.Contains(outputStr, "PATH=") {
			t.Error("Should inherit PATH from parent")
		}
		
		if !strings.Contains(outputStr, "TEST_VAR=test_value") {
			t.Error("Should have new TEST_VAR")
		}
		
		t.Logf("Environment inheritance works correctly")
	})
	
	t.Log("✓ Variables de entorno funcionan correctamente")
}

// TestProcessControl - Control y señales de procesos
func TestProcessControl(t *testing.T) {
	t.Run("Process termination", func(t *testing.T) {
		// Iniciar proceso de larga duración
		cmd := exec.Command("sleep", "10")
		
		err := cmd.Start()
		if err != nil {
			t.Fatalf("Failed to start process: %v", err)
		}
		
		// Obtener PID
		pid := cmd.Process.Pid
		t.Logf("Started process with PID: %d", pid)
		
		// Terminar el proceso
		err = cmd.Process.Kill()
		if err != nil {
			t.Fatalf("Failed to kill process: %v", err)
		}
		
		// Esperar a que termine
		err = cmd.Wait()
		
		// Verificar que fue terminado por señal
		if err == nil {
			t.Error("Expected error from killed process")
		}
		
		t.Logf("Process terminated successfully")
	})
	
	t.Run("Process with timeout", func(t *testing.T) {
		// Usar context con timeout
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		
		// Comando que toma más tiempo que el timeout
		cmd := exec.CommandContext(ctx, "sleep", "5")
		
		start := time.Now()
		err := cmd.Run()
		duration := time.Since(start)
		
		// Debe fallar por timeout
		if err == nil {
			t.Error("Expected timeout error")
		}
		
		// Debe terminar cerca del timeout (2 segundos)
		if duration > 3*time.Second {
			t.Errorf("Process took too long to timeout: %v", duration)
		}
		
		t.Logf("Timeout test completed in %v", duration)
	})
	
	t.Run("Process signals", func(t *testing.T) {
		// Solo en sistemas Unix-like
		if os.Getenv("GOOS") == "windows" {
			t.Skip("Skipping signal test on Windows")
		}
		
		// Iniciar proceso que puede recibir señales
		cmd := exec.Command("sleep", "10")
		
		err := cmd.Start()
		if err != nil {
			t.Fatalf("Failed to start process: %v", err)
		}
		
		// Enviar SIGTERM
		err = cmd.Process.Signal(syscall.SIGTERM)
		if err != nil {
			t.Fatalf("Failed to send signal: %v", err)
		}
		
		// Esperar terminación
		err = cmd.Wait()
		
		// Verificar que terminó por señal
		if err == nil {
			t.Error("Expected signal termination error")
		}
		
		t.Logf("Signal handling test passed")
	})
	
	t.Log("✓ Control de procesos funciona correctamente")
}

// TestProcessChaining - Encadenamiento de procesos (pipes)
func TestProcessChaining(t *testing.T) {
	t.Run("Simple pipe", func(t *testing.T) {
		// Simular: echo "hello world" | wc -w
		
		// Primer comando
		cmd1 := exec.Command("echo", "hello world from pipe test")
		
		// Segundo comando
		cmd2 := exec.Command("wc", "-w")
		
		// Conectar stdout de cmd1 con stdin de cmd2
		pipe, err := cmd1.StdoutPipe()
		if err != nil {
			t.Fatalf("Failed to create pipe: %v", err)
		}
		
		cmd2.Stdin = pipe
		
		// Buffer para capturar salida final
		var output bytes.Buffer
		cmd2.Stdout = &output
		
		// Iniciar ambos procesos
		err = cmd1.Start()
		if err != nil {
			t.Fatalf("Failed to start first command: %v", err)
		}
		
		err = cmd2.Start()
		if err != nil {
			t.Fatalf("Failed to start second command: %v", err)
		}
		
		// Esperar a que cmd1 termine y cerrar el pipe
		err = cmd1.Wait()
		if err != nil {
			t.Fatalf("First command failed: %v", err)
		}
		
		pipe.Close()
		
		// Esperar a que cmd2 termine
		err = cmd2.Wait()
		if err != nil {
			t.Fatalf("Second command failed: %v", err)
		}
		
		// Verificar resultado (debería ser 6 palabras)
		wordCount := strings.TrimSpace(output.String())
		if wordCount != "6" {
			t.Errorf("Expected 6 words, got %s", wordCount)
		}
		
		t.Logf("Pipe test result: %s words", wordCount)
	})
	
	t.Run("Multiple pipes", func(t *testing.T) {
		// Simular: echo "line1\nline2\nline3" | grep "line" | wc -l
		
		// Primer comando: echo con múltiples líneas
		cmd1 := exec.Command("echo", "line1\nline2\nline3\nother")
		
		// Segundo comando: grep
		cmd2 := exec.Command("grep", "line")
		
		// Tercer comando: wc -l
		cmd3 := exec.Command("wc", "-l")
		
		// Configurar pipes
		pipe1, err := cmd1.StdoutPipe()
		if err != nil {
			t.Fatalf("Failed to create first pipe: %v", err)
		}
		
		pipe2, err := cmd2.StdoutPipe()
		if err != nil {
			t.Fatalf("Failed to create second pipe: %v", err)
		}
		
		cmd2.Stdin = pipe1
		cmd3.Stdin = pipe2
		
		// Buffer para salida final
		var output bytes.Buffer
		cmd3.Stdout = &output
		
		// Iniciar todos los comandos
		err = cmd1.Start()
		if err != nil {
			t.Fatalf("Failed to start cmd1: %v", err)
		}
		
		err = cmd2.Start()
		if err != nil {
			t.Fatalf("Failed to start cmd2: %v", err)
		}
		
		err = cmd3.Start()
		if err != nil {
			t.Fatalf("Failed to start cmd3: %v", err)
		}
		
		// Esperar y cerrar pipes en orden
		cmd1.Wait()
		pipe1.Close()
		
		cmd2.Wait()
		pipe2.Close()
		
		cmd3.Wait()
		
		// Verificar resultado (debería ser 3 líneas que contienen "line")
		lineCount := strings.TrimSpace(output.String())
		if lineCount != "3" {
			t.Errorf("Expected 3 lines, got %s", lineCount)
		}
		
		t.Logf("Multiple pipe test result: %s lines", lineCount)
	})
	
	t.Log("✓ Encadenamiento de procesos funciona correctamente")
}

// TestProcessErrorHandling - Manejo de errores en procesos
func TestProcessErrorHandling(t *testing.T) {
	t.Run("Command not found", func(t *testing.T) {
		cmd := exec.Command("nonexistent_command_xyz")
		
		err := cmd.Run()
		if err == nil {
			t.Error("Expected error for nonexistent command")
		}
		
		// Verificar tipo de error
		if !strings.Contains(err.Error(), "not found") && !strings.Contains(err.Error(), "no such file") {
			t.Logf("Error message: %v", err)
		}
		
		t.Logf("Command not found error handled correctly")
	})
	
	t.Run("Command with non-zero exit", func(t *testing.T) {
		// Comando que sale con código de error
		cmd := exec.Command("sh", "-c", "exit 42")
		
		err := cmd.Run()
		if err == nil {
			t.Error("Expected error for non-zero exit code")
		}
		
		// Verificar código de salida
		if exitError, ok := err.(*exec.ExitError); ok {
			if exitError.ExitCode() != 42 {
				t.Errorf("Expected exit code 42, got %d", exitError.ExitCode())
			}
		} else {
			t.Errorf("Expected ExitError, got %T", err)
		}
		
		t.Logf("Non-zero exit code handled correctly")
	})
	
	t.Run("Permission denied", func(t *testing.T) {
		// Crear archivo sin permisos de ejecución
		tmpDir := t.TempDir()
		scriptPath := filepath.Join(tmpDir, "noperm.sh")
		
		err := os.WriteFile(scriptPath, []byte("#!/bin/sh\necho hello"), 0644) // Sin +x
		if err != nil {
			t.Fatalf("Failed to create test script: %v", err)
		}
		
		cmd := exec.Command(scriptPath)
		err = cmd.Run()
		
		if err == nil {
			t.Error("Expected permission error")
		}
		
		t.Logf("Permission error handled correctly: %v", err)
	})
	
	t.Run("Resource limits", func(t *testing.T) {
		// Test con timeout muy corto
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
		defer cancel()
		
		cmd := exec.CommandContext(ctx, "sleep", "1")
		
		start := time.Now()
		err := cmd.Run()
		duration := time.Since(start)
		
		if err == nil {
			t.Error("Expected timeout error")
		}
		
		// Debe ser rápido debido al timeout
		if duration > 100*time.Millisecond {
			t.Errorf("Timeout took too long: %v", duration)
		}
		
		t.Logf("Resource limit test completed")
	})
	
	t.Log("✓ Manejo de errores funciona correctamente")
}

// TestProcessAdvanced - Características avanzadas
func TestProcessAdvanced(t *testing.T) {
	t.Run("Process attributes", func(t *testing.T) {
		cmd := exec.Command("sleep", "1")
		
		// Configurar atributos del proceso
		cmd.SysProcAttr = &syscall.SysProcAttr{
			// Configuraciones específicas del sistema
		}
		
		err := cmd.Start()
		if err != nil {
			t.Fatalf("Failed to start process: %v", err)
		}
		
		// Verificar información del proceso
		process := cmd.Process
		if process.Pid <= 0 {
			t.Error("Invalid PID")
		}
		
		t.Logf("Process started with PID: %d", process.Pid)
		
		// Esperar terminación
		err = cmd.Wait()
		if err != nil {
			t.Fatalf("Process failed: %v", err)
		}
		
		t.Log("Process attributes test completed")
	})
	
	t.Run("Large output handling", func(t *testing.T) {
		// Generar mucha salida
		cmd := exec.Command("sh", "-c", "for i in $(seq 1 1000); do echo \"Line $i with some content\"; done")
		
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("Failed to run command: %v", err)
		}
		
		lines := strings.Split(string(output), "\n")
		
		// Debe tener aproximadamente 1000 líneas (más una vacía al final)
		if len(lines) < 1000 {
			t.Errorf("Expected around 1000 lines, got %d", len(lines))
		}
		
		// Verificar algunas líneas
		if !strings.Contains(lines[0], "Line 1") {
			t.Error("First line incorrect")
		}
		
		if !strings.Contains(lines[500], "Line 501") {
			t.Error("Middle line incorrect")
		}
		
		t.Logf("Large output test: %d lines, %d bytes", len(lines)-1, len(output))
	})
	
	t.Run("Concurrent processes", func(t *testing.T) {
		// Ejecutar múltiples procesos concurrentemente
		numProcesses := 5
		commands := make([]*exec.Cmd, numProcesses)
		
		// Iniciar procesos
		for i := 0; i < numProcesses; i++ {
			commands[i] = exec.Command("echo", fmt.Sprintf("Process %d", i))
		}
		
		// Canal para resultados
		results := make(chan string, numProcesses)
		errors := make(chan error, numProcesses)
		
		// Ejecutar concurrentemente
		for i, cmd := range commands {
			go func(index int, command *exec.Cmd) {
				output, err := command.Output()
				if err != nil {
					errors <- fmt.Errorf("process %d failed: %v", index, err)
					return
				}
				results <- string(output)
			}(i, cmd)
		}
		
		// Recoger resultados
		for i := 0; i < numProcesses; i++ {
			select {
			case result := <-results:
				t.Logf("Process result: %s", strings.TrimSpace(result))
			case err := <-errors:
				t.Errorf("Process error: %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("Timeout waiting for processes")
			}
		}
		
		t.Log("Concurrent processes test completed")
	})
	
	t.Log("✓ Características avanzadas funcionan correctamente")
}