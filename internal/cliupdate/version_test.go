package cliupdate

import "testing"

func TestCompare(t *testing.T) {
	current := CurrentVersion{Version: "0.1.0", Build: "1"}
	latest := Manifest{Version: "0.1.0", Build: 2}
	available, err := Compare(current, latest)
	if err != nil {
		t.Fatal(err)
	}
	if !available {
		t.Fatal("expected update to be available")
	}
}

func TestCompareSameVersion(t *testing.T) {
	current := CurrentVersion{Version: "0.1.0", Build: "2"}
	latest := Manifest{Version: "0.1.0", Build: 2, VersionLabel: "0.1.0-2"}
	available, err := Compare(current, latest)
	if err != nil {
		t.Fatal(err)
	}
	if available {
		t.Fatal("expected no update")
	}
}
