# Makefile para el proyecto de tests de Go
# Ayuda a rastrear el progreso y ejecutar tareas comunes

.PHONY: all test count status missing help clean clean-tests

# Variables simples para evitar problemas de sintaxis
SHELL = /bin/bash

# Target principal
all: status

# Mostrar estadísticas del proyecto
status:
	@echo "📊 Estado del Proyecto de Tests de Go"
	@echo "================================="
	@echo "✅ Tests completados: $$(find . -name main_test.go | wc -l)"
	@echo "📁 Total carpetas: $$(ls -1d */ | wc -l)"
	@echo "❌ Tests faltantes: $$(expr $$(ls -1d */ | wc -l) - $$(find . -name main_test.go | wc -l))"

# Contar tests
count: status

# Listar carpetas faltantes
missing:
	@echo "$(RED)📋 Carpetas sin tests:$(NC)"
	@echo "$(RED)=====================$(NC)"
	@for dir in */; do \
		if [ ! -f "$${dir}main_test.go" ]; then \
			echo "$(RED)❌ $${dir%/}$(NC)"; \
		fi; \
	done
	@echo ""
	@echo "$(YELLOW)Total faltantes: $(MISSING_DIRS)$(NC)"

# Listar carpetas completadas
completed:
	@echo "$(GREEN)📋 Carpetas con tests:$(NC)"
	@echo "$(GREEN)=====================$(NC)"
	@for dir in */; do \
		if [ -f "$${dir}main_test.go" ]; then \
			echo "$(GREEN)✅ $${dir%/}$(NC)"; \
		fi; \
	done
	@echo ""
	@echo "$(GREEN)Total completadas: $(COMPLETED_DIRS)$(NC)"

# Ejecutar todos los tests
test:
	@echo "$(BLUE)🧪 Ejecutando todos los tests...$(NC)"
	go test ./... -short

# Ejecutar tests con verbose
test-verbose:
	@echo "$(BLUE)🧪 Ejecutando tests con verbose...$(NC)"
	go test ./... -v -short

# Ejecutar solo tests que pasan
test-passing:
	@echo "$(BLUE)🧪 Ejecutando solo tests que pasan...$(NC)"
	go test ./... -short 2>&1 | grep -E "(ok|PASS)"

# Verificar errores de compilación
check:
	@echo "$(BLUE)🔍 Verificando errores de compilación...$(NC)"
	go build ./...

# Limpiar archivos temporales
clean:
	@echo "$(BLUE)🧹 Limpiando archivos temporales...$(NC)"
	find . -name "*.tmp" -delete
	find . -name "test_*.txt" -delete
	find . -name "*.test" -delete
	find . -name "*_test" -type f -delete
	rm -rf /tmp/go-test-*

# Limpiar solo archivos .test
clean-tests:
	@echo "$(BLUE)🧹 Limpiando archivos .test...$(NC)"
	@echo "Archivos .test encontrados:"
	@find . -name "*.test" -type f -print
	@find . -name "*.test" -type f -delete
	@echo "✅ Archivos .test eliminados"

# Mostrar progreso detallado
progress:
	@echo "$(BLUE)📊 Progreso Detallado$(NC)"
	@echo "$(BLUE)====================$(NC)"
	@echo ""
	@echo "$(GREEN)Categorías completadas:$(NC)"
	@if [ -f "arrays/main_test.go" ]; then echo "$(GREEN)✅ Arrays$(NC)"; fi
	@if [ -f "slices/main_test.go" ]; then echo "$(GREEN)✅ Slices$(NC)"; fi
	@if [ -f "maps/main_test.go" ]; then echo "$(GREEN)✅ Maps$(NC)"; fi
	@if [ -f "functions/main_test.go" ]; then echo "$(GREEN)✅ Functions$(NC)"; fi
	@if [ -f "channels/main_test.go" ]; then echo "$(GREEN)✅ Channels$(NC)"; fi
	@if [ -f "json/main_test.go" ]; then echo "$(GREEN)✅ JSON$(NC)"; fi
	@if [ -f "time/main_test.go" ]; then echo "$(GREEN)✅ Time$(NC)"; fi
	@if [ -f "errors/main_test.go" ]; then echo "$(GREEN)✅ Errors$(NC)"; fi
	@echo ""
	@echo "$(RED)Próximas a implementar:$(NC)"
	@if [ ! -f "enums/main_test.go" ]; then echo "$(RED)❌ Enums$(NC)"; fi
	@if [ ! -f "generics/main_test.go" ]; then echo "$(RED)❌ Generics$(NC)"; fi
	@if [ ! -f "regular-expressions/main_test.go" ]; then echo "$(RED)❌ Regular Expressions$(NC)"; fi
	@if [ ! -f "logging/main_test.go" ]; then echo "$(RED)❌ Logging$(NC)"; fi

# Crear template para nuevo test
template:
	@read -p "Nombre de la carpeta: " folder; \
	if [ ! -d "$$folder" ]; then \
		echo "$(RED)❌ La carpeta $$folder no existe$(NC)"; \
		exit 1; \
	fi; \
	if [ -f "$$folder/main_test.go" ]; then \
		echo "$(YELLOW)⚠️  El archivo $$folder/main_test.go ya existe$(NC)"; \
		exit 1; \
	fi; \
	echo "package main\n\nimport (\n\t\"testing\"\n)\n\n// Test$${folder^} - Description\nfunc Test$${folder^}(t *testing.T) {\n\t// TODO: Implement test\n\tt.Log(\"✅ $${folder} test placeholder\")\n}" > "$$folder/main_test.go"; \
	echo "$(GREEN)✅ Template creado en $$folder/main_test.go$(NC)"

# Ejecutar test de una carpeta específica
test-folder:
	@read -p "Carpeta a testear: " folder; \
	if [ ! -d "$$folder" ]; then \
		echo "$(RED)❌ La carpeta $$folder no existe$(NC)"; \
		exit 1; \
	fi; \
	echo "$(BLUE)🧪 Ejecutando tests de $$folder...$(NC)"; \
	go test ./$$folder/ -v

# Mostrar estadísticas de cobertura
coverage:
	@echo "$(BLUE)📊 Cobertura de tests por categoría:$(NC)"
	@echo "$(BLUE)===================================$(NC)"
	@echo ""
	@echo "$(BLUE)Fundamentos:$(NC)"
	@for cat in values variables constants functions; do \
		if [ -f "$$cat/main_test.go" ]; then \
			echo "$(GREEN)✅ $$cat$(NC)"; \
		else \
			echo "$(RED)❌ $$cat$(NC)"; \
		fi; \
	done
	@echo ""
	@echo "$(BLUE)Tipos de datos:$(NC)"
	@for cat in arrays slices maps structs interfaces pointers; do \
		if [ -f "$$cat/main_test.go" ]; then \
			echo "$(GREEN)✅ $$cat$(NC)"; \
		else \
			echo "$(RED)❌ $$cat$(NC)"; \
		fi; \
	done
	@echo ""
	@echo "$(BLUE)Concurrencia:$(NC)"
	@for cat in channels goroutines mutexes atomic-counters worker-pools; do \
		if [ -f "$$cat/main_test.go" ]; then \
			echo "$(GREEN)✅ $$cat$(NC)"; \
		else \
			echo "$(RED)❌ $$cat$(NC)"; \
		fi; \
	done

# Ayuda
help:
	@echo "$(BLUE)🔧 Comandos disponibles:$(NC)"
	@echo "$(BLUE)========================$(NC)"
	@echo "$(GREEN)make status$(NC)     - Mostrar estadísticas del proyecto"
	@echo "$(GREEN)make count$(NC)      - Alias para status"
	@echo "$(GREEN)make missing$(NC)    - Listar carpetas sin tests"
	@echo "$(GREEN)make completed$(NC)  - Listar carpetas con tests"
	@echo "$(GREEN)make test$(NC)       - Ejecutar todos los tests"
	@echo "$(GREEN)make test-verbose$(NC) - Tests con output detallado"
	@echo "$(GREEN)make test-passing$(NC) - Solo tests que pasan"
	@echo "$(GREEN)make check$(NC)      - Verificar compilación"
	@echo "$(GREEN)make clean$(NC)      - Limpiar archivos temporales y .test"
	@echo "$(GREEN)make clean-tests$(NC) - Limpiar solo archivos .test"
	@echo "$(GREEN)make progress$(NC)   - Progreso detallado por categorías"
	@echo "$(GREEN)make coverage$(NC)   - Cobertura por categorías"
	@echo "$(GREEN)make template$(NC)   - Crear template para nuevo test"
	@echo "$(GREEN)make test-folder$(NC) - Testear carpeta específica"
	@echo "$(GREEN)make help$(NC)       - Mostrar esta ayuda"

# Default target es mostrar ayuda
.DEFAULT_GOAL := help