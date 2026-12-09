//go:build windows

package bootstrap

import (
	"reflect"
	"testing"
)

func TestParseNetstatListeningPIDs(t *testing.T) {
	sample := `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:3040           0.0.0.0:0              LISTENING       12345
  TCP    [::]:3040              [::]:0                 LISTENING       12345
  TCP    127.0.0.1:8080         0.0.0.0:0              LISTENING       99999
  TCP    127.0.0.1:3040         127.0.0.1:55555        ESTABLISHED     12345
`

	got := parseNetstatListeningPIDs(sample, 3040)
	want := []string{"12345", "12345", "12345"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestUniquePIDs(t *testing.T) {
	got := uniquePIDs([]string{"1234", "1234", "5678", "", "5678"})
	want := []string{"1234", "5678"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
