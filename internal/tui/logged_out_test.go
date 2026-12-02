package tui

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mau.fi/util/jsontime"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/id"

	"github.com/whyyor/tuimessenger/internal/hicli/database"
	"github.com/whyyor/tuimessenger/internal/hicli/jsoncmd"
	"github.com/whyyor/tuimessenger/internal/rpc/client"
	"github.com/whyyor/tuimessenger/internal/rpc/store"
	"github.com/whyyor/tuimessenger/internal/tui/config"
)

func resetLoggedOut(t *testing.T) {
	loggedOutNetworks.Store(nil)
	t.Cleanup(func() { loggedOutNetworks.Store(nil) })
}

// Only a network the backend lists with no login counts as logged out; not knowing yet hides nothing.
func TestNetworkLoggedOut(t *testing.T) {
	resetLoggedOut(t)
	if networkLoggedOut("facebook") {
		t.Error("before the backend answered, nothing is logged out")
	}
	noteNetworks([]client.Network{
		{Name: "facebook"},
		{Name: "whatsapp", Logins: []client.NetworkLogin{{ID: "1", State: "CONNECTED"}}},
		{Name: "telegram", Logins: []client.NetworkLogin{{ID: "2", State: "BAD_CREDENTIALS"}}},
	})
	for bridge, want := range map[string]bool{
		"facebook": true,  // no login
		"whatsapp": false, // logged in
		"telegram": false, // session expired: still shown, so you see you have to log in again
		"slack":    false, // not in the list: unknown shows
		"":         false, // native Matrix room
	} {
		if got := networkLoggedOut(bridge); got != want {
			t.Errorf("%q: %v, want %v", bridge, got, want)
		}
	}
}

func TestListedRoomsHidesLoggedOutNetworks(t *testing.T) {
	rooms := []*store.RoomListEntry{
		{RoomID: "wa", Bridge: "whatsapp"},
		{RoomID: "fb", Bridge: "facebook"},
		{RoomID: "fb-open", Bridge: "facebook"},
		{RoomID: "native"},
	}
	hidden := func(bridge string) bool { return bridge == "facebook" }
	var got []string
	for _, r := range listedRooms(rooms, "fb-open", hidden) {
		got = append(got, string(r.RoomID))
	}
	if want := []string{"wa", "fb-open", "native"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v (the open chat stays)", got, want)
	}
	if len(listedRooms(rooms, "", nil)) != 4 || rooms[1].RoomID != "fb" {
		t.Error("nil hides nothing, and the shared list is left alone")
	}
}

// The screen reads the cache while the background loop replaces it.
func TestLoggedOutNetworksConcurrent(t *testing.T) {
	resetLoggedOut(t)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 1000 {
			noteNetworks([]client.Network{{Name: "facebook"}})
		}
	}()
	go func() {
		defer wg.Done()
		for range 1000 {
			_ = networkLoggedOut("facebook")
		}
	}()
	wg.Wait()
}

// A main view with a WhatsApp and a Messenger chat (the network comes from the members' IDs).
func networksMain(t *testing.T) *MainView {
	t.Helper()
	gs := store.NewStore()
	room := func(roomID id.RoomID, name string, hero id.UserID) *jsoncmd.SyncRoom {
		return &jsoncmd.SyncRoom{Meta: &database.Room{ID: roomID, Name: &name,
			LazyLoadSummary:  &mautrix.LazyLoadSummary{Heroes: []id.UserID{hero}},
			SortingTimestamp: jsontime.UM(time.Now())}}
	}
	gs.ApplySync(&jsoncmd.SyncComplete{Rooms: map[id.RoomID]*jsoncmd.SyncRoom{
		"!wa:x": room("!wa:x", "Peter", "@whatsapp_1:x"),
		"!fb:x": room("!fb:x", "Nadia", "@facebook_2:x"),
	}})
	main := &MainView{matrix: &client.Client{Store: gs}, config: &config.Config{}, parent: &App{}}
	main.roomList = &RoomList{parent: main}
	return main
}

// Ctrl+k leaves out a logged-out network's chats, also with no chat open, and the toggle brings them back.
func TestLoggedOutChatsInSwitcherAndToggle(t *testing.T) {
	resetLoggedOut(t)
	_, _, _ = fakeToasts(t)
	main := networksMain(t)
	main.config.Dir = t.TempDir()
	noteNetworks([]client.Network{{Name: "facebook"}, {Name: "whatsapp", Logins: []client.NetworkLogin{{ID: "1"}}}})
	if got := switcherNames(NewFuzzySearchModal(main, 42, 12)); !slices.Equal(got, []string{"Peter"}) {
		t.Errorf("hidden: %v", got)
	}
	toggle := func() {
		t.Helper()
		for _, item := range (&CommandPalette{parent: main}).commandItems() {
			if strings.HasPrefix(item.title, "Chats of logged-out networks: ") {
				item.run()
				return
			}
		}
		t.Fatal("no logged-out toggle in the palette")
	}
	toggle()
	if !main.config.Preferences.ShowLoggedOut || main.roomList.hiddenNetworks()("facebook") {
		t.Fatal("shown: the preference is on and nothing is hidden")
	}
	if got := switcherNames(NewFuzzySearchModal(main, 42, 12)); len(got) != 2 {
		t.Errorf("shown: %v", got)
	}
	toggle()
	if main.config.Preferences.ShowLoggedOut || !main.roomList.hiddenNetworks()("facebook") {
		t.Error("hidden again")
	}
}
