package bootstrap

import (
	"fmt"
	"strings"
	"testing"
)

func TestHubMirrorRef(t *testing.T) {
	tests := []struct {
		image  string
		mirror string
		ok     bool
	}{
		{image: "mariadb:10.5", mirror: "mirror.gcr.io/library/mariadb:10.5", ok: true},
		{image: "phpmyadmin:5.2", mirror: "mirror.gcr.io/library/phpmyadmin:5.2", ok: true},
		{image: "mailhog/mailhog", mirror: "mirror.gcr.io/mailhog/mailhog", ok: true},
		{image: "docker.io/library/mariadb:10.5", mirror: "mirror.gcr.io/library/mariadb:10.5", ok: true},
		{image: "mariadb@sha256:abc", mirror: "mirror.gcr.io/library/mariadb@sha256:abc", ok: true},
		{image: "ghcr.io/org/app:1", ok: false},
		{image: "mirror.gcr.io/library/node:22", ok: false},
		{image: "localhost:5000/app:dev", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.image, func(t *testing.T) {
			got, ok := hubMirrorRef(tt.image)
			if ok != tt.ok {
				t.Fatalf("hubMirrorRef(%q) ok = %v, want %v", tt.image, ok, tt.ok)
			}
			if got != tt.mirror {
				t.Fatalf("hubMirrorRef(%q) = %q, want %q", tt.image, got, tt.mirror)
			}
		})
	}
}

func TestParseDockerPortConflict(t *testing.T) {
	tests := []struct {
		name   string
		msg    string
		want   int
		wantOK bool
	}{
		{
			name:   "localhost bind",
			msg:    "Bind for 127.0.0.1:3002 failed: port is already allocated",
			want:   3002,
			wantOK: true,
		},
		{
			name:   "all interfaces bind",
			msg:    "Bind for 0.0.0.0:8080 failed: port is already allocated",
			want:   8080,
			wantOK: true,
		},
		{
			name:   "ipv6 bind",
			msg:    "Bind for :::3306 failed: port is already allocated",
			want:   3306,
			wantOK: true,
		},
		{
			name:   "full daemon message",
			msg:    "Error response from daemon: failed to set up container networking: driver failed programming external connectivity on endpoint sample-app-mailhog (abc): Bind for 127.0.0.1:3002 failed: port is already allocated",
			want:   3002,
			wantOK: true,
		},
		{
			name:   "unrelated error",
			msg:    "network not found",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseDockerPortConflict(tt.msg)
			if ok != tt.wantOK {
				t.Fatalf("parseDockerPortConflict() ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Fatalf("parseDockerPortConflict() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestContainersUsingPortFromPS(t *testing.T) {
	out := stringsJoinLines(
		"other-app-mysql\t0.0.0.0:3306->3306/tcp",
		"sample-app-mailhog\t127.0.0.1:3002->1025/tcp",
		"sample-app-phpmyadmin\t127.0.0.1:3003->80/tcp",
	)
	names, err := containersUsingPortFromPSWithOutput(out, 3002)
	if err != nil {
		t.Fatalf("containersUsingPortFromPSWithOutput() error = %v", err)
	}
	if len(names) != 1 || names[0] != "sample-app-mailhog" {
		t.Fatalf("containersUsingPortFromPSWithOutput() = %#v, want [sample-app-mailhog]", names)
	}
}

func stringsJoinLines(lines ...string) string {
	return strings.Join(lines, "\n")
}

func containersUsingPortFromPSWithOutput(out string, port int) ([]string, error) {
	portMarker := fmt.Sprintf(":%d", port)
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 || !strings.Contains(parts[1], portMarker) {
			continue
		}
		names = append(names, parts[0])
	}
	return names, nil
}
