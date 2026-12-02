package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"maunium.net/go/mautrix/id"

	"github.com/whyyor/tuimessenger/internal/hicli/jsoncmd"
)

func TestSpinnerTurns(t *testing.T) {
	start := time.UnixMilli(1000 * spinnerInterval.Milliseconds()) // the start of a frame, whatever the interval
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

// The loading line sits centred on the row right above the oldest message's date rule, in the date rule's colour.
func TestLoadingLineAboveDateRule(t *testing.T) {
	view, room := bubbleView(t)
	old := fillScreen
	fillScreen = func(*MainView, id.RoomID) {}
	t.Cleanup(func() { fillScreen = old })
	liveSync(room, burstEvt(room, 1, burstSender, time.Now().Add(-time.Hour), "hello"))
	room.Paginating.Store(true)
	const w, h = 80, 20
	sim := tcell.NewSimulationScreen("")
	_ = sim.Init()
	sim.SetSize(w, h)
	view.Draw(sim)
	lines := screenText(sim, w, h)
	loading, rule := -1, -1
	for y, line := range lines {
		if strings.Contains(line, "Loading older messages") {
			loading = y
		} else if rule < 0 && strings.Contains(line, "──") {
			rule = y
		}
	}
	if loading < 0 || rule < 0 || loading != rule-1 {
		t.Fatalf("loading line on row %d, date rule on row %d: want it right above\n%s", loading, rule, strings.Join(lines, "\n"))
	}
	text := strings.TrimSpace(lines[loading])
	left := strings.Index(lines[loading], text)
	if right := w - left - len([]rune(text)); left-right > 1 || right-left > 1 {
		t.Errorf("not centred: %d columns left, %d right", left, right)
	}
	_, _, style, _ := sim.GetContent(left, loading)
	if fg, _, _ := style.Decompose(); fg != ColorStatusText {
		t.Errorf("colour %v, want the date rule's (status text) %v", fg, ColorStatusText)
	}
}

// Every frame is as wide as the others, so the text after the spinner stays put while it turns.
func TestSpinnerFramesSameWidth(t *testing.T) {
	for _, f := range spinnerFrames {
		if w := runewidth.StringWidth(f); w != runewidth.StringWidth(spinnerFrames[0]) {
			t.Errorf("%q is %d wide", f, w)
		}
	}
}

// Once the history is exhausted the top line says so instead of promising more.
func TestNoOlderMessagesLine(t *testing.T) {
	view, room := bubbleView(t)
	old := fillScreen
	fillScreen = func(*MainView, id.RoomID) {}
	t.Cleanup(func() { fillScreen = old })
	liveSync(room, burstEvt(room, 1, burstSender, time.Now().Add(-time.Hour), "hello"))
	if got := drawn(view, 10); !strings.Contains(got, "Scroll up to load more messages.") {
		t.Fatalf("before the history ran out:\n%s", got)
	}
	room.ApplyPagination(&jsoncmd.PaginationResponse{HasMore: false})
	got := drawn(view, 10)
	if !strings.Contains(got, "No older messages here.") || strings.Contains(got, "Scroll up") {
		t.Errorf("after the history ran out:\n%s", got)
	}
}

// An empty chat says so centred in the pane, in grey.
func TestEmptyChatCentred(t *testing.T) {
	view, _ := bubbleView(t)
	old := fillScreen
	fillScreen = func(*MainView, id.RoomID) {}
	t.Cleanup(func() { fillScreen = old })
	const w, h = 60, 20
	sim := tcell.NewSimulationScreen("")
	_ = sim.Init()
	sim.SetSize(w, h)
	view.Draw(sim)
	const text = "It's quite empty in here."
	lines := screenText(sim, w, h)
	x := strings.Index(lines[h/2], text)
	if x < 0 || x != (w-len(text))/2 {
		t.Fatalf("want it centred on row %d:\n%s", h/2, strings.Join(lines, "\n"))
	}
	if _, _, style, _ := sim.GetContent(x, h/2); func() bool { fg, _, _ := style.Decompose(); return fg != ColorStatusText }() {
		t.Error("it should be grey (the status text colour)")
	}
}
