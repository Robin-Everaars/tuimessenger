package server

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

// A network this build doesn't have (Signal without libsignal, or a newer one after a downgrade) is skipped with a
// warning instead of stopping the backend.
func TestKnownNetworks(t *testing.T) {
	var buf bytes.Buffer
	got := knownNetworks([]string{"whatsapp", "signal", "slack"}, []string{"slack", "telegram", "whatsapp"}, zerolog.New(&buf))
	if !slices.Equal(got, []string{"whatsapp", "slack"}) {
		t.Errorf("got %v", got)
	}
	if !strings.Contains(buf.String(), `"network":"signal"`) || !strings.Contains(buf.String(), "skipping") {
		t.Errorf("the skipped network should be logged: %s", buf.String())
	}
}
