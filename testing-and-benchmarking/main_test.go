package main

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
	"time"
)

// Funciones de ejemplo para testear
func Add(a, b int) int {
	return a + b
}

func Multiply(a, b int) int {
	return a * b
}

func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func Fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}

func BubbleSort(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	copy(result, arr)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if result[j] > result[j+1] {
				result[j], result[j+1] = result[j+1], result[j]
			}
		}
	}
	return result
}

// TestBasicTesting - Testing básico con Go
func TestBasicTesting(t *testing.T) {
	t.Run("Simple assertions", func(t *testing.T) {
		// Test básico de suma
		result := Add(2, 3)
		expected := 5

		if result != expected {
			t.Errorf("Add(2, 3) = %d; expected %d", result, expected)
		}

		// Test de multiplicación
		result = Multiply(4, 5)
		expected = 20

		if result != expected {
			t.Errorf("Multiply(4, 5) = %d; expected %d", result, expected)
		}

		t.Log("Basic arithmetic tests passed")
	})

	t.Run("Table-driven tests", func(t *testing.T) {
		testCases := []struct {
			name     string
			a, b     int
			expected int
		}{
			{"positive numbers", 5, 3, 8},
			{"with zero", 0, 7, 7},
			{"negative numbers", -2, -3, -5},
			{"mixed signs", -4, 6, 2},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				result := Add(tc.a, tc.b)
				if result != tc.expected {
					t.Errorf("Add(%d, %d) = %d; expected %d",
						tc.a, tc.b, result, tc.expected)
				}
			})
		}
	})

	t.Run("Prime number testing", func(t *testing.T) {
		primeTests := []struct {
			number  int
			isPrime bool
		}{
			{1, false},
			{2, true},
			{3, true},
			{4, false},
			{5, true},
			{17, true},
			{18, false},
			{97, true},
			{100, false},
		}

		for _, test := range primeTests {
			result := IsPrime(test.number)
			if result != test.isPrime {
				t.Errorf("IsPrime(%d) = %v; expected %v",
					test.number, result, test.isPrime)
			}
		}

		t.Log("Prime number tests completed")
	})

	t.Run("Error conditions", func(t *testing.T) {
		// Test con slice vacío
		empty := []int{}
		sorted := BubbleSort(empty)

		if len(sorted) != 0 {
			t.Errorf("BubbleSort of empty slice should return empty slice")
		}

		// Test con un elemento
		single := []int{42}
		sorted = BubbleSort(single)

		if len(sorted) != 1 || sorted[0] != 42 {
			t.Errorf("BubbleSort of single element failed: got %v", sorted)
		}

		t.Log("Edge case tests passed")
	})

	t.Log("✓ Testing básico funciona correctamente")
}

// TestAdvancedTesting - Técnicas avanzadas de testing
func TestAdvancedTesting(t *testing.T) {
	t.Run("Setup and teardown", func(t *testing.T) {
		// Setup
		originalData := []int{64, 34, 25, 12, 22, 11, 90}
		testData := make([]int, len(originalData))
		copy(testData, originalData)

		t.Logf("Setup: original data %v", originalData)

		// Test
		sorted := BubbleSort(testData)

		// Verify sorting
		for i := 1; i < len(sorted); i++ {
			if sorted[i-1] > sorted[i] {
				t.Errorf("Array not properly sorted at position %d: %d > %d",
					i, sorted[i-1], sorted[i])
			}
		}

		// Verify original unchanged
		for i, v := range originalData {
			if testData[i] != v {
				t.Errorf("Original data modified at position %d", i)
			}
		}

		// Teardown implícito (variables de función se limpian automáticamente)
		t.Logf("Teardown: test completed, sorted result %v", sorted)
	})

	t.Run("Skip and parallel tests", func(t *testing.T) {
		if testing.Short() {
			t.Skip("Skipping test in short mode")
		}

		// Este test puede ejecutarse en paralelo
		t.Parallel()

		// Simular trabajo que puede ejecutarse concurrentemente
		time.Sleep(10 * time.Millisecond)

		result := Add(100, 200)
		if result != 300 {
			t.Errorf("Concurrent test failed: expected 300, got %d", result)
		}

		t.Log("Parallel test completed")
	})

	t.Run("Helper functions", func(t *testing.T) {
		// Helper para verificar slices ordenados
		assertSorted := func(t *testing.T, arr []int, name string) {
			t.Helper() // Marca esta función como helper

			for i := 1; i < len(arr); i++ {
				if arr[i-1] > arr[i] {
					t.Errorf("%s not sorted: %d > %d at position %d",
						name, arr[i-1], arr[i], i)
					return
				}
			}
		}

		// Usar helper en múltiples tests
		test1 := []int{1, 2, 3, 4, 5}
		test2 := []int{5, 4, 3, 2, 1}

		assertSorted(t, test1, "pre-sorted array")
		assertSorted(t, BubbleSort(test2), "bubble sorted array")

		t.Log("Helper function tests completed")
	})

	t.Run("Cleanup function", func(t *testing.T) {
		// Simular recurso que necesita limpieza
		resource := "test-resource"

		// Registrar cleanup
		t.Cleanup(func() {
			t.Logf("Cleaning up resource: %s", resource)
			resource = "" // Simular limpieza
		})

		// Usar recurso en test
		if resource != "test-resource" {
			t.Errorf("Resource not available: %s", resource)
		}

		// Cleanup se ejecutará automáticamente al final
	})

	t.Log("✓ Técnicas avanzadas de testing funcionan correctamente")
}

// Benchmarks - Pruebas de rendimiento
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(42, 58)
	}
}

func BenchmarkIsPrime(b *testing.B) {
	numbers := []int{97, 98, 99, 101, 103, 107, 109, 113}

	b.ResetTimer() // No contar la inicialización

	for i := 0; i < b.N; i++ {
		for _, num := range numbers {
			IsPrime(num)
		}
	}
}

func BenchmarkFibonacci(b *testing.B) {
	testCases := []struct {
		name string
		n    int
	}{
		{"small", 10},
		{"medium", 20},
		{"large", 30},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				Fibonacci(tc.n)
			}
		})
	}
}

func BenchmarkSorting(b *testing.B) {
	sizes := []int{10, 100, 1000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("BubbleSort_%d", size), func(b *testing.B) {
			// Preparar datos de test
			data := make([]int, size)
			for i := 0; i < size; i++ {
				data[i] = rand.Intn(1000)
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				testData := make([]int, len(data))
				copy(testData, data)
				b.StartTimer()

				BubbleSort(testData)
			}
		})

		b.Run(fmt.Sprintf("StandardSort_%d", size), func(b *testing.B) {
			// Comparar con sort estándar
			data := make([]int, size)
			for i := 0; i < size; i++ {
				data[i] = rand.Intn(1000)
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				testData := make([]int, len(data))
				copy(testData, data)
				b.StartTimer()

				sort.Ints(testData)
			}
		})
	}
}

// TestBenchmarkValidation - Validar que los benchmarks funcionan correctamente
func TestBenchmarkValidation(t *testing.T) {
	t.Run("Benchmark function validation", func(t *testing.T) {
		// Ejecutar benchmark manualmente para validar
		result := testing.Benchmark(BenchmarkAdd)

		if result.N == 0 {
			t.Error("Benchmark should execute at least once")
		}

		if result.NsPerOp() == 0 {
			t.Error("Benchmark should measure time per operation")
		}

		t.Logf("BenchmarkAdd executed %d times, %.2f ns/op",
			result.N, result.NsPerOp())
	})

	t.Run("Performance comparison", func(t *testing.T) {
		// Comparar rendimiento de IsPrime con números diferentes
		smallPrime := 17
		largePrime := 982451653 // Número primo grande

		// Medir tiempo para número pequeño
		start := time.Now()
		for i := 0; i < 10000; i++ {
			IsPrime(smallPrime)
		}
		smallTime := time.Since(start)

		// Medir tiempo para número grande
		start = time.Now()
		for i := 0; i < 100; i++ { // Menos iteraciones para número grande
			IsPrime(largePrime)
		}
		largeTime := time.Since(start)

		t.Logf("Small prime (17) x10000: %v", smallTime)
		t.Logf("Large prime (%d) x100: %v", largePrime, largeTime)

		// El tiempo por operación debería ser mayor para el número grande
		smallTimePerOp := smallTime / 10000
		largeTimePerOp := largeTime / 100

		if largeTimePerOp <= smallTimePerOp {
			t.Logf("Note: Large number wasn't significantly slower (expected for optimized algorithms)")
		}
	})

	t.Log("✓ Validación de benchmarks funciona correctamente")
}

// TestTestingUtilities - Utilidades de testing
func TestTestingUtilities(t *testing.T) {
	t.Run("Test reporting", func(t *testing.T) {
		// Demostrar diferentes niveles de logging
		t.Log("This is a log message")
		t.Logf("This is a formatted log: %d + %d = %d", 2, 3, Add(2, 3))

		// Error condicional (no fallará el test)
		condition := true
		if !condition {
			t.Error("This would be an error")
		}

		// Fatal condicional (terminaría el test)
		if false { // Cambiar a true para ver el efecto
			t.Fatal("This would stop the test immediately")
		}

		t.Log("Test reporting examples completed")
	})

	t.Run("Test environment", func(t *testing.T) {
		// Información del entorno de testing
		t.Logf("Short mode: %v", testing.Short())
		t.Logf("Verbose mode can be checked with testing flags")

		// Test condicional basado en entorno
		if testing.Short() {
			t.Log("Running in short mode - skipping lengthy operations")
		} else {
			t.Log("Running in full mode - all operations enabled")

			// Simular operación que toma tiempo
			time.Sleep(1 * time.Millisecond)
		}
	})

	t.Run("Custom test data", func(t *testing.T) {
		// Generar datos de test dinámicamente
		generateTestSlice := func(size int, maxValue int) []int {
			result := make([]int, size)
			for i := 0; i < size; i++ {
				result[i] = rand.Intn(maxValue)
			}
			return result
		}

		// Test con datos generados
		testData := generateTestSlice(20, 100)
		sorted := BubbleSort(testData)

		// Verificar que todos los elementos están presentes
		if len(sorted) != len(testData) {
			t.Errorf("Sorted slice has different length: %d vs %d",
				len(sorted), len(testData))
		}

		// Verificar ordenamiento
		for i := 1; i < len(sorted); i++ {
			if sorted[i-1] > sorted[i] {
				t.Errorf("Not sorted at position %d: %d > %d",
					i, sorted[i-1], sorted[i])
				break
			}
		}

		t.Logf("Dynamic test data: %d elements sorted successfully", len(sorted))
	})

	t.Log("✓ Utilidades de testing funcionan correctamente")
}

// ExampleAdd - Ejemplo documentado
func ExampleAdd() {
	result := Add(2, 3)
	fmt.Println(result)
	// Output: 5
}

// ExampleIsPrime - Ejemplo con múltiples casos
func ExampleIsPrime() {
	fmt.Println(IsPrime(2))
	fmt.Println(IsPrime(4))
	fmt.Println(IsPrime(17))
	// Output:
	// true
	// false
	// true
}

// TestExamples - Validar que los examples funcionan
func TestExamples(t *testing.T) {
	t.Run("Example functions", func(t *testing.T) {
		// Los examples se ejecutan automáticamente durante testing
		// Aquí validamos que las funciones usadas en examples funcionan

		if Add(2, 3) != 5 {
			t.Error("Example Add function produces incorrect result")
		}

		if !IsPrime(2) || IsPrime(4) || !IsPrime(17) {
			t.Error("Example IsPrime function produces incorrect results")
		}

		t.Log("Example functions validated")
	})

	t.Run("Documentation examples", func(t *testing.T) {
		// Test que las funciones se comportan como está documentado
		examples := []struct {
			desc     string
			function string
			test     func() bool
		}{
			{
				desc:     "Add function works as documented",
				function: "Add",
				test:     func() bool { return Add(10, 20) == 30 },
			},
			{
				desc:     "IsPrime correctly identifies primes",
				function: "IsPrime",
				test:     func() bool { return IsPrime(13) && !IsPrime(14) },
			},
			{
				desc:     "BubbleSort sorts correctly",
				function: "BubbleSort",
				test: func() bool {
					input := []int{3, 1, 4, 1, 5}
					output := BubbleSort(input)
					return len(output) == 5 && output[0] <= output[4]
				},
			},
		}

		for _, example := range examples {
			if !example.test() {
				t.Errorf("%s failed: %s", example.function, example.desc)
			}
		}

		t.Log("Documentation examples verified")
	})

	t.Log("✓ Examples y documentación funcionan correctamente")
}

// TestTestingBestPractices - Mejores prácticas de testing
func TestTestingBestPractices(t *testing.T) {
	t.Run("Descriptive test names", func(t *testing.T) {
		// Los nombres de tests deben ser descriptivos
		// Bueno: TestUserAuthentication_WithValidCredentials_ReturnsSuccess
		// Malo: TestAuth1

		t.Log("Use descriptive names that explain what is being tested")
	})

	t.Run("Test isolation", func(t *testing.T) {
		// Cada test debe ser independiente
		localVariable := 42

		// Modificar variable local no afecta otros tests
		localVariable = 100

		if localVariable != 100 {
			t.Error("Test isolation failed")
		}

		t.Log("Tests should be independent and not share state")
	})

	t.Run("Arrange Act Assert pattern", func(t *testing.T) {
		// Arrange - Preparar datos de test
		input1, input2 := 15, 25
		expectedResult := 40

		// Act - Ejecutar la función bajo test
		actualResult := Add(input1, input2)

		// Assert - Verificar el resultado
		if actualResult != expectedResult {
			t.Errorf("Expected %d, got %d", expectedResult, actualResult)
		}

		t.Log("Follow Arrange-Act-Assert pattern for clarity")
	})

	t.Run("Test coverage considerations", func(t *testing.T) {
		// Cubrir casos normales, límite y error

		// Caso normal
		if Add(5, 7) != 12 {
			t.Error("Normal case failed")
		}

		// Casos límite
		if Add(0, 0) != 0 {
			t.Error("Zero case failed")
		}

		// Números negativos
		if Add(-5, -3) != -8 {
			t.Error("Negative case failed")
		}

		// Números grandes
		large1, large2 := 1000000, 2000000
		if Add(large1, large2) != 3000000 {
			t.Error("Large number case failed")
		}

		t.Log("Cover normal, boundary, and edge cases")
	})

	t.Run("Clear error messages", func(t *testing.T) {
		// Los mensajes de error deben ser claros y útiles
		input := []int{5, 2, 8, 1, 9}
		result := BubbleSort(input)

		// Mensaje de error detallado
		for i := 1; i < len(result); i++ {
			if result[i-1] > result[i] {
				t.Errorf("BubbleSort failed: element at index %d (%d) is greater than element at index %d (%d). Input was %v, output was %v",
					i-1, result[i-1], i, result[i], input, result)
			}
		}

		t.Log("Provide clear, actionable error messages")
	})

	t.Log("✓ Mejores prácticas de testing aplicadas correctamente")
}
