//go:build signal

// Signal talks to libsignal through cgo: the binary links libsignal_ffi at build time and loads it at
// runtime. Neither the CI runners nor the release archives carry that library, so the connector is
// behind this tag and the Nix package builds it in. Without the tag there is no Signal network, which
// the networks panel and the icon map handle by absence.
package bridges

import (
	signal "go.mau.fi/mautrix-signal/pkg/connector"

	"github.com/whyyor/tuimessenger/internal/config"
)

func init() {
	register("signal", newSignal)
}

func newSignal(_ *config.Config) (*Network, error) {
	connector := &signal.SignalConnector{}
	sig, err := loadDefaults[signal.SignalConfig](connector)
	if err != nil {
		return nil, err
	}
	// The name the Signal app lists this session under in its linked devices.
	sig.DeviceName = "tuimessenger"
	// The Signal app tells you in the chat when a contact's safety number changes; that's a security
	// event, so it's not silenced the way bridge status notices are.
	sig.IdentityChangeNotices = true
	return &Network{Connector: connector, Config: baseConfig("!sig")}, nil
}
