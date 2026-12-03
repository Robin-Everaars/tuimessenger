package config

import (
	"strings"
	"testing"
)

func TestVideoPlayerPreference(t *testing.T) {
	for value, want := range map[string]string{"window": "", "terminal": "terminal"} {
		uf, problems := ParseUserFile([]byte("preferences:\n  video_player: "+value+"\n"), t.TempDir())
		if problems != nil {
			t.Fatalf("video_player: %s: %q", value, problems)
		}
		cfg := &Config{}
		cfg.ApplyPreferences(uf)
		if cfg.Preferences.VideoPlayer != want {
			t.Errorf("video_player: %s set %q, want %q", value, cfg.Preferences.VideoPlayer, want)
		}
	}
	_, problems := ParseUserFile([]byte("preferences:\n  video_player: vlc\n"), t.TempDir())
	if len(problems) != 1 || !strings.Contains(problems[0], "is one of window, terminal") {
		t.Errorf("an unknown player: %q", problems)
	}
}
