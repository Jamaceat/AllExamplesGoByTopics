package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

// Person struct para tests JSON
type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email,omitempty"`
}

// Address struct anidado
type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	Country string `json:"country"`
}

// Employee struct con campos anidados
type Employee struct {
	ID      int     `json:"id"`
	Person  Person  `json:"person"`
	Address Address `json:"address"`
	Salary  float64 `json:"salary"`
}

// TestJSONBasic - JSON básico
func TestJSONBasic(t *testing.T) {
	// Struct a JSON (Marshal)
	person := Person{
		Name:  "Alice",
		Age:   30,
		Email: "alice@example.com",
	}

	jsonData, err := json.Marshal(person)
	if err != nil {
		t.Errorf("Failed to marshal JSON: %v", err)
		return
	}

	t.Logf("JSON marshaled: %s", string(jsonData))

	// Verificar que contiene los campos esperados
	jsonStr := string(jsonData)
	if !contains(jsonStr, "Alice") || !contains(jsonStr, "30") {
		t.Errorf("JSON doesn't contain expected data: %s", jsonStr)
	}

	// JSON a struct (Unmarshal)
	var decodedPerson Person
	err = json.Unmarshal(jsonData, &decodedPerson)
	if err != nil {
		t.Errorf("Failed to unmarshal JSON: %v", err)
		return
	}

	// Verificar que los datos son correctos
	if decodedPerson.Name != person.Name {
		t.Errorf("Name mismatch: expected %s, got %s", person.Name, decodedPerson.Name)
	}
	if decodedPerson.Age != person.Age {
		t.Errorf("Age mismatch: expected %d, got %d", person.Age, decodedPerson.Age)
	}
	if decodedPerson.Email != person.Email {
		t.Errorf("Email mismatch: expected %s, got %s", person.Email, decodedPerson.Email)
	}

	t.Logf("Decoded person: %+v", decodedPerson)
	t.Log("✓ JSON básico funciona correctamente")
}

// TestJSONTags - Tags JSON
func TestJSONTags(t *testing.T) {
	// Test omitempty - campo vacío se omite
	personWithoutEmail := Person{
		Name: "Bob",
		Age:  25,
		// Email omitido
	}

	jsonData, err := json.Marshal(personWithoutEmail)
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
		return
	}

	jsonStr := string(jsonData)
	t.Logf("JSON without email: %s", jsonStr)

	// Verificar que email no está presente debido a omitempty
	if contains(jsonStr, "email") {
		t.Error("Email field should be omitted when empty")
	}

	// Test con email vacío (string vacío)
	personWithEmptyEmail := Person{
		Name:  "Charlie",
		Age:   35,
		Email: "", // String vacío
	}

	jsonData2, err := json.Marshal(personWithEmptyEmail)
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
		return
	}

	jsonStr2 := string(jsonData2)
	t.Logf("JSON with empty email: %s", jsonStr2)

	// Email vacío también se omite con omitempty
	if contains(jsonStr2, "email") {
		t.Error("Empty email field should be omitted")
	}

	t.Log("✓ Tags JSON funcionan correctamente")
}

// TestJSONNested - JSON con structs anidados
func TestJSONNested(t *testing.T) {
	const cityName = "New York"

	employee := Employee{
		ID: 1001,
		Person: Person{
			Name:  "Diana",
			Age:   28,
			Email: "diana@company.com",
		},
		Address: Address{
			Street:  "123 Main St",
			City:    cityName,
			Country: "USA",
		},
		Salary: 75000.50,
	}

	// Marshal struct anidado
	jsonData, err := json.Marshal(employee)
	if err != nil {
		t.Errorf("Failed to marshal nested struct: %v", err)
		return
	}

	jsonStr := string(jsonData)
	t.Logf("Nested JSON: %s", jsonStr)

	// Verificar campos anidados
	if !contains(jsonStr, "Diana") || !contains(jsonStr, cityName) {
		t.Error("Nested fields not found in JSON")
	}

	// Unmarshal de vuelta
	var decodedEmployee Employee
	err = json.Unmarshal(jsonData, &decodedEmployee)
	if err != nil {
		t.Errorf("Failed to unmarshal nested JSON: %v", err)
		return
	}

	// Verificar datos anidados
	if decodedEmployee.Person.Name != "Diana" {
		t.Error("Nested person name not correctly decoded")
	}
	if decodedEmployee.Address.City != cityName {
		t.Error("Nested address city not correctly decoded")
	}
	if decodedEmployee.Salary != 75000.50 {
		t.Errorf("Salary not correctly decoded: expected 75000.50, got %f", decodedEmployee.Salary)
	}

	t.Logf("Decoded employee: %+v", decodedEmployee)
	t.Log("✓ JSON anidado funciona correctamente")
}

// TestJSONArrays - JSON con arrays y slices
func TestJSONArrays(t *testing.T) {
	// Array de personas
	people := []Person{
		{Name: "Alice", Age: 30, Email: "alice@example.com"},
		{Name: "Bob", Age: 25},
		{Name: "Charlie", Age: 35, Email: "charlie@example.com"},
	}

	// Marshal slice
	jsonData, err := json.Marshal(people)
	if err != nil {
		t.Errorf("Failed to marshal slice: %v", err)
		return
	}

	jsonStr := string(jsonData)
	t.Logf("JSON array: %s", jsonStr)

	// Verificar que es un array JSON válido
	if jsonStr[0] != '[' || jsonStr[len(jsonStr)-1] != ']' {
		t.Error("JSON should be an array")
	}

	// Unmarshal de vuelta a slice
	var decodedPeople []Person
	err = json.Unmarshal(jsonData, &decodedPeople)
	if err != nil {
		t.Errorf("Failed to unmarshal array: %v", err)
		return
	}

	// Verificar longitud
	if len(decodedPeople) != len(people) {
		t.Errorf("Array length mismatch: expected %d, got %d", len(people), len(decodedPeople))
	}

	// Verificar algunos elementos
	if decodedPeople[0].Name != "Alice" {
		t.Error("First person name incorrect")
	}
	if decodedPeople[1].Email != "" {
		t.Error("Second person should have no email (omitempty)")
	}

	t.Logf("Decoded people: %+v", decodedPeople)
	t.Log("✓ JSON arrays funcionan correctamente")
}

// TestJSONMap - JSON con maps
func TestJSONMap(t *testing.T) {
	// Map a JSON
	data := map[string]interface{}{
		"name":    "Go Language",
		"version": 1.21,
		"active":  true,
		"tags":    []string{"programming", "language", "google"},
		"stats": map[string]int{
			"stars":    100000,
			"forks":    20000,
			"watchers": 5000,
		},
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		t.Errorf("Failed to marshal map: %v", err)
		return
	}

	jsonStr := string(jsonData)
	t.Logf("Map JSON: %s", jsonStr)

	// Unmarshal de vuelta a map
	var decodedData map[string]interface{}
	err = json.Unmarshal(jsonData, &decodedData)
	if err != nil {
		t.Errorf("Failed to unmarshal map: %v", err)
		return
	}

	// Verificar algunos valores
	if decodedData["name"] != "Go Language" {
		t.Error("Name field incorrect")
	}
	if decodedData["active"] != true {
		t.Error("Active field incorrect")
	}

	// Los números en JSON se decodifican como float64
	if version, ok := decodedData["version"].(float64); !ok || version != 1.21 {
		t.Error("Version field incorrect or wrong type")
	}

	t.Logf("Decoded map: %+v", decodedData)
	t.Log("✓ JSON maps funcionan correctamente")
}

// TestJSONRawMessage - JSON raw message
func TestJSONRawMessage(t *testing.T) {
	// JSON con parte raw (sin decodificar)
	type Response struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
	}

	jsonInput := `{"status":"ok","data":{"name":"Alice","age":30}}`

	var response Response
	err := json.Unmarshal([]byte(jsonInput), &response)
	if err != nil {
		t.Errorf("Failed to unmarshal with RawMessage: %v", err)
		return
	}

	t.Logf("Status: %s", response.Status)
	t.Logf("Raw data: %s", string(response.Data))

	// Ahora decodificar la parte raw
	var person Person
	err = json.Unmarshal(response.Data, &person)
	if err != nil {
		t.Errorf("Failed to unmarshal raw data: %v", err)
		return
	}

	if person.Name != "Alice" || person.Age != 30 {
		t.Error("Raw message data incorrect")
	}

	t.Logf("Decoded person from raw: %+v", person)
	t.Log("✓ JSON RawMessage funciona correctamente")
}

// TestJSONDecoder - JSON Decoder/Encoder streams
func TestJSONDecoder(t *testing.T) {
	// Múltiples objetos JSON en un stream
	jsonStream := `{"name":"Alice","age":30}
{"name":"Bob","age":25}
{"name":"Charlie","age":35}`

	decoder := json.NewDecoder(bytes.NewReader([]byte(jsonStream)))

	var people []Person
	for decoder.More() {
		var person Person
		err := decoder.Decode(&person)
		if err != nil {
			t.Errorf("Failed to decode person: %v", err)
			break
		}
		people = append(people, person)
		t.Logf("Decoded: %+v", person)
	}

	if len(people) != 3 {
		t.Errorf("Expected 3 people, got %d", len(people))
	}

	// Test Encoder
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)

	for _, person := range people {
		err := encoder.Encode(person)
		if err != nil {
			t.Errorf("Failed to encode person: %v", err)
		}
	}

	encoded := buf.String()
	t.Logf("Encoded stream: %s", encoded)

	// Verificar que contiene los datos esperados
	if !contains(encoded, "Alice") || !contains(encoded, "Bob") {
		t.Error("Encoded stream missing expected data")
	}

	t.Log("✓ JSON Decoder/Encoder funcionan correctamente")
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(len(substr) == 0 ||
			s[:len(substr)] == substr ||
			(len(s) > len(substr) && contains(s[1:], substr)))
}
