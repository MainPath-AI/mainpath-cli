package runlocal

import (
	"reflect"
	"testing"
)

func TestResolveEnvFiles_LocalDefault(t *testing.T) {
	configured := []string{
		"env/local.custom.env",
		"env/local.generated.env",
		"env/shared.custom.env",
		"env/shared.generated.env",
	}
	got, err := ResolveEnvFiles("local", configured)
	if err != nil {
		t.Fatalf("ResolveEnvFiles: %v", err)
	}
	if !reflect.DeepEqual(got, configured) {
		t.Fatalf("got %#v, want %#v", got, configured)
	}
}

func TestResolveEnvFiles_RewritesStageKeepsShared(t *testing.T) {
	configured := []string{
		"env/local.custom.env",
		"env/local.generated.env",
		"env/shared.custom.env",
		"env/shared.generated.env",
	}
	want := []string{
		"env/dev.custom.env",
		"env/dev.generated.env",
		"env/shared.custom.env",
		"env/shared.generated.env",
	}
	got, err := ResolveEnvFiles("dev", configured)
	if err != nil {
		t.Fatalf("ResolveEnvFiles: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestResolveEnvFiles_ScreenshotTests(t *testing.T) {
	configured := []string{"env/local.generated.env", "env/shared.generated.env"}
	want := []string{"env/screenshot-tests.generated.env", "env/shared.generated.env"}
	got, err := ResolveEnvFiles("screenshot-tests", configured)
	if err != nil {
		t.Fatalf("ResolveEnvFiles: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestResolveEnvFiles_EmptyConfigured(t *testing.T) {
	got, err := ResolveEnvFiles("prod", nil)
	if err != nil {
		t.Fatalf("ResolveEnvFiles: %v", err)
	}
	if got != nil {
		t.Fatalf("got %#v, want nil", got)
	}
}

func TestValidateEnvName(t *testing.T) {
	cases := []struct {
		env     string
		wantErr bool
	}{
		{"local", false},
		{"dev", false},
		{"prod", false},
		{"screenshot-tests", false},
		{"my-feat-1", false},
		{"", true},
		{"shared", true},
		{"Local", true},
		{"-dev", true},
		{"dev-", true},
		{"dev_env", true},
	}
	for _, tc := range cases {
		err := ValidateEnvName(tc.env)
		if tc.wantErr && err == nil {
			t.Errorf("ValidateEnvName(%q): want error", tc.env)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("ValidateEnvName(%q): %v", tc.env, err)
		}
	}
}

func TestResolveEnvFiles_InvalidEnv(t *testing.T) {
	_, err := ResolveEnvFiles("shared", []string{"env/local.custom.env"})
	if err == nil {
		t.Fatal("expected error for shared")
	}
}
