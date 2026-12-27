package testdata

import (
	"strings"
)

// Format says how Render prints generated values.
type Format int

const (
	// Text prints one value per line, or "field: value" lines for records, with a blank line
	// between records.
	Text Format = iota
	// JSON prints a JSON object for one record, or an array of objects.
	JSON
	// CSV prints a header row, then one row per record (RFC 4180 quoting, "\n" line ends).
	CSV
)

// FormatError reports a format name that is not text, json or csv.
type FormatError struct {
	Text string
}

func (e *FormatError) Error() string {
	return "format must be text, json or csv, got '" + e.Text + "'"
}

// ParseFormat parses "text", "json" or "csv" (lowercase only).
func ParseFormat(s string) (Format, error) {
	switch s {
	case "text":
		return Text, nil
	case "json":
		return JSON, nil
	case "csv":
		return CSV, nil
	}
	return Text, &FormatError{s}
}

// Field is one named field of a record. Values are text so every format prints them alike.
type Field struct {
	Name  string
	Value string
}

// Record is an ordered list of fields: one generated person, or one generated value.
type Record struct {
	Fields []Field
}

// SingleRecord returns a record with one field.
func SingleRecord(name, value string) Record {
	return Record{Fields: []Field{{name, value}}}
}

// Record returns the person as a flat record, with the address split into columns.
func (p Person) Record() Record {
	return Record{Fields: []Field{
		{"first_name", p.FirstName},
		{"last_name", p.LastName},
		{"full_name", p.FirstName + " " + p.LastName},
		{"email", p.Email},
		{"phone", p.Phone},
		{"street", p.Address.Street},
		{"city", p.Address.City},
		{"state", p.Address.State},
		{"postal_code", p.Address.PostalCode},
		{"birth_date", p.BirthDate.String()},
	}}
}

// Render renders records in format. asList asks for a list even for one record: a JSON array
// instead of one object. Text and CSV look the same either way. Every non-empty output ends
// with "\n"; text and CSV of no records are empty.
func Render(records []Record, format Format, asList bool) string {
	switch format {
	case JSON:
		return renderJSON(records, asList)
	case CSV:
		return renderCSV(records)
	default:
		return renderText(records)
	}
}

// CSVField returns s as one CSV field: quoted when it holds a comma, a quote, CR or LF, with
// each quote doubled (RFC 4180).
func CSVField(s string) string {
	if !strings.ContainsAny(s, ",\"\n\r") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// JSONString returns s as a JSON string literal, quotes included. It escapes the quote, the
// backslash and control characters (\b, \f, \n, \r and \t by name, others as \u00xx) and
// writes every other byte as is, so non-ASCII text stays readable.
func JSONString(s string) string {
	const hex = "0123456789abcdef"
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte(hex[c>>4])
				b.WriteByte(hex[c&0xf])
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func renderText(records []Record) string {
	var b strings.Builder
	for i, rec := range records {
		if len(rec.Fields) == 1 {
			b.WriteString(rec.Fields[0].Value + "\n")
			continue
		}
		if i > 0 {
			b.WriteString("\n")
		}
		for _, f := range rec.Fields {
			b.WriteString(f.Name + ": " + f.Value + "\n")
		}
	}
	return b.String()
}

func renderJSON(records []Record, asList bool) string {
	list := asList || len(records) != 1
	var b strings.Builder
	if list {
		b.WriteString("[")
	}
	for i, rec := range records {
		if i > 0 {
			b.WriteString(",")
		}
		if list {
			b.WriteString("\n  ")
		}
		b.WriteString("{")
		for j, f := range rec.Fields {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteString(JSONString(f.Name) + ": " + JSONString(f.Value))
		}
		b.WriteString("}")
	}
	if list {
		if len(records) > 0 {
			b.WriteString("\n")
		}
		b.WriteString("]")
	}
	b.WriteString("\n")
	return b.String()
}

func renderCSV(records []Record) string {
	if len(records) == 0 {
		return ""
	}
	var b strings.Builder
	writeRow := func(fields []Field, cell func(Field) string) {
		for j, f := range fields {
			if j > 0 {
				b.WriteString(",")
			}
			b.WriteString(CSVField(cell(f)))
		}
		b.WriteString("\n")
	}
	writeRow(records[0].Fields, func(f Field) string { return f.Name })
	for _, rec := range records {
		writeRow(rec.Fields, func(f Field) string { return f.Value })
	}
	return b.String()
}
