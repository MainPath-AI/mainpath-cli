package trytunnel

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Upstream resolves a local origin from --url or a single port argument.
func Upstream(rawURL string, args []string) (string, error) {
	if trimmed := strings.TrimSpace(rawURL); trimmed != "" {
		parsed, err := url.Parse(trimmed)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", fmt.Errorf("use an http URL such as http://127.0.0.1:4321")
		}
		return parsed.String(), nil
	}
	port := "4321"
	if len(args) > 0 {
		port = strings.TrimSpace(args[0])
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", fmt.Errorf("port must be between 1 and 65535")
	}
	return "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(number)), nil
}
