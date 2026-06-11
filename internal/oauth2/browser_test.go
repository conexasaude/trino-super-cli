package oauth2

import (
	"runtime"
	"testing"
)

func TestBrowserAvailable_Linux_WithDisplay(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux-only test")
	}
	t.Setenv("DISPLAY", ":0")
	t.Setenv("WAYLAND_DISPLAY", "")
	if !BrowserAvailable() {
		t.Error("expected BrowserAvailable=true with DISPLAY set")
	}
}

func TestBrowserAvailable_Linux_WithWayland(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux-only test")
	}
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	if !BrowserAvailable() {
		t.Error("expected BrowserAvailable=true with WAYLAND_DISPLAY set")
	}
}

func TestBrowserAvailable_Linux_Headless(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux-only test")
	}
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	if BrowserAvailable() {
		t.Error("expected BrowserAvailable=false in headless Linux")
	}
}
