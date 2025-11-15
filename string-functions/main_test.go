package main

import (
	"testing"
)

// TestStringLength - Longitud de strings
func TestStringLength(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"", 0},
		{"a", 1},
		{"hello", 5},
		{"hello world", 11},
		{"Go programming", 14},
		{"🚀", 4}, // emoji ocupa 4 bytes en UTF-8
	}

	for _, test := range tests {
		actual := len(test.input)
		if actual != test.expected {
			t.Errorf("len(%q) = %d; want %d", test.input, actual, test.expected)
		}
		t.Logf("len(%q) = %d", test.input, actual)
	}

	t.Log("✓ Longitud de strings funciona correctamente")
}

// TestStringComparison - Comparación de strings
func TestStringComparison(t *testing.T) {
	// Comparación de igualdad
	if "hello" != "hello" {
		t.Error("Strings iguales deberían ser iguales")
	}

	if "hello" == "Hello" {
		t.Error("Strings con diferente case deberían ser diferentes")
	}

	// Comparación lexicográfica
	tests := []struct {
		a, b     string
		expected string // "less", "equal", "greater"
	}{
		{"abc", "abc", "equal"},
		{"abc", "def", "less"},
		{"def", "abc", "greater"},
		{"apple", "application", "less"},
		{"", "a", "less"},
		{"a", "", "greater"},
	}

	for _, test := range tests {
		var result string
		if test.a < test.b {
			result = "less"
		} else if test.a > test.b {
			result = "greater"
		} else {
			result = "equal"
		}

		if result != test.expected {
			t.Errorf("Compare %q with %q: got %s, want %s", test.a, test.b, result, test.expected)
		}
		t.Logf("%q compared to %q: %s", test.a, test.b, result)
	}

	t.Log("✓ Comparación de strings funciona correctamente")
}

// TestStringConcatenation - Concatenación de strings
func TestStringConcatenation(t *testing.T) {
	// Concatenación simple con +
	result1 := "Hello" + " " + "World"
	expected1 := "Hello World"
	if result1 != expected1 {
		t.Errorf("Concatenación simple: got %q, want %q", result1, expected1)
	}

	// Concatenación con variables
	first := "Go"
	second := "lang"
	result2 := first + second
	expected2 := "Golang"
	if result2 != expected2 {
		t.Errorf("Concatenación con variables: got %q, want %q", result2, expected2)
	}

	// Concatenación múltiple
	parts := []string{"a", "b", "c", "d"}
	result3 := ""
	for _, part := range parts {
		result3 += part
	}
	expected3 := "abcd"
	if result3 != expected3 {
		t.Errorf("Concatenación múltiple: got %q, want %q", result3, expected3)
	}

	t.Logf("Concatenación simple: %q", result1)
	t.Logf("Concatenación con variables: %q", result2)
	t.Logf("Concatenación múltiple: %q", result3)
	t.Log("✓ Concatenación de strings funciona correctamente")
}

// TestStringContains - Verificar si string contiene substring
func TestStringContains(t *testing.T) {
	// Función helper para verificar si contiene substring
	contains := func(s, substr string) bool {
		return indexOf(s, substr) >= 0
	}

	tests := []struct {
		haystack string
		needle   string
		expected bool
	}{
		{"hello world", "world", true},
		{"hello world", "World", false}, // case sensitive
		{"hello world", "hello", true},
		{"hello world", "", true}, // string vacío está en cualquier string
		{"", "hello", false},
		{"go programming", "gram", true},
		{"abc", "abcd", false}, // needle más largo que haystack
	}

	for _, test := range tests {
		actual := contains(test.haystack, test.needle)
		if actual != test.expected {
			t.Errorf("contains(%q, %q) = %t; want %t", test.haystack, test.needle, actual, test.expected)
		}
		t.Logf("contains(%q, %q) = %t", test.haystack, test.needle, actual)
	}

	t.Log("✓ Verificación de substring funciona correctamente")
}

// Helper function para encontrar índice de substring
func indexOf(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(substr) > len(s) {
		return -1
	}

	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// TestStringPrefix - Verificar prefijos y sufijos
func TestStringPrefix(t *testing.T) {
	// Función para verificar prefijo
	hasPrefix := func(s, prefix string) bool {
		return len(s) >= len(prefix) && s[:len(prefix)] == prefix
	}

	// Función para verificar sufijo
	hasSuffix := func(s, suffix string) bool {
		return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
	}

	tests := []struct {
		str       string
		prefix    string
		suffix    string
		hasPrefix bool
		hasSuffix bool
	}{
		{"hello.txt", "hello", ".txt", true, true},
		{"main.go", "main", ".go", true, true},
		{"test.py", "main", ".go", false, false},
		{"", "", "", true, true},
		{"a", "ab", "ba", false, false},
	}

	for _, test := range tests {
		actualPrefix := hasPrefix(test.str, test.prefix)
		actualSuffix := hasSuffix(test.str, test.suffix)

		if actualPrefix != test.hasPrefix {
			t.Errorf("hasPrefix(%q, %q) = %t; want %t", test.str, test.prefix, actualPrefix, test.hasPrefix)
		}

		if actualSuffix != test.hasSuffix {
			t.Errorf("hasSuffix(%q, %q) = %t; want %t", test.str, test.suffix, actualSuffix, test.hasSuffix)
		}

		t.Logf("String: %q, hasPrefix(%q)=%t, hasSuffix(%q)=%t", test.str, test.prefix, actualPrefix, test.suffix, actualSuffix)
	}

	t.Log("✓ Verificación de prefijos y sufijos funciona correctamente")
}

// TestStringReplace - Reemplazar substrings
func TestStringReplace(t *testing.T) {
	// Función simple para reemplazar primera ocurrencia
	replace := func(s, old, new string) string {
		index := indexOf(s, old)
		if index == -1 {
			return s
		}
		return s[:index] + new + s[index+len(old):]
	}

	// Función para reemplazar todas las ocurrencias
	replaceAll := func(s, old, new string) string {
		result := s
		for {
			index := indexOf(result, old)
			if index == -1 {
				break
			}
			result = result[:index] + new + result[index+len(old):]
		}
		return result
	}

	tests := []struct {
		input       string
		old         string
		new         string
		expectFirst string
		expectAll   string
	}{
		{"hello world", "l", "L", "heLlo world", "heLLo worLd"},
		{"go go go", "go", "GO", "GO go go", "GO GO GO"},
		{"test", "xyz", "abc", "test", "test"}, // no match
		{"", "a", "b", "", ""},                 // empty string
		{"aaa", "aa", "b", "ba", "ba"},         // overlapping
	}

	for _, test := range tests {
		actualFirst := replace(test.input, test.old, test.new)
		actualAll := replaceAll(test.input, test.old, test.new)

		if actualFirst != test.expectFirst {
			t.Errorf("replace(%q, %q, %q) = %q; want %q", test.input, test.old, test.new, actualFirst, test.expectFirst)
		}

		if actualAll != test.expectAll {
			t.Errorf("replaceAll(%q, %q, %q) = %q; want %q", test.input, test.old, test.new, actualAll, test.expectAll)
		}

		t.Logf("Input: %q, replace first: %q, replace all: %q", test.input, actualFirst, actualAll)
	}

	t.Log("✓ Reemplazo de substrings funciona correctamente")
}

// TestStringSplit - Dividir strings
func TestStringSplit(t *testing.T) {
	// Función simple para dividir por delimitador
	split := func(s, delimiter string) []string {
		if s == "" {
			return []string{""}
		}

		if delimiter == "" {
			// Split cada carácter
			result := make([]string, len(s))
			for i, c := range s {
				result[i] = string(c)
			}
			return result
		}

		var result []string
		start := 0

		for {
			index := indexOf(s[start:], delimiter)
			if index == -1 {
				result = append(result, s[start:])
				break
			}

			result = append(result, s[start:start+index])
			start += index + len(delimiter)
		}

		return result
	}

	tests := []struct {
		input     string
		delimiter string
		expected  []string
	}{
		{"a,b,c", ",", []string{"a", "b", "c"}},
		{"hello world", " ", []string{"hello", "world"}},
		{"one", ",", []string{"one"}},
		{"", ",", []string{""}},
		{"a,,b", ",", []string{"a", "", "b"}},
	}

	for _, test := range tests {
		actual := split(test.input, test.delimiter)

		if len(actual) != len(test.expected) {
			t.Errorf("split(%q, %q) length = %d; want %d", test.input, test.delimiter, len(actual), len(test.expected))
			continue
		}

		for i, part := range actual {
			if part != test.expected[i] {
				t.Errorf("split(%q, %q)[%d] = %q; want %q", test.input, test.delimiter, i, part, test.expected[i])
			}
		}

		t.Logf("split(%q, %q) = %v", test.input, test.delimiter, actual)
	}

	t.Log("✓ División de strings funciona correctamente")
}

// TestStringCase - Conversión de mayúsculas y minúsculas
func TestStringCase(t *testing.T) {
	// Función para convertir a mayúsculas
	toUpper := func(s string) string {
		result := make([]byte, len(s))
		for i, c := range []byte(s) {
			if c >= 'a' && c <= 'z' {
				result[i] = c - 'a' + 'A'
			} else {
				result[i] = c
			}
		}
		return string(result)
	}

	// Función para convertir a minúsculas
	toLower := func(s string) string {
		result := make([]byte, len(s))
		for i, c := range []byte(s) {
			if c >= 'A' && c <= 'Z' {
				result[i] = c - 'A' + 'a'
			} else {
				result[i] = c
			}
		}
		return string(result)
	}

	tests := []struct {
		input         string
		expectedUpper string
		expectedLower string
	}{
		{"Hello World", "HELLO WORLD", "hello world"},
		{"golang", "GOLANG", "golang"},
		{"PROGRAMMING", "PROGRAMMING", "programming"},
		{"MixEd CaSe", "MIXED CASE", "mixed case"},
		{"123abc", "123ABC", "123abc"},
		{"", "", ""},
	}

	for _, test := range tests {
		actualUpper := toUpper(test.input)
		actualLower := toLower(test.input)

		if actualUpper != test.expectedUpper {
			t.Errorf("toUpper(%q) = %q; want %q", test.input, actualUpper, test.expectedUpper)
		}

		if actualLower != test.expectedLower {
			t.Errorf("toLower(%q) = %q; want %q", test.input, actualLower, test.expectedLower)
		}

		t.Logf("Input: %q, Upper: %q, Lower: %q", test.input, actualUpper, actualLower)
	}

	t.Log("✓ Conversión de case funciona correctamente")
}

// TestStringTrim - Eliminar espacios en blanco
func TestStringTrim(t *testing.T) {
	// Función para verificar si es espacio en blanco
	isWhitespace := func(c byte) bool {
		return c == ' ' || c == '\t' || c == '\n' || c == '\r'
	}

	// Función para eliminar espacios al inicio y final
	trim := func(s string) string {
		if len(s) == 0 {
			return s
		}

		start := 0
		end := len(s) - 1

		// Encontrar primer carácter no-espacio
		for start < len(s) && isWhitespace(s[start]) {
			start++
		}

		// Si solo hay espacios
		if start == len(s) {
			return ""
		}

		// Encontrar último carácter no-espacio
		for end >= 0 && isWhitespace(s[end]) {
			end--
		}

		return s[start : end+1]
	}

	tests := []struct {
		input    string
		expected string
	}{
		{"  hello world  ", "hello world"},
		{"\t\n test \r\n", "test"},
		{"no spaces", "no spaces"},
		{"   ", ""},
		{"", ""},
		{" a ", "a"},
	}

	for _, test := range tests {
		actual := trim(test.input)
		if actual != test.expected {
			t.Errorf("trim(%q) = %q; want %q", test.input, actual, test.expected)
		}
		t.Logf("trim(%q) = %q", test.input, actual)
	}

	t.Log("✓ Eliminación de espacios funciona correctamente")
}
