package main

import (
	"flag"
	"fmt"
	"strings"
	"testing"
)

// TestBasicSubcommands - Subcomandos básicos
func TestBasicSubcommands(t *testing.T) {
	// Simulación de estructura de subcomandos
	type Command struct {
		Name        string
		Description string
		Execute     func(args []string) error
	}

	// Comandos disponibles
	commands := map[string]*Command{
		"create": {
			Name:        "create",
			Description: "Create a new resource",
			Execute: func(args []string) error {
				if len(args) < 1 {
					return fmt.Errorf("create requires a resource name")
				}
				return nil
			},
		},
		"delete": {
			Name:        "delete",
			Description: "Delete an existing resource",
			Execute: func(args []string) error {
				if len(args) < 1 {
					return fmt.Errorf("delete requires a resource name")
				}
				return nil
			},
		},
		"list": {
			Name:        "list",
			Description: "List all resources",
			Execute: func(args []string) error {
				// List no requiere argumentos adicionales
				return nil
			},
		},
	}

	// Función para parsear subcomandos
	parseSubcommand := func(args []string) (string, []string, error) {
		if len(args) < 1 {
			return "", nil, fmt.Errorf("no subcommand provided")
		}

		subcommand := args[0]
		remainingArgs := args[1:]

		if _, exists := commands[subcommand]; !exists {
			return "", nil, fmt.Errorf("unknown subcommand: %s", subcommand)
		}

		return subcommand, remainingArgs, nil
	}

	testCases := []struct {
		name        string
		args        []string
		expectCmd   string
		expectArgs  []string
		expectError bool
	}{
		{
			name:        "Create command with arg",
			args:        []string{"create", "myresource"},
			expectCmd:   "create",
			expectArgs:  []string{"myresource"},
			expectError: false,
		},
		{
			name:        "Delete command with arg",
			args:        []string{"delete", "oldresource"},
			expectCmd:   "delete",
			expectArgs:  []string{"oldresource"},
			expectError: false,
		},
		{
			name:        "List command no args",
			args:        []string{"list"},
			expectCmd:   "list",
			expectArgs:  []string{},
			expectError: false,
		},
		{
			name:        "No subcommand",
			args:        []string{},
			expectCmd:   "",
			expectArgs:  nil,
			expectError: true,
		},
		{
			name:        "Unknown subcommand",
			args:        []string{"unknown", "arg"},
			expectCmd:   "",
			expectArgs:  nil,
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, args, err := parseSubcommand(tc.args)

			hasError := err != nil
			if hasError != tc.expectError {
				t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
				return
			}

			if !tc.expectError {
				if cmd != tc.expectCmd {
					t.Errorf("%s: expected cmd='%s', got cmd='%s'", tc.name, tc.expectCmd, cmd)
				}

				if len(args) != len(tc.expectArgs) {
					t.Errorf("%s: expected %d args, got %d args", tc.name, len(tc.expectArgs), len(args))
				}

				for i, expectedArg := range tc.expectArgs {
					if i < len(args) && args[i] != expectedArg {
						t.Errorf("%s: arg %d expected '%s', got '%s'", tc.name, i, expectedArg, args[i])
					}
				}

				// Test execution
				if command, exists := commands[cmd]; exists {
					err := command.Execute(args)

					// Para create y delete, verificar que requieren argumentos
					if (cmd == "create" || cmd == "delete") && len(args) == 0 {
						if err == nil {
							t.Errorf("%s: %s should require arguments", tc.name, cmd)
						}
					} else if cmd == "list" && err != nil {
						t.Errorf("%s: list should not require arguments, got error: %v", tc.name, err)
					}
				}
			}

			t.Logf("%s: cmd=%s, args=%v, error=%v", tc.name, cmd, args, err)
		})
	}

	t.Log("✓ Subcomandos básicos funcionan correctamente")
}

// TestSubcommandWithFlags - Subcomandos con flags específicos
func TestSubcommandWithFlags(t *testing.T) {
	// Estructura para manejar subcomandos con flags
	type SubcommandHandler struct {
		Name  string
		Flags *flag.FlagSet
		Run   func() error
	}

	// Función para crear handler de create
	createCreateHandler := func() *SubcommandHandler {
		fs := flag.NewFlagSet("create", flag.ContinueOnError)
		var name string
		var force bool
		var template string

		fs.StringVar(&name, "name", "", "Resource name")
		fs.BoolVar(&force, "force", false, "Force creation")
		fs.StringVar(&template, "template", "default", "Template to use")

		return &SubcommandHandler{
			Name:  "create",
			Flags: fs,
			Run: func() error {
				if name == "" {
					return fmt.Errorf("name is required")
				}
				return nil
			},
		}
	}

	// Función para crear handler de delete
	createDeleteHandler := func() *SubcommandHandler {
		fs := flag.NewFlagSet("delete", flag.ContinueOnError)
		var name string
		var recursive bool
		var dryRun bool

		fs.StringVar(&name, "name", "", "Resource name")
		fs.BoolVar(&recursive, "recursive", false, "Delete recursively")
		fs.BoolVar(&dryRun, "dry-run", false, "Show what would be deleted")

		return &SubcommandHandler{
			Name:  "delete",
			Flags: fs,
			Run: func() error {
				if name == "" {
					return fmt.Errorf("name is required")
				}
				return nil
			},
		}
	}

	// Test casos para create
	t.Run("Create subcommand", func(t *testing.T) {
		testCases := []struct {
			name        string
			args        []string
			expectError bool
		}{
			{
				name:        "Valid create",
				args:        []string{"-name=myresource", "-force", "-template=custom"},
				expectError: false,
			},
			{
				name:        "Create without name",
				args:        []string{"-force", "-template=custom"},
				expectError: true,
			},
			{
				name:        "Create with defaults",
				args:        []string{"-name=resource"},
				expectError: false,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				handler := createCreateHandler()

				err := handler.Flags.Parse(tc.args)
				if err != nil {
					t.Errorf("Parse error: %v", err)
					return
				}

				err = handler.Run()
				hasError := err != nil

				if hasError != tc.expectError {
					t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
				}

				t.Logf("%s: args=%v, error=%v", tc.name, tc.args, err)
			})
		}
	})

	// Test casos para delete
	t.Run("Delete subcommand", func(t *testing.T) {
		testCases := []struct {
			name        string
			args        []string
			expectError bool
		}{
			{
				name:        "Valid delete",
				args:        []string{"-name=oldresource", "-recursive"},
				expectError: false,
			},
			{
				name:        "Delete without name",
				args:        []string{"-recursive", "-dry-run"},
				expectError: true,
			},
			{
				name:        "Dry run delete",
				args:        []string{"-name=testresource", "-dry-run"},
				expectError: false,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				handler := createDeleteHandler()

				err := handler.Flags.Parse(tc.args)
				if err != nil {
					t.Errorf("Parse error: %v", err)
					return
				}

				err = handler.Run()
				hasError := err != nil

				if hasError != tc.expectError {
					t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
				}

				t.Logf("%s: args=%v, error=%v", tc.name, tc.args, err)
			})
		}
	})

	t.Log("✓ Subcomandos con flags específicos funcionan correctamente")
}

// TestNestedSubcommands - Subcomandos anidados
func TestNestedSubcommands(t *testing.T) {
	// Estructura para comandos anidados
	type NestedCommand struct {
		Path        []string
		Description string
		Handler     func(args []string) error
	}

	// Comandos anidados disponibles
	commands := map[string]*NestedCommand{
		"user.create": {
			Path:        []string{"user", "create"},
			Description: "Create a new user",
			Handler: func(args []string) error {
				if len(args) < 1 {
					return fmt.Errorf("username required")
				}
				return nil
			},
		},
		"user.delete": {
			Path:        []string{"user", "delete"},
			Description: "Delete a user",
			Handler: func(args []string) error {
				if len(args) < 1 {
					return fmt.Errorf("username required")
				}
				return nil
			},
		},
		"user.list": {
			Path:        []string{"user", "list"},
			Description: "List all users",
			Handler: func(args []string) error {
				return nil
			},
		},
		"project.create": {
			Path:        []string{"project", "create"},
			Description: "Create a new project",
			Handler: func(args []string) error {
				if len(args) < 1 {
					return fmt.Errorf("project name required")
				}
				return nil
			},
		},
		"project.build": {
			Path:        []string{"project", "build"},
			Description: "Build a project",
			Handler: func(args []string) error {
				return nil
			},
		},
	}

	// Función para resolver comandos anidados
	resolveNestedCommand := func(args []string) (*NestedCommand, []string, error) {
		if len(args) < 2 {
			return nil, nil, fmt.Errorf("nested command requires at least 2 parts")
		}

		// Intentar resolver comando de 2 niveles
		commandKey := args[0] + "." + args[1]
		if cmd, exists := commands[commandKey]; exists {
			return cmd, args[2:], nil
		}

		return nil, nil, fmt.Errorf("unknown nested command: %s %s", args[0], args[1])
	}

	testCases := []struct {
		name        string
		args        []string
		expectPath  []string
		expectArgs  []string
		expectError bool
	}{
		{
			name:        "User create with username",
			args:        []string{"user", "create", "alice"},
			expectPath:  []string{"user", "create"},
			expectArgs:  []string{"alice"},
			expectError: false,
		},
		{
			name:        "User delete with username",
			args:        []string{"user", "delete", "bob"},
			expectPath:  []string{"user", "delete"},
			expectArgs:  []string{"bob"},
			expectError: false,
		},
		{
			name:        "User list no args",
			args:        []string{"user", "list"},
			expectPath:  []string{"user", "list"},
			expectArgs:  []string{},
			expectError: false,
		},
		{
			name:        "Project create with name",
			args:        []string{"project", "create", "myproject"},
			expectPath:  []string{"project", "create"},
			expectArgs:  []string{"myproject"},
			expectError: false,
		},
		{
			name:        "Project build",
			args:        []string{"project", "build"},
			expectPath:  []string{"project", "build"},
			expectArgs:  []string{},
			expectError: false,
		},
		{
			name:        "Too few args",
			args:        []string{"user"},
			expectPath:  nil,
			expectArgs:  nil,
			expectError: true,
		},
		{
			name:        "Unknown nested command",
			args:        []string{"user", "unknown", "arg"},
			expectPath:  nil,
			expectArgs:  nil,
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, args, err := resolveNestedCommand(tc.args)

			hasError := err != nil
			if hasError != tc.expectError {
				t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
				return
			}

			if !tc.expectError {
				// Verificar path
				if len(cmd.Path) != len(tc.expectPath) {
					t.Errorf("%s: expected path length %d, got %d", tc.name, len(tc.expectPath), len(cmd.Path))
				}

				for i, expectedPart := range tc.expectPath {
					if i < len(cmd.Path) && cmd.Path[i] != expectedPart {
						t.Errorf("%s: path part %d expected '%s', got '%s'", tc.name, i, expectedPart, cmd.Path[i])
					}
				}

				// Verificar args
				if len(args) != len(tc.expectArgs) {
					t.Errorf("%s: expected %d args, got %d", tc.name, len(tc.expectArgs), len(args))
				}

				for i, expectedArg := range tc.expectArgs {
					if i < len(args) && args[i] != expectedArg {
						t.Errorf("%s: arg %d expected '%s', got '%s'", tc.name, i, expectedArg, args[i])
					}
				}

				// Test handler
				handlerErr := cmd.Handler(args)

				// Verificar que handlers requieren args apropiados
				if strings.Contains(cmd.Description, "Create") || strings.Contains(cmd.Description, "Delete") {
					if len(args) == 0 && handlerErr == nil {
						t.Errorf("%s: handler should require arguments for %s", tc.name, cmd.Description)
					}
				}

				t.Logf("%s: path=%v, args=%v, handler_error=%v", tc.name, cmd.Path, args, handlerErr)
			}
		})
	}

	t.Log("✓ Subcomandos anidados funcionan correctamente")
}

// TestSubcommandHelp - Sistema de ayuda para subcomandos
func TestSubcommandHelp(t *testing.T) {
	// Estructura de comando con ayuda
	type CommandWithHelp struct {
		Name        string
		Usage       string
		Description string
		Examples    []string
		Flags       map[string]string
	}

	// Comandos con información de ayuda
	commands := map[string]*CommandWithHelp{
		"create": {
			Name:        "create",
			Usage:       "program create [OPTIONS] <name>",
			Description: "Create a new resource with the specified name",
			Examples: []string{
				"program create myresource",
				"program create --template=custom myresource",
				"program create --force --template=minimal newresource",
			},
			Flags: map[string]string{
				"--template": "Template to use (default: default)",
				"--force":    "Force creation even if resource exists",
				"--dry-run":  "Show what would be created without creating",
			},
		},
		"delete": {
			Name:        "delete",
			Usage:       "program delete [OPTIONS] <name>",
			Description: "Delete an existing resource by name",
			Examples: []string{
				"program delete oldresource",
				"program delete --recursive myresource",
				"program delete --dry-run --recursive testresource",
			},
			Flags: map[string]string{
				"--recursive": "Delete resource and all children",
				"--dry-run":   "Show what would be deleted without deleting",
				"--force":     "Skip confirmation prompts",
			},
		},
		"list": {
			Name:        "list",
			Usage:       "program list [OPTIONS]",
			Description: "List all available resources",
			Examples: []string{
				"program list",
				"program list --format=json",
				"program list --filter=active",
			},
			Flags: map[string]string{
				"--format": "Output format (table, json, yaml)",
				"--filter": "Filter resources by status",
				"--sort":   "Sort order (name, created, modified)",
			},
		},
	}

	// Función para generar ayuda
	generateHelp := func(commandName string) (string, error) {
		cmd, exists := commands[commandName]
		if !exists {
			return "", fmt.Errorf("unknown command: %s", commandName)
		}

		var help strings.Builder

		// Usage
		help.WriteString(fmt.Sprintf("Usage: %s\n\n", cmd.Usage))

		// Description
		help.WriteString(fmt.Sprintf("Description:\n  %s\n\n", cmd.Description))

		// Options
		if len(cmd.Flags) > 0 {
			help.WriteString("Options:\n")
			for flag, desc := range cmd.Flags {
				help.WriteString(fmt.Sprintf("  %-12s %s\n", flag, desc))
			}
			help.WriteString("\n")
		}

		// Examples
		if len(cmd.Examples) > 0 {
			help.WriteString("Examples:\n")
			for _, example := range cmd.Examples {
				help.WriteString(fmt.Sprintf("  %s\n", example))
			}
		}

		return help.String(), nil
	}

	// Función para generar ayuda general
	generateGeneralHelp := func() string {
		var help strings.Builder

		help.WriteString("Available commands:\n\n")

		for _, cmd := range commands {
			help.WriteString(fmt.Sprintf("  %-10s %s\n", cmd.Name, cmd.Description))
		}

		help.WriteString("\nUse 'program help <command>' for more information about a command.\n")

		return help.String()
	}

	// Test ayuda de comandos específicos
	for commandName := range commands {
		t.Run(fmt.Sprintf("Help for %s", commandName), func(t *testing.T) {
			help, err := generateHelp(commandName)
			if err != nil {
				t.Errorf("Error generating help for %s: %v", commandName, err)
				return
			}

			// Verificar que la ayuda contiene elementos esperados
			expectedElements := []string{
				"Usage:",
				"Description:",
				commandName,
			}

			for _, element := range expectedElements {
				if !strings.Contains(help, element) {
					t.Errorf("Help for %s missing expected element: %s", commandName, element)
				}
			}

			// Verificar que contiene opciones si las tiene
			cmd := commands[commandName]
			if len(cmd.Flags) > 0 {
				if !strings.Contains(help, "Options:") {
					t.Errorf("Help for %s should contain Options section", commandName)
				}
			}

			// Verificar que contiene ejemplos si los tiene
			if len(cmd.Examples) > 0 {
				if !strings.Contains(help, "Examples:") {
					t.Errorf("Help for %s should contain Examples section", commandName)
				}
			}

			t.Logf("Help for %s:\n%s", commandName, help)
		})
	}

	// Test ayuda general
	t.Run("General help", func(t *testing.T) {
		generalHelp := generateGeneralHelp()

		// Verificar que contiene todos los comandos
		for commandName := range commands {
			if !strings.Contains(generalHelp, commandName) {
				t.Errorf("General help should contain command: %s", commandName)
			}
		}

		// Verificar estructura básica
		if !strings.Contains(generalHelp, "Available commands:") {
			t.Error("General help should contain 'Available commands:'")
		}

		t.Logf("General help:\n%s", generalHelp)
	})

	// Test comando desconocido
	t.Run("Unknown command help", func(t *testing.T) {
		_, err := generateHelp("unknown")
		if err == nil {
			t.Error("Should return error for unknown command")
		}

		expectedError := "unknown command: unknown"
		if err.Error() != expectedError {
			t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
		}
	})

	t.Log("✓ Sistema de ayuda para subcomandos funciona correctamente")
}

// TestSubcommandCompletion - Auto-completado de subcomandos
func TestSubcommandCompletion(t *testing.T) {
	// Comandos disponibles
	availableCommands := []string{
		"create", "delete", "list", "update", "show", "help",
		"user", "project", "config", "deploy", "build", "test",
	}

	// Función de auto-completado
	autocomplete := func(partial string) []string {
		var matches []string

		for _, cmd := range availableCommands {
			if strings.HasPrefix(cmd, partial) {
				matches = append(matches, cmd)
			}
		}

		return matches
	}

	testCases := []struct {
		name     string
		partial  string
		expected []string
	}{
		{
			name:     "Empty prefix",
			partial:  "",
			expected: availableCommands,
		},
		{
			name:     "Single letter c",
			partial:  "c",
			expected: []string{"create", "config"},
		},
		{
			name:     "Prefix cr",
			partial:  "cr",
			expected: []string{"create"},
		},
		{
			name:     "Prefix de",
			partial:  "de",
			expected: []string{"delete", "deploy"},
		},
		{
			name:     "Prefix pro",
			partial:  "pro",
			expected: []string{"project"},
		},
		{
			name:     "No matches",
			partial:  "xyz",
			expected: []string{},
		},
		{
			name:     "Exact match",
			partial:  "list",
			expected: []string{"list"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			matches := autocomplete(tc.partial)

			// Verificar número de coincidencias
			if len(matches) != len(tc.expected) {
				t.Errorf("%s: expected %d matches, got %d", tc.name, len(tc.expected), len(matches))
			}

			// Verificar coincidencias específicas
			expectedSet := make(map[string]bool)
			for _, expected := range tc.expected {
				expectedSet[expected] = true
			}

			for _, match := range matches {
				if !expectedSet[match] {
					t.Errorf("%s: unexpected match '%s'", tc.name, match)
				}
				// Verificar que realmente coincide con el prefijo
				if !strings.HasPrefix(match, tc.partial) {
					t.Errorf("%s: match '%s' doesn't start with '%s'", tc.name, match, tc.partial)
				}
			}

			t.Logf("%s: partial='%s', matches=%v", tc.name, tc.partial, matches)
		})
	}

	t.Log("✓ Auto-completado de subcomandos funciona correctamente")
}

// TestSubcommandRegistry - Registro dinámico de subcomandos
func TestSubcommandRegistry(t *testing.T) {
	// Registro de comandos
	type CommandRegistry struct {
		commands map[string]func(args []string) error
	}

	// Crear nuevo registro
	newRegistry := func() *CommandRegistry {
		return &CommandRegistry{
			commands: make(map[string]func(args []string) error),
		}
	}

	// Métodos del registro
	register := func(registry *CommandRegistry, name string, handler func(args []string) error) {
		registry.commands[name] = handler
	}

	execute := func(registry *CommandRegistry, name string, args []string) error {
		handler, exists := registry.commands[name]
		if !exists {
			return fmt.Errorf("command not found: %s", name)
		}
		return handler(args)
	}

	listCommands := func(registry *CommandRegistry) []string {
		var commands []string
		for name := range registry.commands {
			commands = append(commands, name)
		}
		return commands
	}

	unregister := func(registry *CommandRegistry, name string) bool {
		if _, exists := registry.commands[name]; exists {
			delete(registry.commands, name)
			return true
		}
		return false
	}

	// Test registro
	t.Run("Command registration", func(t *testing.T) {
		registry := newRegistry()

		// Registrar comandos
		register(registry, "hello", func(args []string) error {
			return nil
		})

		register(registry, "echo", func(args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("echo requires arguments")
			}
			return nil
		})

		register(registry, "fail", func(args []string) error {
			return fmt.Errorf("intentional failure")
		})

		// Verificar que los comandos están registrados
		commands := listCommands(registry)
		expectedCommands := []string{"hello", "echo", "fail"}

		if len(commands) != len(expectedCommands) {
			t.Errorf("Expected %d commands, got %d", len(expectedCommands), len(commands))
		}

		for _, expected := range expectedCommands {
			found := false
			for _, cmd := range commands {
				if cmd == expected {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Command '%s' not found in registry", expected)
			}
		}

		t.Logf("Registered commands: %v", commands)
	})

	// Test ejecución
	t.Run("Command execution", func(t *testing.T) {
		registry := newRegistry()

		register(registry, "success", func(args []string) error {
			return nil
		})

		register(registry, "needsargs", func(args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("arguments required")
			}
			return nil
		})

		testCases := []struct {
			name        string
			command     string
			args        []string
			expectError bool
		}{
			{
				name:        "Successful execution",
				command:     "success",
				args:        []string{},
				expectError: false,
			},
			{
				name:        "Command with args success",
				command:     "needsargs",
				args:        []string{"arg1"},
				expectError: false,
			},
			{
				name:        "Command missing args",
				command:     "needsargs",
				args:        []string{},
				expectError: true,
			},
			{
				name:        "Unknown command",
				command:     "unknown",
				args:        []string{},
				expectError: true,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				err := execute(registry, tc.command, tc.args)
				hasError := err != nil

				if hasError != tc.expectError {
					t.Errorf("%s: expected error=%t, got error=%t (%v)", tc.name, tc.expectError, hasError, err)
				}

				t.Logf("%s: command=%s, args=%v, error=%v", tc.name, tc.command, tc.args, err)
			})
		}
	})

	// Test desregistro
	t.Run("Command unregistration", func(t *testing.T) {
		registry := newRegistry()

		register(registry, "temp", func(args []string) error { return nil })
		register(registry, "permanent", func(args []string) error { return nil })

		// Verificar que ambos están registrados
		commands := listCommands(registry)
		if len(commands) != 2 {
			t.Errorf("Expected 2 commands after registration, got %d", len(commands))
		}

		// Desregistrar comando existente
		if !unregister(registry, "temp") {
			t.Error("Should successfully unregister existing command")
		}

		// Verificar que se eliminó
		commands = listCommands(registry)
		if len(commands) != 1 {
			t.Errorf("Expected 1 command after unregistration, got %d", len(commands))
		}

		// Intentar desregistrar comando inexistente
		if unregister(registry, "nonexistent") {
			t.Error("Should not successfully unregister nonexistent command")
		}

		// Verificar que el comando permanente aún existe
		err := execute(registry, "permanent", []string{})
		if err != nil {
			t.Errorf("Permanent command should still be accessible: %v", err)
		}

		// Verificar que el comando temporal ya no existe
		err = execute(registry, "temp", []string{})
		if err == nil {
			t.Error("Temporary command should no longer be accessible")
		}

		t.Logf("Final commands after unregistration: %v", listCommands(registry))
	})

	t.Log("✓ Registro dinámico de subcomandos funciona correctamente")
}
