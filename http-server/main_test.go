package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHTTPServer - Servidor HTTP básico
func TestHTTPServer(t *testing.T) {
	// Handler básico
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Hello, %s!", r.URL.Query().Get("name"))
	}

	// Crear servidor de test
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Test petición sin parámetros
	resp, err := http.Get(server.URL)
	if err != nil {
		t.Errorf("Failed to make request: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "Hello") {
		t.Errorf("Response should contain greeting: %s", string(body))
	}
	t.Logf("Response without name: %s", string(body))

	// Test con parámetro name
	resp2, err := http.Get(server.URL + "?name=Go")
	if err != nil {
		t.Errorf("Failed to make request with param: %v", err)
		return
	}
	defer resp2.Body.Close()

	body2, _ := io.ReadAll(resp2.Body)
	expected := "Hello, Go!"
	if string(body2) != expected {
		t.Errorf("Expected '%s', got '%s'", expected, string(body2))
	}
	t.Logf("Response with name: %s", string(body2))

	t.Log("✓ Servidor HTTP básico funciona correctamente")
}

// TestHTTPServerRouting - Servidor con múltiples rutas
func TestHTTPServerRouting(t *testing.T) {
	// Crear mux con múltiples rutas
	mux := http.NewServeMux()

	// Ruta raíz
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "Home page")
	})

	// Ruta /about
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "About page")
	})

	// Ruta /api/status
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":"ok","service":"test"}`)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	// Test rutas
	testCases := []struct {
		path         string
		expectedCode int
		expectedBody string
	}{
		{"/", http.StatusOK, "Home page"},
		{"/about", http.StatusOK, "About page"},
		{"/api/status", http.StatusOK, `{"status":"ok","service":"test"}`},
		{"/nonexistent", http.StatusNotFound, ""}, // 404 por defecto
	}

	for _, tc := range testCases {
		resp, err := http.Get(server.URL + tc.path)
		if err != nil {
			t.Errorf("Failed to request %s: %v", tc.path, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != tc.expectedCode {
			t.Errorf("Path %s: expected status %d, got %d",
				tc.path, tc.expectedCode, resp.StatusCode)
		}

		if tc.expectedCode == http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			if string(body) != tc.expectedBody {
				t.Errorf("Path %s: expected body '%s', got '%s'",
					tc.path, tc.expectedBody, string(body))
			}
		}

		t.Logf("Path %s: %d - %s", tc.path, resp.StatusCode, tc.expectedBody)
	}

	t.Log("✓ Enrutamiento HTTP funciona correctamente")
}

// TestHTTPServerMethods - Servidor con diferentes métodos HTTP
func TestHTTPServerMethods(t *testing.T) {
	mux := http.NewServeMux()

	// Handler que responde según el método
	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "GET response")
		case http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, "POST received: %s", string(body))
		case http.MethodPut:
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "PUT response")
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprint(w, "Method not allowed")
		}
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := &http.Client{}

	// Test GET
	getResp, err := client.Get(server.URL + "/data")
	if err != nil {
		t.Fatalf("GET request failed: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Errorf("GET: expected 200, got %d", getResp.StatusCode)
	}
	getBody, _ := io.ReadAll(getResp.Body)
	t.Logf("GET response: %s", string(getBody))

	// Test POST
	postReq, _ := http.NewRequest("POST", server.URL+"/data", strings.NewReader("test data"))
	postResp, err := client.Do(postReq)
	if err != nil {
		t.Fatalf("POST request failed: %v", err)
	}
	defer postResp.Body.Close()
	if postResp.StatusCode != http.StatusCreated {
		t.Errorf("POST: expected 201, got %d", postResp.StatusCode)
	}
	postBody, _ := io.ReadAll(postResp.Body)
	t.Logf("POST response: %s", string(postBody))

	// Test DELETE
	delReq, _ := http.NewRequest("DELETE", server.URL+"/data", nil)
	delResp, err := client.Do(delReq)
	if err != nil {
		t.Fatalf("DELETE request failed: %v", err)
	}
	defer delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Errorf("DELETE: expected 204, got %d", delResp.StatusCode)
	}
	t.Logf("DELETE status: %d", delResp.StatusCode)

	// Test método no permitido
	patchReq, _ := http.NewRequest("PATCH", server.URL+"/data", nil)
	patchResp, err := client.Do(patchReq)
	if err != nil {
		t.Fatalf("PATCH request failed: %v", err)
	}
	defer patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("PATCH: expected 405, got %d", patchResp.StatusCode)
	}
	t.Logf("PATCH status: %d", patchResp.StatusCode)

	t.Log("✓ Métodos HTTP funcionan correctamente")
}

// TestHTTPServerMiddleware - Servidor con middleware
func TestHTTPServerMiddleware(t *testing.T) {
	// Middleware de logging
	loggingMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Agregar header de logging
			w.Header().Set("X-Logged", "true")
			next.ServeHTTP(w, r)
		})
	}

	// Middleware de autenticación simple
	authMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth != "Bearer valid-token" {
				w.WriteHeader(http.StatusUnauthorized)
				fmt.Fprint(w, "Unauthorized")
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	// Handler principal
	mainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "Protected content")
	})

	// Aplicar middlewares
	handler := loggingMiddleware(authMiddleware(mainHandler))
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Test sin autenticación
	req1, _ := http.NewRequest("GET", server.URL, nil)
	resp1, err := client.Do(req1)
	if err != nil {
		t.Fatalf("Request without auth failed: %v", err)
	}
	defer resp1.Body.Close()

	if resp1.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", resp1.StatusCode)
	}

	// Verificar que el middleware de logging se ejecutó
	if resp1.Header.Get("X-Logged") != "true" {
		t.Error("Logging middleware not executed")
	}
	t.Logf("Unauthorized request: %d", resp1.StatusCode)

	// Test con autenticación válida
	req2, _ := http.NewRequest("GET", server.URL, nil)
	req2.Header.Set("Authorization", "Bearer valid-token")
	resp2, err := client.Do(req2)
	if err != nil {
		t.Fatalf("Request with auth failed: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		t.Errorf("Expected 200, got %d", resp2.StatusCode)
	}

	body2, _ := io.ReadAll(resp2.Body)
	if string(body2) != "Protected content" {
		t.Errorf("Expected 'Protected content', got '%s'", string(body2))
	}
	t.Logf("Authorized request: %s", string(body2))

	t.Log("✓ Middleware HTTP funciona correctamente")
}

// TestHTTPServerHeaders - Manejo de headers
func TestHTTPServerHeaders(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		// Leer headers de la petición
		userAgent := r.Header.Get("User-Agent")
		acceptLang := r.Header.Get("Accept-Language")

		// Establecer headers de respuesta
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Server", "Go-Test-Server")
		w.Header().Set("X-Request-ID", "12345")

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"user_agent":"%s","accept_language":"%s"}`, userAgent, acceptLang)
	}

	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Petición con headers customizados
	req, _ := http.NewRequest("GET", server.URL, nil)
	req.Header.Set("User-Agent", "Go-Test/1.0")
	req.Header.Set("Accept-Language", "en-US,es;q=0.8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Errorf("Request failed: %v", err)
		return
	}
	defer resp.Body.Close()

	// Verificar headers de respuesta
	if resp.Header.Get("X-Server") != "Go-Test-Server" {
		t.Error("Custom header X-Server not found")
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		t.Error("Content-Type header incorrect")
	}

	// Verificar body
	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)

	if !strings.Contains(bodyStr, "Go-Test/1.0") {
		t.Error("User-Agent not reflected in response")
	}

	if !strings.Contains(bodyStr, "en-US") {
		t.Error("Accept-Language not reflected in response")
	}

	t.Logf("Response headers: %v", resp.Header)
	t.Logf("Response body: %s", bodyStr)

	t.Log("✓ Manejo de headers HTTP funciona correctamente")
}
