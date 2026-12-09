package secrets

import (
	"os"
	"testing"
)

func TestFixProdGeneratedYAML(t *testing.T) {
	path := os.Getenv("AP_PROD_GENERATED_YAML")
	if path == "" {
		t.Skip("set AP_PROD_GENERATED_YAML")
	}
	creds, err := LoadCredentials()
	if err != nil || creds == nil {
		t.Skip("no stored credentials")
	}
	ApplyOpenbaoEnv(creds)

	if err := FixPlaintextSecretsFile(path); err != nil {
		t.Fatalf("fix: %v", err)
	}
	if err := ValidateSopsDecrypt(path); err != nil {
		t.Fatalf("validate after fix: %v", err)
	}
}

func TestValidateProdGeneratedYAMLDecrypt(t *testing.T) {
	path := os.Getenv("AP_PROD_GENERATED_YAML")
	if path == "" {
		t.Skip("set AP_PROD_GENERATED_YAML to run integration test")
	}
	creds, err := LoadCredentials()
	if err != nil || creds == nil {
		t.Skip("no stored credentials")
	}
	ApplyOpenbaoEnv(creds)
	if err := ValidateSopsDecrypt(path); err != nil {
		t.Logf("decrypt error: %v", err)
		t.Logf("plaintext=%v mac=%v", IsPlaintextSecretsError(err), IsMacMismatchError(err))
	} else {
		t.Log("decrypt ok")
	}
}
