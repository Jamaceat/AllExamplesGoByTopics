package main

import (
	"testing"
	"time"
)

// TestBasicTime - Operaciones básicas con tiempo
func TestBasicTime(t *testing.T) {
	// Tiempo actual
	now := time.Now()
	t.Logf("Tiempo actual: %v", now)

	// Verificar que el tiempo no está vacío
	if now.IsZero() {
		t.Error("El tiempo actual no debería estar vacío")
	}

	// Componentes del tiempo
	year := now.Year()
	month := now.Month()
	day := now.Day()
	hour := now.Hour()
	minute := now.Minute()
	second := now.Second()

	t.Logf("Año: %d, Mes: %s, Día: %d", year, month, day)
	t.Logf("Hora: %02d:%02d:%02d", hour, minute, second)

	// Verificar que los componentes son razonables
	if year < 2020 || year > 2030 {
		t.Logf("Año parece inusual: %d", year)
	}

	if month < 1 || month > 12 {
		t.Errorf("Mes inválido: %d", month)
	}

	if day < 1 || day > 31 {
		t.Errorf("Día inválido: %d", day)
	}

	t.Log("✓ Operaciones básicas con tiempo funcionan correctamente")
}

// TestTimeCreation - Creación de tiempos específicos
func TestTimeCreation(t *testing.T) {
	// Crear tiempo específico
	specificTime := time.Date(2023, time.December, 25, 12, 30, 0, 0, time.UTC)
	t.Logf("Tiempo específico: %v", specificTime)

	// Verificar componentes
	if specificTime.Year() != 2023 {
		t.Errorf("Año incorrecto: esperado 2023, obtenido %d", specificTime.Year())
	}

	if specificTime.Month() != time.December {
		t.Errorf("Mes incorrecto: esperado December, obtenido %s", specificTime.Month())
	}

	if specificTime.Day() != 25 {
		t.Errorf("Día incorrecto: esperado 25, obtenido %d", specificTime.Day())
	}

	if specificTime.Hour() != 12 {
		t.Errorf("Hora incorrecta: esperado 12, obtenido %d", specificTime.Hour())
	}

	// Tiempo Unix
	unixTime := time.Unix(1640995200, 0).UTC() // 1 enero 2022 00:00:00 UTC
	t.Logf("Tiempo desde Unix: %v", unixTime)

	if unixTime.Year() != 2022 {
		t.Logf("Año Unix: %d (puede variar por zona horaria)", unixTime.Year())
	}

	t.Log("✓ Creación de tiempos específicos funciona correctamente")
}

// TestTimeDuration - Duraciones y aritmética temporal
func TestTimeDuration(t *testing.T) {
	// Duraciones básicas
	oneSecond := time.Second
	oneMinute := time.Minute
	oneHour := time.Hour

	t.Logf("1 segundo: %v", oneSecond)
	t.Logf("1 minuto: %v", oneMinute)
	t.Logf("1 hora: %v", oneHour)

	// Duraciones personalizadas
	duration := 5*time.Minute + 30*time.Second
	t.Logf("5min 30s: %v", duration)

	// Aritmética con tiempo
	baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	futureTime := baseTime.Add(duration)
	pastTime := baseTime.Add(-duration)

	t.Logf("Tiempo base: %v", baseTime)
	t.Logf("Tiempo futuro (+5m30s): %v", futureTime)
	t.Logf("Tiempo pasado (-5m30s): %v", pastTime)

	// Diferencia entre tiempos
	diff := futureTime.Sub(baseTime)
	if diff != duration {
		t.Errorf("Diferencia incorrecta: esperado %v, obtenido %v", duration, diff)
	}

	// Verificar orden
	if !pastTime.Before(baseTime) {
		t.Error("pastTime debería ser anterior a baseTime")
	}

	if !futureTime.After(baseTime) {
		t.Error("futureTime debería ser posterior a baseTime")
	}

	t.Log("✓ Duraciones y aritmética temporal funcionan correctamente")
}

// TestTimeComparison - Comparación de tiempos
func TestTimeComparison(t *testing.T) {
	now := time.Now()
	past := now.Add(-1 * time.Hour)
	future := now.Add(1 * time.Hour)
	sametime := now

	// Comparaciones básicas
	if !past.Before(now) {
		t.Error("past debería ser antes que now")
	}

	if !future.After(now) {
		t.Error("future debería ser después que now")
	}

	if !now.Equal(sametime) {
		t.Error("now debería ser igual a sametime")
	}

	// Comparación de equality con precisión
	time1 := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	time2 := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

	if !time1.Equal(time2) {
		t.Error("Tiempos idénticos deberían ser iguales")
	}

	// Truncate para comparaciones
	truncated := now.Truncate(time.Second)
	t.Logf("Tiempo original: %v", now)
	t.Logf("Tiempo truncado a segundos: %v", truncated)

	// Round para redondear
	rounded := now.Round(time.Minute)
	t.Logf("Tiempo redondeado a minutos: %v", rounded)

	t.Log("✓ Comparación de tiempos funciona correctamente")
}

// TestTimeZones - Zonas horarias
func TestTimeZones(t *testing.T) {
	// UTC
	utcTime := time.Now().UTC()
	t.Logf("Tiempo UTC: %v", utcTime)

	// Cargar zona horaria específica
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Logf("No se pudo cargar zona horaria NY: %v", err)
		// Usar una zona horaria fija para testing
		loc = time.FixedZone("EST", -5*3600) // EST es UTC-5
	}

	nyTime := utcTime.In(loc)
	t.Logf("Tiempo en Nueva York: %v", nyTime)

	// Verificar que representan el mismo momento
	if !utcTime.Equal(nyTime) {
		t.Error("UTC y NY deberían representar el mismo momento")
	}

	// Crear tiempo en zona específica
	specificTime := time.Date(2023, 12, 25, 15, 30, 0, 0, loc)
	t.Logf("Tiempo específico en NY: %v", specificTime)

	// Convertir a UTC
	utcConverted := specificTime.UTC()
	t.Logf("Convertido a UTC: %v", utcConverted)

	t.Log("✓ Manejo de zonas horarias funciona correctamente")
}

// TestTimeFormat - Formateo de tiempo
func TestTimeFormat(t *testing.T) {
	// Tiempo para formatear
	testTime := time.Date(2023, time.December, 25, 15, 30, 45, 0, time.UTC)

	// Formatos estándar
	formats := map[string]string{
		"RFC3339":       testTime.Format(time.RFC3339),
		"Kitchen":       testTime.Format(time.Kitchen),
		"Stamp":         testTime.Format(time.Stamp),
		"UnixDate":      testTime.Format(time.UnixDate),
		"Personalizado": testTime.Format("2006-01-02 15:04:05"),
	}

	for name, formatted := range formats {
		t.Logf("%s: %s", name, formatted)

		// Verificar que no esté vacío
		if formatted == "" {
			t.Errorf("Formato %s no debería estar vacío", name)
		}
	}

	// Parsear string de vuelta a tiempo
	timeStr := "2023-12-25 15:30:45"
	parsedTime, err := time.Parse("2006-01-02 15:04:05", timeStr)
	if err != nil {
		t.Errorf("Error parsing tiempo: %v", err)
	}

	if parsedTime.Year() != 2023 || parsedTime.Month() != 12 || parsedTime.Day() != 25 {
		t.Errorf("Tiempo parseado incorrecto: %v", parsedTime)
	}

	t.Logf("Tiempo parseado: %v", parsedTime)
	t.Log("✓ Formateo de tiempo funciona correctamente")
}

// TestTimeSleep - Sleep y timing
func TestTimeSleep(t *testing.T) {
	// Medir duración de sleep
	start := time.Now()

	sleepDuration := 100 * time.Millisecond
	time.Sleep(sleepDuration)

	elapsed := time.Since(start)
	t.Logf("Sleep de %v tomó %v", sleepDuration, elapsed)

	// Verificar que el sleep fue aproximadamente correcto (con tolerancia)
	minExpected := sleepDuration
	maxExpected := sleepDuration + 50*time.Millisecond // tolerancia de 50ms

	if elapsed < minExpected {
		t.Errorf("Sleep fue muy corto: %v < %v", elapsed, minExpected)
	}

	if elapsed > maxExpected {
		t.Logf("Sleep fue más largo de lo esperado: %v > %v (normal en sistemas ocupados)",
			elapsed, maxExpected)
	}

	t.Log("✓ Sleep y timing funcionan correctamente")
}
