package main

import (
	"testing"
)

// TestBasicIterator - Iterator básico simulado
func TestBasicIterator(t *testing.T) {
	// Simular un iterator simple sobre slice
	type Iterator struct {
		data  []int
		index int
	}
	
	// Función para crear iterator
	newIterator := func(data []int) *Iterator {
		return &Iterator{
			data:  data,
			index: 0,
		}
	}
	
	// Métodos del iterator
	hasNext := func(it *Iterator) bool {
		return it.index < len(it.data)
	}
	
	next := func(it *Iterator) (int, bool) {
		if !hasNext(it) {
			return 0, false
		}
		value := it.data[it.index]
		it.index++
		return value, true
	}
	
	// Test del iterator
	data := []int{10, 20, 30, 40, 50}
	it := newIterator(data)
	
	var collected []int
	for hasNext(it) {
		value, ok := next(it)
		if !ok {
			t.Error("next() should return true when hasNext() is true")
		}
		collected = append(collected, value)
	}
	
	// Verificar que recolectamos todos los valores
	if len(collected) != len(data) {
		t.Errorf("Collected length: got %d, want %d", len(collected), len(data))
	}
	
	for i, val := range collected {
		if val != data[i] {
			t.Errorf("Collected[%d]: got %d, want %d", i, val, data[i])
		}
	}
	
	// Verificar que no hay más elementos
	if hasNext(it) {
		t.Error("Iterator should be exhausted")
	}
	
	_, ok := next(it)
	if ok {
		t.Error("next() on exhausted iterator should return false")
	}
	
	t.Logf("Original data: %v", data)
	t.Logf("Collected via iterator: %v", collected)
	t.Log("✓ Iterator básico funciona correctamente")
}

// TestIteratorWithChannels - Iterator usando canales
func TestIteratorWithChannels(t *testing.T) {
	// Función que crea un iterator usando canales
	createChannelIterator := func(data []string) <-chan string {
		ch := make(chan string, len(data))
		
		// Goroutine que envía datos
		go func() {
			defer close(ch)
			for _, item := range data {
				ch <- item
			}
		}()
		
		return ch
	}
	
	// Test del iterator con canales
	data := []string{"apple", "banana", "cherry", "date"}
	iterator := createChannelIterator(data)
	
	var collected []string
	for item := range iterator {
		collected = append(collected, item)
	}
	
	// Verificar resultados
	if len(collected) != len(data) {
		t.Errorf("Collected length: got %d, want %d", len(collected), len(data))
	}
	
	for i, item := range collected {
		if item != data[i] {
			t.Errorf("Collected[%d]: got %s, want %s", i, item, data[i])
		}
	}
	
	t.Logf("Channel iterator data: %v", data)
	t.Logf("Collected: %v", collected)
	t.Log("✓ Iterator con canales funciona correctamente")
}

// TestIteratorWithFiltering - Iterator con filtrado
func TestIteratorWithFiltering(t *testing.T) {
	// Iterator que filtra elementos
	type FilterIterator struct {
		data      []int
		index     int
		predicate func(int) bool
	}
	
	newFilterIterator := func(data []int, predicate func(int) bool) *FilterIterator {
		return &FilterIterator{
			data:      data,
			index:     0,
			predicate: predicate,
		}
	}
	
	// Encontrar el siguiente elemento que cumple el predicado
	findNext := func(it *FilterIterator) bool {
		for it.index < len(it.data) {
			if it.predicate(it.data[it.index]) {
				return true
			}
			it.index++
		}
		return false
	}
	
	hasNext := func(it *FilterIterator) bool {
		return findNext(it)
	}
	
	next := func(it *FilterIterator) (int, bool) {
		if !findNext(it) {
			return 0, false
		}
		value := it.data[it.index]
		it.index++
		return value, true
	}
	
	// Test: filtrar números pares
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evenPredicate := func(n int) bool { return n%2 == 0 }
	
	evenIt := newFilterIterator(data, evenPredicate)
	var evens []int
	
	for hasNext(evenIt) {
		value, ok := next(evenIt)
		if !ok {
			t.Error("next() failed when hasNext() returned true")
		}
		evens = append(evens, value)
	}
	
	expectedEvens := []int{2, 4, 6, 8, 10}
	if len(evens) != len(expectedEvens) {
		t.Errorf("Evens length: got %d, want %d", len(evens), len(expectedEvens))
	}
	
	for i, val := range evens {
		if i < len(expectedEvens) && val != expectedEvens[i] {
			t.Errorf("Even[%d]: got %d, want %d", i, val, expectedEvens[i])
		}
	}
	
	// Test: filtrar números > 5
	greaterThan5 := func(n int) bool { return n > 5 }
	largeIt := newFilterIterator(data, greaterThan5)
	var large []int
	
	for hasNext(largeIt) {
		value, _ := next(largeIt)
		large = append(large, value)
	}
	
	expectedLarge := []int{6, 7, 8, 9, 10}
	if len(large) != len(expectedLarge) {
		t.Errorf("Large numbers length: got %d, want %d", len(large), len(expectedLarge))
	}
	
	t.Logf("Original: %v", data)
	t.Logf("Evens: %v", evens)
	t.Logf("Greater than 5: %v", large)
	t.Log("✓ Iterator con filtrado funciona correctamente")
}

// TestIteratorWithTransformation - Iterator con transformación
func TestIteratorWithTransformation(t *testing.T) {
	// Iterator que transforma elementos
	type TransformIterator struct {
		data        []string
		index       int
		transformer func(string) string
	}
	
	newTransformIterator := func(data []string, transformer func(string) string) *TransformIterator {
		return &TransformIterator{
			data:        data,
			index:       0,
			transformer: transformer,
		}
	}
	
	hasNext := func(it *TransformIterator) bool {
		return it.index < len(it.data)
	}
	
	next := func(it *TransformIterator) (string, bool) {
		if !hasNext(it) {
			return "", false
		}
		
		originalValue := it.data[it.index]
		transformedValue := it.transformer(originalValue)
		it.index++
		
		return transformedValue, true
	}
	
	// Test: transformar a mayúsculas
	data := []string{"hello", "world", "go", "programming"}
	
	toUpperCase := func(s string) string {
		result := ""
		for _, char := range s {
			if char >= 'a' && char <= 'z' {
				result += string(char - 'a' + 'A')
			} else {
				result += string(char)
			}
		}
		return result
	}
	
	upperIt := newTransformIterator(data, toUpperCase)
	var upperCased []string
	
	for hasNext(upperIt) {
		value, _ := next(upperIt)
		upperCased = append(upperCased, value)
	}
	
	expectedUpper := []string{"HELLO", "WORLD", "GO", "PROGRAMMING"}
	if len(upperCased) != len(expectedUpper) {
		t.Errorf("Upper cased length: got %d, want %d", len(upperCased), len(expectedUpper))
	}
	
	for i, val := range upperCased {
		if i < len(expectedUpper) && val != expectedUpper[i] {
			t.Errorf("Upper[%d]: got %s, want %s", i, val, expectedUpper[i])
		}
	}
	
	// Test: agregar prefijo
	addPrefix := func(s string) string {
		return "prefix_" + s
	}
	
	prefixIt := newTransformIterator(data, addPrefix)
	var prefixed []string
	
	for hasNext(prefixIt) {
		value, _ := next(prefixIt)
		prefixed = append(prefixed, value)
	}
	
	t.Logf("Original: %v", data)
	t.Logf("Upper cased: %v", upperCased)
	t.Logf("Prefixed: %v", prefixed)
	t.Log("✓ Iterator con transformación funciona correctamente")
}

// TestIteratorChaining - Encadenamiento de iterators
func TestIteratorChaining(t *testing.T) {
	// Combinar múltiples iterators
	chainIterators := func(data1, data2 []int) <-chan int {
		ch := make(chan int, len(data1)+len(data2))
		
		go func() {
			defer close(ch)
			
			// Enviar elementos del primer iterator
			for _, item := range data1 {
				ch <- item
			}
			
			// Enviar elementos del segundo iterator
			for _, item := range data2 {
				ch <- item
			}
		}()
		
		return ch
	}
	
	// Test encadenamiento
	data1 := []int{1, 2, 3}
	data2 := []int{4, 5, 6}
	
	chained := chainIterators(data1, data2)
	var collected []int
	
	for item := range chained {
		collected = append(collected, item)
	}
	
	expected := []int{1, 2, 3, 4, 5, 6}
	if len(collected) != len(expected) {
		t.Errorf("Chained length: got %d, want %d", len(collected), len(expected))
	}
	
	for i, val := range collected {
		if i < len(expected) && val != expected[i] {
			t.Errorf("Chained[%d]: got %d, want %d", i, val, expected[i])
		}
	}
	
	t.Logf("First iterator: %v", data1)
	t.Logf("Second iterator: %v", data2)
	t.Logf("Chained result: %v", collected)
	t.Log("✓ Encadenamiento de iterators funciona correctamente")
}

// TestIteratorWithState - Iterator con estado
func TestIteratorWithState(t *testing.T) {
	// Iterator que mantiene estado (contador de elementos procesados)
	type StatefulIterator struct {
		data      []string
		index     int
		processed int
		skipped   int
	}
	
	newStatefulIterator := func(data []string) *StatefulIterator {
		return &StatefulIterator{
			data:      data,
			index:     0,
			processed: 0,
			skipped:   0,
		}
	}
	
	// Skip elementos que empiecen con vocal
	hasNext := func(it *StatefulIterator) bool {
		return it.index < len(it.data)
	}
	
	next := func(it *StatefulIterator) (string, bool) {
		for it.index < len(it.data) {
			value := it.data[it.index]
			it.index++
			
			// Skip si empieza con vocal
			firstChar := value[0]
			if firstChar == 'a' || firstChar == 'e' || firstChar == 'i' || 
			   firstChar == 'o' || firstChar == 'u' ||
			   firstChar == 'A' || firstChar == 'E' || firstChar == 'I' ||
			   firstChar == 'O' || firstChar == 'U' {
				it.skipped++
				continue
			}
			
			it.processed++
			return value, true
		}
		
		return "", false
	}
	
	getStats := func(it *StatefulIterator) (processed, skipped int) {
		return it.processed, it.skipped
	}
	
	// Test con datos
	data := []string{"apple", "banana", "cherry", "elderberry", "fig", "grape", "orange"}
	it := newStatefulIterator(data)
	
	var collected []string
	for hasNext(it) {
		if value, ok := next(it); ok {
			collected = append(collected, value)
		}
	}
	
	processed, skipped := getStats(it)
	
	// Verificar resultados
	expectedCollected := []string{"banana", "cherry", "fig", "grape"}
	if len(collected) != len(expectedCollected) {
		t.Errorf("Collected length: got %d, want %d", len(collected), len(expectedCollected))
	}
	
	for i, val := range collected {
		if i < len(expectedCollected) && val != expectedCollected[i] {
			t.Errorf("Collected[%d]: got %s, want %s", i, val, expectedCollected[i])
		}
	}
	
	expectedSkipped := 3 // apple, elderberry, orange
	if skipped != expectedSkipped {
		t.Errorf("Skipped count: got %d, want %d", skipped, expectedSkipped)
	}
	
	if processed != len(collected) {
		t.Errorf("Processed count: got %d, want %d", processed, len(collected))
	}
	
	t.Logf("Original data: %v", data)
	t.Logf("Collected (non-vowel start): %v", collected)
	t.Logf("Statistics - Processed: %d, Skipped: %d", processed, skipped)
	t.Log("✓ Iterator con estado funciona correctamente")
}

// TestIteratorReset - Iterator con reset
func TestIteratorReset(t *testing.T) {
	// Iterator que se puede resetear
	type ResettableIterator struct {
		data         []int
		currentIndex int
		startIndex   int
	}
	
	newResettableIterator := func(data []int) *ResettableIterator {
		return &ResettableIterator{
			data:         data,
			currentIndex: 0,
			startIndex:   0,
		}
	}
	
	hasNext := func(it *ResettableIterator) bool {
		return it.currentIndex < len(it.data)
	}
	
	next := func(it *ResettableIterator) (int, bool) {
		if !hasNext(it) {
			return 0, false
		}
		value := it.data[it.currentIndex]
		it.currentIndex++
		return value, true
	}
	
	reset := func(it *ResettableIterator) {
		it.currentIndex = it.startIndex
	}
	
	setStart := func(it *ResettableIterator, index int) {
		if index >= 0 && index < len(it.data) {
			it.startIndex = index
			it.currentIndex = index
		}
	}
	
	// Test reset
	data := []int{10, 20, 30, 40, 50}
	it := newResettableIterator(data)
	
	// Primera iteración
	var firstPass []int
	for hasNext(it) {
		value, _ := next(it)
		firstPass = append(firstPass, value)
		if len(firstPass) == 3 { // solo tomar primeros 3
			break
		}
	}
	
	// Reset y segunda iteración
	reset(it)
	var secondPass []int
	for hasNext(it) {
		value, _ := next(it)
		secondPass = append(secondPass, value)
	}
	
	// Verificar que ambas pasadas son correctas
	expectedFirst := []int{10, 20, 30}
	expectedSecond := data
	
	if len(firstPass) != len(expectedFirst) {
		t.Errorf("First pass length: got %d, want %d", len(firstPass), len(expectedFirst))
	}
	
	if len(secondPass) != len(expectedSecond) {
		t.Errorf("Second pass length: got %d, want %d", len(secondPass), len(expectedSecond))
	}
	
	// Test con start index diferente
	setStart(it, 2) // empezar desde índice 2
	var thirdPass []int
	for hasNext(it) {
		value, _ := next(it)
		thirdPass = append(thirdPass, value)
	}
	
	expectedThird := []int{30, 40, 50}
	if len(thirdPass) != len(expectedThird) {
		t.Errorf("Third pass length: got %d, want %d", len(thirdPass), len(expectedThird))
	}
	
	t.Logf("Data: %v", data)
	t.Logf("First pass (partial): %v", firstPass)
	t.Logf("Second pass (reset): %v", secondPass)
	t.Logf("Third pass (start index 2): %v", thirdPass)
	t.Log("✓ Iterator con reset funciona correctamente")
}