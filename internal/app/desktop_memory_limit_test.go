package app

import (
	"runtime/debug"
	"testing"
)

func TestConfigureDesktopMemoryLimit(t *testing.T) {
	previous := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(previous)
	debug.SetMemoryLimit(192 << 20)
	t.Setenv("GOMEMLIMIT", "192MiB")
	configureDesktopMemoryLimit()
	if got := debug.SetMemoryLimit(-1); got != 192<<20 {
		t.Fatalf("explicit memory limit replaced: %d", got)
	}
	t.Setenv("GOMEMLIMIT", "")
	configureDesktopMemoryLimit()
	if got := debug.SetMemoryLimit(-1); got != desktopMemoryLimit {
		t.Fatalf("default memory limit=%d", got)
	}
}
