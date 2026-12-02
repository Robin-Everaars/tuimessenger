package tui

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/whyyor/tuimessenger/internal/rpc/client"
	"github.com/whyyor/tuimessenger/internal/tui/debug"
)

// loggedOutNetworks says which networks have no login, so their chats can be hidden; nil until the backend answered.
var loggedOutNetworks atomic.Pointer[map[string]bool]

// noteNetworks records the backend's networks: a new map each time, as the screen may be reading the old one.
func noteNetworks(networks []client.Network) {
	m := make(map[string]bool)
	for _, n := range networks {
		m[n.Name] = len(n.Logins) == 0
	}
	loggedOutNetworks.Store(&m)
}

// networkLoggedOut: unknown networks and "not fetched yet" count as logged in, so nothing hides by mistake.
func networkLoggedOut(bridge string) bool {
	if bridge == "" {
		return false
	}
	p := loggedOutNetworks.Load()
	if p == nil {
		return false
	}
	return (*p)[bridge]
}

// shownHidden names the show_logged_out state for the Ctrl+p toggle.
func shownHidden(shown bool) string {
	if shown {
		return "shown"
	}
	return "hidden"
}

// tickNetworks keeps loggedOutNetworks current: networks can log out on their own or from another client, so it
// checks every few minutes, retrying until the backend answers at startup.
func (view *MainView) tickNetworks() {
	defer debug.Recover()
	backend, ok := view.matrix.Backend.(client.NetworkSettings)
	if !ok {
		return
	}
	fetch := func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), netRequestTimeout)
		defer cancel()
		networks, err := backend.Networks(ctx)
		if err != nil {
			debug.Print("Failed to list networks:", err)
			return false
		}
		noteNetworks(networks)
		view.parent.Render()
		return true
	}
	for !fetch() {
		time.Sleep(10 * time.Second)
	}
	for range time.Tick(2 * time.Minute) {
		fetch()
	}
}
