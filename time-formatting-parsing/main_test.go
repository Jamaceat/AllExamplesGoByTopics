package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestBasicTimeFormatting - Formateo básico de tiempo
func TestBasicTimeFormatting(t *testing.T) {
	// Tiempo de referencia para tests
	referenceTime := time.Date(2023, 6, 15, 14, 30, 45, 123456789, time.UTC)
	
	t.Run("Standard formats", func(t *testing.T) {
		testCases := []struct {
			layout   string
			expected string
		}{
			{time.RFC3339, "2023-06-15T14:30:45Z"},
			{time.RFC822, "15 Jun 23 14:30 UTC"},
			{time.Kitchen, "2:30PM"},
			{time.Stamp, "Jun 15 14:30:45"},
			{"2006-01-02", "2023-06-15"},
			{"15:04:05", "14:30:45"},
			{"January 2, 2006", "June 15, 2023"},
			{"Mon Jan 2 15:04:05 2006", "Thu Jun 15 14:30:45 2023"},
		}
		
		for _, tc := range testCases {
			result := referenceTime.Format(tc.layout)
			if result != tc.expected {
				t.Errorf("Format %q: expected %q, got %q", tc.layout, tc.expected, result)
			}
		}
		
		t.Log("Standard formats work correctly")
	})
	
	t.Run("Custom formats", func(t *testing.T) {
		testCases := []struct {
			name     string
			layout   string
			expected string
		}{
			{"ISO date", "2006-01-02", "2023-06-15"},
			{"US format", "01/02/2006", "06/15/2023"},
			{"European format", "02/01/2006", "15/06/2023"},
			{"Time only", "15:04", "14:30"},
			{"12-hour format", "3:04 PM", "2:30 PM"},
			{"Full timestamp", "2006-01-02 15:04:05", "2023-06-15 14:30:45"},
			{"With milliseconds", "2006-01-02 15:04:05.000", "2023-06-15 14:30:45.123"},
			{"Weekday and month", "Monday, January 2", "Thursday, June 15"},
		}
		
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				result := referenceTime.Format(tc.layout)
				if result != tc.expected {
					t.Errorf("Expected %q, got %q", tc.expected, result)
				}
			})
		}
	})
	
	t.Run("Timezone formatting", func(t *testing.T) {
		// Crear tiempo en diferentes zonas horarias
		utcTime := time.Date(2023, 6, 15, 14, 30, 45, 0, time.UTC)
		
		// Nueva York (UTC-4 en verano)
		nyLocation, err := time.LoadLocation("America/New_York")
		if err != nil {
			t.Skipf("Cannot load New York timezone: %v", err)
		}
		nyTime := utcTime.In(nyLocation)
		
		// Tokio (UTC+9)
		tokyoLocation, err := time.LoadLocation("Asia/Tokyo")
		if err != nil {
			t.Skipf("Cannot load Tokyo timezone: %v", err)
		}
		tokyoTime := utcTime.In(tokyoLocation)
		
		// Formatear con zona horaria
		layout := "2006-01-02 15:04:05 MST"
		
		utcFormatted := utcTime.Format(layout)
		nyFormatted := nyTime.Format(layout)
		tokyoFormatted := tokyoTime.Format(layout)
		
		t.Logf("UTC: %s", utcFormatted)
		t.Logf("New York: %s", nyFormatted)
		t.Logf("Tokyo: %s", tokyoFormatted)
		
		// Verificar que contienen diferentes zonas horarias
		if !strings.Contains(utcFormatted, "UTC") {
			t.Error("UTC time should contain UTC timezone")
		}
		
		// Los tiempos deben ser diferentes debido a las zonas horarias
		if utcFormatted == nyFormatted {
			t.Error("UTC and NY times should be different")
		}
	})
	
	t.Log("✓ Formateo básico de tiempo funciona correctamente")
}

// TestTimeParsingBasic - Parsing básico de tiempo
func TestTimeParsingBasic(t *testing.T) {
	t.Run("Standard format parsing", func(t *testing.T) {
		testCases := []struct {
			layout    string
			timeStr   string
			expected  time.Time
		}{
			{
				layout:   time.RFC3339,
				timeStr:  "2023-06-15T14:30:45Z",
				expected: time.Date(2023, 6, 15, 14, 30, 45, 0, time.UTC),
			},
			{
				layout:   "2006-01-02",
				timeStr:  "2023-06-15",
				expected: time.Date(2023, 6, 15, 0, 0, 0, 0, time.UTC),
			},
			{
				layout:   "15:04:05",
				timeStr:  "14:30:45",
				expected: time.Date(0, 1, 1, 14, 30, 45, 0, time.UTC),
			},
			{
				layout:   "2006-01-02 15:04:05",
				timeStr:  "2023-06-15 14:30:45",
				expected: time.Date(2023, 6, 15, 14, 30, 45, 0, time.UTC),
			},
		}
		
		for _, tc := range testCases {
			parsed, err := time.Parse(tc.layout, tc.timeStr)
			if err != nil {
				t.Errorf("Failed to parse %q with layout %q: %v", tc.timeStr, tc.layout, err)
				continue
			}
			
			if !parsed.Equal(tc.expected) {
				t.Errorf("Parse %q: expected %v, got %v", tc.timeStr, tc.expected, parsed)
			}
		}
		
		t.Log("Standard format parsing works correctly")
	})
	
	t.Run("Custom format parsing", func(t *testing.T) {
		testCases := []struct {
			name     string
			layout   string
			timeStr  string
			validate func(time.Time) bool
		}{
			{
				name:    "US date format",
				layout:  "01/02/2006",
				timeStr: "06/15/2023",
				validate: func(t time.Time) bool {
					return t.Year() == 2023 && t.Month() == 6 && t.Day() == 15
				},
			},
			{
				name:    "12-hour format",
				layout:  "3:04 PM",
				timeStr: "2:30 PM",
				validate: func(t time.Time) bool {
					return t.Hour() == 14 && t.Minute() == 30
				},
			},
			{
				name:    "Month name format",
				layout:  "January 2, 2006",
				timeStr: "June 15, 2023",
				validate: func(t time.Time) bool {
					return t.Year() == 2023 && t.Month() == time.June && t.Day() == 15
				},
			},
		}
		
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				parsed, err := time.Parse(tc.layout, tc.timeStr)
				if err != nil {
					t.Errorf("Failed to parse %q: %v", tc.timeStr, err)
					return
				}
				
				if !tc.validate(parsed) {
					t.Errorf("Validation failed for parsed time: %v", parsed)
				}
			})
		}
	})
	
	t.Run("Timezone parsing", func(t *testing.T) {
		testCases := []struct {
			name    string
			layout  string
			timeStr string
		}{
			{
				name:    "RFC3339 with timezone",
				layout:  time.RFC3339,
				timeStr: "2023-06-15T14:30:45+05:30",
			},
			{
				name:    "RFC822 with timezone",
				layout:  time.RFC822,
				timeStr: "15 Jun 23 14:30 EST",
			},
			{
				name:    "Custom with timezone",
				layout:  "2006-01-02 15:04:05 MST",
				timeStr: "2023-06-15 14:30:45 UTC",
			},
		}
		
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				parsed, err := time.Parse(tc.layout, tc.timeStr)
				if err != nil {
					t.Errorf("Failed to parse %q: %v", tc.timeStr, err)
					return
				}
				
				// Verificar que se parseó correctamente
				if parsed.IsZero() {
					t.Error("Parsed time should not be zero")
				}
				
				t.Logf("Parsed %q as %v", tc.timeStr, parsed)
			})
		}
	})
	
	t.Log("✓ Parsing básico de tiempo funciona correctamente")
}

// TestAdvancedTimeFormatting - Formateo avanzado de tiempo
func TestAdvancedTimeFormatting(t *testing.T) {
	t.Run("Milliseconds and nanoseconds", func(t *testing.T) {
		timeWithNanos := time.Date(2023, 6, 15, 14, 30, 45, 123456789, time.UTC)
		
		testCases := []struct {
			name     string
			layout   string
			expected string
		}{
			{"Milliseconds", "15:04:05.000", "14:30:45.123"},
			{"Microseconds", "15:04:05.000000", "14:30:45.123456"},
			{"Nanoseconds", "15:04:05.000000000", "14:30:45.123456789"},
			{"Fractional seconds", "15:04:05.999999999", "14:30:45.123456789"},
		}
		
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				result := timeWithNanos.Format(tc.layout)
				if result != tc.expected {
					t.Errorf("Expected %q, got %q", tc.expected, result)
				}
			})
		}
	})
	
	t.Run("Weekday and day of year", func(t *testing.T) {
		testTime := time.Date(2023, 6, 15, 14, 30, 45, 0, time.UTC) // Thursday
		
		testCases := []struct {
			layout   string
			expected string
		}{
			{"Monday", "Thursday"},
			{"Mon", "Thu"},
			{"002", "166"}, // Day of year (June 15 is day 166 in 2023)
			{"Monday, January 2, 2006", "Thursday, June 15, 2023"},
		}
		
		for _, tc := range testCases {
			result := testTime.Format(tc.layout)
			if result != tc.expected {
				t.Errorf("Format %q: expected %q, got %q", tc.layout, tc.expected, result)
			}
		}
	})
	
	t.Run("AM/PM and 12-hour formats", func(t *testing.T) {
		testCases := []struct {
			hour     int
			minute   int
			layout   string
			expected string
		}{
			{0, 0, "3:04 PM", "12:00 AM"},
			{1, 30, "3:04 PM", "1:30 AM"},
			{12, 0, "3:04 PM", "12:00 PM"},
			{13, 45, "3:04 PM", "1:45 PM"},
			{23, 59, "3:04 PM", "11:59 PM"},
			{14, 30, "15:04", "14:30"},
		}
		
		for _, tc := range testCases {
			testTime := time.Date(2023, 6, 15, tc.hour, tc.minute, 0, 0, time.UTC)
			result := testTime.Format(tc.layout)
			
			if result != tc.expected {
				t.Errorf("Time %02d:%02d with layout %q: expected %q, got %q", 
					tc.hour, tc.minute, tc.layout, tc.expected, result)
			}
		}
	})
	
	t.Run("Timezone offset formats", func(t *testing.T) {
		// Crear tiempo con offset específico
		location := time.FixedZone("Custom", 5*3600+30*60) // +05:30
		testTime := time.Date(2023, 6, 15, 14, 30, 45, 0, location)
		
		testCases := []struct {
			layout   string
			expected string
		}{
			{"-0700", "+0530"},
			{"-07:00", "+05:30"},
			{"MST", "Custom"},
		}
		
		for _, tc := range testCases {
			result := testTime.Format(tc.layout)
			if result != tc.expected {
				t.Errorf("Timezone format %q: expected %q, got %q", tc.layout, tc.expected, result)
			}
		}
	})
	
	t.Log("✓ Formateo avanzado de tiempo funciona correctamente")
}

// TestAdvancedTimeParsing - Parsing avanzado de tiempo
func TestAdvancedTimeParsing(t *testing.T) {
	t.Run("ParseInLocation", func(t *testing.T) {
		// Parsing en zona horaria específica
		location, err := time.LoadLocation("America/New_York")
		if err != nil {
			t.Skipf("Cannot load New York timezone: %v", err)
		}
		
		timeStr := "2023-06-15 14:30:45"
		layout := "2006-01-02 15:04:05"
		
		// Parse en UTC vs Parse en NY
		utcTime, err := time.Parse(layout, timeStr)
		if err != nil {
			t.Fatalf("Failed to parse in UTC: %v", err)
		}
		
		nyTime, err := time.ParseInLocation(layout, timeStr, location)
		if err != nil {
			t.Fatalf("Failed to parse in NY location: %v", err)
		}
		
		// Los tiempos deben ser diferentes
		if utcTime.Equal(nyTime) {
			t.Error("UTC and NY parsed times should be different")
		}
		
		// Verificar zonas horarias
		if utcTime.Location() != time.UTC {
			t.Error("UTC parsed time should be in UTC")
		}
		
		if nyTime.Location() != location {
			t.Error("NY parsed time should be in NY location")
		}
		
		t.Logf("UTC parsed: %v", utcTime)
		t.Logf("NY parsed: %v", nyTime)
	})
	
	t.Run("Flexible parsing", func(t *testing.T) {
		// Diferentes formatos de la misma fecha
		dateFormats := []struct {
			layout  string
			timeStr string
		}{
			{"2006-01-02", "2023-06-15"},
			{"01/02/2006", "06/15/2023"},
			{"02/01/2006", "15/06/2023"},
			{"January 2, 2006", "June 15, 2023"},
			{"Jan 2, 2006", "Jun 15, 2023"},
			{"2 January 2006", "15 June 2023"},
		}
		
		expectedDate := time.Date(2023, 6, 15, 0, 0, 0, 0, time.UTC)
		
		for _, format := range dateFormats {
			parsed, err := time.Parse(format.layout, format.timeStr)
			if err != nil {
				t.Errorf("Failed to parse %q with layout %q: %v", format.timeStr, format.layout, err)
				continue
			}
			
			// Comparar solo la fecha (ignorar tiempo)
			if parsed.Year() != expectedDate.Year() ||
				parsed.Month() != expectedDate.Month() ||
				parsed.Day() != expectedDate.Day() {
				t.Errorf("Date mismatch for %q: expected %v, got %v", 
					format.timeStr, expectedDate, parsed)
			}
		}
	})
	
	t.Run("Parsing with milliseconds", func(t *testing.T) {
		testCases := []struct {
			layout    string
			timeStr   string
			expectNs  int
		}{
			{"15:04:05.000", "14:30:45.123", 123000000},
			{"15:04:05.000000", "14:30:45.123456", 123456000},
			{"15:04:05.000000000", "14:30:45.123456789", 123456789},
		}
		
		for _, tc := range testCases {
			parsed, err := time.Parse(tc.layout, tc.timeStr)
			if err != nil {
				t.Errorf("Failed to parse %q: %v", tc.timeStr, err)
				continue
			}
			
			if parsed.Nanosecond() != tc.expectNs {
				t.Errorf("Nanoseconds for %q: expected %d, got %d", 
					tc.timeStr, tc.expectNs, parsed.Nanosecond())
			}
		}
	})
	
	t.Run("Error handling in parsing", func(t *testing.T) {
		// Casos que deben fallar
		errorCases := []struct {
			layout  string
			timeStr string
		}{
			{"2006-01-02", "invalid-date"},
			{"15:04:05", "25:00:00"}, // Hora inválida
			{"2006-01-02", "2023-13-01"}, // Mes inválido
			{"January 2, 2006", "February 30, 2023"}, // Día inválido
		}
		
		for _, tc := range errorCases {
			_, err := time.Parse(tc.layout, tc.timeStr)
			if err == nil {
				t.Errorf("Should fail to parse invalid time %q", tc.timeStr)
			}
		}
		
		t.Log("Error handling works correctly")
	})
	
	t.Log("✓ Parsing avanzado de tiempo funciona correctamente")
}

// TestTimeRoundTrip - Formateo y parsing de ida y vuelta
func TestTimeRoundTrip(t *testing.T) {
	t.Run("Round trip formatting", func(t *testing.T) {
		originalTime := time.Date(2023, 6, 15, 14, 30, 45, 123456789, time.UTC)
		
		layouts := []string{
			time.RFC3339,
			time.RFC3339Nano,
			"2006-01-02 15:04:05",
			"2006-01-02 15:04:05.000000000",
			"January 2, 2006 3:04:05 PM",
		}
		
		for _, layout := range layouts {
			// Format -> Parse -> Compare
			formatted := originalTime.Format(layout)
			parsed, err := time.Parse(layout, formatted)
			if err != nil {
				t.Errorf("Failed to parse formatted time with layout %q: %v", layout, err)
				continue
			}
			
			// La precisión puede perderse dependiendo del layout
			if layout == "2006-01-02 15:04:05" {
				// Sin nanosegundos, comparar hasta segundos
				if !parsed.Truncate(time.Second).Equal(originalTime.Truncate(time.Second)) {
					t.Errorf("Round trip failed for %q (second precision)", layout)
				}
			} else if strings.Contains(layout, ".000000000") {
				// Con nanosegundos completos
				if !parsed.Equal(originalTime) {
					t.Errorf("Round trip failed for %q (nano precision): original=%v, parsed=%v", 
						layout, originalTime, parsed)
				}
			}
			
			t.Logf("Round trip OK for %q: %s", layout, formatted)
		}
	})
	
	t.Run("Timezone round trip", func(t *testing.T) {
		// Test con diferentes zonas horarias
		locations := []string{"UTC", "America/New_York", "Asia/Tokyo", "Europe/London"}
		
		for _, locName := range locations {
			var loc *time.Location
			var err error
			
			if locName == "UTC" {
				loc = time.UTC
			} else {
				loc, err = time.LoadLocation(locName)
				if err != nil {
					t.Logf("Skipping %s: %v", locName, err)
					continue
				}
			}
			
			originalTime := time.Date(2023, 6, 15, 14, 30, 45, 0, loc)
			
			// Format con zona horaria
			layout := "2006-01-02 15:04:05 MST"
			formatted := originalTime.Format(layout)
			
			// Parse de vuelta
			parsed, err := time.Parse(layout, formatted)
			if err != nil {
				t.Errorf("Failed to parse %q: %v", formatted, err)
				continue
			}
			
			// Convertir ambos a UTC para comparar
			if !parsed.UTC().Equal(originalTime.UTC()) {
				t.Errorf("Timezone round trip failed for %s", locName)
			}
			
			t.Logf("Timezone round trip OK for %s: %s", locName, formatted)
		}
	})
	
	t.Log("✓ Formateo y parsing de ida y vuelta funciona correctamente")
}

// TestTimeFormattingEdgeCases - Casos extremos en formateo de tiempo
func TestTimeFormattingEdgeCases(t *testing.T) {
	t.Run("Zero time", func(t *testing.T) {
		zeroTime := time.Time{}
		
		layouts := []string{
			"2006-01-02",
			"15:04:05",
			time.RFC3339,
		}
		
		for _, layout := range layouts {
			result := zeroTime.Format(layout)
			t.Logf("Zero time with %q: %s", layout, result)
			
			// Parsing de vuelta
			parsed, err := time.Parse(layout, result)
			if err != nil {
				t.Errorf("Failed to parse zero time result: %v", err)
			} else {
				t.Logf("Parsed zero time: %v", parsed)
			}
		}
	})
	
	t.Run("Leap year handling", func(t *testing.T) {
		// 29 de febrero en año bisiesto
		leapYear := time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC)
		
		formatted := leapYear.Format("2006-01-02")
		expected := "2024-02-29"
		
		if formatted != expected {
			t.Errorf("Leap year date: expected %s, got %s", expected, formatted)
		}
		
		// Parse de vuelta
		parsed, err := time.Parse("2006-01-02", formatted)
		if err != nil {
			t.Errorf("Failed to parse leap year date: %v", err)
		}
		
		if !parsed.Equal(leapYear.Truncate(24 * time.Hour)) {
			t.Error("Leap year round trip failed")
		}
	})
	
	t.Run("Year boundaries", func(t *testing.T) {
		testTimes := []time.Time{
			time.Date(1999, 12, 31, 23, 59, 59, 0, time.UTC), // Fin del milenio
			time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),      // Inicio del milenio
			time.Date(2038, 1, 19, 3, 14, 7, 0, time.UTC),    // Unix timestamp límite (32-bit)
		}
		
		layout := "2006-01-02 15:04:05"
		
		for i, testTime := range testTimes {
			formatted := testTime.Format(layout)
			parsed, err := time.Parse(layout, formatted)
			if err != nil {
				t.Errorf("Failed to parse boundary time %d: %v", i, err)
				continue
			}
			
			if !parsed.Equal(testTime) {
				t.Errorf("Boundary time %d round trip failed", i)
			}
			
			t.Logf("Boundary time %d OK: %s", i, formatted)
		}
	})
	
	t.Run("Maximum precision", func(t *testing.T) {
		// Tiempo con máxima precisión de nanosegundos
		maxPrecisionTime := time.Date(2023, 6, 15, 14, 30, 45, 999999999, time.UTC)
		
		layout := "2006-01-02 15:04:05.000000000"
		formatted := maxPrecisionTime.Format(layout)
		expected := "2023-06-15 14:30:45.999999999"
		
		if formatted != expected {
			t.Errorf("Max precision: expected %s, got %s", expected, formatted)
		}
		
		// Parse de vuelta
		parsed, err := time.Parse(layout, formatted)
		if err != nil {
			t.Errorf("Failed to parse max precision time: %v", err)
		}
		
		if !parsed.Equal(maxPrecisionTime) {
			t.Error("Max precision round trip failed")
		}
		
		t.Logf("Max precision formatting: %s", formatted)
	})
	
	t.Log("✓ Casos extremos en formateo funcionan correctamente")
}

// TestTimeFormattingBestPractices - Mejores prácticas
func TestTimeFormattingBestPractices(t *testing.T) {
	t.Run("ISO 8601 compliance", func(t *testing.T) {
		testTime := time.Date(2023, 6, 15, 14, 30, 45, 123456789, time.UTC)
		
		// Diferentes variantes de ISO 8601
		iso8601Formats := []struct {
			name   string
			layout string
		}{
			{"Basic date", "2006-01-02"},
			{"Basic datetime", "2006-01-02T15:04:05Z"},
			{"With milliseconds", "2006-01-02T15:04:05.000Z"},
			{"With microseconds", "2006-01-02T15:04:05.000000Z"},
			{"RFC3339", time.RFC3339},
			{"RFC3339Nano", time.RFC3339Nano},
		}
		
		for _, format := range iso8601Formats {
			formatted := testTime.Format(format.layout)
			t.Logf("ISO 8601 %s: %s", format.name, formatted)
			
			// Verificar que se puede parsear de vuelta
			_, err := time.Parse(format.layout, formatted)
			if err != nil {
				t.Errorf("ISO 8601 %s not parseable: %v", format.name, err)
			}
		}
	})
	
	t.Run("Database compatible formats", func(t *testing.T) {
		testTime := time.Date(2023, 6, 15, 14, 30, 45, 123456000, time.UTC)
		
		dbFormats := []struct {
			name   string
			layout string
		}{
			{"MySQL DATETIME", "2006-01-02 15:04:05"},
			{"PostgreSQL", "2006-01-02 15:04:05.000000"},
			{"SQLite", "2006-01-02 15:04:05"},
			{"ISO for DB", "2006-01-02T15:04:05"},
		}
		
		for _, format := range dbFormats {
			formatted := testTime.Format(format.layout)
			t.Logf("DB %s: %s", format.name, formatted)
		}
	})
	
	t.Run("Human readable formats", func(t *testing.T) {
		testTime := time.Date(2023, 6, 15, 14, 30, 45, 0, time.UTC)
		
		humanFormats := []struct {
			name   string
			layout string
		}{
			{"US format", "January 2, 2006 3:04 PM"},
			{"European format", "2 January 2006 15:04"},
			{"Casual", "Mon Jan 2 15:04"},
			{"Date only", "Monday, January 2, 2006"},
			{"Time only", "3:04:05 PM"},
		}
		
		for _, format := range humanFormats {
			formatted := testTime.Format(format.layout)
			t.Logf("Human %s: %s", format.name, formatted)
		}
	})
	
	t.Run("API response formats", func(t *testing.T) {
		testTime := time.Date(2023, 6, 15, 14, 30, 45, 123456789, time.UTC)
		
		// Formateo para diferentes tipos de APIs
		formats := map[string]string{
			"REST API (ISO)":     testTime.Format(time.RFC3339),
			"REST API (Unix)":    fmt.Sprintf("%d", testTime.Unix()),
			"GraphQL":           testTime.Format(time.RFC3339Nano),
			"JSON":              testTime.Format(time.RFC3339),
			"CSV export":        testTime.Format("2006-01-02 15:04:05"),
		}
		
		for apiType, formatted := range formats {
			t.Logf("%s: %s", apiType, formatted)
		}
	})
	
	t.Log("✓ Mejores prácticas de formateo implementadas correctamente")
}