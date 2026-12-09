package bootstrap

import "testing"

func TestParseJavaToolVersion(t *testing.T) {
	cases := map[string]string{
		"openjdk-21":         "21",
		"openjdk-17.0.2":     "17",
		"temurin-17.0.13+11": "17",
		"21":                 "21",
		"17.0.13":            "17",
		"zulu-11.66.15":      "11",
	}
	for raw, want := range cases {
		t.Run(raw, func(t *testing.T) {
			got, err := parseJavaToolVersion(raw)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		})
	}
	for _, raw := range []string{"", "latest", "temurin-"} {
		if _, err := parseJavaToolVersion(raw); err == nil {
			t.Fatalf("expected error for %q", raw)
		}
	}
}

func TestJdkDirectoryMatchesMajor(t *testing.T) {
	if !jdkDirectoryMatchesMajor("jdk-21", "21") {
		t.Fatal("expected exact jdk-21 directory to match")
	}
	if !jdkDirectoryMatchesMajor("jdk-21.0.5.11-hotspot", "21") {
		t.Fatal("expected Microsoft JDK 21 directory to match")
	}
	if !jdkDirectoryMatchesMajor("jdk-17.0.13+11", "17") {
		t.Fatal("expected Temurin 17 directory to match")
	}
	if jdkDirectoryMatchesMajor("jdk-211.0.1", "21") {
		t.Fatal("jdk-211 must not match Java 21")
	}
}

func TestMicrosoftOpenJdkPackageID(t *testing.T) {
	id, err := microsoftOpenJdkPackageID("21")
	if err != nil {
		t.Fatal(err)
	}
	if id != "Microsoft.OpenJDK.21" {
		t.Fatalf("got %s", id)
	}
	if _, err := microsoftOpenJdkPackageID("8"); err == nil {
		t.Fatal("expected no package for Java 8")
	}
}

func TestRegistryDwordIsOne(t *testing.T) {
	enabled := "" +
		"HKEY_LOCAL_MACHINE\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\AppModelUnlock\r\n" +
		"    AllowDevelopmentWithoutDevLicense    REG_DWORD    0x1\r\n"
	if !registryDwordIsOne(enabled, "AllowDevelopmentWithoutDevLicense") {
		t.Fatal("expected developer mode value 0x1")
	}
	disabled := "    AllowDevelopmentWithoutDevLicense    REG_DWORD    0x0\r\n"
	if registryDwordIsOne(disabled, "AllowDevelopmentWithoutDevLicense") {
		t.Fatal("0x0 is not enabled")
	}
}

func TestWingetAlreadyInstalled(t *testing.T) {
	if !wingetAlreadyInstalled(2316632107) {
		t.Fatal("expected unsigned winget already-installed code")
	}
	if !wingetAlreadyInstalled(-1978335189) {
		t.Fatal("expected signed winget already-installed code")
	}
	if wingetAlreadyInstalled(1) {
		t.Fatal("exit code 1 is a real failure")
	}
}

func TestJavaReleaseMajor(t *testing.T) {
	release := "JAVA_VERSION=\"21.0.5\"\nIMPLEMENTOR=\"Microsoft\"\n"
	if got := javaReleaseMajor(release); got != "21" {
		t.Fatalf("got %q", got)
	}
}
