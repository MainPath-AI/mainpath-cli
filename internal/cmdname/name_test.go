package cmdname

import "testing"

func TestNameFromExecutable(t *testing.T) {
	cases := map[string]string{
		`C:\Users\Example Janke\AppData\Local\ap-cli\mainpath.exe`: "mainpath",
		`C:\ap-cli\ap.exe`:   "ap",
		`/usr/local/bin/mp`:  "mp",
		`/usr/local/bin/ap`:  "ap",
		`/tmp/some-test.bin`: Default(),
	}
	for path, want := range cases {
		if got := NameFromExecutable(path); got != want {
			t.Errorf("NameFromExecutable(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestRun(t *testing.T) {
	if got, want := Run("login"), Default()+" login"; got != want {
		t.Fatalf("Run(login) = %q, want %q", got, want)
	}
	if got := Run(""); got != Default() {
		t.Fatalf("Run(empty) = %q, want %q", got, Default())
	}
}
