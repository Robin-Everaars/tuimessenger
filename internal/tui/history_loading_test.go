package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"maunium.net/go/mautrix/id"
)

func TestSpinnerTurns(t *testing.T) {
	start := time.UnixMilli(1_000_000)
	seen := map[string]bool{}
	for i := range len(spinnerFrames) {
		seen[spinnerFrame(start.Add(time.Duration(i)*spinnerInterval))] = true
	}
	if len(seen) != len(spinnerFrames) {
		t.Errorf("one turn shows %d of %d frames", len(seen), len(spinnerFrames))
	}
	if spinnerFrame(start) != spinnerFrame(start.Add(spinnerInterval/2)) {
		t.Error("the frame changes only every interval")
	}
}

func drawn(view *MessageView, h int) string {
	sim := tcell.NewSimulationScreen("")
	_ = sim.Init()
	sim.SetSize(80, h)
	view.Draw(sim)
	return strings.Join(screenText(sim, 80, h), "\n")
}

// A short chat fetches at most maxAutoLoads pages by itself to fill the screen; scrolling up loads the rest.
func TestFillScreenIsCapped(t *testing.T) {
	view, room := bubbleView(t)
	loads := 0
	old := fillScreen
	fillScreen = func(*MainView, id.RoomID) { loads++ }
	t.Cleanup(func() { fillScreen = old })
	for i := range 3 {
		liveSync(room, burstEvt(room, i+1, burstSender, time.Now().Add(-time.Hour), fmt.Sprint("msg ", i)))
	}
	if !room.HasMoreHistory() {
		t.Fatal("a new room should have more history")
	}
	for range 10 {
		drawn(view, 40)
	}
	if loads != maxAutoLoads {
		t.Errorf("%d automatic loads in 10 redraws, want %d", loads, maxAutoLoads)
	}
}

// While a page loads the top line spins, and an empty chat says it's loading instead of "quite empty".
func TestLoadingSpinnerShows(t *testing.T) {
	view, room := bubbleView(t)
	old := fillScreen
	fillScreen = func(*MainView, id.RoomID) {}
	t.Cleanup(func() { fillScreen = old })
	room.Paginating.Store(true)
	if got := drawn(view, 10); !strings.Contains(got, "Loading messages…") || !strings.ContainsAny(got, strings.Join(spinnerFrames, "")) {
		t.Errorf("empty chat while loading:\n%s", got)
	}
	liveSync(room, burstEvt(room, 1, burstSender, time.Now().Add(-time.Hour), "hello"))
	if got := drawn(view, 10); !strings.Contains(got, "Loading older messages…") {
		t.Errorf("top line while loading:\n%s", got)
	}
	room.Paginating.Store(false)
	if got := drawn(view, 10); !strings.Contains(got, "Scroll up to load more messages.") {
		t.Errorf("top line when idle:\n%s", got)
	}
}
