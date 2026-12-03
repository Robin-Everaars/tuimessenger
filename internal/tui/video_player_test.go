package tui

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// Videos play in mpv's own window by default; video_player: terminal uses kitty graphics at half the frames.
func TestMpvArgsFor(t *testing.T) {
	window := mpvArgsFor(false, "/tmp/esc.lua", gifMpvArgs)
	if !slices.Contains(window, "--force-window=immediate") || slices.Contains(window, "--vo=kitty") {
		t.Errorf("window: %q", window)
	}
	term := mpvArgsFor(true, "/tmp/esc.lua", nil)
	if !slices.Contains(term, "--vo=kitty") || !slices.Contains(term, "--vf=fps=15") || slices.Contains(term, "--force-window=immediate") {
		t.Errorf("terminal: %q", term)
	}
	for _, args := range [][]string{window, term} {
		if !slices.Contains(args, "--script=/tmp/esc.lua") {
			t.Errorf("no Esc script in %q", args)
		}
	}
	if !slices.Contains(window, "--loop-file=inf") {
		t.Errorf("the GIF options are dropped: %q", window)
	}
	if slices.ContainsFunc(mpvArgsFor(false, "", nil), func(a string) bool { return strings.HasPrefix(a, "--script") }) {
		t.Error("no script path, no --script")
	}
}

func TestEscQuitScript(t *testing.T) {
	path := escQuitScript()
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), `add_forced_key_binding("ESC"`) || !strings.Contains(string(data), "quit") {
		t.Fatalf("Esc script at %q: %v %q", path, err, data)
	}
}
