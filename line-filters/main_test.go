package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"
)

// TestBasicLineFilter - Filtro básico de líneas
func TestBasicLineFilter(t *testing.T) {
	// Función para filtrar líneas que contienen una palabra
	filterLines := func(input string, keyword string) []string {
		var result []string
		reader := strings.NewReader(input)
		scanner := bufio.NewScanner(reader)

		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, keyword) {
				result = append(result, line)
			}
		}

		return result
	}

	testCases := []struct {
		name     string
		input    string
		keyword  string
		expected []string
	}{
		{
			name:     "Filter with match",
			input:    "hello world\ntest line\nhello again\nother line",
			keyword:  "hello",
			expected: []string{"hello world", "hello again"},
		},
		{
			name:     "Filter no match",
			input:    "line one\nline two\nline three",
			keyword:  "test",
			expected: []string{},
		},
		{
			name:     "Filter all match",
			input:    "test one\ntest two\ntest three",
			keyword:  "test",
			expected: []string{"test one", "test two", "test three"},
		},
		{
			name:     "Empty input",
			input:    "",
			keyword:  "test",
			expected: []string{},
		},
		{
			name:     "Single line match",
			input:    "single test line",
			keyword:  "test",
			expected: []string{"single test line"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := filterLines(tc.input, tc.keyword)

			if len(result) != len(tc.expected) {
				t.Errorf("%s: expected %d lines, got %d", tc.name, len(tc.expected), len(result))
			}

			for i, expected := range tc.expected {
				if i < len(result) && result[i] != expected {
					t.Errorf("%s: line %d expected '%s', got '%s'", tc.name, i, expected, result[i])
				}
			}

			t.Logf("%s: filtered %d/%d lines", tc.name, len(result), strings.Count(tc.input, "\n")+1)
		})
	}

	t.Log("✓ Filtro básico de líneas funciona correctamente")
}

// TestLineFilterWithRegex - Filtro con expresiones regulares
func TestLineFilterWithRegex(t *testing.T) {
	// Simulación de filtro con patrones (sin regex real para simplicidad)
	filterWithPattern := func(input string, pattern string) []string {
		var result []string
		reader := strings.NewReader(input)
		scanner := bufio.NewScanner(reader)

		for scanner.Scan() {
			line := scanner.Text()
			match := false

			// Simulación de patrones simples
			switch pattern {
			case "^[0-9]": // Líneas que empiezan con número
				if len(line) > 0 && line[0] >= '0' && line[0] <= '9' {
					match = true
				}
			case "[a-z]+@[a-z]+": // Simulación de email simple
				if strings.Contains(line, "@") && strings.Contains(line, ".") {
					match = true
				}
			case "ERROR|WARN": // Líneas con ERROR o WARN
				if strings.Contains(line, "ERROR") || strings.Contains(line, "WARN") {
					match = true
				}
			case "\\d{4}-\\d{2}-\\d{2}": // Simulación de fecha YYYY-MM-DD
				parts := strings.Split(line, "-")
				if len(parts) >= 3 && len(parts[0]) == 4 && len(parts[1]) == 2 && len(parts[2]) >= 2 {
					match = true
				}
			default:
				// Fallback a búsqueda simple
				match = strings.Contains(line, pattern)
			}

			if match {
				result = append(result, line)
			}
		}

		return result
	}

	testCases := []struct {
		name     string
		input    string
		pattern  string
		expected int // número esperado de matches
	}{
		{
			name:     "Numbers at start",
			input:    "1. First item\n2. Second item\nNo number here\n3. Third item",
			pattern:  "^[0-9]",
			expected: 3,
		},
		{
			name:     "Email addresses",
			input:    "Contact: john@example.com\nPhone: 123-456\nEmail: jane@test.org\nAddress: Main St",
			pattern:  "[a-z]+@[a-z]+",
			expected: 2,
		},
		{
			name:     "Log levels",
			input:    "INFO: Starting app\nERROR: Connection failed\nDEBUG: Processing\nWARN: Low memory",
			pattern:  "ERROR|WARN",
			expected: 2,
		},
		{
			name:     "Date format",
			input:    "Event on 2023-12-25\nOther event\nMeeting 2024-01-15\nToday",
			pattern:  "\\d{4}-\\d{2}-\\d{2}",
			expected: 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := filterWithPattern(tc.input, tc.pattern)

			if len(result) != tc.expected {
				t.Errorf("%s: expected %d matches, got %d", tc.name, tc.expected, len(result))
			}

			t.Logf("%s: pattern '%s' matched %d lines", tc.name, tc.pattern, len(result))
			for i, line := range result {
				t.Logf("  %d: %s", i+1, line)
			}
		})
	}

	t.Log("✓ Filtro con patrones funciona correctamente")
}

// TestLineTransformation - Transformación de líneas
func TestLineTransformation(t *testing.T) {
	// Función para transformar líneas
	transformLines := func(input string, transformer func(string) string) []string {
		var result []string
		reader := strings.NewReader(input)
		scanner := bufio.NewScanner(reader)

		for scanner.Scan() {
			line := scanner.Text()
			transformed := transformer(line)
			if transformed != "" { // Solo incluir líneas no vacías
				result = append(result, transformed)
			}
		}

		return result
	}

	testCases := []struct {
		name        string
		input       string
		transformer func(string) string
		description string
	}{
		{
			name:  "Uppercase transform",
			input: "hello world\ntest line\nanother line",
			transformer: func(line string) string {
				return strings.ToUpper(line)
			},
			description: "Convert to uppercase",
		},
		{
			name:  "Add line numbers",
			input: "first line\nsecond line\nthird line",
			transformer: func(line string) string {
				// Simulación simple de numeración
				return fmt.Sprintf("%d: %s", len(line)%10+1, line)
			},
			description: "Add line numbers",
		},
		{
			name:  "Extract words",
			input: "hello world test\nanother line here\nfinal words",
			transformer: func(line string) string {
				words := strings.Fields(line)
				if len(words) > 0 {
					return words[0] // Primera palabra
				}
				return ""
			},
			description: "Extract first word",
		},
		{
			name:  "Trim and filter empty",
			input: "  line with spaces  \n\n  another line  \n   \nfinal",
			transformer: func(line string) string {
				trimmed := strings.TrimSpace(line)
				if trimmed == "" {
					return "" // Filtrar líneas vacías
				}
				return trimmed
			},
			description: "Trim whitespace and filter empty",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := transformLines(tc.input, tc.transformer)

			// Verificar que hay resultado
			if len(result) == 0 {
				t.Errorf("%s: no output from transformation", tc.name)
			}

			t.Logf("%s (%s):", tc.name, tc.description)
			t.Logf("  Input lines: %d", strings.Count(tc.input, "\n")+1)
			t.Logf("  Output lines: %d", len(result))

			for i, line := range result {
				if i < 5 { // Mostrar solo primeras 5 líneas
					t.Logf("  %d: %s", i+1, line)
				}
			}
		})
	}

	t.Log("✓ Transformación de líneas funciona correctamente")
}

// TestStreamProcessing - Procesamiento de stream
func TestStreamProcessing(t *testing.T) {
	// Procesador de stream que aplica filtros y transformaciones
	type StreamProcessor struct {
		filters      []func(string) bool
		transformers []func(string) string
	}

	newStreamProcessor := func() *StreamProcessor {
		return &StreamProcessor{
			filters:      make([]func(string) bool, 0),
			transformers: make([]func(string) string, 0),
		}
	}

	// Agregar filtro
	addFilter := func(sp *StreamProcessor, filter func(string) bool) {
		sp.filters = append(sp.filters, filter)
	}

	// Agregar transformador
	addTransformer := func(sp *StreamProcessor, transformer func(string) string) {
		sp.transformers = append(sp.transformers, transformer)
	}

	// Procesar stream
	processStream := func(sp *StreamProcessor, input io.Reader) []string {
		var result []string
		scanner := bufio.NewScanner(input)

		for scanner.Scan() {
			line := scanner.Text()

			// Aplicar filtros
			shouldInclude := true
			for _, filter := range sp.filters {
				if !filter(line) {
					shouldInclude = false
					break
				}
			}

			if !shouldInclude {
				continue
			}

			// Aplicar transformaciones
			processedLine := line
			for _, transformer := range sp.transformers {
				processedLine = transformer(processedLine)
			}

			result = append(result, processedLine)
		}

		return result
	}

	// Test complejo de procesamiento
	t.Run("Complex stream processing", func(t *testing.T) {
		input := `LOG 2023-12-25 10:30:15 INFO: Application started
LOG 2023-12-25 10:30:16 ERROR: Database connection failed
LOG 2023-12-25 10:30:17 DEBUG: Retrying connection
LOG 2023-12-25 10:30:18 INFO: Connection restored
LOG 2023-12-25 10:30:19 WARN: High memory usage
LOG 2023-12-25 10:30:20 ERROR: Request timeout`

		processor := newStreamProcessor()

		// Filtro: solo líneas con ERROR o WARN
		addFilter(processor, func(line string) bool {
			return strings.Contains(line, "ERROR") || strings.Contains(line, "WARN")
		})

		// Transformador: extraer timestamp y mensaje
		addTransformer(processor, func(line string) string {
			parts := strings.Split(line, " ")
			if len(parts) >= 4 {
				timestamp := parts[1] + " " + parts[2]
				level := parts[3]
				message := strings.Join(parts[4:], " ")
				return fmt.Sprintf("[%s] %s %s", timestamp, level, message)
			}
			return line
		})

		reader := strings.NewReader(input)
		result := processStream(processor, reader)

		// Debería haber 3 líneas (2 ERROR + 1 WARN)
		expectedCount := 3
		if len(result) != expectedCount {
			t.Errorf("Expected %d filtered lines, got %d", expectedCount, len(result))
		}

		// Verificar formato de transformación
		for i, line := range result {
			if !strings.HasPrefix(line, "[2023-12-25") {
				t.Errorf("Line %d should start with timestamp: %s", i, line)
			}
		}

		t.Logf("Processed %d lines from %d input lines", len(result), strings.Count(input, "\n")+1)
		for i, line := range result {
			t.Logf("  %d: %s", i+1, line)
		}
	})

	t.Log("✓ Procesamiento de stream funciona correctamente")
}

// TestBufferedProcessing - Procesamiento con buffer
func TestBufferedProcessing(t *testing.T) {
	// Procesador que acumula líneas en buffer
	type BufferedProcessor struct {
		buffer   []string
		maxSize  int
		callback func([]string) []string
	}

	newBufferedProcessor := func(maxSize int, callback func([]string) []string) *BufferedProcessor {
		return &BufferedProcessor{
			buffer:   make([]string, 0, maxSize),
			maxSize:  maxSize,
			callback: callback,
		}
	}

	// Procesar línea
	processLine := func(bp *BufferedProcessor, line string) []string {
		bp.buffer = append(bp.buffer, line)

		if len(bp.buffer) >= bp.maxSize {
			result := bp.callback(bp.buffer)
			bp.buffer = bp.buffer[:0] // Limpiar buffer
			return result
		}

		return nil
	}

	// Procesar buffer final
	flush := func(bp *BufferedProcessor) []string {
		if len(bp.buffer) > 0 {
			result := bp.callback(bp.buffer)
			bp.buffer = bp.buffer[:0]
			return result
		}
		return nil
	}

	testCases := []struct {
		name        string
		input       []string
		bufferSize  int
		description string
	}{
		{
			name:        "Small buffer",
			input:       []string{"line1", "line2", "line3", "line4", "line5"},
			bufferSize:  2,
			description: "Process in chunks of 2",
		},
		{
			name:        "Large buffer",
			input:       []string{"a", "b", "c"},
			bufferSize:  5,
			description: "Buffer larger than input",
		},
		{
			name:        "Exact fit buffer",
			input:       []string{"x", "y", "z", "w"},
			bufferSize:  4,
			description: "Buffer exactly matches input",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var allResults []string

			// Callback que procesa buffer
			processor := newBufferedProcessor(tc.bufferSize, func(buffer []string) []string {
				// Simular procesamiento: concatenar líneas del buffer
				processed := strings.Join(buffer, " | ")
				return []string{processed}
			})

			// Procesar todas las líneas
			for _, line := range tc.input {
				results := processLine(processor, line)
				allResults = append(allResults, results...)
			}

			// Procesar buffer final
			finalResults := flush(processor)
			allResults = append(allResults, finalResults...)

			// Verificar que se procesó todo
			totalChunks := (len(tc.input) + tc.bufferSize - 1) / tc.bufferSize // Ceiling division
			if len(allResults) != totalChunks {
				t.Errorf("%s: expected %d chunks, got %d", tc.name, totalChunks, len(allResults))
			}

			t.Logf("%s (%s):", tc.name, tc.description)
			t.Logf("  Input: %d lines, Buffer: %d, Chunks: %d", len(tc.input), tc.bufferSize, len(allResults))

			for i, result := range allResults {
				t.Logf("  Chunk %d: %s", i+1, result)
			}
		})
	}

	t.Log("✓ Procesamiento con buffer funciona correctamente")
}

// TestPipelineProcessing - Pipeline de procesamiento
func TestPipelineProcessing(t *testing.T) {
	// Stage del pipeline
	type PipelineStage func(input <-chan string, output chan<- string)

	// Ejecutar pipeline
	runPipeline := func(input []string, stages ...PipelineStage) []string {
		// Crear canales
		channels := make([]chan string, len(stages)+1)
		for i := range channels {
			channels[i] = make(chan string, 10)
		}

		// Iniciar stages
		for i, stage := range stages {
			go stage(channels[i], channels[i+1])
		}

		// Enviar input
		go func() {
			defer close(channels[0])
			for _, line := range input {
				channels[0] <- line
			}
		}()

		// Recoger output
		var result []string
		for line := range channels[len(channels)-1] {
			result = append(result, line)
		}

		return result
	}

	// Stages del pipeline
	filterStage := func(keyword string) PipelineStage {
		return func(input <-chan string, output chan<- string) {
			defer close(output)
			for line := range input {
				if strings.Contains(line, keyword) {
					output <- line
				}
			}
		}
	}

	transformStage := func(transformer func(string) string) PipelineStage {
		return func(input <-chan string, output chan<- string) {
			defer close(output)
			for line := range input {
				output <- transformer(line)
			}
		}
	}

	// Test pipeline completo
	t.Run("Multi-stage pipeline", func(t *testing.T) {
		input := []string{
			"INFO: System started",
			"ERROR: Database failed",
			"DEBUG: Processing request",
			"ERROR: Network timeout",
			"INFO: System ready",
			"WARN: Low disk space",
		}

		result := runPipeline(input,
			// Stage 1: Filtrar solo ERROR
			filterStage("ERROR"),
			// Stage 2: Transformar a mayúsculas
			transformStage(strings.ToUpper),
			// Stage 3: Agregar prefijo
			transformStage(func(s string) string {
				return "[CRITICAL] " + s
			}),
		)

		// Debería haber 2 líneas ERROR transformadas
		expectedCount := 2
		if len(result) != expectedCount {
			t.Errorf("Expected %d results, got %d", expectedCount, len(result))
		}

		// Verificar transformaciones
		for i, line := range result {
			if !strings.HasPrefix(line, "[CRITICAL]") {
				t.Errorf("Result %d should have prefix: %s", i, line)
			}

			if !strings.Contains(line, "ERROR") {
				t.Errorf("Result %d should contain ERROR: %s", i, line)
			}
		}

		t.Logf("Pipeline processed %d/%d lines:", len(result), len(input))
		for i, line := range result {
			t.Logf("  %d: %s", i+1, line)
		}
	})

	t.Log("✓ Pipeline de procesamiento funciona correctamente")
}

// TestPerformanceFiltering - Rendimiento de filtrado
func TestPerformanceFiltering(t *testing.T) {
	// Generar datos de prueba
	generateTestData := func(lines int) []string {
		data := make([]string, lines)
		patterns := []string{"INFO", "ERROR", "WARN", "DEBUG"}

		for i := 0; i < lines; i++ {
			pattern := patterns[i%len(patterns)]
			data[i] = fmt.Sprintf("%s: Message %d with some content", pattern, i)
		}

		return data
	}

	// Filtro simple
	simpleFilter := func(data []string, keyword string) int {
		count := 0
		for _, line := range data {
			if strings.Contains(line, keyword) {
				count++
			}
		}
		return count
	}

	// Filtro con scanner
	scannerFilter := func(data []string, keyword string) int {
		count := 0
		input := strings.Join(data, "\n")
		reader := strings.NewReader(input)
		scanner := bufio.NewScanner(reader)

		for scanner.Scan() {
			if strings.Contains(scanner.Text(), keyword) {
				count++
			}
		}

		return count
	}

	testSizes := []int{100, 1000, 10000}

	for _, size := range testSizes {
		t.Run(fmt.Sprintf("Size_%d", size), func(t *testing.T) {
			data := generateTestData(size)
			keyword := "ERROR"

			// Test filtro simple
			count1 := simpleFilter(data, keyword)

			// Test filtro con scanner
			count2 := scannerFilter(data, keyword)

			// Verificar que ambos dan el mismo resultado
			if count1 != count2 {
				t.Errorf("Filter mismatch: simple=%d, scanner=%d", count1, count2)
			}

			expectedCount := size / 4 // ERROR aparece 1 de cada 4 líneas
			if count1 != expectedCount {
				t.Errorf("Expected %d matches, got %d", expectedCount, count1)
			}

			t.Logf("Size %d: processed %d lines, found %d matches", size, size, count1)
		})
	}

	t.Log("✓ Rendimiento de filtrado funciona correctamente")
}
