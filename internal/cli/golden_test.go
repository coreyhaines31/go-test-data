package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// TestMatchesRecordedBloodOutput runs every case in testdata/blood-cli.json, recorded from the
// Blood reference CLI by tools/record-blood-golden.py, and requires byte-identical stdout and
// stderr and the same exit status.
func TestMatchesRecordedBloodOutput(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/blood-cli.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Args   []string `json:"args"`
		Stdout string   `json:"stdout"`
		Stderr string   `json:"stderr"`
		Code   int      `json:"code"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 100 {
		t.Fatalf("only %d recorded cases", len(cases))
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		code := Main(c.Args, &stdout, &stderr)
		if code != c.Code || stdout.String() != c.Stdout || stderr.String() != c.Stderr {
			t.Errorf("testdata %q\n got exit %d stdout %q stderr %q\nwant exit %d stdout %q stderr %q",
				c.Args, code, stdout.String(), stderr.String(), c.Code, c.Stdout, c.Stderr)
		}
	}
}
