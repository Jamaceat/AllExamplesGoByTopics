package main

import (
	"fmt"
	"testing"
)

// Base structs para embedding
type Person struct {
	Name string
	Age  int
}

func (p Person) Greet() string {
	return fmt.Sprintf("Hello, I'm %s and I'm %d years old", p.Name, p.Age)
}

func (p Person) Walk() string {
	return fmt.Sprintf("%s is walking", p.Name)
}

// Employee embeds Person
type Employee struct {
	Person
	EmployeeID int
	Department string
}

func (e Employee) Work() string {
	return fmt.Sprintf("%s is working in %s department", e.Name, e.Department)
}

// Developer embeds Employee (nested embedding)
type Developer struct {
	Employee
	ProgrammingLanguages []string
	YearsExperience      int
}

// Override embedded method
func (d Developer) Greet() string {
	languages := ""
	if len(d.ProgrammingLanguages) > 0 {
		languages = fmt.Sprintf(" I code in %v", d.ProgrammingLanguages)
	}
	return fmt.Sprintf("Hello, I'm %s, a developer with %d years of experience.%s",
		d.Name, d.YearsExperience, languages)
}

func (d Developer) Code() string {
	return fmt.Sprintf("%s is coding in %v", d.Name, d.ProgrammingLanguages)
}

// Interface embedding
type Walker interface {
	Walk() string
}

type Talker interface {
	Greet() string
}

type WalkingTalker interface {
	Walker
	Talker
}

// Anonymous embedding with interfaces
type Robot struct {
	Model string
}

func (r Robot) Walk() string {
	return fmt.Sprintf("Robot %s is walking mechanically", r.Model)
}

func (r Robot) Greet() string {
	return fmt.Sprintf("Robot %s says: HELLO HUMAN", r.Model)
}

// TestBasicEmbedding - Embedding básico
func TestBasicEmbedding(t *testing.T) {
	// Crear Employee que embebe Person
	emp := Employee{
		Person: Person{
			Name: "Alice",
			Age:  30,
		},
		EmployeeID: 12345,
		Department: "Engineering",
	}

	// Acceso directo a campos embebidos
	if emp.Name != "Alice" {
		t.Errorf("Expected Name 'Alice', got '%s'", emp.Name)
	}

	if emp.Age != 30 {
		t.Errorf("Expected Age 30, got %d", emp.Age)
	}

	// Llamar métodos embebidos
	greeting := emp.Greet()
	expectedGreeting := "Hello, I'm Alice and I'm 30 years old"
	if greeting != expectedGreeting {
		t.Errorf("Expected greeting '%s', got '%s'", expectedGreeting, greeting)
	}

	// Llamar método propio
	work := emp.Work()
	expectedWork := "Alice is working in Engineering department"
	if work != expectedWork {
		t.Errorf("Expected work '%s', got '%s'", expectedWork, work)
	}

	t.Logf("Employee: %+v", emp)
	t.Logf("Greeting: %s", greeting)
	t.Logf("Work: %s", work)
	t.Log("✓ Embedding básico funciona correctamente")
}

// TestMethodOverriding - Sobrescribir métodos embebidos
func TestMethodOverriding(t *testing.T) {
	dev := Developer{
		Employee: Employee{
			Person: Person{
				Name: "Bob",
				Age:  25,
			},
			EmployeeID: 67890,
			Department: "Engineering",
		},
		ProgrammingLanguages: []string{"Go", "Python", "JavaScript"},
		YearsExperience:      5,
	}

	// El método Greet() fue sobrescrito en Developer
	greeting := dev.Greet()
	expectedGreeting := "Hello, I'm Bob, a developer with 5 years of experience. I code in [Go Python JavaScript]"
	if greeting != expectedGreeting {
		t.Errorf("Expected greeting '%s', got '%s'", expectedGreeting, greeting)
	}

	// Métodos embebidos aún disponibles
	walking := dev.Walk()
	expectedWalking := "Bob is walking"
	if walking != expectedWalking {
		t.Errorf("Expected walking '%s', got '%s'", expectedWalking, walking)
	}

	working := dev.Work()
	expectedWorking := "Bob is working in Engineering department"
	if working != expectedWorking {
		t.Errorf("Expected working '%s', got '%s'", expectedWorking, working)
	}

	// Método propio de Developer
	coding := dev.Code()
	expectedCoding := "Bob is coding in [Go Python JavaScript]"
	if coding != expectedCoding {
		t.Errorf("Expected coding '%s', got '%s'", expectedCoding, coding)
	}

	t.Logf("Developer: %+v", dev)
	t.Logf("Overridden greeting: %s", greeting)
	t.Logf("Inherited walk: %s", walking)
	t.Logf("Coding: %s", coding)
	t.Log("✓ Method overriding funciona correctamente")
}

// TestInterfaceEmbedding - Interface embedding
func TestInterfaceEmbedding(t *testing.T) {
	// Person implementa WalkingTalker (a través de embedded interfaces)
	var wt WalkingTalker = Person{Name: "Carol", Age: 28}

	greeting := wt.Greet()
	walking := wt.Walk()

	expectedGreeting := "Hello, I'm Carol and I'm 28 years old"
	expectedWalking := "Carol is walking"

	if greeting != expectedGreeting {
		t.Errorf("Expected greeting '%s', got '%s'", expectedGreeting, greeting)
	}

	if walking != expectedWalking {
		t.Errorf("Expected walking '%s', got '%s'", expectedWalking, walking)
	}

	// Robot también implementa WalkingTalker
	robot := Robot{Model: "R2D2"}
	var robotWT WalkingTalker = robot

	robotGreeting := robotWT.Greet()
	robotWalking := robotWT.Walk()

	expectedRobotGreeting := "Robot R2D2 says: HELLO HUMAN"
	expectedRobotWalking := "Robot R2D2 is walking mechanically"

	if robotGreeting != expectedRobotGreeting {
		t.Errorf("Expected robot greeting '%s', got '%s'", expectedRobotGreeting, robotGreeting)
	}

	if robotWalking != expectedRobotWalking {
		t.Errorf("Expected robot walking '%s', got '%s'", expectedRobotWalking, robotWalking)
	}

	t.Logf("Person as WalkingTalker: %s, %s", greeting, walking)
	t.Logf("Robot as WalkingTalker: %s, %s", robotGreeting, robotWalking)
	t.Log("✓ Interface embedding funciona correctamente")
}

// TestComplexEmbedding - Embedding complejo con múltiples niveles
func TestComplexEmbedding(t *testing.T) {
	// Developer embebe Employee que embebe Person (3 niveles)
	dev := Developer{
		Employee: Employee{
			Person: Person{
				Name: "David",
				Age:  32,
			},
			EmployeeID: 11111,
			Department: "Backend",
		},
		ProgrammingLanguages: []string{"Go", "Rust"},
		YearsExperience:      8,
	}

	// Acceso a todos los niveles
	if dev.Name != "David" { // Del Person embebido
		t.Errorf("Expected Name 'David', got '%s'", dev.Name)
	}

	if dev.EmployeeID != 11111 { // Del Employee embebido
		t.Errorf("Expected EmployeeID 11111, got %d", dev.EmployeeID)
	}

	if len(dev.ProgrammingLanguages) != 2 { // Propio de Developer
		t.Errorf("Expected 2 programming languages, got %d", len(dev.ProgrammingLanguages))
	}

	// Todos los métodos disponibles
	greeting := dev.Greet() // Sobrescrito en Developer
	walking := dev.Walk()   // De Person
	working := dev.Work()   // De Employee
	coding := dev.Code()    // De Developer

	t.Logf("Complex embedding test:")
	t.Logf("  Greeting: %s", greeting)
	t.Logf("  Walking: %s", walking)
	t.Logf("  Working: %s", working)
	t.Logf("  Coding: %s", coding)
	t.Log("✓ Complex embedding funciona correctamente")
}

// TestPolymorphism - Polimorfismo con embedding
func TestPolymorphism(t *testing.T) {
	// Slice de WalkingTalker con diferentes tipos
	entities := []WalkingTalker{
		Person{Name: "Emma", Age: 26},
		Robot{Model: "C3PO"},
		Developer{
			Employee: Employee{
				Person:     Person{Name: "Frank", Age: 29},
				EmployeeID: 22222,
				Department: "Frontend",
			},
			ProgrammingLanguages: []string{"JavaScript", "TypeScript"},
			YearsExperience:      4,
		},
	}

	// Polimorfismo en acción
	for i, entity := range entities {
		greeting := entity.Greet()
		walking := entity.Walk()

		t.Logf("Entity %d:", i+1)
		t.Logf("  Greet: %s", greeting)
		t.Logf("  Walk: %s", walking)

		// Verificar que cada tipo tiene su comportamiento específico
		switch e := entity.(type) {
		case Person:
			if e.Name == "" {
				t.Error("Person should have a name")
			}
		case Robot:
			if e.Model == "" {
				t.Error("Robot should have a model")
			}
		case Developer:
			if len(e.ProgrammingLanguages) == 0 {
				t.Error("Developer should have programming languages")
			}
		}
	}

	t.Log("✓ Polymorphism con embedding funciona correctamente")
}
