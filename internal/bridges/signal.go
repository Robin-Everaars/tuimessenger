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
