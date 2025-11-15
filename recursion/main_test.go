package main

import (
	"testing"
)

// TestBasicRecursion - Recursión básica
func TestBasicRecursion(t *testing.T) {
	// Función factorial recursiva
	var factorial func(n int) int
	factorial = func(n int) int {
		if n <= 1 {
			return 1
		}
		return n * factorial(n-1)
	}
	
	tests := []struct {
		input    int
		expected int
	}{
		{0, 1},
		{1, 1},
		{2, 2},
		{3, 6},
		{4, 24},
		{5, 120},
	}
	
	for _, test := range tests {
		result := factorial(test.input)
		if result != test.expected {
			t.Errorf("factorial(%d) = %d; want %d", test.input, result, test.expected)
		} else {
			t.Logf("factorial(%d) = %d ✓", test.input, result)
		}
	}
	
	t.Log("✓ Recursión básica (factorial) funciona correctamente")
}

// TestFibonacciRecursion - Secuencia de Fibonacci recursiva
func TestFibonacciRecursion(t *testing.T) {
	// Función Fibonacci recursiva
	var fibonacci func(n int) int
	fibonacci = func(n int) int {
		if n <= 1 {
			return n
		}
		return fibonacci(n-1) + fibonacci(n-2)
	}
	
	tests := []struct {
		input    int
		expected int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 2},
		{4, 3},
		{5, 5},
		{6, 8},
		{7, 13},
		{8, 21},
	}
	
	for _, test := range tests {
		result := fibonacci(test.input)
		if result != test.expected {
			t.Errorf("fibonacci(%d) = %d; want %d", test.input, result, test.expected)
		} else {
			t.Logf("fibonacci(%d) = %d ✓", test.input, result)
		}
	}
	
	t.Log("✓ Recursión de Fibonacci funciona correctamente")
}

// TestTreeTraversal - Recorrido de árbol recursivo
func TestTreeTraversal(t *testing.T) {
	// Definir estructura de nodo de árbol
	type TreeNode struct {
		Value int
		Left  *TreeNode
		Right *TreeNode
	}
	
	// Función para recorrido in-order recursivo
	var inOrder func(*TreeNode, *[]int)
	inOrder = func(node *TreeNode, result *[]int) {
		if node != nil {
			inOrder(node.Left, result)
			*result = append(*result, node.Value)
			inOrder(node.Right, result)
		}
	}
	
	// Función para recorrido pre-order recursivo
	var preOrder func(*TreeNode, *[]int)
	preOrder = func(node *TreeNode, result *[]int) {
		if node != nil {
			*result = append(*result, node.Value)
			preOrder(node.Left, result)
			preOrder(node.Right, result)
		}
	}
	
	// Crear árbol de prueba:
	//       4
	//      / \
	//     2   6
	//    / \ / \
	//   1  3 5  7
	root := &TreeNode{
		Value: 4,
		Left: &TreeNode{
			Value: 2,
			Left:  &TreeNode{Value: 1},
			Right: &TreeNode{Value: 3},
		},
		Right: &TreeNode{
			Value: 6,
			Left:  &TreeNode{Value: 5},
			Right: &TreeNode{Value: 7},
		},
	}
	
	// Test in-order traversal
	var inOrderResult []int
	inOrder(root, &inOrderResult)
	expectedInOrder := []int{1, 2, 3, 4, 5, 6, 7}
	
	if len(inOrderResult) != len(expectedInOrder) {
		t.Errorf("In-order length: got %d, want %d", len(inOrderResult), len(expectedInOrder))
	} else {
		for i, val := range inOrderResult {
			if val != expectedInOrder[i] {
				t.Errorf("In-order[%d]: got %d, want %d", i, val, expectedInOrder[i])
			}
		}
	}
	
	// Test pre-order traversal
	var preOrderResult []int
	preOrder(root, &preOrderResult)
	expectedPreOrder := []int{4, 2, 1, 3, 6, 5, 7}
	
	if len(preOrderResult) != len(expectedPreOrder) {
		t.Errorf("Pre-order length: got %d, want %d", len(preOrderResult), len(expectedPreOrder))
	} else {
		for i, val := range preOrderResult {
			if val != expectedPreOrder[i] {
				t.Errorf("Pre-order[%d]: got %d, want %d", i, val, expectedPreOrder[i])
			}
		}
	}
	
	t.Logf("In-order traversal: %v", inOrderResult)
	t.Logf("Pre-order traversal: %v", preOrderResult)
	t.Log("✓ Recorrido de árbol recursivo funciona correctamente")
}

// TestBinarySearch - Búsqueda binaria recursiva
func TestBinarySearch(t *testing.T) {
	// Función de búsqueda binaria recursiva
	var binarySearch func([]int, int, int, int) int
	binarySearch = func(arr []int, target, left, right int) int {
		if left > right {
			return -1 // No encontrado
		}
		
		mid := left + (right-left)/2
		
		if arr[mid] == target {
			return mid
		} else if arr[mid] > target {
			return binarySearch(arr, target, left, mid-1)
		} else {
			return binarySearch(arr, target, mid+1, right)
		}
	}
	
	// Array ordenado para búsqueda
	sortedArray := []int{1, 3, 5, 7, 9, 11, 13, 15, 17, 19}
	
	tests := []struct {
		target   int
		expected int // índice esperado, -1 si no existe
	}{
		{1, 0},
		{5, 2},
		{11, 5},
		{19, 9},
		{2, -1}, // no existe
		{20, -1}, // no existe
		{0, -1},  // no existe
	}
	
	for _, test := range tests {
		result := binarySearch(sortedArray, test.target, 0, len(sortedArray)-1)
		if result != test.expected {
			t.Errorf("binarySearch(%v, %d) = %d; want %d", sortedArray, test.target, result, test.expected)
		} else {
			if result == -1 {
				t.Logf("binarySearch(%d) = not found ✓", test.target)
			} else {
				t.Logf("binarySearch(%d) = index %d ✓", test.target, result)
			}
		}
	}
	
	t.Log("✓ Búsqueda binaria recursiva funciona correctamente")
}

// TestPowerFunction - Función potencia recursiva
func TestPowerFunction(t *testing.T) {
	// Función potencia recursiva (base^exp)
	var power func(base, exp int) int
	power = func(base, exp int) int {
		if exp == 0 {
			return 1
		}
		if exp == 1 {
			return base
		}
		
		// Optimización: si exp es par, calculamos (base^(exp/2))^2
		if exp%2 == 0 {
			half := power(base, exp/2)
			return half * half
		} else {
			return base * power(base, exp-1)
		}
	}
	
	tests := []struct {
		base     int
		exp      int
		expected int
	}{
		{2, 0, 1},
		{2, 1, 2},
		{2, 3, 8},
		{2, 4, 16},
		{3, 2, 9},
		{3, 3, 27},
		{5, 2, 25},
		{10, 3, 1000},
	}
	
	for _, test := range tests {
		result := power(test.base, test.exp)
		if result != test.expected {
			t.Errorf("power(%d, %d) = %d; want %d", test.base, test.exp, result, test.expected)
		} else {
			t.Logf("power(%d, %d) = %d ✓", test.base, test.exp, result)
		}
	}
	
	t.Log("✓ Función potencia recursiva funciona correctamente")
}

// TestStringReversal - Reversión de string recursiva
func TestStringReversal(t *testing.T) {
	// Función para revertir string recursivamente
	var reverseString func(s string) string
	reverseString = func(s string) string {
		if len(s) <= 1 {
			return s
		}
		return reverseString(s[1:]) + string(s[0])
	}
	
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"a", "a"},
		{"ab", "ba"},
		{"abc", "cba"},
		{"hello", "olleh"},
		{"recursion", "noisrucer"},
		{"racecar", "racecar"}, // palíndromo
	}
	
	for _, test := range tests {
		result := reverseString(test.input)
		if result != test.expected {
			t.Errorf("reverseString(%q) = %q; want %q", test.input, result, test.expected)
		} else {
			t.Logf("reverseString(%q) = %q ✓", test.input, result)
		}
	}
	
	t.Log("✓ Reversión de string recursiva funciona correctamente")
}

// TestGCD - Máximo Común Divisor recursivo (algoritmo de Euclides)
func TestGCD(t *testing.T) {
	// Función GCD recursiva usando algoritmo de Euclides
	var gcd func(a, b int) int
	gcd = func(a, b int) int {
		if b == 0 {
			return a
		}
		return gcd(b, a%b)
	}
	
	tests := []struct {
		a, b     int
		expected int
	}{
		{12, 8, 4},
		{15, 25, 5},
		{17, 13, 1}, // primos relativos
		{100, 75, 25},
		{48, 18, 6},
		{7, 0, 7}, // caso especial
		{0, 5, 5}, // caso especial
	}
	
	for _, test := range tests {
		result := gcd(test.a, test.b)
		if result != test.expected {
			t.Errorf("gcd(%d, %d) = %d; want %d", test.a, test.b, result, test.expected)
		} else {
			t.Logf("gcd(%d, %d) = %d ✓", test.a, test.b, result)
		}
	}
	
	t.Log("✓ GCD recursivo funciona correctamente")
}

// TestTowerOfHanoi - Torres de Hanoi recursivo
func TestTowerOfHanoi(t *testing.T) {
	// Función para resolver Torres de Hanoi y contar movimientos
	var hanoi func(n int, from, to, aux string, moves *[]string)
	hanoi = func(n int, from, to, aux string, moves *[]string) {
		if n == 1 {
			move := from + " -> " + to
			*moves = append(*moves, move)
			return
		}
		
		// Mover n-1 discos de 'from' a 'aux' usando 'to'
		hanoi(n-1, from, aux, to, moves)
		
		// Mover el disco más grande de 'from' a 'to'
		move := from + " -> " + to
		*moves = append(*moves, move)
		
		// Mover n-1 discos de 'aux' a 'to' usando 'from'
		hanoi(n-1, aux, to, from, moves)
	}
	
	// Test con diferentes números de discos
	tests := []struct {
		disks         int
		expectedMoves int
	}{
		{1, 1},
		{2, 3},
		{3, 7},
		{4, 15},
	}
	
	for _, test := range tests {
		var moves []string
		hanoi(test.disks, "A", "C", "B", &moves)
		
		if len(moves) != test.expectedMoves {
			t.Errorf("Hanoi(%d disks): got %d moves, want %d", test.disks, len(moves), test.expectedMoves)
		} else {
			t.Logf("Hanoi(%d disks): %d moves ✓", test.disks, len(moves))
		}
		
		// Mostrar movimientos para caso pequeño
		if test.disks <= 2 {
			t.Logf("  Moves for %d disks: %v", test.disks, moves)
		}
	}
	
	t.Log("✓ Torres de Hanoi recursivo funciona correctamente")
}

// TestMutualRecursion - Recursión mutua
func TestMutualRecursion(t *testing.T) {
	// Funciones mutuamente recursivas para determinar si un número es par o impar
	var isEven, isOdd func(n int) bool
	
	isEven = func(n int) bool {
		if n == 0 {
			return true
		}
		return isOdd(n - 1)
	}
	
	isOdd = func(n int) bool {
		if n == 0 {
			return false
		}
		return isEven(n - 1)
	}
	
	tests := []struct {
		number   int
		even     bool
		odd      bool
	}{
		{0, true, false},
		{1, false, true},
		{2, true, false},
		{3, false, true},
		{4, true, false},
		{5, false, true},
		{10, true, false},
	}
	
	for _, test := range tests {
		evenResult := isEven(test.number)
		oddResult := isOdd(test.number)
		
		if evenResult != test.even {
			t.Errorf("isEven(%d) = %t; want %t", test.number, evenResult, test.even)
		}
		
		if oddResult != test.odd {
			t.Errorf("isOdd(%d) = %t; want %t", test.number, oddResult, test.odd)
		}
		
		// Verificar que son mutuamente excluyentes
		if evenResult == oddResult {
			t.Errorf("Number %d cannot be both even and odd", test.number)
		}
		
		t.Logf("%d: even=%t, odd=%t ✓", test.number, evenResult, oddResult)
	}
	
	t.Log("✓ Recursión mutua funciona correctamente")
}