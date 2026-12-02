package tui

import (
	"testing"
	"time"
)

// A message's layout is reused while nothing it depends on changes, and made again when something does.
func TestLayoutCacheReusesAndRefreshes(t *testing.T) {
	view, room := bubbleView(t)
	now := time.Now()
	msg := textMsg(room, burstSender, now.Add(-2*time.Hour), "hello there")
	msg.Event.RowID, msg.RowID = 7, 7
	view.config.Preferences.TimestampStyle = "off"
	lay := func(width int) *bubbleLayout { return view.layoutBubbleCached(msg, width, true, nil, true, now) }

	first := lay(80)
	if lay(80) != first {
		t.Fatal("nothing changed: the layout should be reused")
	}
	view.selected = 7 // "off" timestamps show only on the selected message
	if got := lay(80); got == first || got.meta == "" {
		t.Errorf("selecting it: meta %q, reused %v", got.meta, got == first)
	}
	view.selected = 0
	before := lay(80)
	msg.Event.Reactions = map[string]int{"👍": 1}
	if lay(80) == before {
		t.Error("a new reaction should lay it out again")
	}
	before = lay(80)
	if lay(40) == before {
		t.Error("a new width should lay it out again")
	}
}

// Relative times ("5m") are recomputed once their text can have changed, not on every redraw.
func TestMetaCacheExpires(t *testing.T) {
	view, room := bubbleView(t)
	view.config.Preferences.TimestampStyle = "relative"
	sent := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	msg := textMsg(room, burstSender, sent, "hi")
	var c cachedMeta
	if got := view.metaCached(&c, msg, sent.Add(30*time.Second)); got != "now" {
		t.Fatalf("at 30s: %q", got)
	}
	if got := view.metaCached(&c, msg, sent.Add(59*time.Second)); got != "now" {
		t.Errorf("at 59s: %q", got)
	}
	if got := view.metaCached(&c, msg, sent.Add(61*time.Second)); got != "1m" {
		t.Errorf("at 61s: %q (should have expired)", got)
	}
	if got := view.metaCached(&c, msg, sent.Add(90*time.Minute)); got != "1h" {
		t.Errorf("at 90m: %q", got)
	}
	for _, tc := range []struct {
		age, want time.Duration
	}{{30 * time.Second, time.Minute}, {5*time.Minute + 10*time.Second, 6 * time.Minute}, {3*time.Hour + time.Minute, 4 * time.Hour}, {50 * time.Hour, 72 * time.Hour}} {
		if got := metaValidUntil(sent, "relative", sent.Add(tc.age)).Sub(sent); got != tc.want {
			t.Errorf("age %v: valid until +%v, want +%v", tc.age, got, tc.want)
		}
	}
	msg.Event.RedactedBy = "$redaction"
	msg.RedactedBy = "$redaction"
	if got := view.metaCached(&c, msg, sent.Add(91*time.Minute)); got != "deleted 1h" {
		t.Errorf("deleted: %q", got)
	}
}

// Your own bubbles sit at the right edge: a slightly wider pane moves them even when the text wraps the same.
func TestLayoutCacheOwnBubbleFollowsWidth(t *testing.T) {
	view, room := bubbleView(t)
	msg := textMsg(room, me, time.Now().Add(-time.Hour), "mine")
	w1, w2 := 0, 0
	for w := 60; w < 200 && w2 == 0; w++ {
		if bubbleInnerMax(w) == bubbleInnerMax(w+1) {
			w1, w2 = w, w+1
		}
	}
	if w2 == 0 {
		t.Fatal("no two widths with the same wrap width")
	}
	a := view.layoutBubbleCached(msg, w1, true, nil, true, time.Now())
	b := view.layoutBubbleCached(msg, w2, true, nil, true, time.Now())
	if a.barX != w1-1 || b.barX != w2-1 {
		t.Errorf("right edge at %d and %d, want %d and %d", a.barX, b.barX, w1-1, w2-1)
	}
}
