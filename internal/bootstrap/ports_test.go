package bootstrap

import (
	"reflect"
	"testing"
)

func TestSplitPIDs(t *testing.T) {
	got := splitPIDs("1234 5678\n8901\n")
	want := []string{"1234", "5678", "8901"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
