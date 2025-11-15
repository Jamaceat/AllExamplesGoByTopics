package main

import (
	"sort"
	"strings"
	"testing"
)

// Person - Struct para demostrar sorting por funciones
type Person struct {
	Name string
	Age  int
}

// ByLength - Tipo para sorting por longitud de string
type ByLength []string

func (a ByLength) Len() int           { return len(a) }
func (a ByLength) Less(i, j int) bool { return len(a[i]) < len(a[j]) }
func (a ByLength) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

// ByCharCount - Tipo para sorting por número de caracteres únicos
type ByCharCount []string

func (a ByCharCount) Len() int { return len(a) }
func (a ByCharCount) Less(i, j int) bool {
	return len(strings.Join(strings.Fields(a[i]), "")) < len(strings.Join(strings.Fields(a[j]), ""))
}
func (a ByCharCount) Swap(i, j int) { a[i], a[j] = a[j], a[i] }

// TestSortByCustomFunction - Sorting con función personalizada
func TestSortByCustomFunction(t *testing.T) {
	// Datos de prueba
	people := []Person{
		{"Alice", 30},
		{"Bob", 25},
		{"Carol", 35},
		{"David", 20},
	}

	// Sort por edad usando sort.Slice
	sort.Slice(people, func(i, j int) bool {
		return people[i].Age < people[j].Age
	})

	// Verificar orden por edad
	expectedAges := []int{20, 25, 30, 35}
	for i, person := range people {
		if person.Age != expectedAges[i] {
			t.Errorf("Position %d: expected age %d, got %d", i, expectedAges[i], person.Age)
		}
	}

	t.Logf("Sorted by age: %+v", people)
	t.Log("✓ Sort por función personalizada funciona correctamente")
}

// TestSortByMultipleFields - Sorting por múltiples campos
func TestSortByMultipleFields(t *testing.T) {
	people := []Person{
		{"Alice", 30},
		{"Bob", 25},
		{"Alice", 25},
		{"Bob", 30},
	}

	// Sort por nombre primero, luego por edad
	sort.Slice(people, func(i, j int) bool {
		if people[i].Name != people[j].Name {
			return people[i].Name < people[j].Name
		}
		return people[i].Age < people[j].Age
	})

	// Verificar orden esperado
	expected := []Person{
		{"Alice", 25},
		{"Alice", 30},
		{"Bob", 25},
		{"Bob", 30},
	}

	for i, person := range people {
		if person.Name != expected[i].Name || person.Age != expected[i].Age {
			t.Errorf("Position %d: expected %+v, got %+v", i, expected[i], person)
		}
	}

	t.Logf("Sorted by name then age: %+v", people)
	t.Log("✓ Sort por múltiples campos funciona correctamente")
}

// TestSortByLength - Sort por longitud usando sort.Interface
func TestSortByLength(t *testing.T) {
	words := []string{"banana", "pie", "Washington", "book"}

	// Convert to ByLength and sort
	sortableWords := ByLength(words)
	sort.Sort(sortableWords)

	// Verificar orden por longitud
	expectedLengths := []int{3, 4, 6, 10} // pie, book, banana, Washington
	for i, word := range sortableWords {
		if len(word) != expectedLengths[i] {
			t.Errorf("Position %d: expected length %d, got word '%s' with length %d",
				i, expectedLengths[i], word, len(word))
		}
	}

	t.Logf("Original: %v", words)
	t.Logf("Sorted by length: %v", []string(sortableWords))
	t.Log("✓ Sort por longitud funciona correctamente")
}

// TestSortStability - Test de estabilidad del sort
func TestSortStability(t *testing.T) {
	// Items con mismo key pero diferentes values
	items := []Person{
		{"Alice", 25},
		{"Bob", 25},
		{"Carol", 25},
		{"David", 30},
	}

	// Sort estable por edad
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Age < items[j].Age
	})

	// Verificar que el orden relativo se mantiene para elementos con misma edad
	sameAgeGroup := items[:3] // Los primeros 3 tienen edad 25
	expectedNames := []string{"Alice", "Bob", "Carol"}

	for i, item := range sameAgeGroup {
		if item.Name != expectedNames[i] {
			t.Errorf("Stable sort failed: position %d expected %s, got %s",
				i, expectedNames[i], item.Name)
		}
	}

	t.Logf("Stable sorted: %+v", items)
	t.Log("✓ Sort estable funciona correctamente")
}

// TestSortReverse - Sort en orden reverso
func TestSortReverse(t *testing.T) {
	numbers := []int{3, 1, 4, 1, 5, 9, 2, 6}

	// Sort en orden descendente
	sort.Slice(numbers, func(i, j int) bool {
		return numbers[i] > numbers[j] // Cambiar > por < para orden descendente
	})

	// Verificar orden descendente
	for i := 0; i < len(numbers)-1; i++ {
		if numbers[i] < numbers[i+1] {
			t.Errorf("Reverse sort failed: %d at position %d should be >= %d at position %d",
				numbers[i], i, numbers[i+1], i+1)
		}
	}

	t.Logf("Reverse sorted: %v", numbers)
	t.Log("✓ Sort reverso funciona correctamente")
}

// TestSortByStringLength - Sort strings por longitud con ties por alfabético
func TestSortByStringLength(t *testing.T) {
	words := []string{"aaa", "c", "bb", "dddd", "bb", "ccc"}

	// Sort por longitud primero, luego alfabéticamente
	sort.Slice(words, func(i, j int) bool {
		if len(words[i]) != len(words[j]) {
			return len(words[i]) < len(words[j])
		}
		return words[i] < words[j]
	})

	// Verificar resultado
	expected := []string{"c", "bb", "bb", "aaa", "ccc", "dddd"}
	for i, word := range words {
		if word != expected[i] {
			t.Errorf("Position %d: expected '%s', got '%s'", i, expected[i], word)
		}
	}

	t.Logf("Sorted by length then alphabetically: %v", words)
	t.Log("✓ Sort por longitud con ties alfabéticos funciona correctamente")
}
