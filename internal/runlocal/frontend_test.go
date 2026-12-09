package runlocal

import "testing"

func TestHeadlessOS(t *testing.T) {
	if !headlessOS("linux", "", "") {
		t.Fatal("linux without a display should be headless")
	}
	if headlessOS("linux", ":0", "") {
		t.Fatal("linux with DISPLAY should keep Chrome")
	}
	if headlessOS("linux", "", "wayland-0") {
		t.Fatal("linux with Wayland should keep Chrome")
	}
	if headlessOS("darwin", "", "") || headlessOS("windows", "", "") {
		t.Fatal("desktop systems should keep Chrome")
	}
}

func TestExpoWebSkipsChromeOnAHeadlessMachine(t *testing.T) {
	if !expoWebWithoutChrome("chrome", true) {
		t.Fatal("headless chrome target should start the web server")
	}
	if expoWebWithoutChrome("chrome", false) {
		t.Fatal("a desktop should keep Chrome")
	}
	if expoWebWithoutChrome("android-emulator", true) {
		t.Fatal("an emulator target should not switch to the web server")
	}
}
