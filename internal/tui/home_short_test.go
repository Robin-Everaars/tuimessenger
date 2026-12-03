package tui

import (
	"path/filepath"
	"testing"
)

func TestHomeShort(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for path, want := range map[string]string{
		filepath.Join(home, "Downloads", "photo.jpg"): "~/Downloads/photo.jpg",
		"/tmp/photo.jpg":      "/tmp/photo.jpg",
		home + "-other/x.jpg": home + "-other/x.jpg", // a sibling folder whose name starts like home's
		home:                  home,
	} {
		if got := homeShort(path); got != want {
			t.Errorf("homeShort(%q) = %q, want %q", path, got, want)
		}
	}
}
