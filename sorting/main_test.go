package main

import (
	"sort"
	"testing"
)

// Person - Struct para demostrar sorting personalizado
type Person struct {
	Name string
	Age  int
}

// ByAge - Tipo para sorting por edad
type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }

// Product - Struct para demostrar sorting por precio
type Product struct {
	Name  string
	Price float64
}

// ByPrice - Tipo para sorting por precio
type ByPrice []Product

func (p ByPrice) Len() int           { return len(p) }
func (p ByPrice) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p ByPrice) Less(i, j int) bool { return p[i].Price < p[j].Price }

// Item - Struct para demostrar sorting reverso
type Item struct {
	Key   int
	Value string
}

// ByIDReverse - Tipo para sorting reverso por ID
type ByIDReverse []Item

func (items ByIDReverse) Len() int           { return len(items) }
func (items ByIDReverse) Swap(i, j int)      { items[i], items[j] = items[j], items[i] }
func (items ByIDReverse) Less(i, j int) bool { return items[i].Key > items[j].Key }

// TestBasicSorting - Sorting básico
func TestBasicSorting(t *testing.T) {
	// Sort de integers
	ints := []int{64, 34, 25, 12, 22, 11, 90}
	originalInts := make([]int, len(ints))
	copy(originalInts, ints)

	sort.Ints(ints)

	expectedInts := []int{11, 12, 22, 25, 34, 64, 90}
	for i, v := range expectedInts {
		if ints[i] != v {
			t.Errorf("Posición %d: esperado %d, obtenido %d", i, v, ints[i])
		}
	}

	t.Logf("Original: %v", originalInts)
	t.Logf("Ordenado: %v", ints)

	// Sort de strings
	strings := []string{"banana", "apple", "cherry", "date"}
	originalStrings := make([]string, len(strings))
	copy(originalStrings, strings)

	sort.Strings(strings)

	expectedStrings := []string{"apple", "banana", "cherry", "date"}
	for i, v := range expectedStrings {
		if strings[i] != v {
			t.Errorf("Posición %d: esperado %s, obtenido %s", i, v, strings[i])
		}
	}

	t.Logf("Strings original: %v", originalStrings)
	t.Logf("Strings ordenado: %v", strings)

	// Sort de floats
	floats := []float64{3.14, 2.71, 1.41, 0.57}
	sort.Float64s(floats)

	if floats[0] != 0.57 || floats[len(floats)-1] != 3.14 {
		t.Errorf("Float sort incorrecto: %v", floats)
	}

	t.Logf("Floats ordenado: %v", floats)
	t.Log("✓ Sorting básico funciona correctamente")
}

// TestSortInterface - Implementación de sort.Interface
func TestSortInterface(t *testing.T) {
	// Datos de prueba
	people := []Person{
		{"Bob", 31},
		{"John", 42},
		{"Michael", 17},
		{"Jenny", 26},
	}

	// Ordenar por edad
	sort.Sort(ByAge(people))

	expectedAges := []int{17, 26, 31, 42}
	for i, expectedAge := range expectedAges {
		if people[i].Age != expectedAge {
			t.Errorf("Posición %d: esperado edad %d, obtenido %d", i, expectedAge, people[i].Age)
		}
	}

	t.Log("Personas ordenadas por edad:")
	for _, person := range people {
		t.Logf("  %s: %d años", person.Name, person.Age)
	}

	t.Log("✓ Sort.Interface funciona correctamente")
}

// TestSortSlice - sort.Slice con función personalizada
func TestSortSlice(t *testing.T) {
	products := []Product{
		{"Laptop", 999.99},
		{"Mouse", 25.50},
		{"Keyboard", 79.99},
		{"Monitor", 299.00},
	}

	// Ordenar por precio (ascendente)
	sort.Slice(products, func(i, j int) bool {
		return products[i].Price < products[j].Price
	})

	expectedPrices := []float64{25.50, 79.99, 299.00, 999.99}
	for i, expectedPrice := range expectedPrices {
		if products[i].Price != expectedPrice {
			t.Errorf("Posición %d: esperado precio %.2f, obtenido %.2f",
				i, expectedPrice, products[i].Price)
		}
	}

	t.Log("Productos ordenados por precio:")
	for _, product := range products {
		t.Logf("  %s: $%.2f", product.Name, product.Price)
	}

	// Ordenar por nombre (alfabético)
	sort.Slice(products, func(i, j int) bool {
		return products[i].Name < products[j].Name
	})

	expectedNames := []string{"Keyboard", "Laptop", "Monitor", "Mouse"}
	for i, expectedName := range expectedNames {
		if products[i].Name != expectedName {
			t.Errorf("Posición %d: esperado nombre %s, obtenido %s",
				i, expectedName, products[i].Name)
		}
	}

	t.Log("Productos ordenados por nombre:")
	for _, product := range products {
		t.Logf("  %s: $%.2f", product.Name, product.Price)
	}

	t.Log("✓ sort.Slice funciona correctamente")
}

// TestSortStability - Estabilidad del sort
func TestSortStability(t *testing.T) {
	items := []Item{
		{2, "first"},
		{1, "second"},
		{2, "third"},
		{1, "fourth"},
	}

	// Sort estable por Key
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Key < items[j].Key
	})

	// Verificar que el orden relativo se mantiene para elementos iguales
	expected := []Item{
		{1, "second"},
		{1, "fourth"},
		{2, "first"},
		{2, "third"},
	}

	for i, expectedItem := range expected {
		if items[i].Key != expectedItem.Key || items[i].Value != expectedItem.Value {
			t.Errorf("Posición %d: esperado {%d, %s}, obtenido {%d, %s}",
				i, expectedItem.Key, expectedItem.Value, items[i].Key, items[i].Value)
		}
	}

	t.Log("Sort estable:")
	for _, item := range items {
		t.Logf("  {%d, %s}", item.Key, item.Value)
	}

	t.Log("✓ Sort estable funciona correctamente")
}

// TestSortSearch - Búsqueda en arrays ordenados
func TestSortSearch(t *testing.T) {
	// Array ordenado para búsqueda
	sorted := []int{1, 3, 5, 7, 9, 11, 13, 15}

	// Buscar elementos existentes
	testCases := []struct {
		value    int
		expected int
	}{
		{1, 0},
		{7, 3},
		{15, 7},
	}

	for _, tc := range testCases {
		index := sort.SearchInts(sorted, tc.value)
		if index != tc.expected {
			t.Errorf("Búsqueda de %d: esperado índice %d, obtenido %d",
				tc.value, tc.expected, index)
		}
		t.Logf("Valor %d encontrado en índice %d ✓", tc.value, index)
	}

	// Buscar elemento no existente
	index := sort.SearchInts(sorted, 6)
	// SearchInts devuelve el índice donde debería insertarse
	if index != 3 { // Debería insertarse en posición 3
		t.Errorf("Búsqueda de 6: esperado índice 3, obtenido %d", index)
	}
	t.Logf("Valor 6 debería insertarse en índice %d", index)

	// Verificar que está ordenado
	if !sort.IntsAreSorted(sorted) {
		t.Error("Array debería estar ordenado")
	}

	t.Log("✓ Búsqueda en arrays ordenados funciona correctamente")
}
