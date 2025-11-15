package main

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
	"testing"
	"text/template"
	txtTemplate "text/template"
	"time"
)

// Estructuras para templates
type Person struct {
	Name     string
	Age      int
	Email    string
	Active   bool
	Skills   []string
	Address  Address
	JoinDate time.Time
}

type Address struct {
	Street  string
	City    string
	Country string
	ZIP     string
}

type Company struct {
	Name      string
	Founded   int
	Employees []Person
	Revenue   float64
}

// TestBasicTemplates - Templates básicos
func TestBasicTemplates(t *testing.T) {
	t.Run("Simple text template", func(t *testing.T) {
		// Template simple con sustitución
		tmplText := "Hello, {{.Name}}! You are {{.Age}} years old."

		tmpl, err := txtTemplate.New("greeting").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		person := Person{
			Name: "Alice",
			Age:  30,
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, person)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		expected := "Hello, Alice! You are 30 years old."
		result := output.String()

		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}

		t.Logf("Template output: %s", result)
	})

	t.Run("Template with conditionals", func(t *testing.T) {
		tmplText := `{{.Name}} is {{if .Active}}active{{else}}inactive{{end}}.`

		tmpl, err := txtTemplate.New("status").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		// Test with active person
		activePerson := Person{Name: "Bob", Active: true}
		var output1 bytes.Buffer
		err = tmpl.Execute(&output1, activePerson)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		expected1 := "Bob is active."
		if output1.String() != expected1 {
			t.Errorf("Active person: expected %q, got %q", expected1, output1.String())
		}

		// Test with inactive person
		inactivePerson := Person{Name: "Carol", Active: false}
		var output2 bytes.Buffer
		err = tmpl.Execute(&output2, inactivePerson)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		expected2 := "Carol is inactive."
		if output2.String() != expected2 {
			t.Errorf("Inactive person: expected %q, got %q", expected2, output2.String())
		}

		t.Logf("Conditional templates work: %s | %s", output1.String(), output2.String())
	})

	t.Run("Template with loops", func(t *testing.T) {
		tmplText := `Skills: {{range .Skills}}{{.}}, {{end}}`

		tmpl, err := txtTemplate.New("skills").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		person := Person{
			Name:   "David",
			Skills: []string{"Go", "Python", "JavaScript"},
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, person)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()
		expected := "Skills: Go, Python, JavaScript, "

		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}

		t.Logf("Loop template output: %s", result)
	})

	t.Run("Nested field access", func(t *testing.T) {
		tmplText := `{{.Name}} lives at {{.Address.Street}}, {{.Address.City}}, {{.Address.Country}}`

		tmpl, err := txtTemplate.New("address").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		person := Person{
			Name: "Eve",
			Address: Address{
				Street:  "123 Main St",
				City:    "New York",
				Country: "USA",
			},
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, person)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()
		expected := "Eve lives at 123 Main St, New York, USA"

		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}

		t.Logf("Nested field access: %s", result)
	})

	t.Log("✓ Templates básicos funcionan correctamente")
}

// TestAdvancedTemplates - Templates avanzados
func TestAdvancedTemplates(t *testing.T) {
	t.Run("Template functions", func(t *testing.T) {
		// Crear template con funciones personalizadas
		funcMap := txtTemplate.FuncMap{
			"upper": strings.ToUpper,
			"add":   func(a, b int) int { return a + b },
			"formatDate": func(t time.Time) string {
				return t.Format("2006-01-02")
			},
		}

		tmplText := `{{upper .Name}} joined on {{formatDate .JoinDate}} at age {{add .Age 0}}`

		tmpl, err := txtTemplate.New("advanced").Funcs(funcMap).Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		person := Person{
			Name:     "frank",
			Age:      25,
			JoinDate: time.Date(2023, 6, 15, 0, 0, 0, 0, time.UTC),
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, person)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()
		expected := "FRANK joined on 2023-06-15 at age 25"

		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}

		t.Logf("Template with functions: %s", result)
	})

	t.Run("Template with range and conditions", func(t *testing.T) {
		tmplText := `Company: {{.Name}}
{{if .Employees}}Employees:
{{range $i, $emp := .Employees}}{{$i | add 1}}. {{$emp.Name}} ({{$emp.Email}})
{{end}}{{else}}No employees
{{end}}`

		funcMap := txtTemplate.FuncMap{
			"add": func(a, b int) int { return a + b },
		}

		tmpl, err := txtTemplate.New("company").Funcs(funcMap).Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		company := Company{
			Name: "Tech Corp",
			Employees: []Person{
				{Name: "Alice", Email: "alice@techcorp.com"},
				{Name: "Bob", Email: "bob@techcorp.com"},
			},
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, company)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()

		// Verificar que contiene elementos esperados
		if !strings.Contains(result, "Tech Corp") {
			t.Error("Should contain company name")
		}

		if !strings.Contains(result, "1. Alice") {
			t.Error("Should contain first employee")
		}

		if !strings.Contains(result, "2. Bob") {
			t.Error("Should contain second employee")
		}

		t.Logf("Complex template output:\n%s", result)
	})

	t.Run("Template with variables", func(t *testing.T) {
		tmplText := `{{$total := len .Skills}}{{.Name}} has {{$total}} skill{{if ne $total 1}}s{{end}}:
{{range $i, $skill := .Skills}}{{$skill}}{{if lt $i (sub $total 1)}}, {{end}}{{end}}`

		funcMap := txtTemplate.FuncMap{
			"sub": func(a, b int) int { return a - b },
		}

		tmpl, err := txtTemplate.New("skills").Funcs(funcMap).Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		person := Person{
			Name:   "Grace",
			Skills: []string{"Go", "Docker", "Kubernetes"},
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, person)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()
		expected := "Grace has 3 skills:\nGo, Docker, Kubernetes"

		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}

		t.Logf("Template with variables: %s", result)
	})

	t.Log("✓ Templates avanzados funcionan correctamente")
}

// TestHTMLTemplates - Templates HTML
func TestHTMLTemplates(t *testing.T) {
	t.Run("Basic HTML template", func(t *testing.T) {
		tmplText := `<h1>Welcome {{.Name}}</h1>
<p>Email: <a href="mailto:{{.Email}}">{{.Email}}</a></p>
<p>Age: {{.Age}}</p>`

		tmpl, err := template.New("html").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse HTML template: %v", err)
		}

		person := Person{
			Name:  "Henry",
			Age:   28,
			Email: "henry@example.com",
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, person)
		if err != nil {
			t.Fatalf("Failed to execute HTML template: %v", err)
		}

		result := output.String()

		// Verificar elementos HTML
		if !strings.Contains(result, "<h1>Welcome Henry</h1>") {
			t.Error("Should contain welcome header")
		}

		if !strings.Contains(result, "henry@example.com") {
			t.Error("Should contain email")
		}

		t.Logf("HTML template output:\n%s", result)
	})

	t.Run("HTML escaping", func(t *testing.T) {
		tmplText := `<p>Message: {{.}}</p>`

		tmpl, err := template.New("escape").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		// Datos con caracteres que necesitan escapado
		dangerousInput := "<script>alert('xss')</script>"

		var output bytes.Buffer
		err = tmpl.Execute(&output, dangerousInput)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()

		// Verificar que se escapó correctamente
		if strings.Contains(result, "<script>") {
			t.Error("Script tag should be escaped")
		}

		if !strings.Contains(result, "&lt;script&gt;") {
			t.Error("Should contain escaped HTML")
		}

		t.Logf("HTML escaping works: %s", result)
	})

	t.Run("HTML template with safe content", func(t *testing.T) {
		tmplText := `<div>{{.SafeHTML}}</div>
<div>{{.UnsafeText}}</div>`

		tmpl, err := template.New("safe").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		data := struct {
			SafeHTML   template.HTML
			UnsafeText string
		}{
			SafeHTML:   template.HTML("<em>This is safe HTML</em>"),
			UnsafeText: "<script>This will be escaped</script>",
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, data)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()

		// SafeHTML no debería ser escapado
		if !strings.Contains(result, "<em>This is safe HTML</em>") {
			t.Error("SafeHTML should not be escaped")
		}

		// UnsafeText debería ser escapado
		if strings.Contains(result, "<script>This will be escaped</script>") {
			t.Error("UnsafeText should be escaped")
		}

		t.Logf("Safe vs unsafe HTML:\n%s", result)
	})

	t.Log("✓ Templates HTML funcionan correctamente")
}

// TestTemplateComposition - Composición de templates
func TestTemplateComposition(t *testing.T) {
	t.Run("Named templates", func(t *testing.T) {
		// Template principal con sub-templates
		mainTemplate := `{{define "header"}}=== {{.Title}} ==={{end}}
{{define "footer"}}--- End of {{.Title}} ---{{end}}
{{template "header" .}}
Content: {{.Content}}
{{template "footer" .}}`

		tmpl, err := txtTemplate.New("main").Parse(mainTemplate)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		data := struct {
			Title   string
			Content string
		}{
			Title:   "Document",
			Content: "This is the main content of the document.",
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, data)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()

		// Verificar que se incluyen header y footer
		if !strings.Contains(result, "=== Document ===") {
			t.Error("Should contain header")
		}

		if !strings.Contains(result, "--- End of Document ---") {
			t.Error("Should contain footer")
		}

		t.Logf("Named templates output:\n%s", result)
	})

	t.Run("Template inheritance", func(t *testing.T) {
		// Template base
		baseTemplate := `{{define "base"}}<!DOCTYPE html>
<html>
<head><title>{{.Title}}</title></head>
<body>
{{block "content" .}}Default content{{end}}
</body>
</html>{{end}}`

		// Template específico
		pageTemplate := `{{define "content"}}
<h1>{{.Title}}</h1>
<p>{{.Body}}</p>
{{end}}`

		// Crear template combinado
		tmpl, err := template.New("base").Parse(baseTemplate)
		if err != nil {
			t.Fatalf("Failed to parse base template: %v", err)
		}

		_, err = tmpl.Parse(pageTemplate)
		if err != nil {
			t.Fatalf("Failed to parse page template: %v", err)
		}

		data := struct {
			Title string
			Body  string
		}{
			Title: "Test Page",
			Body:  "This is the page content.",
		}

		var output bytes.Buffer
		err = tmpl.ExecuteTemplate(&output, "base", data)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()

		// Verificar estructura HTML
		if !strings.Contains(result, "<!DOCTYPE html>") {
			t.Error("Should contain DOCTYPE")
		}

		if !strings.Contains(result, "<title>Test Page</title>") {
			t.Error("Should contain title")
		}

		if !strings.Contains(result, "<h1>Test Page</h1>") {
			t.Error("Should contain content")
		}

		t.Logf("Template inheritance works correctly")
	})

	t.Run("Multiple template files simulation", func(t *testing.T) {
		// Simular múltiples archivos de template
		templates := map[string]string{
			"layout": `{{define "layout"}}
Header: {{.Header}}
{{template "body" .}}
Footer: {{.Footer}}
{{end}}`,
			"page": `{{define "body"}}
Page Title: {{.Title}}
Page Content: {{.Content}}
{{end}}`,
		}

		// Crear template set
		tmpl := txtTemplate.New("layout")

		for name, content := range templates {
			_, err := tmpl.New(name).Parse(content)
			if err != nil {
				t.Fatalf("Failed to parse template %s: %v", name, err)
			}
		}

		data := struct {
			Header  string
			Footer  string
			Title   string
			Content string
		}{
			Header:  "Site Header",
			Footer:  "Site Footer",
			Title:   "Welcome",
			Content: "Welcome to our site!",
		}

		var output bytes.Buffer
		err := tmpl.ExecuteTemplate(&output, "layout", data)
		if err != nil {
			t.Fatalf("Failed to execute template: %v", err)
		}

		result := output.String()

		// Verificar todas las partes
		expectedParts := []string{
			"Header: Site Header",
			"Page Title: Welcome",
			"Page Content: Welcome to our site!",
			"Footer: Site Footer",
		}

		for _, part := range expectedParts {
			if !strings.Contains(result, part) {
				t.Errorf("Should contain: %s", part)
			}
		}

		t.Logf("Multi-template execution:\n%s", result)
	})

	t.Log("✓ Composición de templates funciona correctamente")
}

// TestTemplateErrorHandling - Manejo de errores en templates
func TestTemplateErrorHandling(t *testing.T) {
	t.Run("Parse errors", func(t *testing.T) {
		// Template con sintaxis incorrecta
		badTemplate := "Hello {{.Name"

		_, err := txtTemplate.New("bad").Parse(badTemplate)
		if err == nil {
			t.Error("Should fail to parse bad template syntax")
		}

		t.Logf("Parse error correctly caught: %v", err)
	})

	t.Run("Execution errors", func(t *testing.T) {
		// Template que accede a campo inexistente
		tmplText := "Hello {{.NonexistentField}}"

		tmpl, err := txtTemplate.New("missing").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		data := struct {
			Name string
		}{
			Name: "Alice",
		}

		var output bytes.Buffer
		err = tmpl.Execute(&output, data)

		// Dependiendo de la configuración, esto puede o no dar error
		if err != nil {
			t.Logf("Execution error correctly caught: %v", err)
		} else {
			// Si no da error, debería producir <no value>
			result := output.String()
			if !strings.Contains(result, "<no value>") && result != "Hello " {
				t.Logf("Template produced: %q", result)
			}
		}
	})

	t.Run("Function errors", func(t *testing.T) {
		// Función que puede fallar
		funcMap := txtTemplate.FuncMap{
			"divide": func(a, b int) (int, error) {
				if b == 0 {
					return 0, fmt.Errorf("division by zero")
				}
				return a / b, nil
			},
		}

		tmplText := "Result: {{divide .A .B}}"

		tmpl, err := txtTemplate.New("divide").Funcs(funcMap).Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		// Test con división válida
		validData := struct{ A, B int }{10, 2}
		var output1 bytes.Buffer
		err = tmpl.Execute(&output1, validData)
		if err != nil {
			t.Fatalf("Valid division should not error: %v", err)
		}

		result1 := output1.String()
		if result1 != "Result: 5" {
			t.Errorf("Expected 'Result: 5', got %q", result1)
		}

		// Test con división por cero
		invalidData := struct{ A, B int }{10, 0}
		var output2 bytes.Buffer
		err = tmpl.Execute(&output2, invalidData)
		if err == nil {
			t.Error("Division by zero should cause error")
		}

		t.Logf("Function error correctly handled: %v", err)
	})

	t.Run("Safe template execution", func(t *testing.T) {
		// Template que maneja datos faltantes de forma segura
		tmplText := `Name: {{if .Name}}{{.Name}}{{else}}Unknown{{end}}
Email: {{if .Email}}{{.Email}}{{else}}No email{{end}}`

		tmpl, err := txtTemplate.New("safe").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		// Test con datos completos
		completeData := struct {
			Name  string
			Email string
		}{"Alice", "alice@example.com"}

		var output1 bytes.Buffer
		err = tmpl.Execute(&output1, completeData)
		if err != nil {
			t.Fatalf("Complete data execution failed: %v", err)
		}

		// Test con datos parciales
		partialData := struct {
			Name  string
			Email string
		}{"Bob", ""}

		var output2 bytes.Buffer
		err = tmpl.Execute(&output2, partialData)
		if err != nil {
			t.Fatalf("Partial data execution failed: %v", err)
		}

		result2 := output2.String()
		if !strings.Contains(result2, "Bob") {
			t.Error("Should contain name")
		}

		if !strings.Contains(result2, "No email") {
			t.Error("Should contain default email message")
		}

		t.Log("Safe template execution works correctly")
	})

	t.Log("✓ Manejo de errores en templates funciona correctamente")
}

// TestTemplatePerformance - Rendimiento de templates
func TestTemplatePerformance(t *testing.T) {
	t.Run("Template reuse", func(t *testing.T) {
		// Compilar template una vez
		tmplText := "Hello {{.Name}}, you have {{len .Skills}} skills."
		tmpl, err := txtTemplate.New("reuse").Parse(tmplText)
		if err != nil {
			t.Fatalf("Failed to parse template: %v", err)
		}

		// Datos de test
		people := []Person{
			{Name: "Alice", Skills: []string{"Go", "Python"}},
			{Name: "Bob", Skills: []string{"JavaScript", "React", "Node.js"}},
			{Name: "Carol", Skills: []string{"Java"}},
		}

		// Ejecutar template múltiples veces
		start := time.Now()
		for i := 0; i < 1000; i++ {
			for _, person := range people {
				var output bytes.Buffer
				err := tmpl.Execute(&output, person)
				if err != nil {
					t.Fatalf("Template execution failed: %v", err)
				}
			}
		}
		duration := time.Since(start)

		t.Logf("Template reuse: 3000 executions in %v", duration)
	})

	t.Run("Template compilation cost", func(t *testing.T) {
		tmplText := "Processing {{.Name}} with {{.Count}} items."

		// Medir compilación repetida
		start := time.Now()
		for i := 0; i < 100; i++ {
			_, err := txtTemplate.New("compile").Parse(tmplText)
			if err != nil {
				t.Fatalf("Template compilation failed: %v", err)
			}
		}
		compileTime := time.Since(start)

		// Medir ejecución con template pre-compilado
		tmpl, _ := txtTemplate.New("precompiled").Parse(tmplText)
		data := struct {
			Name  string
			Count int
		}{"Test", 42}

		start = time.Now()
		for i := 0; i < 100; i++ {
			var output bytes.Buffer
			err := tmpl.Execute(&output, data)
			if err != nil {
				t.Fatalf("Template execution failed: %v", err)
			}
		}
		executeTime := time.Since(start)

		t.Logf("Template compilation: 100 compilations in %v", compileTime)
		t.Logf("Template execution: 100 executions in %v", executeTime)

		// La compilación debería ser más costosa que la ejecución
		if compileTime < executeTime {
			t.Logf("Note: Execution time higher than expected (may vary by system)")
		}
	})

	t.Log("✓ Rendimiento de templates medido correctamente")
}
