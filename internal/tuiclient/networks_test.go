package tuiclient

import (
	"context"
	"errors"
	"testing"
)

// On a first launch the chat list asks for the networks before you've logged in: that must be an error the caller
// retries, not a crash (it panicked on the missing backend address).
func TestNetworksBeforeLogin(t *testing.T) {
	b := newTestBackend(t)
	if _, err := b.Networks(context.Background()); !errors.Is(err, errNotLoggedIn) {
		t.Fatalf("Networks before login: %v, want errNotLoggedIn", err)
	}
}
