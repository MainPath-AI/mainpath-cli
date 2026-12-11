package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestProjectLogLinesSortAndNeutralizeControlCharacters(t *testing.T) {
	var out bytes.Buffer
	response := `{"status":"success","data":{"resultType":"streams","result":[
		{"stream":{"service_name":"api"},"values":[["1700000001000000000","second\u001b[0m"]]},
		{"stream":{"service_name":"worker"},"values":[["1700000000000000000","first"]]}
	]}}`
	if err := printProjectLogLines(&out, []byte(response)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "worker") || !strings.HasSuffix(lines[0], "first") ||
		!strings.Contains(lines[1], "api") || strings.Contains(out.String(), "\x1b") {
		t.Fatalf("unexpected terminal output: %q", out.String())
	}
}
