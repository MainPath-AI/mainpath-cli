package bootstrap

import (
	"reflect"
	"testing"
)

func TestNPMExecArgs(t *testing.T) {
	got := npmExecArgs("expo", "start", "--web", "--port", "3040")
	want := []string{"exec", "--", "expo", "start", "--web", "--port", "3040"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("npmExecArgs() = %v, want %v", got, want)
	}
}

func TestNormalizeFvmFlutterVersion(t *testing.T) {
	cases := map[string]string{
		"3.44.0-stable":   "3.44.0",
		"3.44.0-beta":     "3.44.0",
		"3.44.0-dev":      "3.44.0",
		"3.44.0":          "3.44.0",
		" 3.35.1-stable ": "3.35.1",
	}
	for input, want := range cases {
		if got := normalizeFvmFlutterVersion(input); got != want {
			t.Fatalf("normalizeFvmFlutterVersion(%q) = %q, want %q", input, got, want)
		}
	}
}
