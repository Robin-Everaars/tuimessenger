//go:build signal

// These build only with the Signal connector, which the plain build leaves out (see signal.go).
package bridges

import (
	"slices"
	"testing"

	signal "go.mau.fi/mautrix-signal/pkg/connector"

	"github.com/whyyor/tuimessenger/internal/config"
)

func TestSignalNetwork(t *testing.T) {
	sg, err := New("signal", &config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(Available(), "signal") {
		t.Errorf("Expected signal in the available networks, got %v", Available())
	}
	connector := sg.Connector.(*signal.SignalConnector)
	if connector.Config.DeviceName != "tuimessenger" {
		t.Errorf("Signal lists this session under %q in the linked devices, want the app name", connector.Config.DeviceName)
	}
	if !connector.Config.IdentityChangeNotices {
		t.Error("A contact changing their safety number should show in the chat, like the Signal app reports it")
	}
	if got := sg.Config.CommandPrefix; got != "!sig" {
		t.Errorf("Got wrong command prefix %q", got)
	}
	if got := connector.GetName().NetworkID; got != "signal" {
		t.Errorf("Got wrong network name %q", got)
	}
}
