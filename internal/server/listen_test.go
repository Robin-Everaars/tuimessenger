package server

import (
	"strings"
	"testing"
)

// The backend only listens where other machines can't reach it, unless you say the network is already encrypted.
func TestCheckListen(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:8008":   true,
		"127.0.0.2:8008":   true,
		"[::1]:8008":       true,
		"localhost:8008":   true,
		"LocalHost:9000":   true,
		":8008":            false, // every interface
		"0.0.0.0:8008":     false,
		"[::]:8008":        false,
		"192.168.1.5:8008": false,
		"100.64.0.7:8008":  false, // a Tailscale address still needs -allow-remote
		"mybox.local:8008": false, // a host name could resolve anywhere
	} {
		err := CheckListen(addr, false)
		if (err == nil) != ok {
			t.Errorf("%s: %v, want allowed=%v", addr, err, ok)
		}
		if err != nil && !strings.Contains(err.Error(), "-allow-remote") {
			t.Errorf("%s: the error should say how to allow it: %v", addr, err)
		}
		if err := CheckListen(addr, true); err != nil {
			t.Errorf("%s with -allow-remote: %v", addr, err)
		}
	}
	if err := CheckListen("8008", true); err == nil {
		t.Error("an address without a port is refused even with -allow-remote")
	}
}
