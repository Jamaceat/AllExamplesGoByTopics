package main

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// TestBasicStringOperations - Operaciones básicas con strings
func TestBasicStringOperations(t *testing.T) {
	t.Run("String length", func(t *testing.T) {
		// String ASCII
		ascii := "hello"
		if len(ascii) != 5 {
			t.Errorf("Expected length 5, got %d", len(ascii))
		}
		
		// String con caracteres Unicode
		unicode := "hëllo"
		if len(unicode) != 6 { // ë ocupa 2 bytes en UTF-8
			t.Errorf("Expected byte length 6, got %d", len(unicode))
		}
		
		// Contar runas (caracteres)
		runeCount := utf8.RuneCountInString(unicode)
		if runeCount != 5 {
			t.Errorf("Expected rune count 5, got %d", runeCount)
		}
		
		t.Logf("ASCII '%s': %d bytes", ascii, len(ascii))
		t.Logf("Unicode '%s': %d bytes, %d runes", unicode, len(unicode), runeCount)
	})
	
	t.Run("String indexing and slicing", func(t *testing.T) {
		str := "hello"
		
		// Indexing por bytes
		if str[0] != 'h' {
			t.Errorf("Expected 'h', got %c", str[0])
		}
		
		// Slicing
		slice := str[1:4]
		if slice != "ell" {
			t.Errorf("Expected 'ell', got %s", slice)
		}
		
		// Con caracteres Unicode - cuidado!
		unicodeStr := "hëllo"
		// unicodeStr[1] NO es 'ë' porque ë ocupa 2 bytes
		
		t.Logf("String slicing: '%s'[1:4] = '%s'", str, slice)
		t.Logf("Unicode string: '%s' (be careful with indexing!)", unicodeStr)
	})
	
	t.Run("String comparison", func(t *testing.T) {
		str1 := "hello"
		str2 := "hello"
		str3 := "Hello"
		
		// Comparación directa
		if str1 != str2 {
			t.Error("Identical strings should be equal")
		}
		
		if str1 == str3 {
			t.Error("Different case strings should not be equal")
		}
		
		// Comparación insensible a mayúsculas
		if !strings.EqualFold(str1, str3) {
			t.Error("Case-insensitive comparison should be equal")
		}
		
		// Comparación lexicográfica
		if strings.Compare(str1, str3) >= 0 {
			t.Error("'hello' should be lexicographically less than 'Hello'")
		}
		
		t.Log("String comparison works correctly")
	})
	
	t.Log("✓ Operaciones básicas con strings funcionan correctamente")
}

// TestRuneOperations - Trabajando con runas
func TestRuneOperations(t *testing.T) {
	t.Run("Rune basics", func(t *testing.T) {
		// Runas individuales
		r1 := 'h'
		r2 := 'ë'
		r3 := '世'
		r4 := '🌍'
		
		// Verificar valores Unicode
		if r1 != 104 {
			t.Errorf("Expected 104, got %d", r1)
		}
		
		t.Logf("Rune values: 'h'=%d, 'ë'=%d, '世'=%d, '🌍'=%d", r1, r2, r3, r4)
		
		// Convertir runas a string
		str := string([]rune{r1, r2, r3, r4})
		expectedRuneCount := 4
		actualRuneCount := utf8.RuneCountInString(str)
		
		if actualRuneCount != expectedRuneCount {
			t.Errorf("Expected %d runes, got %d", expectedRuneCount, actualRuneCount)
		}
		
		t.Logf("Combined string: '%s' (%d runes, %d bytes)", 
			str, actualRuneCount, len(str))
	})
	
	t.Run("Iterating over runes", func(t *testing.T) {
		str := "hëllo 世界🌍"
		
		// Método 1: range sobre string (automáticamente decodifica runas)
		var runes1 []rune
		for _, r := range str {
			runes1 = append(runes1, r)
		}
		
		// Método 2: convertir a slice de runas
		runes2 := []rune(str)
		
		// Método 3: utf8.DecodeRuneInString manual
		var runes3 []rune
		for len(str) > 0 {
			r, size := utf8.DecodeRuneInString(str)
			runes3 = append(runes3, r)
			str = str[size:]
		}
		
		// Todos los métodos deben dar el mismo resultado
		if len(runes1) != len(runes2) || len(runes2) != len(runes3) {
			t.Errorf("Different rune counts: %d, %d, %d", 
				len(runes1), len(runes2), len(runes3))
		}
		
		for i := 0; i < len(runes1); i++ {
			if runes1[i] != runes2[i] || runes2[i] != runes3[i] {
				t.Errorf("Rune mismatch at position %d: %c, %c, %c", 
					i, runes1[i], runes2[i], runes3[i])
			}
		}
		
		t.Logf("Extracted %d runes from string", len(runes1))
		for i, r := range runes1 {
			t.Logf("  [%d]: '%c' (U+%04X)", i, r, r)
		}
	})
	
	t.Run("Rune properties", func(t *testing.T) {
		testRunes := []rune{'A', 'a', '5', ' ', 'ñ', '世', '🌍', '\n', '\t'}
		
		for _, r := range testRunes {
			properties := []string{}
			
			if unicode.IsLetter(r) {
				properties = append(properties, "letter")
			}
			if unicode.IsDigit(r) {
				properties = append(properties, "digit")
			}
			if unicode.IsSpace(r) {
				properties = append(properties, "space")
			}
			if unicode.IsUpper(r) {
				properties = append(properties, "upper")
			}
			if unicode.IsLower(r) {
				properties = append(properties, "lower")
			}
			if unicode.IsPunct(r) {
				properties = append(properties, "punct")
			}
			if unicode.IsSymbol(r) {
				properties = append(properties, "symbol")
			}
			
			t.Logf("'%c' (U+%04X): %v", r, r, properties)
		}
	})
	
	t.Run("Rune conversion", func(t *testing.T) {
		// Conversiones de caso
		testCases := []struct {
			input    rune
			upper    rune
			lower    rune
			title    rune
		}{
			{'a', 'A', 'a', 'A'},
			{'Z', 'Z', 'z', 'Z'},
			{'ñ', 'Ñ', 'ñ', 'Ñ'},
			{'5', '5', '5', '5'},
		}
		
		for _, tc := range testCases {
			upper := unicode.ToUpper(tc.input)
			lower := unicode.ToLower(tc.input)
			title := unicode.ToTitle(tc.input)
			
			if upper != tc.upper {
				t.Errorf("ToUpper('%c'): expected '%c', got '%c'", 
					tc.input, tc.upper, upper)
			}
			
			if lower != tc.lower {
				t.Errorf("ToLower('%c'): expected '%c', got '%c'", 
					tc.input, tc.lower, lower)
			}
			
			if title != tc.title {
				t.Errorf("ToTitle('%c'): expected '%c', got '%c'", 
					tc.input, tc.title, title)
			}
		}
		
		t.Log("Rune case conversion works correctly")
	})
	
	t.Log("✓ Operaciones con runas funcionan correctamente")
}

// TestUTF8Encoding - Codificación UTF-8
func TestUTF8Encoding(t *testing.T) {
	t.Run("UTF-8 validation", func(t *testing.T) {
		validUTF8 := "Hello, 世界! 🌍"
		invalidUTF8 := string([]byte{0xff, 0xfe, 0xfd}) // Bytes inválidos
		
		if !utf8.ValidString(validUTF8) {
			t.Error("Valid UTF-8 string marked as invalid")
		}
		
		if utf8.ValidString(invalidUTF8) {
			t.Error("Invalid UTF-8 string marked as valid")
		}
		
		t.Logf("UTF-8 validation works correctly")
	})
	
	t.Run("Byte sequence analysis", func(t *testing.T) {
		testString := "hë🌍"
		
		t.Logf("String: '%s'", testString)
		t.Logf("Bytes: %v", []byte(testString))
		t.Logf("Byte length: %d", len(testString))
		t.Logf("Rune count: %d", utf8.RuneCountInString(testString))
		
		// Analizar cada runa y sus bytes
		for i, r := range testString {
			runeBytes := []byte(string(r))
			t.Logf("Position %d: '%c' (U+%04X) = %v (%d bytes)", 
				i, r, r, runeBytes, len(runeBytes))
		}
	})
	
	t.Run("Manual UTF-8 decoding", func(t *testing.T) {
		str := "A🌍B"
		bytes := []byte(str)
		
		t.Logf("Decoding string: '%s'", str)
		t.Logf("Byte sequence: %v", bytes)
		
		pos := 0
		runeIndex := 0
		
		for pos < len(bytes) {
			r, size := utf8.DecodeRune(bytes[pos:])
			
			if r == utf8.RuneError {
				t.Errorf("Failed to decode rune at position %d", pos)
				break
			}
			
			t.Logf("Rune %d: '%c' (U+%04X) at byte position %d, size %d bytes", 
				runeIndex, r, r, pos, size)
			
			pos += size
			runeIndex++
		}
	})
	
	t.Run("UTF-8 encoding", func(t *testing.T) {
		runes := []rune{'H', 'ë', '世', '🌍'}
		
		// Codificar runas a bytes UTF-8
		var encoded []byte
		for _, r := range runes {
			buffer := make([]byte, utf8.UTFMax)
			n := utf8.EncodeRune(buffer, r)
			encoded = append(encoded, buffer[:n]...)
		}
		
		// Convertir de vuelta a string
		result := string(encoded)
		
		t.Logf("Original runes: %c", runes)
		t.Logf("Encoded bytes: %v", encoded)
		t.Logf("Decoded string: '%s'", result)
		
		// Verificar que la codificación/decodificación es correcta
		if utf8.RuneCountInString(result) != len(runes) {
			t.Errorf("Rune count mismatch: expected %d, got %d", 
				len(runes), utf8.RuneCountInString(result))
		}
	})
	
	t.Log("✓ Codificación UTF-8 funciona correctamente")
}

// TestStringBuilding - Construcción eficiente de strings
func TestStringBuilding(t *testing.T) {
	t.Run("String concatenation methods", func(t *testing.T) {
		parts := []string{"Hello", " ", "beautiful", " ", "world", "!"}
		
		// Método 1: concatenación simple (ineficiente para muchas operaciones)
		result1 := ""
		for _, part := range parts {
			result1 += part
		}
		
		// Método 2: strings.Join
		result2 := strings.Join(parts, "")
		
		// Método 3: strings.Builder (más eficiente)
		var builder strings.Builder
		for _, part := range parts {
			builder.WriteString(part)
		}
		result3 := builder.String()
		
		// Método 4: fmt.Sprintf
		result4 := fmt.Sprintf("%s%s%s%s%s%s", parts[0], parts[1], parts[2], parts[3], parts[4], parts[5])
		
		// Todos deben dar el mismo resultado
		expected := "Hello beautiful world!"
		results := []string{result1, result2, result3, result4}
		
		for i, result := range results {
			if result != expected {
				t.Errorf("Method %d: expected '%s', got '%s'", i+1, expected, result)
			}
		}
		
		t.Logf("All methods produced: '%s'", expected)
	})
	
	t.Run("StringBuilder advanced usage", func(t *testing.T) {
		var builder strings.Builder
		
		// Diferentes tipos de escritura
		builder.WriteString("Numbers: ")
		
		for i := 1; i <= 5; i++ {
			if i > 1 {
				builder.WriteString(", ")
			}
			fmt.Fprintf(&builder, "%d", i)
		}
		
		builder.WriteRune('\n')
		builder.WriteString("Runes: ")
		
		runes := []rune{'α', 'β', 'γ', 'δ'}
		for i, r := range runes {
			if i > 0 {
				builder.WriteString(" ")
			}
			builder.WriteRune(r)
		}
		
		result := builder.String()
		expected := "Numbers: 1, 2, 3, 4, 5\nRunes: α β γ δ"
		
		if result != expected {
			t.Errorf("Expected:\n%s\nGot:\n%s", expected, result)
		}
		
		t.Logf("StringBuilder result:\n%s", result)
		
		// Verificar capacidad y longitud
		t.Logf("Builder capacity: %d, length: %d", builder.Cap(), builder.Len())
	})
	
	t.Run("Rune slice operations", func(t *testing.T) {
		text := "Hello, 世界!"
		runes := []rune(text)
		
		// Modificar runas
		runes[0] = unicode.ToLower(runes[0]) // H -> h
		runes[7] = '🌍'                      // Cambiar 世 por 🌍
		
		// Agregar runas
		runes = append(runes, ' ', 'G', 'o', '!')
		
		// Convertir de vuelta a string
		result := string(runes)
		
		t.Logf("Original: '%s'", text)
		t.Logf("Modified: '%s'", result)
		
		// Verificar cambios específicos
		if !strings.HasPrefix(result, "hello") {
			t.Error("First character should be lowercase")
		}
		
		if !strings.Contains(result, "🌍") {
			t.Error("Should contain earth emoji")
		}
		
		if !strings.HasSuffix(result, "Go!") {
			t.Error("Should end with 'Go!'")
		}
	})
	
	t.Log("✓ Construcción de strings funciona correctamente")
}

// TestStringSearching - Búsqueda en strings
func TestStringSearching(t *testing.T) {
	text := "The quick brown fox jumps over the lazy dog. The fox is quick!"
	
	t.Run("Basic searching", func(t *testing.T) {
		// Contains
		if !strings.Contains(text, "fox") {
			t.Error("Should contain 'fox'")
		}
		
		if strings.Contains(text, "cat") {
			t.Error("Should not contain 'cat'")
		}
		
		// Index
		foxIndex := strings.Index(text, "fox")
		if foxIndex != 16 {
			t.Errorf("First 'fox' should be at index 16, got %d", foxIndex)
		}
		
		// LastIndex
		lastFoxIndex := strings.LastIndex(text, "fox")
		if lastFoxIndex == foxIndex {
			t.Error("Should find different positions for first and last 'fox'")
		}
		
		// Count
		foxCount := strings.Count(text, "fox")
		if foxCount != 2 {
			t.Errorf("Should find 2 occurrences of 'fox', got %d", foxCount)
		}
		
		t.Logf("'fox' found at positions: first=%d, last=%d, count=%d", 
			foxIndex, lastFoxIndex, foxCount)
	})
	
	t.Run("Case insensitive searching", func(t *testing.T) {
		// ContainsAny
		if !strings.ContainsAny(text, "AEIOU") {
			t.Error("Should contain uppercase vowels")
		}
		
		// Fields (split by whitespace)
		words := strings.Fields(text)
		expectedWordCount := 13 // Contar palabras manualmente
		if len(words) != expectedWordCount {
			t.Errorf("Expected %d words, got %d", expectedWordCount, len(words))
		}
		
		// Buscar palabra específica (case sensitive)
		found := false
		for _, word := range words {
			if strings.TrimRight(word, ".,!") == "fox" {
				found = true
				break
			}
		}
		
		if !found {
			t.Error("Should find 'fox' as a word")
		}
		
		t.Logf("Text contains %d words", len(words))
	})
	
	t.Run("Advanced searching", func(t *testing.T) {
		// HasPrefix/HasSuffix
		if !strings.HasPrefix(text, "The") {
			t.Error("Should start with 'The'")
		}
		
		if !strings.HasSuffix(text, "quick!") {
			t.Error("Should end with 'quick!'")
		}
		
		// Split
		sentences := strings.Split(text, ". ")
		if len(sentences) != 2 {
			t.Errorf("Expected 2 sentences, got %d", len(sentences))
		}
		
		// SplitN (limitar número de splits)
		parts := strings.SplitN(text, " ", 5)
		if len(parts) != 5 {
			t.Errorf("Expected 5 parts, got %d", len(parts))
		}
		
		t.Logf("First 5 words: %v", parts[:4])
		t.Logf("Rest: %s", parts[4])
	})
	
	t.Run("Unicode-aware searching", func(t *testing.T) {
		unicodeText := "Café naïve résumé 世界"
		
		// Buscar caracteres acentuados
		if !strings.Contains(unicodeText, "é") {
			t.Error("Should contain 'é'")
		}
		
		// Contar runas vs bytes
		byteLen := len(unicodeText)
		runeLen := utf8.RuneCountInString(unicodeText)
		
		t.Logf("Unicode text: '%s'", unicodeText)
		t.Logf("Byte length: %d, Rune length: %d", byteLen, runeLen)
		
		// Split por espacios debería manejar Unicode correctamente
		words := strings.Fields(unicodeText)
		expectedWords := []string{"Café", "naïve", "résumé", "世界"}
		
		if len(words) != len(expectedWords) {
			t.Errorf("Expected %d words, got %d", len(expectedWords), len(words))
		}
		
		for i, word := range words {
			if word != expectedWords[i] {
				t.Errorf("Word %d: expected '%s', got '%s'", i, expectedWords[i], word)
			}
		}
	})
	
	t.Log("✓ Búsqueda en strings funciona correctamente")
}

// TestStringTransformation - Transformaciones de strings
func TestStringTransformation(t *testing.T) {
	t.Run("Case transformations", func(t *testing.T) {
		original := "Hello, World! 123 ñoño"
		
		upper := strings.ToUpper(original)
		lower := strings.ToLower(original)
		title := strings.Title(original)
		
		expectedUpper := "HELLO, WORLD! 123 ÑOÑO"
		expectedLower := "hello, world! 123 ñoño"
		
		if upper != expectedUpper {
			t.Errorf("ToUpper: expected '%s', got '%s'", expectedUpper, upper)
		}
		
		if lower != expectedLower {
			t.Errorf("ToLower: expected '%s', got '%s'", expectedLower, lower)
		}
		
		t.Logf("Original: '%s'", original)
		t.Logf("Upper: '%s'", upper)
		t.Logf("Lower: '%s'", lower)
		t.Logf("Title: '%s'", title)
	})
	
	t.Run("Trimming", func(t *testing.T) {
		testCases := []struct {
			input    string
			function string
			expected string
		}{
			{"  hello  ", "TrimSpace", "hello"},
			{"!!!hello!!!", "Trim('!')", "hello"},
			{"xyzabcxyz", "Trim('xyz')", "abc"},
			{"hello world", "TrimPrefix('hello ')", "world"},
			{"file.txt", "TrimSuffix('.txt')", "file"},
		}
		
		for _, tc := range testCases {
			var result string
			
			switch tc.function {
			case "TrimSpace":
				result = strings.TrimSpace(tc.input)
			case "Trim('!')":
				result = strings.Trim(tc.input, "!")
			case "Trim('xyz')":
				result = strings.Trim(tc.input, "xyz")
			case "TrimPrefix('hello ')":
				result = strings.TrimPrefix(tc.input, "hello ")
			case "TrimSuffix('.txt')":
				result = strings.TrimSuffix(tc.input, ".txt")
			}
			
			if result != tc.expected {
				t.Errorf("%s('%s'): expected '%s', got '%s'", 
					tc.function, tc.input, tc.expected, result)
			}
		}
	})
	
	t.Run("Replacement", func(t *testing.T) {
		text := "The fox jumps. The fox runs. The fox sleeps."
		
		// Replace all
		replaced := strings.ReplaceAll(text, "fox", "cat")
		expectedReplaced := "The cat jumps. The cat runs. The cat sleeps."
		
		if replaced != expectedReplaced {
			t.Errorf("ReplaceAll failed: expected '%s', got '%s'", 
				expectedReplaced, replaced)
		}
		
		// Replace limited
		replacedLimited := strings.Replace(text, "fox", "dog", 2)
		expectedLimited := "The dog jumps. The dog runs. The fox sleeps."
		
		if replacedLimited != expectedLimited {
			t.Errorf("Replace(n=2) failed: expected '%s', got '%s'", 
				expectedLimited, replacedLimited)
		}
		
		t.Logf("Original: %s", text)
		t.Logf("Replace all 'fox'->'cat': %s", replaced)
		t.Logf("Replace 2 'fox'->'dog': %s", replacedLimited)
	})
	
	t.Run("Custom transformations", func(t *testing.T) {
		text := "hello world 123"
		
		// Map function para transformar caracteres
		result := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) {
				return unicode.ToUpper(r)
			}
			if unicode.IsDigit(r) {
				return '*'
			}
			return r
		}, text)
		
		expected := "HELLO WORLD ***"
		if result != expected {
			t.Errorf("Custom transformation: expected '%s', got '%s'", expected, result)
		}
		
		// Transformación a nivel de runa
		runes := []rune(text)
		for i, r := range runes {
			if r == 'o' {
				runes[i] = '0'
			}
		}
		
		transformed := string(runes)
		expectedTransformed := "hell0 w0rld 123"
		
		if transformed != expectedTransformed {
			t.Errorf("Rune transformation: expected '%s', got '%s'", 
				expectedTransformed, transformed)
		}
		
		t.Logf("Map transformation: '%s' -> '%s'", text, result)
		t.Logf("Rune transformation: '%s' -> '%s'", text, transformed)
	})
	
	t.Log("✓ Transformaciones de strings funcionan correctamente")
}