package secrets

import "testing"

func TestIsMacMismatchError(t *testing.T) {
	if IsMacMismatchError(nil) {
		t.Fatal("nil error should not be MAC mismatch")
	}
	if !IsMacMismatchError(fmtError("MAC mismatch. File has abc, computed def")) {
		t.Fatal("expected MAC mismatch detection")
	}
	if IsMacMismatchError(fmtError("could not decrypt data key")) {
		t.Fatal("decrypt key error should not be MAC mismatch")
	}
}

type fmtError string

func (e fmtError) Error() string { return string(e) }
