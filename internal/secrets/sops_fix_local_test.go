package secrets

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Generate disposable local age keys; these fixtures never use a platform
// credential, an existing GitOps file, or any remote key service.
func localSopsFixture(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("sops"); err != nil {
		t.Skip("local SOPS executable is unavailable")
	}
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SOPS_AGE_KEY", strings.ToUpper(testBech32("age-secret-key-", key.Bytes())))
	t.Setenv("SOPS_AGE_KEY_FILE", "")
	_ = os.Unsetenv("SOPS_AGE_KEY_FILE")
	t.Setenv("SOPS_AGE_KEY_CMD", "")
	_ = os.Unsetenv("SOPS_AGE_KEY_CMD")
	root := t.TempDir()
	// MainPath's config resolver requires a complete Vault URI. The second rule
	// can never match; SOPS encrypts only with the first, local age rule.
	config := "creation_rules:\n  - path_regex: '(^|/)custom[.]yaml$'\n    encrypted_regex: '^(.*_TOKEN|DB_PASSWORD)$'\n    age: " + testBech32("age", key.PublicKey().Bytes()) + "\n  - path_regex: '^never-match$'\n    hc_vault_transit_uri: https://not-used.invalid/v1/transit/keys/test\n"
	if err := os.WriteFile(filepath.Join(root, ".sops.yaml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "custom.yaml")
	plain := "global:\n  GIT_BOT_TOKEN: fixture-global-token\n  GIT.EXTRA_TOKEN: fixture-dotted-token\napplication:\n  container_environment:\n    GIT_BOT_TOKEN: fixture-app-token\n    DB_PASSWORD: fixture-password\n  web_url: https://before.example.invalid\n"
	if err := os.WriteFile(path, []byte(plain), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EncryptInPlace(path); err != nil {
		t.Fatal("encrypt disposable fixture:", err)
	}
	return path
}

func testBech32(hrp string, raw []byte) string {
	const alphabet = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
	var values []byte
	var accumulator uint32
	bits := 0
	for _, value := range raw {
		accumulator = accumulator<<8 | uint32(value)
		bits += 8
		for bits >= 5 {
			bits -= 5
			values = append(values, byte(accumulator>>bits)&31)
		}
	}
	if bits > 0 {
		values = append(values, byte(accumulator<<uint(5-bits))&31)
	}
	var expanded []byte
	for _, value := range []byte(hrp) {
		expanded = append(expanded, value>>5)
	}
	expanded = append(expanded, 0)
	for _, value := range []byte(hrp) {
		expanded = append(expanded, value&31)
	}
	expanded = append(expanded, values...)
	expanded = append(expanded, make([]byte, 6)...)
	checksum := uint32(1)
	for _, value := range expanded {
		top := checksum >> 25
		checksum = checksum&0x1ffffff<<5 ^ uint32(value)
		for index, generator := range []uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3} {
			if top>>index&1 != 0 {
				checksum ^= generator
			}
		}
	}
	checksum ^= 1
	var result strings.Builder
	result.WriteString(hrp + "1")
	for _, value := range values {
		result.WriteByte(alphabet[value])
	}
	for index := 0; index < 6; index++ {
		result.WriteByte(alphabet[checksum>>uint(5*(5-index))&31])
	}
	return result.String()
}

func assertLocalSopsSecrets(t *testing.T, path, password string) {
	t.Helper()
	plain, err := DecryptContent(path)
	if err != nil {
		t.Fatal("strict fixture decrypt failed:", err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(plain, &document); err != nil {
		t.Fatal(err)
	}
	global := document["global"].(map[string]any)
	application := document["application"].(map[string]any)
	environment := application["container_environment"].(map[string]any)
	if global["GIT_BOT_TOKEN"] != "fixture-global-token" || global["GIT.EXTRA_TOKEN"] != "fixture-dotted-token" || environment["GIT_BOT_TOKEN"] != "fixture-app-token" || environment["DB_PASSWORD"] != password {
		t.Fatal("SOPS repair changed a secret or encrypted existing ciphertext a second time")
	}
}

func TestFixPlaintextPreservesENCValuesWithRegexAndOriginalAADPaths(t *testing.T) {
	path := localSopsFixture(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A public URL edit invalidates the MAC without changing any ciphertext.
	data = []byte(strings.Replace(string(data), "before.example.invalid", "after.example.invalid", 1))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSopsDecrypt(path); err == nil || !IsMacMismatchError(err) {
		t.Fatal("fixture did not reproduce a MAC-only error")
	}
	if err := FixPlaintextSecretsFile(path); err != nil {
		t.Fatal("repair failed:", err)
	}
	assertLocalSopsSecrets(t, path, "fixture-password")
}

func TestFixMixedPlaintextSecretKeepsOtherEncryptedSecrets(t *testing.T) {
	path := localSopsFixture(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	setYAMLPath(&document, []string{"application", "container_environment", "DB_PASSWORD"}, "fixture-new-password")
	changed, err := yaml.Marshal(&document)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, changed, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := FixPlaintextSecretsFile(path); err != nil {
		t.Fatal("repair mixed fixture:", err)
	}
	assertLocalSopsSecrets(t, path, "fixture-new-password")
}

func TestRepairMACOnlyPreservesOriginalSecretValues(t *testing.T) {
	path := localSopsFixture(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), "before.example.invalid", "after.example.invalid", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RepairSopsFile(path); err != nil {
		t.Fatal("repair MAC fixture:", err)
	}
	assertLocalSopsSecrets(t, path, "fixture-password")
}

func TestRepairRefusesUndecryptedENCAndLeavesSourceUnchanged(t *testing.T) {
	path := localSopsFixture(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	document["sops"].(map[string]any)["encrypted_regex"] = "^NO_SECRET_FIELD$"
	original, err := yaml.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, repair := range []func(string) error{FixPlaintextSecretsFile, RepairSopsFile} {
		if err := repair(path); err == nil {
			t.Fatal("repair accepted ciphertext as decrypted plaintext")
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(original, after) {
			t.Fatal("failed repair changed the original encrypted document")
		}
	}
}

func TestRepairEncryptionFailureLeavesEncryptedSourceAndRemovesPrivateTemps(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX executable wrapper fixture")
	}
	path := localSopsFixture(t)
	realSops, err := exec.LookPath("sops")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	original := []byte(strings.Replace(string(data), "before.example.invalid", "after.example.invalid", 1))
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := t.TempDir()
	script := "#!/bin/sh\nfor arg do if [ \"$arg\" = \"--encrypt\" ]; then echo 'fixture encryption unavailable' >&2; exit 23; fi; done\nexec '" + strings.ReplaceAll(realSops, "'", "'\\''") + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(binary, "sops"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binary+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, repair := range []func(string) error{FixPlaintextSecretsFile, RepairSopsFile} {
		if err := repair(path); err == nil || !strings.Contains(err.Error(), "fixture encryption unavailable") {
			t.Fatal("fixture did not reach the intended encryption failure")
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(original, after) {
			t.Fatal("encryption failure replaced the encrypted source with plaintext")
		}
		leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".ap-sops-*"))
		if err != nil || len(leftovers) != 0 {
			t.Fatal("repair left private temporary files")
		}
	}
}

func TestMixedUnsupportedSecretShapesFailWithoutChangingFile(t *testing.T) {
	for _, shape := range []string{"sequence", "typed"} {
		t.Run(shape, func(t *testing.T) {
			path := localSopsFixture(t)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var document map[string]any
			if err := yaml.Unmarshal(data, &document); err != nil {
				t.Fatal(err)
			}
			if shape == "sequence" {
				document["items"] = []any{map[string]any{"DB_PASSWORD": "fixture-array-secret"}}
			} else {
				document["DB_PASSWORD"] = true
			}
			original, err := yaml.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, original, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := FixPlaintextSecretsFile(path); err == nil {
				t.Fatal("unsupported secret shape was silently changed")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(original, after) {
				t.Fatal("unsupported secret shape changed the encrypted source")
			}
		})
	}
}
