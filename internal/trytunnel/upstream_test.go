package trytunnel

import "testing"

func TestUpstream(t *testing.T) {
	got, err := Upstream("", nil)
	if err != nil || got != "http://127.0.0.1:4321" {
		t.Fatalf("default: %s %v", got, err)
	}
	got, err = Upstream("", []string{"8080"})
	if err != nil || got != "http://127.0.0.1:8080" {
		t.Fatalf("port: %s %v", got, err)
	}
	got, err = Upstream("http://127.0.0.1:3000/app", nil)
	if err != nil || got != "http://127.0.0.1:3000/app" {
		t.Fatalf("url: %s %v", got, err)
	}
	if _, err = Upstream("", []string{"nope"}); err == nil {
		t.Fatal("expected an invalid port to fail")
	}
}
