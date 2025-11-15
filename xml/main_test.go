package main

import (
	"encoding/xml"
	"strings"
	"testing"
)

// Book struct para XML
type Book struct {
	XMLName xml.Name `xml:"book"`
	ID      string   `xml:"id,attr"`
	Title   string   `xml:"title"`
	Author  Author   `xml:"author"`
	Year    int      `xml:"year"`
	Pages   int      `xml:"pages,omitempty"`
}

// Author struct anidado
type Author struct {
	Name  string `xml:"name"`
	Email string `xml:"email,omitempty"`
}

// Library struct con slice de books
type Library struct {
	XMLName xml.Name `xml:"library"`
	Name    string   `xml:"name,attr"`
	Books   []Book   `xml:"book"`
}

// TestXMLBasic - XML básico
func TestXMLBasic(t *testing.T) {
	// Struct a XML (Marshal)
	book := Book{
		ID:    "1",
		Title: "Go Programming",
		Author: Author{
			Name:  "John Doe",
			Email: "john@example.com",
		},
		Year:  2023,
		Pages: 250,
	}

	xmlData, err := xml.MarshalIndent(book, "", "  ")
	if err != nil {
		t.Errorf("Failed to marshal XML: %v", err)
		return
	}

	xmlStr := string(xmlData)
	t.Logf("XML marshaled:\n%s", xmlStr)

	// Verificar elementos básicos
	if !strings.Contains(xmlStr, "Go Programming") {
		t.Error("XML should contain book title")
	}
	if !strings.Contains(xmlStr, "John Doe") {
		t.Error("XML should contain author name")
	}
	if !strings.Contains(xmlStr, `id="1"`) {
		t.Error("XML should contain id attribute")
	}

	// XML a struct (Unmarshal)
	var decodedBook Book
	err = xml.Unmarshal(xmlData, &decodedBook)
	if err != nil {
		t.Errorf("Failed to unmarshal XML: %v", err)
		return
	}

	// Verificar datos decodificados
	if decodedBook.ID != book.ID {
		t.Errorf("ID mismatch: expected %s, got %s", book.ID, decodedBook.ID)
	}
	if decodedBook.Title != book.Title {
		t.Errorf("Title mismatch: expected %s, got %s", book.Title, decodedBook.Title)
	}
	if decodedBook.Author.Name != book.Author.Name {
		t.Errorf("Author name mismatch: expected %s, got %s",
			book.Author.Name, decodedBook.Author.Name)
	}
	if decodedBook.Year != book.Year {
		t.Errorf("Year mismatch: expected %d, got %d", book.Year, decodedBook.Year)
	}

	t.Logf("Decoded book: %+v", decodedBook)
	t.Log("✓ XML básico funciona correctamente")
}

// TestXMLAttributes - Atributos XML
func TestXMLAttributes(t *testing.T) {
	book := Book{
		ID:    "book-123",
		Title: "XML Guide",
		Author: Author{
			Name: "Jane Smith",
		},
		Year: 2024,
	}

	xmlData, err := xml.MarshalIndent(book, "", "  ")
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
		return
	}

	xmlStr := string(xmlData)
	t.Logf("XML with attributes:\n%s", xmlStr)

	// Verificar atributo id
	if !strings.Contains(xmlStr, `id="book-123"`) {
		t.Error("XML should contain id attribute")
	}

	// Verificar que XMLName no aparece como elemento
	if strings.Contains(xmlStr, "<XMLName>") {
		t.Error("XMLName should not appear as element")
	}

	// Decodificar y verificar atributo
	var decoded Book
	err = xml.Unmarshal(xmlData, &decoded)
	if err != nil {
		t.Errorf("Failed to unmarshal: %v", err)
		return
	}

	if decoded.ID != "book-123" {
		t.Errorf("Attribute not decoded correctly: expected 'book-123', got '%s'", decoded.ID)
	}

	t.Log("✓ Atributos XML funcionan correctamente")
}

// TestXMLOmitEmpty - Omitir campos vacíos
func TestXMLOmitEmpty(t *testing.T) {
	// Book sin Pages (debería omitirse) y sin email en Author
	book := Book{
		ID:    "2",
		Title: "Short Book",
		Author: Author{
			Name: "Anonymous",
			// Email omitido
		},
		Year: 2023,
		// Pages omitido (valor cero)
	}

	xmlData, err := xml.MarshalIndent(book, "", "  ")
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
		return
	}

	xmlStr := string(xmlData)
	t.Logf("XML with omitempty:\n%s", xmlStr)

	// Verificar que pages no está presente
	if strings.Contains(xmlStr, "<pages>0</pages>") {
		t.Error("Pages with zero value should be omitted")
	}

	// Verificar que email no está presente
	if strings.Contains(xmlStr, "<email>") {
		t.Error("Empty email should be omitted")
	}

	// Pero title y name sí deben estar
	if !strings.Contains(xmlStr, "Short Book") || !strings.Contains(xmlStr, "Anonymous") {
		t.Error("Required fields should be present")
	}

	t.Log("✓ XML omitempty funciona correctamente")
}

// TestXMLArray - Arrays/slices en XML
func TestXMLArray(t *testing.T) {
	const basicBookTitle = "Go Basics"

	library := Library{
		Name: "City Library",
		Books: []Book{
			{
				ID:     "1",
				Title:  basicBookTitle,
				Author: Author{Name: "Alice"},
				Year:   2023,
			},
			{
				ID:     "2",
				Title:  "Advanced Go",
				Author: Author{Name: "Bob"},
				Year:   2024,
			},
		},
	}

	xmlData, err := xml.MarshalIndent(library, "", "  ")
	if err != nil {
		t.Errorf("Failed to marshal library: %v", err)
		return
	}

	xmlStr := string(xmlData)
	t.Logf("XML with array:\n%s", xmlStr)

	// Verificar estructura
	if !strings.Contains(xmlStr, `name="City Library"`) {
		t.Error("Library name attribute missing")
	}

	// Verificar que ambos libros están presentes
	if !strings.Contains(xmlStr, basicBookTitle) || !strings.Contains(xmlStr, "Advanced Go") {
		t.Error("Books missing from XML")
	}

	// Contar elementos book
	bookCount := strings.Count(xmlStr, "<book ")
	if bookCount != 2 {
		t.Errorf("Expected 2 book elements, found %d", bookCount)
	}

	// Decodificar de vuelta
	var decodedLibrary Library
	err = xml.Unmarshal(xmlData, &decodedLibrary)
	if err != nil {
		t.Errorf("Failed to unmarshal library: %v", err)
		return
	}

	// Verificar datos decodificados
	if decodedLibrary.Name != "City Library" {
		t.Error("Library name not decoded correctly")
	}
	if len(decodedLibrary.Books) != 2 {
		t.Errorf("Expected 2 books, got %d", len(decodedLibrary.Books))
	}
	if decodedLibrary.Books[0].Title != basicBookTitle {
		t.Error("First book title incorrect")
	}

	t.Logf("Decoded library: %+v", decodedLibrary)
	t.Log("✓ XML arrays funcionan correctamente")
}

// TestXMLRawData - Datos XML crudos
func TestXMLRawData(t *testing.T) {
	xmlInput := `<book id="3">
		<title>XML Processing</title>
		<author>
			<name>Charlie Brown</name>
			<email>charlie@example.com</email>
		</author>
		<year>2023</year>
		<pages>180</pages>
	</book>`

	var book Book
	err := xml.Unmarshal([]byte(xmlInput), &book)
	if err != nil {
		t.Errorf("Failed to unmarshal raw XML: %v", err)
		return
	}

	// Verificar todos los campos
	if book.ID != "3" {
		t.Errorf("ID incorrect: expected '3', got '%s'", book.ID)
	}
	if book.Title != "XML Processing" {
		t.Errorf("Title incorrect: expected 'XML Processing', got '%s'", book.Title)
	}
	if book.Author.Name != "Charlie Brown" {
		t.Errorf("Author name incorrect: expected 'Charlie Brown', got '%s'", book.Author.Name)
	}
	if book.Author.Email != "charlie@example.com" {
		t.Errorf("Author email incorrect: expected 'charlie@example.com', got '%s'", book.Author.Email)
	}
	if book.Year != 2023 {
		t.Errorf("Year incorrect: expected 2023, got %d", book.Year)
	}
	if book.Pages != 180 {
		t.Errorf("Pages incorrect: expected 180, got %d", book.Pages)
	}

	t.Logf("Parsed book from raw XML: %+v", book)
	t.Log("✓ XML raw data funciona correctamente")
}

// TestXMLNamespaces - Namespaces XML (básico)
func TestXMLNamespaces(t *testing.T) {
	// XML con namespace
	xmlWithNS := `<library xmlns="http://example.com/library">
		<book id="1">
			<title>Namespace Test</title>
		</book>
	</library>`

	// Para namespaces necesitaríamos struct más complejo
	// Aquí solo probamos que se puede parsear XML con namespaces
	type SimpleLibrary struct {
		XMLName xml.Name `xml:"library"`
		Book    struct {
			ID    string `xml:"id,attr"`
			Title string `xml:"title"`
		} `xml:"book"`
	}

	var lib SimpleLibrary
	err := xml.Unmarshal([]byte(xmlWithNS), &lib)
	if err != nil {
		t.Errorf("Failed to parse XML with namespace: %v", err)
		return
	}

	if lib.Book.Title != "Namespace Test" {
		t.Error("Title not parsed correctly from namespaced XML")
	}

	t.Logf("Parsed namespaced XML: %+v", lib)
	t.Log("✓ XML namespaces básicos funcionan correctamente")
}

// TestXMLDecoder - XML Decoder para streams
func TestXMLDecoder(t *testing.T) {
	xmlStream := `<library>
		<book id="1"><title>Book One</title></book>
		<book id="2"><title>Book Two</title></book>
	</library>`

	decoder := xml.NewDecoder(strings.NewReader(xmlStream))

	var books []Book

	for {
		token, err := decoder.Token()
		if err != nil {
			break // End of stream
		}

		switch se := token.(type) {
		case xml.StartElement:
			if se.Name.Local == "book" {
				var book Book
				err := decoder.DecodeElement(&book, &se)
				if err != nil {
					t.Errorf("Failed to decode book element: %v", err)
					continue
				}
				books = append(books, book)
				t.Logf("Decoded book: %+v", book)
			}
		}
	}

	if len(books) != 2 {
		t.Errorf("Expected 2 books, got %d", len(books))
	}

	if len(books) > 0 && books[0].Title != "Book One" {
		t.Error("First book title incorrect")
	}

	t.Log("✓ XML Decoder funciona correctamente")
}

// TestXMLErrorHandling - Manejo de errores XML
func TestXMLErrorHandling(t *testing.T) {
	// XML malformado
	invalidXML := `<book><title>Unclosed tag</book>`

	var book Book
	err := xml.Unmarshal([]byte(invalidXML), &book)
	if err == nil {
		t.Error("Should have failed to parse invalid XML")
	}
	t.Logf("Expected error for invalid XML: %v", err)

	// XML con estructura incorrecta
	wrongStructureXML := `<wrongelement><title>Test</title></wrongelement>`

	var book2 Book
	err2 := xml.Unmarshal([]byte(wrongStructureXML), &book2)
	// Esto no necesariamente falla, pero el struct estará vacío/default
	t.Logf("Parsing wrong structure result: %+v, error: %v", book2, err2)

	t.Log("✓ Manejo de errores XML funciona correctamente")
}
