package trytunnel

import "testing"

func TestNormalizeNameIsOptional(t *testing.T) {
	name, err := NormalizeName("  ")
	if err != nil || name != "" {
		t.Fatalf("empty name = %q %v", name, err)
	}
	name, err = NormalizeName("Open-Code")
	if err != nil || name != "open-code" {
		t.Fatalf("normalized name = %q %v", name, err)
	}
	for _, raw := range []string{"no", "www", "a--b", "-bad", "aabbccddeeff"} {
		if _, err := NormalizeName(raw); err == nil {
			t.Fatalf("accepted invalid name %q", raw)
		}
	}
}
