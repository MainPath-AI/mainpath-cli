package trytunnel

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var namedLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,30}[a-z0-9])$`)

var reservedNames = map[string]struct{}{
	"www":       {},
	"api":       {},
	"mail":      {},
	"ftp":       {},
	"localhost": {},
}

// NormalizeName accepts an empty value. A supplied name is the single
// hostname label, without the trymainpath.com suffix.
func NormalizeName(raw string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if name == "" {
		return "", nil
	}
	if strings.Contains(name, "--") || !namedLabel.MatchString(name) {
		return "", fmt.Errorf("preview: a name uses 3 to 32 lowercase letters, digits and single hyphens")
	}
	if _, reserved := reservedNames[name]; reserved || isRandomLabel(name) {
		return "", fmt.Errorf("preview: the name %q is not allowed", name)
	}
	return name, nil
}

func isRandomLabel(name string) bool {
	if len(name) != 12 {
		return false
	}
	for _, r := range name {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func hostnameLabel(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	const suffix = ".trymainpath.com"
	if !strings.HasSuffix(host, suffix) {
		return ""
	}
	return strings.TrimSuffix(host, suffix)
}
