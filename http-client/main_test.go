package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Constantes para reutilizar en los tests
const (
	contentTypeHeader = "Content-Type"
	textPlain         = "text/plain"
	applicationJSON   = "application/json"
	statusErrorFormat = "Expected status %d, got %d"
)

// TestHTTPClient - Cliente HTTP básico
func TestHTTPClient(t *testing.T) {

	// Crear servidor de prueba
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(contentTypeHeader, textPlain)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello from test server!"))
	}))
	defer server.Close()

	// Realizar petición GET
	resp, err := http.Get(server.URL)
	if err != nil {
		t.Errorf("Failed to make GET request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Verificar status code
	if resp.StatusCode != http.StatusOK {
		t.Errorf(statusErrorFormat, http.StatusOK, resp.StatusCode)
	}
	t.Logf("Response status: %d %s", resp.StatusCode, resp.Status)

	// Leer body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Failed to read response body: %v", err)
		return
	}

	expectedBody := "Hello from test server!"
	actualBody := string(body)
	if actualBody != expectedBody {
		t.Errorf("Expected body '%s', got '%s'", expectedBody, actualBody)
	}
	t.Logf("Response body: %s", actualBody)

	// Verificar headers
	contentType := resp.Header.Get(contentTypeHeader)
	if contentType != textPlain {
		t.Errorf("Expected Content-Type '%s', got '%s'", textPlain, contentType)
	}

	t.Log("✓ HTTP GET request funciona correctamente")
}

// TestHTTPClientPost - Cliente HTTP con POST
func TestHTTPClientPost(t *testing.T) {
	// Servidor que acepta POST
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Leer body de la petición
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusBadRequest)
			return
		}

		// Echo del contenido recibido
		w.Header().Set(contentTypeHeader, textPlain)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("Received: " + string(body)))
	}))
	defer server.Close()

	// Realizar petición POST
	requestBody := "Hello, server!"
	resp, err := http.Post(server.URL, textPlain, strings.NewReader(requestBody))
	if err != nil {
		t.Errorf("Failed to make POST request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Verificar status
	if resp.StatusCode != http.StatusCreated {
		t.Errorf(statusErrorFormat, http.StatusCreated, resp.StatusCode)
	}

	// Leer respuesta
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Failed to read response body: %v", err)
		return
	}

	expectedResponse := "Received: " + requestBody
	actualResponse := string(responseBody)
	if actualResponse != expectedResponse {
		t.Errorf("Expected response '%s', got '%s'", expectedResponse, actualResponse)
	}
	t.Logf("POST response: %s", actualResponse)

	t.Log("✓ HTTP POST request funciona correctamente")
}

// TestHTTPClientWithHeaders - Cliente con headers customizados
func TestHTTPClientWithHeaders(t *testing.T) {
	// Servidor que verifica headers
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verificar header customizado
		customHeader := r.Header.Get("X-Custom-Header")
		userAgent := r.Header.Get("User-Agent")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := `{"custom_header":"` + customHeader + `","user_agent":"` + userAgent + `"}`
		w.Write([]byte(response))
	}))
	defer server.Close()

	// Crear petición con headers
	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Errorf("Failed to create request: %v", err)
		return
	}

	// Agregar headers customizados
	req.Header.Set("X-Custom-Header", "MyCustomValue")
	req.Header.Set("User-Agent", "Go-Test-Client/1.0")

	// Realizar petición
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Errorf("Failed to make request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Verificar respuesta
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Failed to read response: %v", err)
		return
	}

	responseStr := string(body)
	t.Logf("Response with custom headers: %s", responseStr)

	// Verificar que los headers fueron enviados
	if !strings.Contains(responseStr, "MyCustomValue") {
		t.Error("Custom header not found in response")
	}
	if !strings.Contains(responseStr, "Go-Test-Client") {
		t.Error("User-Agent header not found in response")
	}

	t.Log("✓ HTTP request con headers customizados funciona correctamente")
}

// TestHTTPClientWithTimeout - Cliente con timeout
func TestHTTPClientWithTimeout(t *testing.T) {
	// Servidor que demora en responder
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond) // Demora 200ms
		w.Write([]byte("Slow response"))
	}))
	defer slowServer.Close()

	// Cliente con timeout corto
	client := &http.Client{
		Timeout: 100 * time.Millisecond, // Timeout de 100ms
	}

	// Esta petición debería fallar por timeout
	_, err := client.Get(slowServer.URL)
	if err == nil {
		t.Error("Request should have timed out")
	}
	t.Logf("Expected timeout error: %v", err)

	// Cliente con timeout más largo
	client2 := &http.Client{
		Timeout: 300 * time.Millisecond, // Timeout de 300ms
	}

	// Esta petición debería succeeder
	resp, err := client2.Get(slowServer.URL)
	if err != nil {
		t.Errorf("Request with longer timeout failed: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	t.Log("✓ HTTP timeout funciona correctamente")
}

// TestHTTPClientWithJSON - Cliente enviando JSON
func TestHTTPClientWithJSON(t *testing.T) {
	// Servidor que acepta JSON
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verificar Content-Type
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" {
			http.Error(w, "Expected JSON content type", http.StatusBadRequest)
			return
		}

		// Leer JSON body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusBadRequest)
			return
		}

		// Responder con JSON
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"received":` + string(body) + `,"status":"ok"}`))
	}))
	defer server.Close()

	// Preparar JSON data
	jsonData := `{"name":"Go","version":"1.21","type":"language"}`

	// Crear petición POST con JSON
	req, err := http.NewRequest("POST", server.URL, bytes.NewBuffer([]byte(jsonData)))
	if err != nil {
		t.Errorf("Failed to create request: %v", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	// Enviar petición
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Errorf("Failed to send JSON request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Verificar respuesta
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Failed to read JSON response: %v", err)
		return
	}

	responseStr := string(responseBody)
	t.Logf("JSON response: %s", responseStr)

	// Verificar que contiene datos esperados
	if !strings.Contains(responseStr, "Go") {
		t.Error("Response should contain sent JSON data")
	}
	if !strings.Contains(responseStr, `"status":"ok"`) {
		t.Error("Response should contain success status")
	}

	t.Log("✓ HTTP request con JSON funciona correctamente")
}

// TestHTTPClientErrorHandling - Manejo de errores
func TestHTTPClientErrorHandling(t *testing.T) {
	// Test 404 Not Found
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/notfound" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/error" {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	// Test 404
	resp404, err := http.Get(server.URL + "/notfound")
	if err != nil {
		t.Errorf("Request failed: %v", err)
		return
	}
	defer resp404.Body.Close()

	if resp404.StatusCode != http.StatusNotFound {
		t.Errorf("Expected 404, got %d", resp404.StatusCode)
	}
	t.Logf("404 response status: %d", resp404.StatusCode)

	// Test 500
	resp500, err := http.Get(server.URL + "/error")
	if err != nil {
		t.Errorf("Request failed: %v", err)
		return
	}
	defer resp500.Body.Close()

	if resp500.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected 500, got %d", resp500.StatusCode)
	}
	t.Logf("500 response status: %d", resp500.StatusCode)

	// Test URL inválida
	_, errInvalid := http.Get("http://invalid-url-that-does-not-exist.local")
	if errInvalid == nil {
		t.Error("Request to invalid URL should fail")
	}
	t.Logf("Expected error for invalid URL: %v", errInvalid)

	t.Log("✓ Manejo de errores HTTP funciona correctamente")
}
