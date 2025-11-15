package main

import (
	"regexp"
	"testing"
)

// TestBasicRegularExpressions - Expresiones regulares básicas
func TestBasicRegularExpressions(t *testing.T) {
	// Test 1: Compilar expresión regular simple
	pattern := `hello`
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("Error compiling regex: %v", err)
	}

	// Test match simple
	testString := "hello world"
	if !re.MatchString(testString) {
		t.Errorf("Pattern '%s' should match string '%s'", pattern, testString)
	}

	// Test no match
	noMatchString := "goodbye world"
	if re.MatchString(noMatchString) {
		t.Errorf("Pattern '%s' should not match string '%s'", pattern, noMatchString)
	}

	// Test case sensitive
	caseString := "Hello world"
	if re.MatchString(caseString) {
		t.Errorf("Pattern '%s' should not match string '%s' (case sensitive)", pattern, caseString)
	}

	// Test case insensitive
	caseInsensitive := `(?i)hello`
	reInsensitive, err := regexp.Compile(caseInsensitive)
	if err != nil {
		t.Errorf("Error compiling case insensitive regex: %v", err)
	}

	if !reInsensitive.MatchString(caseString) {
		t.Errorf("Case insensitive pattern should match '%s'", caseString)
	}

	t.Logf("Basic pattern: %s", pattern)
	t.Logf("Test string: %s", testString)
	t.Logf("No match string: %s", noMatchString)
	t.Logf("Case insensitive match: %s with %s", caseInsensitive, caseString)
	t.Log("✓ Expresiones regulares básicas funcionan correctamente")
}

// TestRegexMetacharacters - Metacaracteres en regex
func TestRegexMetacharacters(t *testing.T) {
	testCases := []struct {
		pattern     string
		testString  string
		shouldMatch bool
		description string
	}{
		{`\.`, "hello.", true, "Literal dot"},
		{`\.`, "hello!", false, "Literal dot (no match)"},
		{`.`, "hello.", true, "Any character"},
		{`.`, "hello!", true, "Any character (exclamation)"},
		{`^hello`, "hello world", true, "Start of string"},
		{`^hello`, "say hello", false, "Start of string (no match)"},
		{`world$`, "hello world", true, "End of string"},
		{`world$`, "world hello", false, "End of string (no match)"},
		{`[aeiou]`, "hello", true, "Character class (vowels)"},
		{`[aeiou]`, "xyz", false, "Character class (no vowels)"},
		{`[0-9]`, "abc123", true, "Character range (digits)"},
		{`[0-9]`, "abcdef", false, "Character range (no digits)"},
		{`[^0-9]`, "abc123", true, "Negated character class"},
		{`[^0-9]`, "123", false, "Negated character class (only digits)"},
	}

	for _, tc := range testCases {
		re, err := regexp.Compile(tc.pattern)
		if err != nil {
			t.Errorf("Error compiling pattern '%s': %v", tc.pattern, err)
			continue
		}

		result := re.MatchString(tc.testString)
		if result != tc.shouldMatch {
			t.Errorf("%s: pattern '%s' with string '%s' - expected %t, got %t",
				tc.description, tc.pattern, tc.testString, tc.shouldMatch, result)
		}

		t.Logf("%s: '%s' on '%s' = %t", tc.description, tc.pattern, tc.testString, result)
	}

	t.Log("✓ Metacaracteres en regex funcionan correctamente")
}

// TestRegexQuantifiers - Cuantificadores
func TestRegexQuantifiers(t *testing.T) {
	testCases := []struct {
		pattern     string
		testString  string
		shouldMatch bool
		description string
	}{
		{`a*`, "", true, "Zero or more (empty)"},
		{`a*`, "aaa", true, "Zero or more (multiple)"},
		{`a*`, "bbb", true, "Zero or more (none, but matches empty)"},
		{`a+`, "aaa", true, "One or more (multiple)"},
		{`a+`, "", false, "One or more (empty)"},
		{`a+`, "bbb", false, "One or more (none)"},
		{`a?`, "", true, "Zero or one (empty)"},
		{`a?`, "a", true, "Zero or one (one)"},
		{`a?`, "aa", true, "Zero or one (multiple, matches first)"},
		{`a{3}`, "aaa", true, "Exactly 3"},
		{`a{3}`, "aa", false, "Exactly 3 (only 2)"},
		{`a{3}`, "aaaa", true, "Exactly 3 (more than 3, matches first 3)"},
		{`a{2,4}`, "aa", true, "Between 2 and 4 (minimum)"},
		{`a{2,4}`, "aaa", true, "Between 2 and 4 (middle)"},
		{`a{2,4}`, "aaaa", true, "Between 2 and 4 (maximum)"},
		{`a{2,4}`, "a", false, "Between 2 and 4 (too few)"},
		{`a{2,}`, "aa", true, "Two or more (minimum)"},
		{`a{2,}`, "aaaaa", true, "Two or more (many)"},
		{`a{2,}`, "a", false, "Two or more (too few)"},
	}

	for _, tc := range testCases {
		re, err := regexp.Compile(tc.pattern)
		if err != nil {
			t.Errorf("Error compiling pattern '%s': %v", tc.pattern, err)
			continue
		}

		result := re.MatchString(tc.testString)
		if result != tc.shouldMatch {
			t.Errorf("%s: pattern '%s' with string '%s' - expected %t, got %t",
				tc.description, tc.pattern, tc.testString, tc.shouldMatch, result)
		}

		t.Logf("%s: '%s' on '%s' = %t", tc.description, tc.pattern, tc.testString, result)
	}

	t.Log("✓ Cuantificadores funcionan correctamente")
}

// TestRegexGroups - Grupos y captura
func TestRegexGroups(t *testing.T) {
	// Test 1: Grupos simples
	pattern := `(\w+)\s+(\w+)`
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("Error compiling group pattern: %v", err)
	}

	testString := "hello world"
	matches := re.FindStringSubmatch(testString)

	expectedLength := 3 // Full match + 2 groups
	if len(matches) != expectedLength {
		t.Errorf("Expected %d matches, got %d", expectedLength, len(matches))
	}

	if len(matches) >= 3 {
		fullMatch := matches[0]
		group1 := matches[1]
		group2 := matches[2]

		if fullMatch != testString {
			t.Errorf("Full match: expected '%s', got '%s'", testString, fullMatch)
		}

		if group1 != "hello" {
			t.Errorf("Group 1: expected 'hello', got '%s'", group1)
		}

		if group2 != "world" {
			t.Errorf("Group 2: expected 'world', got '%s'", group2)
		}

		t.Logf("Full match: '%s'", fullMatch)
		t.Logf("Group 1: '%s'", group1)
		t.Logf("Group 2: '%s'", group2)
	}

	// Test 2: Grupos nombrados
	namedPattern := `(?P<first>\w+)\s+(?P<second>\w+)`
	namedRe, err := regexp.Compile(namedPattern)
	if err != nil {
		t.Errorf("Error compiling named group pattern: %v", err)
	} else {
		namedMatches := namedRe.FindStringSubmatch(testString)
		if len(namedMatches) >= 3 {
			// Obtener nombres de grupos
			subexpNames := namedRe.SubexpNames()

			for i, name := range subexpNames {
				if i < len(namedMatches) && name != "" {
					t.Logf("Named group '%s': '%s'", name, namedMatches[i])
				}
			}
		}
	}

	// Test 3: Grupos no capturantes
	nonCapturingPattern := `(?:\w+)\s+(\w+)`
	nonCapRe, err := regexp.Compile(nonCapturingPattern)
	if err != nil {
		t.Errorf("Error compiling non-capturing pattern: %v", err)
	} else {
		nonCapMatches := nonCapRe.FindStringSubmatch(testString)
		expectedNonCapLength := 2 // Full match + 1 capturing group
		if len(nonCapMatches) != expectedNonCapLength {
			t.Errorf("Non-capturing: expected %d matches, got %d", expectedNonCapLength, len(nonCapMatches))
		}

		t.Logf("Non-capturing groups: %v", nonCapMatches)
	}

	t.Log("✓ Grupos y captura funcionan correctamente")
}

// TestRegexFindMethods - Métodos de búsqueda
func TestRegexFindMethods(t *testing.T) {
	pattern := `\d+`
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("Error compiling find pattern: %v", err)
	}

	testString := "There are 123 apples and 456 oranges, plus 789 bananas."

	// Test 1: FindString (primera coincidencia)
	firstMatch := re.FindString(testString)
	expectedFirst := "123"
	if firstMatch != expectedFirst {
		t.Errorf("FindString: expected '%s', got '%s'", expectedFirst, firstMatch)
	}

	// Test 2: FindAllString (todas las coincidencias)
	allMatches := re.FindAllString(testString, -1)
	expectedAll := []string{"123", "456", "789"}
	if len(allMatches) != len(expectedAll) {
		t.Errorf("FindAllString: expected %d matches, got %d", len(expectedAll), len(allMatches))
	}

	for i, match := range allMatches {
		if i < len(expectedAll) && match != expectedAll[i] {
			t.Errorf("FindAllString[%d]: expected '%s', got '%s'", i, expectedAll[i], match)
		}
	}

	// Test 3: FindStringIndex (posición de la primera coincidencia)
	firstIndex := re.FindStringIndex(testString)
	if len(firstIndex) != 2 {
		t.Error("FindStringIndex should return start and end positions")
	} else {
		start, end := firstIndex[0], firstIndex[1]
		foundText := testString[start:end]
		if foundText != expectedFirst {
			t.Errorf("FindStringIndex: expected '%s' at positions, got '%s'", expectedFirst, foundText)
		}

		t.Logf("First match '%s' at positions %d:%d", foundText, start, end)
	}

	// Test 4: FindAllStringIndex (posiciones de todas las coincidencias)
	allIndices := re.FindAllStringIndex(testString, -1)
	if len(allIndices) != len(expectedAll) {
		t.Errorf("FindAllStringIndex: expected %d indices, got %d", len(expectedAll), len(allIndices))
	}

	for i, index := range allIndices {
		if len(index) == 2 {
			start, end := index[0], index[1]
			foundText := testString[start:end]
			if i < len(expectedAll) && foundText != expectedAll[i] {
				t.Errorf("FindAllStringIndex[%d]: expected '%s', got '%s'", i, expectedAll[i], foundText)
			}

			t.Logf("Match %d: '%s' at positions %d:%d", i, foundText, start, end)
		}
	}

	// Test 5: Limitar número de coincidencias
	limitedMatches := re.FindAllString(testString, 2)
	expectedLimited := 2
	if len(limitedMatches) != expectedLimited {
		t.Errorf("FindAllString with limit: expected %d matches, got %d", expectedLimited, len(limitedMatches))
	}

	t.Logf("Original text: %s", testString)
	t.Logf("Pattern: %s", pattern)
	t.Logf("First match: %s", firstMatch)
	t.Logf("All matches: %v", allMatches)
	t.Logf("Limited matches (2): %v", limitedMatches)
	t.Log("✓ Métodos de búsqueda funcionan correctamente")
}

// TestRegexReplace - Reemplazos con regex
func TestRegexReplace(t *testing.T) {
	// Test 1: Reemplazo simple
	pattern := `\d+`
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("Error compiling replace pattern: %v", err)
	}

	original := "I have 5 apples and 10 oranges"
	replacement := "X"

	// Reemplazar primera coincidencia
	replacedFirst := re.ReplaceAllString(original, replacement)
	expectedFirst := "I have X apples and X oranges"
	if replacedFirst != expectedFirst {
		t.Errorf("ReplaceAllString: expected '%s', got '%s'", expectedFirst, replacedFirst)
	}

	// Test 2: Reemplazo con función
	replaceFunc := func(match string) string {
		return "[" + match + "]"
	}

	replacedFunc := re.ReplaceAllStringFunc(original, replaceFunc)
	expectedFunc := "I have [5] apples and [10] oranges"
	if replacedFunc != expectedFunc {
		t.Errorf("ReplaceAllStringFunc: expected '%s', got '%s'", expectedFunc, replacedFunc)
	}

	// Test 3: Reemplazo con grupos
	groupPattern := `(\w+)\s+(\d+)`
	groupRe, err := regexp.Compile(groupPattern)
	if err != nil {
		t.Errorf("Error compiling group replace pattern: %v", err)
	} else {
		groupOriginal := "apples 5 oranges 10"
		groupReplacement := "$2 $1" // Intercambiar orden
		groupReplaced := groupRe.ReplaceAllString(groupOriginal, groupReplacement)
		expectedGroup := "5 apples 10 oranges"
		if groupReplaced != expectedGroup {
			t.Errorf("Group replacement: expected '%s', got '%s'", expectedGroup, groupReplaced)
		}

		t.Logf("Group replacement: '%s' -> '%s'", groupOriginal, groupReplaced)
	}

	// Test 4: Reemplazo literal
	literalReplaced := re.ReplaceAllLiteralString(original, "$&")
	expectedLiteral := "I have $& apples and $& oranges"
	if literalReplaced != expectedLiteral {
		t.Errorf("ReplaceAllLiteralString: expected '%s', got '%s'", expectedLiteral, literalReplaced)
	}

	t.Logf("Original: %s", original)
	t.Logf("Simple replacement: %s", replacedFirst)
	t.Logf("Function replacement: %s", replacedFunc)
	t.Logf("Literal replacement: %s", literalReplaced)
	t.Log("✓ Reemplazos con regex funcionan correctamente")
}

// TestRegexSplit - División con regex
func TestRegexSplit(t *testing.T) {
	// Test 1: Split simple
	pattern := `\s+` // Uno o más espacios
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("Error compiling split pattern: %v", err)
	}

	testString := "hello    world   go    programming"
	parts := re.Split(testString, -1)
	expectedParts := []string{"hello", "world", "go", "programming"}

	if len(parts) != len(expectedParts) {
		t.Errorf("Split: expected %d parts, got %d", len(expectedParts), len(parts))
	}

	for i, part := range parts {
		if i < len(expectedParts) && part != expectedParts[i] {
			t.Errorf("Split part %d: expected '%s', got '%s'", i, expectedParts[i], part)
		}
	}

	// Test 2: Split con límite
	limitedParts := re.Split(testString, 2)
	expectedLimited := 2
	if len(limitedParts) != expectedLimited {
		t.Errorf("Split with limit: expected %d parts, got %d", expectedLimited, len(limitedParts))
	}

	// Test 3: Split por delimitadores múltiples
	multiPattern := `[,;:]`
	multiRe, err := regexp.Compile(multiPattern)
	if err != nil {
		t.Errorf("Error compiling multi-delimiter pattern: %v", err)
	} else {
		multiString := "apple,banana;cherry:date"
		multiParts := multiRe.Split(multiString, -1)
		expectedMulti := []string{"apple", "banana", "cherry", "date"}

		if len(multiParts) != len(expectedMulti) {
			t.Errorf("Multi-delimiter split: expected %d parts, got %d", len(expectedMulti), len(multiParts))
		}

		for i, part := range multiParts {
			if i < len(expectedMulti) && part != expectedMulti[i] {
				t.Errorf("Multi-delimiter part %d: expected '%s', got '%s'", i, expectedMulti[i], part)
			}
		}

		t.Logf("Multi-delimiter split: %s -> %v", multiString, multiParts)
	}

	t.Logf("Original: '%s'", testString)
	t.Logf("Split pattern: %s", pattern)
	t.Logf("Parts: %v", parts)
	t.Logf("Limited parts (2): %v", limitedParts)
	t.Log("✓ División con regex funciona correctamente")
}

// TestRegexValidation - Validación con regex
func TestRegexValidation(t *testing.T) {
	// Test cases para validación
	validationTests := []struct {
		name          string
		pattern       string
		validInputs   []string
		invalidInputs []string
	}{
		{
			name:          "Email validation",
			pattern:       `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`,
			validInputs:   []string{"user@example.com", "test.email+tag@domain.co.uk"},
			invalidInputs: []string{"invalid.email", "@domain.com", "user@", "user@domain"},
		},
		{
			name:          "Phone number (US format)",
			pattern:       `^\(\d{3}\) \d{3}-\d{4}$`,
			validInputs:   []string{"(555) 123-4567", "(800) 555-1234"},
			invalidInputs: []string{"555-123-4567", "5551234567", "(55) 123-4567"},
		},
		{
			name:          "IPv4 address",
			pattern:       `^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$`,
			validInputs:   []string{"192.168.1.1", "10.0.0.1", "255.255.255.255"},
			invalidInputs: []string{"256.1.1.1", "192.168.1", "192.168.1.1.1"},
		},
		{
			name:          "Hexadecimal color",
			pattern:       `^#[0-9a-fA-F]{6}$`,
			validInputs:   []string{"#FF0000", "#00ff00", "#123abc"},
			invalidInputs: []string{"FF0000", "#FF00", "#gggggg", "#FF00000"},
		},
	}

	for _, test := range validationTests {
		re, err := regexp.Compile(test.pattern)
		if err != nil {
			t.Errorf("%s: Error compiling pattern: %v", test.name, err)
			continue
		}

		// Test valid inputs
		for _, valid := range test.validInputs {
			if !re.MatchString(valid) {
				t.Errorf("%s: Valid input '%s' should match pattern", test.name, valid)
			} else {
				t.Logf("%s: ✓ Valid input '%s' matched", test.name, valid)
			}
		}

		// Test invalid inputs
		for _, invalid := range test.invalidInputs {
			if re.MatchString(invalid) {
				t.Errorf("%s: Invalid input '%s' should not match pattern", test.name, invalid)
			} else {
				t.Logf("%s: ✓ Invalid input '%s' correctly rejected", test.name, invalid)
			}
		}
	}

	t.Log("✓ Validación con regex funciona correctamente")
}

// TestRegexPerformance - Performance y compilación
func TestRegexPerformance(t *testing.T) {
	// Test 1: Compilación vs MustCompile
	pattern := `\w+@\w+\.\w+`

	// Compilación normal
	re1, err := regexp.Compile(pattern)
	if err != nil {
		t.Errorf("Error in normal compilation: %v", err)
	}

	// MustCompile (panic si falla)
	re2 := regexp.MustCompile(pattern)

	testEmail := "test@example.com"

	// Ambos deberían funcionar igual
	if re1.MatchString(testEmail) != re2.MatchString(testEmail) {
		t.Error("Compile and MustCompile should produce same results")
	}

	// Test 2: Pattern inválido con Compile
	invalidPattern := `[unclosed`
	_, err = regexp.Compile(invalidPattern)
	if err == nil {
		t.Error("Should get error for invalid pattern")
	} else {
		t.Logf("Expected error for invalid pattern: %v", err)
	}

	// Test 3: Reutilización de regex compilado
	emails := []string{
		"user1@domain.com",
		"user2@example.org",
		"user3@test.net",
		"invalid-email",
		"user4@site.co.uk",
	}

	validCount := 0
	for _, email := range emails {
		if re1.MatchString(email) {
			validCount++
			t.Logf("Valid email: %s", email)
		} else {
			t.Logf("Invalid email: %s", email)
		}
	}

	expectedValid := 4
	if validCount != expectedValid {
		t.Errorf("Expected %d valid emails, got %d", expectedValid, validCount)
	}

	t.Logf("Pattern: %s", pattern)
	t.Logf("Test emails: %v", emails)
	t.Logf("Valid emails found: %d/%d", validCount, len(emails))
	t.Log("✓ Performance y compilación funcionan correctamente")
}
