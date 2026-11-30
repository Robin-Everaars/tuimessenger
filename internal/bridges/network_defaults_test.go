package bridges

import (
	"testing"

	facebook "go.mau.fi/mautrix-meta/pkg/connector"
	instagram "go.mau.fi/mautrix-meta/pkg/igconnector"
	signal "go.mau.fi/mautrix-signal/pkg/connector"
	whatsapp "go.mau.fi/mautrix-whatsapp/pkg/connector"

	"github.com/whyyor/tuimessenger/internal/config"
)

func TestLinkedDeviceOS(t *testing.T) {
	for goos, want := range map[string]string{"darwin": "Mac OS", "linux": "Linux", "windows": "Windows", "freebsd": "Linux"} {
		if got := linkedDeviceOS(goos); got != want {
			t.Errorf("%s: %q, want %q", goos, got, want)
		}
	}
}

func TestNetworkDefaults(t *testing.T) {
	wa, err := New("whatsapp", &config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	waCfg := wa.Connector.(*whatsapp.WhatsAppConnector).Config
	if waCfg.OSName == "tuimessenger" || waCfg.OSName == "" || waCfg.BrowserName != "chrome" {
		t.Errorf("WhatsApp linked device should look like a web session on this OS: %q / %q", waCfg.OSName, waCfg.BrowserName)
	}
	ig, err := New("instagram", &config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	igCfg := ig.Connector.(*instagram.IGConnector).Config
	if igCfg.ThreadBackfill.BatchCount != 0 {
		t.Errorf("Instagram should sync only the recent chats, like Beeper: %+v", igCfg.ThreadBackfill)
	}
}

func TestMessengerNetwork(t *testing.T) {
	fb, err := New("facebook", &config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	connector := fb.Connector.(*facebook.MetaConnector)
	if connector.Config.ThreadBackfill.BatchCount != 0 {
		t.Errorf("Messenger should sync only the recent chats, like Beeper: %+v", connector.Config.ThreadBackfill)
	}
	if !connector.Config.CacheConnectionState {
		t.Error("Expected connector cache to be true")
	}
	if got := fb.Config.CommandPrefix; got != "!fb" {
		t.Errorf("Got wrong command prefix %q", got)
	}
	if got := connector.GetName().NetworkID; got != "facebook" {
		t.Errorf("Got wrong network name %q", got)
	}
}

func TestSignalNetwork(t *testing.T) {
	sg, err := New("signal", &config.Config{})
	if err != nil {
		t.Fatal(err)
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
