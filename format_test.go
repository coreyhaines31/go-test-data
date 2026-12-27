package testdata

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCSVFieldsAreQuotedPerRFC4180(t *testing.T) {
	cases := map[string]string{
		"plain":       "plain",
		"":            "",
		"a,b":         `"a,b"`,
		`say "hi"`:    `"say ""hi"""`,
		"two\nlines":  "\"two\nlines\"",
		"cr\rhere":    "\"cr\rhere\"",
		"Lee & Co":    "Lee & Co",
		"semi;colon":  "semi;colon",
		"tab\tinside": "tab\tinside",
	}
	for in, want := range cases {
		if got := CSVField(in); got != want {
			t.Errorf("CSVField(%q) = %q, want %q", in, got, want)
		}
	}
	recs := []Record{
		{Fields: []Field{{"name", "Ana"}, {"company", "Lee, Kim & Co"}}},
		{Fields: []Field{{"name", `Bo "B"`}, {"company", "Acme"}}},
	}
	want := "name,company\nAna,\"Lee, Kim & Co\"\n\"Bo \"\"B\"\"\",Acme\n"
	if got := Render(recs, CSV, true); got != want {
		t.Errorf("Render CSV = %q, want %q", got, want)
	}
	if got := Render(nil, CSV, true); got != "" {
		t.Errorf("Render CSV of nothing = %q", got)
	}
}

func TestJSONIsAnObjectForOneRecordAndAnArrayForAList(t *testing.T) {
	cases := []struct {
		records []Record
		asList  bool
		want    string
	}{
		{[]Record{SingleRecord("email", `a"b@example.com`)}, false, "{\"email\": \"a\\\"b@example.com\"}\n"},
		{[]Record{SingleRecord("email", "x@example.org")}, true, "[\n  {\"email\": \"x@example.org\"}\n]\n"},
		{nil, true, "[]\n"},
		{nil, false, "[]\n"},
		{[]Record{SingleRecord("a", "1"), SingleRecord("a", "2")}, false, "[\n  {\"a\": \"1\"},\n  {\"a\": \"2\"}\n]\n"},
	}
	for _, c := range cases {
		if got := Render(c.records, JSON, c.asList); got != c.want {
			t.Errorf("Render JSON = %q, want %q", got, c.want)
		}
	}
}

func TestJSONStringMatchesBloodEscaping(t *testing.T) {
	// Expected strings were checked against Blood 0.0.24's std.json.push_str.
	cases := map[string]string{
		"tab\there":      `"tab\there"`,
		"\x01":           `"\u0001"`,
		"\x1f":           `"\u001f"`,
		"\b\f\n\r":       `"\b\f\n\r"`,
		`back\slash`:     `"back\\slash"`,
		"a/b <>&":        `"a/b <>&"`,
		"\x7f":           "\"\x7f\"",
		"é\u2028":        "\"é\u2028\"",
		"O'Connor":       `"O'Connor"`,
		`quote " inside`: `"quote \" inside"`,
	}
	for in, want := range cases {
		got := JSONString(in)
		if got != want {
			t.Errorf("JSONString(%q) = %s, want %s", in, got, want)
		}
		var back string
		if err := json.Unmarshal([]byte(got), &back); err != nil || back != in {
			t.Errorf("JSONString(%q) does not decode back: %q %v", in, back, err)
		}
	}
}

func TestTextPrintsValuesOrFieldLines(t *testing.T) {
	vals := []Record{SingleRecord("city", "Oakdale"), SingleRecord("city", "Ironwood")}
	if got := Render(vals, Text, true); got != "Oakdale\nIronwood\n" {
		t.Errorf("Render text values = %q", got)
	}
	p := People("42", 2, PersonOptions{})
	text := Render([]Record{p[0].Record()}, Text, false)
	if !strings.HasPrefix(text, "first_name: "+p[0].FirstName+"\n") || !strings.Contains(text, "\nbirth_date: "+p[0].BirthDate.String()+"\n") {
		t.Errorf("Render text person = %q", text)
	}
	if n := strings.Count(text, "\n"); n != 10 {
		t.Errorf("person text has %d lines", n)
	}
	two := Render([]Record{p[0].Record(), p[1].Record()}, Text, true)
	if !strings.HasPrefix(two, text+"\nfirst_name: ") || strings.Count(two, "\n\n") != 1 {
		t.Errorf("two people are not separated by one blank line: %q", two)
	}
}

func TestPersonRecordsCarryEveryFieldInOrder(t *testing.T) {
	var names []string
	for _, f := range People("fields", 1, PersonOptions{})[0].Record().Fields {
		names = append(names, f.Name)
	}
	if got := strings.Join(names, ","); got != "first_name,last_name,full_name,email,phone,street,city,state,postal_code,birth_date" {
		t.Errorf("fields = %s", got)
	}
}

func TestFormatNamesParseAndUnknownOnesFail(t *testing.T) {
	for in, want := range map[string]Format{"csv": CSV, "json": JSON, "text": Text} {
		if got, err := ParseFormat(in); err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"xml", "JSON", "", " text"} {
		if _, err := ParseFormat(in); err == nil {
			t.Errorf("ParseFormat(%q) succeeded", in)
		}
	}
}
