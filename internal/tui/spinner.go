package tui

import (
	"time"

	"maunium.net/go/mautrix/id"

	"github.com/whyyor/tuimessenger/internal/tui/debug"
)

// spinnerFrames are rotating braille dots: they render in practically every terminal font.
var spinnerFrames = []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}

const spinnerInterval = 100 * time.Millisecond

// maxAutoLoads caps the older pages a chat fetches by itself to fill the screen on each visit, on top of the one
// switchRoom asks for when it opens with few messages: two at most, then scrolling up loads more.
const maxAutoLoads = 1

// fillScreen starts loading older messages to fill the screen; swapped out in tests.
var fillScreen = func(main *MainView, roomID id.RoomID) { go main.LoadHistory(roomID) }

// spinnerFrame is the frame to show at now; taken from the clock, so every spinner on screen turns together.
func spinnerFrame(now time.Time) string {
	return spinnerFrames[int(now.UnixMilli()/spinnerInterval.Milliseconds())%len(spinnerFrames)]
}

// animateLoading redraws the screen every spinnerInterval while a history load for roomID runs, so its spinner turns;
// only while that chat is open (elsewhere nothing shows it).
func (view *MainView) animateLoading(roomID id.RoomID, done <-chan struct{}) {
	defer debug.Recover()
	ticker := time.NewTicker(spinnerInterval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			if room := view.currentRoom; room != nil && room.Room.ID == roomID {
				view.parent.Render()
			}
		}
	}
}
