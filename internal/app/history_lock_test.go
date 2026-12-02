package app

import (
	"testing"
	"time"
)

// A slow history fetch in one chat doesn't hold up another chat's; two in the same chat still take turns.
func TestHistoryLockPerChat(t *testing.T) {
	a := &App{}
	slow := a.historyLock("!messenger:x")
	slow.Lock()
	defer slow.Unlock()
	got := make(chan struct{})
	go func() {
		other := a.historyLock("!whatsapp:x")
		other.Lock()
		other.Unlock()
		close(got)
	}()
	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("another chat waited for the slow one")
	}
	if a.historyLock("!messenger:x") != slow {
		t.Error("the same chat should share one lock")
	}
}
