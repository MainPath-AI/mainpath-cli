package bootstrap

import (
	"fmt"
	"strings"
)

func parseJavaToolVersion(raw string) (string, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	for _, prefix := range []string{"openjdk-", "temurin-", "zulu-", "corretto-", "java-"} {
		raw = strings.TrimPrefix(raw, prefix)
	}
	if raw == "" {
		return "", fmt.Errorf("empty java version")
	}
	end := 0
	for end < len(raw) && raw[end] >= '0' && raw[end] <= '9' {
		end++
	}
	if end == 0 {
		return "", fmt.Errorf("invalid java version %q", raw)
	}
	return raw[:end], nil
}

func jdkDirectoryMatchesMajor(name, major string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	major = strings.TrimSpace(major)
	if name == "" || major == "" {
		return false
	}
	prefix := "jdk-" + major
	return name == prefix || strings.HasPrefix(name, prefix+".") || strings.HasPrefix(name, prefix+"+")
}

// wingetAlreadyInstalled reports winget's "no upgrade applies" exit
// (APPINSTALLER_CLI_ERROR_UPDATE_NOT_APPLICABLE, 0x8A15002B). Git Bash prints
// that code unsigned; a 32-bit process prints it signed.
func wingetAlreadyInstalled(code int) bool {
	return uint32(code) == 0x8A15002B
}

func microsoftOpenJdkPackageID(major string) (string, error) {
	switch major {
	case "11", "17", "21":
		return "Microsoft.OpenJDK." + major, nil
	default:
		return "", fmt.Errorf("no Windows OpenJDK package for Java %s", major)
	}
}

func registryDwordIsOne(output, valueName string) bool {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || !strings.EqualFold(fields[0], valueName) {
			continue
		}
		if strings.EqualFold(fields[len(fields)-1], "0x1") {
			return true
		}
	}
	return false
}

func javaReleaseMajor(releaseFile string) string {
	for _, line := range strings.Split(releaseFile, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "JAVA_VERSION=") {
			continue
		}
		value := strings.Trim(strings.TrimPrefix(line, "JAVA_VERSION="), `"`)
		major, err := parseJavaToolVersion(value)
		if err != nil {
			return ""
		}
		return major
	}
	return ""
}
