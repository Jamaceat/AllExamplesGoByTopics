package main

import (
	"strconv"
	"testing"
)

// TestParseInt - Parsear enteros
func TestParseInt(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
		hasError bool
	}{
		{"123", 123, false},
		{"-456", -456, false},
		{"0", 0, false},
		{"9223372036854775807", 9223372036854775807, false}, // max int64
		{"-9223372036854775808", -9223372036854775808, false}, // min int64
		{"abc", 0, true},
		{"", 0, true},
		{"123abc", 0, true},
		{"12.34", 0, true},
	}
	
	for _, test := range tests {
		result, err := strconv.ParseInt(test.input, 10, 64)
		
		if test.hasError {
			if err == nil {
				t.Errorf("ParseInt(%q) should have error but got none", test.input)
			} else {
				t.Logf("Expected error for %q: %v", test.input, err)
			}
		} else {
			if err != nil {
				t.Errorf("ParseInt(%q) unexpected error: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("ParseInt(%q) = %d; want %d", test.input, result, test.expected)
			} else {
				t.Logf("ParseInt(%q) = %d ✓", test.input, result)
			}
		}
	}
	
	t.Log("✓ ParseInt funciona correctamente")
}

// TestParseFloat - Parsear números de punto flotante
func TestParseFloat(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
		hasError bool
	}{
		{"3.14159", 3.14159, false},
		{"-2.5", -2.5, false},
		{"0.0", 0.0, false},
		{"123", 123.0, false},
		{"-456", -456.0, false},
		{"1.23e10", 1.23e10, false},
		{"1.23E-5", 1.23e-5, false},
		{"abc", 0, true},
		{"", 0, true},
		{"12.34.56", 0, true},
	}
	
	for _, test := range tests {
		result, err := strconv.ParseFloat(test.input, 64)
		
		if test.hasError {
			if err == nil {
				t.Errorf("ParseFloat(%q) should have error but got none", test.input)
			} else {
				t.Logf("Expected error for %q: %v", test.input, err)
			}
		} else {
			if err != nil {
				t.Errorf("ParseFloat(%q) unexpected error: %v", test.input, err)
			} else {
				// Para floats, verificar con tolerancia pequeña
				diff := result - test.expected
				if diff < 0 {
					diff = -diff
				}
				if diff > 1e-10 {
					t.Errorf("ParseFloat(%q) = %g; want %g", test.input, result, test.expected)
				} else {
					t.Logf("ParseFloat(%q) = %g ✓", test.input, result)
				}
			}
		}
	}
	
	t.Log("✓ ParseFloat funciona correctamente")
}

// TestParseBool - Parsear booleanos
func TestParseBool(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
		hasError bool
	}{
		{"true", true, false},
		{"false", false, false},
		{"TRUE", true, false},
		{"FALSE", false, false},
		{"True", true, false},
		{"False", false, false},
		{"1", true, false},
		{"0", false, false},
		{"t", true, false},
		{"f", false, false},
		{"T", true, false},
		{"F", false, false},
		{"yes", false, true}, // no es válido
		{"no", false, true},  // no es válido
		{"", false, true},
		{"maybe", false, true},
	}
	
	for _, test := range tests {
		result, err := strconv.ParseBool(test.input)
		
		if test.hasError {
			if err == nil {
				t.Errorf("ParseBool(%q) should have error but got none", test.input)
			} else {
				t.Logf("Expected error for %q: %v", test.input, err)
			}
		} else {
			if err != nil {
				t.Errorf("ParseBool(%q) unexpected error: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("ParseBool(%q) = %t; want %t", test.input, result, test.expected)
			} else {
				t.Logf("ParseBool(%q) = %t ✓", test.input, result)
			}
		}
	}
	
	t.Log("✓ ParseBool funciona correctamente")
}

// TestAtoi - Conversión simple string a int
func TestAtoi(t *testing.T) {
	tests := []struct {
		input    string
		expected int
		hasError bool
	}{
		{"123", 123, false},
		{"-456", -456, false},
		{"0", 0, false},
		{"2147483647", 2147483647, false}, // max int32
		{"-2147483648", -2147483648, false}, // min int32
		{"abc", 0, true},
		{"", 0, true},
		{"123abc", 0, true},
		{"12.34", 0, true},
	}
	
	for _, test := range tests {
		result, err := strconv.Atoi(test.input)
		
		if test.hasError {
			if err == nil {
				t.Errorf("Atoi(%q) should have error but got none", test.input)
			} else {
				t.Logf("Expected error for %q: %v", test.input, err)
			}
		} else {
			if err != nil {
				t.Errorf("Atoi(%q) unexpected error: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("Atoi(%q) = %d; want %d", test.input, result, test.expected)
			} else {
				t.Logf("Atoi(%q) = %d ✓", test.input, result)
			}
		}
	}
	
	t.Log("✓ Atoi funciona correctamente")
}

// TestFormatInt - Formatear enteros a string
func TestFormatInt(t *testing.T) {
	tests := []struct {
		value    int64
		base     int
		expected string
	}{
		{123, 10, "123"},
		{-456, 10, "-456"},
		{255, 16, "ff"},
		{255, 2, "11111111"},
		{8, 8, "10"},
		{0, 10, "0"},
		{15, 16, "f"},
		{1000, 36, "rs"}, // base 36 usa letras hasta 'z'
	}
	
	for _, test := range tests {
		result := strconv.FormatInt(test.value, test.base)
		if result != test.expected {
			t.Errorf("FormatInt(%d, %d) = %q; want %q", test.value, test.base, result, test.expected)
		} else {
			t.Logf("FormatInt(%d, base %d) = %q ✓", test.value, test.base, result)
		}
	}
	
	t.Log("✓ FormatInt funciona correctamente")
}

// TestFormatFloat - Formatear floats a string
func TestFormatFloat(t *testing.T) {
	tests := []struct {
		value     float64
		format    byte
		precision int
		expected  string
	}{
		{3.14159, 'f', 2, "3.14"},
		{3.14159, 'f', 4, "3.1416"},
		{1234.5, 'e', 2, "1.23e+03"},
		{1234.5, 'E', 2, "1.23E+03"},
		{123.456, 'g', 4, "123.5"},
		{0.000123, 'g', 3, "0.000123"},
		{123456789.0, 'g', -1, "1.23456789e+08"},
	}
	
	for _, test := range tests {
		result := strconv.FormatFloat(test.value, test.format, test.precision, 64)
		if result != test.expected {
			t.Errorf("FormatFloat(%g, %c, %d) = %q; want %q", test.value, test.format, test.precision, result, test.expected)
		} else {
			t.Logf("FormatFloat(%g, %c, %d) = %q ✓", test.value, test.format, test.precision, result)
		}
	}
	
	t.Log("✓ FormatFloat funciona correctamente")
}

// TestFormatBool - Formatear booleanos a string
func TestFormatBool(t *testing.T) {
	tests := []struct {
		value    bool
		expected string
	}{
		{true, "true"},
		{false, "false"},
	}
	
	for _, test := range tests {
		result := strconv.FormatBool(test.value)
		if result != test.expected {
			t.Errorf("FormatBool(%t) = %q; want %q", test.value, result, test.expected)
		} else {
			t.Logf("FormatBool(%t) = %q ✓", test.value, result)
		}
	}
	
	t.Log("✓ FormatBool funciona correctamente")
}

// TestItoa - Conversión simple int a string
func TestItoa(t *testing.T) {
	tests := []struct {
		value    int
		expected string
	}{
		{123, "123"},
		{-456, "-456"},
		{0, "0"},
		{2147483647, "2147483647"},
		{-2147483648, "-2147483648"},
	}
	
	for _, test := range tests {
		result := strconv.Itoa(test.value)
		if result != test.expected {
			t.Errorf("Itoa(%d) = %q; want %q", test.value, result, test.expected)
		} else {
			t.Logf("Itoa(%d) = %q ✓", test.value, result)
		}
	}
	
	t.Log("✓ Itoa funciona correctamente")
}

// TestParseWithDifferentBases - Parsing con diferentes bases
func TestParseWithDifferentBases(t *testing.T) {
	tests := []struct {
		input    string
		base     int
		expected int64
		hasError bool
	}{
		{"1010", 2, 10, false},    // binario
		{"377", 8, 255, false},    // octal
		{"ff", 16, 255, false},    // hexadecimal
		{"FF", 16, 255, false},    // hex mayúsculas
		{"zz", 36, 1295, false},   // base 36
		{"123", 4, 27, false},     // base 4: 1*16 + 2*4 + 3*1
		{"789", 8, 0, true},       // inválido para base 8
		{"gg", 16, 0, true},       // inválido para base 16
	}
	
	for _, test := range tests {
		result, err := strconv.ParseInt(test.input, test.base, 64)
		
		if test.hasError {
			if err == nil {
				t.Errorf("ParseInt(%q, base %d) should have error but got none", test.input, test.base)
			} else {
				t.Logf("Expected error for %q base %d: %v", test.input, test.base, err)
			}
		} else {
			if err != nil {
				t.Errorf("ParseInt(%q, base %d) unexpected error: %v", test.input, test.base, err)
			} else if result != test.expected {
				t.Errorf("ParseInt(%q, base %d) = %d; want %d", test.input, test.base, result, test.expected)
			} else {
				t.Logf("ParseInt(%q, base %d) = %d ✓", test.input, test.base, result)
			}
		}
	}
	
	t.Log("✓ Parsing con diferentes bases funciona correctamente")
}

// TestQuote - Quoting/Unquoting strings
func TestQuote(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", `"hello"`},
		{"hello\nworld", `"hello\nworld"`},
		{"tab\there", `"tab\there"`},
		{`"quoted"`, `"\"quoted\""`},
		{"", `""`},
		{"hello'world", `"hello'world"`},
	}
	
	for _, test := range tests {
		result := strconv.Quote(test.input)
		if result != test.expected {
			t.Errorf("Quote(%q) = %q; want %q", test.input, result, test.expected)
		} else {
			t.Logf("Quote(%q) = %q ✓", test.input, result)
		}
		
		// Test unquote
		unquoted, err := strconv.Unquote(result)
		if err != nil {
			t.Errorf("Unquote(%q) error: %v", result, err)
		} else if unquoted != test.input {
			t.Errorf("Unquote(%q) = %q; want %q", result, unquoted, test.input)
		} else {
			t.Logf("Unquote(%q) = %q ✓", result, unquoted)
		}
	}
	
	t.Log("✓ Quote/Unquote funciona correctamente")
}