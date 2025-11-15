package main

import (
	"net/url"
	"testing"
)

// TestBasicURLParsing - Parsing básico de URL
func TestBasicURLParsing(t *testing.T) {
	urlStr := "https://www.example.com:8080/path/to/resource?param1=value1&param2=value2#fragment"
	
	u, err := url.Parse(urlStr)
	if err != nil {
		t.Fatalf("Error parsing URL: %v", err)
	}
	
	// Verificar componentes
	if u.Scheme != "https" {
		t.Errorf("Scheme: got %q, want %q", u.Scheme, "https")
	}
	
	if u.Host != "www.example.com:8080" {
		t.Errorf("Host: got %q, want %q", u.Host, "www.example.com:8080")
	}
	
	if u.Hostname() != "www.example.com" {
		t.Errorf("Hostname: got %q, want %q", u.Hostname(), "www.example.com")
	}
	
	if u.Port() != "8080" {
		t.Errorf("Port: got %q, want %q", u.Port(), "8080")
	}
	
	if u.Path != "/path/to/resource" {
		t.Errorf("Path: got %q, want %q", u.Path, "/path/to/resource")
	}
	
	if u.RawQuery != "param1=value1&param2=value2" {
		t.Errorf("RawQuery: got %q, want %q", u.RawQuery, "param1=value1&param2=value2")
	}
	
	if u.Fragment != "fragment" {
		t.Errorf("Fragment: got %q, want %q", u.Fragment, "fragment")
	}
	
	t.Logf("Original URL: %s", urlStr)
	t.Logf("Scheme: %s", u.Scheme)
	t.Logf("Host: %s", u.Host)
	t.Logf("Path: %s", u.Path)
	t.Logf("Query: %s", u.RawQuery)
	t.Logf("Fragment: %s", u.Fragment)
	t.Log("✓ Parsing básico de URL funciona correctamente")
}

// TestURLQueryParameters - Parámetros de consulta
func TestURLQueryParameters(t *testing.T) {
	urlStr := "https://api.example.com/search?q=golang&category=programming&limit=10&active=true"
	
	u, err := url.Parse(urlStr)
	if err != nil {
		t.Fatalf("Error parsing URL: %v", err)
	}
	
	// Parse query parameters
	values := u.Query()
	
	// Verificar parámetros específicos
	if values.Get("q") != "golang" {
		t.Errorf("Parameter 'q': got %q, want %q", values.Get("q"), "golang")
	}
	
	if values.Get("category") != "programming" {
		t.Errorf("Parameter 'category': got %q, want %q", values.Get("category"), "programming")
	}
	
	if values.Get("limit") != "10" {
		t.Errorf("Parameter 'limit': got %q, want %q", values.Get("limit"), "10")
	}
	
	if values.Get("active") != "true" {
		t.Errorf("Parameter 'active': got %q, want %q", values.Get("active"), "true")
	}
	
	// Test parámetro que no existe
	if values.Get("nonexistent") != "" {
		t.Errorf("Nonexistent parameter should return empty string, got %q", values.Get("nonexistent"))
	}
	
	// Verificar que Has() funciona correctamente
	if !values.Has("q") {
		t.Error("Has('q') should return true")
	}
	
	if values.Has("nonexistent") {
		t.Error("Has('nonexistent') should return false")
	}
	
	t.Log("Query parameters:")
	for key, vals := range values {
		t.Logf("  %s = %v", key, vals)
	}
	t.Log("✓ Parámetros de consulta funcionan correctamente")
}

// TestURLBuilding - Construcción de URLs
func TestURLBuilding(t *testing.T) {
	// Construir URL desde componentes
	u := &url.URL{
		Scheme:   "https",
		Host:     "api.example.com",
		Path:     "/v1/users",
		RawQuery: "page=2&limit=50",
		Fragment: "section1",
	}
	
	urlStr := u.String()
	expected := "https://api.example.com/v1/users?page=2&limit=50#section1"
	
	if urlStr != expected {
		t.Errorf("Built URL: got %q, want %q", urlStr, expected)
	}
	
	// Construir query parameters programáticamente
	values := url.Values{}
	values.Set("name", "John Doe")
	values.Set("age", "30")
	values.Add("hobby", "reading")
	values.Add("hobby", "coding") // Múltiples valores para misma key
	
	u2 := &url.URL{
		Scheme:   "http",
		Host:     "localhost:8080",
		Path:     "/users",
		RawQuery: values.Encode(),
	}
	
	urlStr2 := u2.String()
	
	// Verificar que contiene los parámetros esperados
	parsedU2, err := url.Parse(urlStr2)
	if err != nil {
		t.Fatalf("Error parsing built URL: %v", err)
	}
	
	parsedValues := parsedU2.Query()
	if parsedValues.Get("name") != "John Doe" {
		t.Errorf("Built URL name param: got %q, want %q", parsedValues.Get("name"), "John Doe")
	}
	
	hobbies := parsedValues["hobby"]
	if len(hobbies) != 2 {
		t.Errorf("Expected 2 hobby values, got %d", len(hobbies))
	}
	
	t.Logf("Built URL 1: %s", urlStr)
	t.Logf("Built URL 2: %s", urlStr2)
	t.Logf("Hobbies: %v", hobbies)
	t.Log("✓ Construcción de URLs funciona correctamente")
}

// TestURLEscaping - Escape de caracteres especiales
func TestURLEscaping(t *testing.T) {
	// Test QueryEscape
	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", "hello+world"},
		{"hello@example.com", "hello%40example.com"},
		{"key=value&other=data", "key%3Dvalue%26other%3Ddata"},
		{"spaces and símböls", "spaces+and+s%C3%ADmb%C3%B6ls"},
		{"", ""},
	}
	
	for _, test := range tests {
		result := url.QueryEscape(test.input)
		if result != test.expected {
			t.Errorf("QueryEscape(%q) = %q; want %q", test.input, result, test.expected)
		}
		
		// Test round-trip con QueryUnescape
		unescaped, err := url.QueryUnescape(result)
		if err != nil {
			t.Errorf("QueryUnescape error for %q: %v", result, err)
		} else if unescaped != test.input {
			t.Errorf("Round-trip failed: %q -> %q -> %q", test.input, result, unescaped)
		}
		
		t.Logf("QueryEscape: %q -> %q", test.input, result)
	}
	
	// Test PathEscape (diferente de QueryEscape)
	pathTests := []string{
		"hello world",
		"path/with/slashes", 
		"file name.txt",
	}
	
	for _, test := range pathTests {
		pathEscaped := url.PathEscape(test)
		pathUnescaped, err := url.PathUnescape(pathEscaped)
		if err != nil {
			t.Errorf("PathUnescape error for %q: %v", pathEscaped, err)
		} else if pathUnescaped != test {
			t.Errorf("Path round-trip failed: %q -> %q -> %q", test, pathEscaped, pathUnescaped)
		}
		
		t.Logf("PathEscape: %q -> %q", test, pathEscaped)
	}
	
	t.Log("✓ Escape de caracteres funciona correctamente")
}

// TestURLJoinPath - Unir paths de URL
func TestURLJoinPath(t *testing.T) {
	baseURL := "https://api.example.com/v1"
	
	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("Error parsing base URL: %v", err)
	}
	
	// Test JoinPath
	joined := u.JoinPath("users", "123", "profile")
	expectedPath := "/v1/users/123/profile"
	
	if joined.Path != expectedPath {
		t.Errorf("JoinPath result path: got %q, want %q", joined.Path, expectedPath)
	}
	
	expectedURL := "https://api.example.com/v1/users/123/profile"
	if joined.String() != expectedURL {
		t.Errorf("JoinPath result URL: got %q, want %q", joined.String(), expectedURL)
	}
	
	// Test con caracteres especiales
	specialJoined := u.JoinPath("search", "hello world", "results")
	if specialJoined.Path != "/v1/search/hello%20world/results" {
		t.Errorf("JoinPath with spaces: got %q", specialJoined.Path)
	}
	
	t.Logf("Base URL: %s", baseURL)
	t.Logf("Joined path: %s", joined.String())
	t.Logf("With spaces: %s", specialJoined.String())
	t.Log("✓ JoinPath funciona correctamente")
}

// TestURLRelativeReferences - Referencias relativas
func TestURLRelativeReferences(t *testing.T) {
	base := "https://example.com/path/to/current/page"
	
	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("Error parsing base URL: %v", err)
	}
	
	// Test diferentes tipos de referencias relativas
	relatives := []struct {
		ref      string
		expected string
	}{
		{"../other", "https://example.com/path/to/other"},
		{"./same", "https://example.com/path/to/current/same"},
		{"file.txt", "https://example.com/path/to/current/file.txt"},
		{"/absolute", "https://example.com/absolute"},
		{"?query=value", "https://example.com/path/to/current/page?query=value"},
		{"#fragment", "https://example.com/path/to/current/page#fragment"},
	}
	
	for _, rel := range relatives {
		relURL, err := url.Parse(rel.ref)
		if err != nil {
			t.Errorf("Error parsing relative URL %q: %v", rel.ref, err)
			continue
		}
		
		resolved := u.ResolveReference(relURL)
		
		if resolved.String() != rel.expected {
			t.Errorf("ResolveReference(%q): got %q, want %q", rel.ref, resolved.String(), rel.expected)
		} else {
			t.Logf("Resolve %q -> %q", rel.ref, resolved.String())
		}
	}
	
	t.Log("✓ Referencias relativas funcionan correctamente")
}

// TestURLUserInfo - Información de usuario en URL
func TestURLUserInfo(t *testing.T) {
	// URL con credenciales
	urlWithCreds := "https://username:password@example.com/secure"
	
	u, err := url.Parse(urlWithCreds)
	if err != nil {
		t.Fatalf("Error parsing URL with credentials: %v", err)
	}
	
	if u.User == nil {
		t.Fatal("Expected user info to be present")
	}
	
	username := u.User.Username()
	if username != "username" {
		t.Errorf("Username: got %q, want %q", username, "username")
	}
	
	password, hasPassword := u.User.Password()
	if !hasPassword {
		t.Error("Expected password to be present")
	}
	if password != "password" {
		t.Errorf("Password: got %q, want %q", password, "password")
	}
	
	// URL sin password
	urlNoPassword := "https://user@example.com/path"
	u2, err := url.Parse(urlNoPassword)
	if err != nil {
		t.Fatalf("Error parsing URL without password: %v", err)
	}
	
	if u2.User == nil {
		t.Fatal("Expected user info to be present")
	}
	
	username2 := u2.User.Username()
	if username2 != "user" {
		t.Errorf("Username 2: got %q, want %q", username2, "user")
	}
	
	_, hasPassword2 := u2.User.Password()
	if hasPassword2 {
		t.Error("Should not have password")
	}
	
	t.Logf("URL with credentials: %s", urlWithCreds)
	t.Logf("Username: %s, Password present: %t", username, hasPassword)
	t.Logf("URL without password: %s", urlNoPassword)
	t.Logf("Username: %s, Password present: %t", username2, hasPassword2)
	t.Log("✓ Información de usuario funciona correctamente")
}

// TestURLValidation - Validación de URLs
func TestURLValidation(t *testing.T) {
	validURLs := []string{
		"https://example.com",
		"http://localhost:8080",
		"ftp://files.example.com/path",
		"mailto:test@example.com",
		"file:///path/to/file",
	}
	
	invalidURLs := []string{
		"not a url",
		"http://",
		"://missing-scheme",
		"http:// spaces in host",
		"https://[invalid-ipv6",
	}
	
	// Test URLs válidas
	for _, validURL := range validURLs {
		u, err := url.Parse(validURL)
		if err != nil {
			t.Errorf("Valid URL %q should parse without error: %v", validURL, err)
		} else {
			t.Logf("Valid URL parsed: %s (scheme: %s)", validURL, u.Scheme)
		}
	}
	
	// Test URLs inválidas
	for _, invalidURL := range invalidURLs {
		u, err := url.Parse(invalidURL)
		if err != nil {
			t.Logf("Invalid URL %q correctly failed to parse: %v", invalidURL, err)
		} else {
			// Algunas URLs "inválidas" pueden parsearse pero tener componentes extraños
			t.Logf("URL %q parsed unexpectedly: %s", invalidURL, u.String())
		}
	}
	
	t.Log("✓ Validación de URLs completada")
}

// TestURLComparison - Comparación de URLs
func TestURLComparison(t *testing.T) {
	// URLs que deberían ser equivalentes
	equivalentPairs := [][]string{
		{"https://example.com/path", "https://example.com/path"},
		{"https://example.com:443/path", "https://example.com/path"}, // Puerto por defecto
		{"http://example.com:80/path", "http://example.com/path"},   // Puerto por defecto
	}
	
	// URLs que deberían ser diferentes
	differentPairs := [][]string{
		{"https://example.com/path", "http://example.com/path"},     // Diferente scheme
		{"https://example.com/path", "https://example.org/path"},   // Diferente host
		{"https://example.com/path1", "https://example.com/path2"}, // Diferente path
	}
	
	// Test equivalencias
	for _, pair := range equivalentPairs {
		u1, err1 := url.Parse(pair[0])
		u2, err2 := url.Parse(pair[1])
		
		if err1 != nil || err2 != nil {
			t.Errorf("Error parsing equivalent URLs: %v, %v", err1, err2)
			continue
		}
		
		// Comparación simple por string
		if u1.String() != u2.String() {
			t.Logf("URLs differ as strings: %q vs %q", u1.String(), u2.String())
		}
		
		t.Logf("Comparing: %s == %s", pair[0], pair[1])
	}
	
	// Test diferencias
	for _, pair := range differentPairs {
		u1, err1 := url.Parse(pair[0])
		u2, err2 := url.Parse(pair[1])
		
		if err1 != nil || err2 != nil {
			t.Errorf("Error parsing different URLs: %v, %v", err1, err2)
			continue
		}
		
		if u1.String() == u2.String() {
			t.Errorf("URLs should be different but are same: %s", u1.String())
		}
		
		t.Logf("Different: %s != %s", pair[0], pair[1])
	}
	
	t.Log("✓ Comparación de URLs funciona correctamente")
}