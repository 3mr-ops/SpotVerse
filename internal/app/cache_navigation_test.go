package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/player"
)

func TestSettingsOnlyScansCacheWhenStorageControlsAreShown(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cache = player.NewCache(t.TempDir(), 1<<20)
	scans := make(chan struct{}, 20)
	old := getTrackCacheSize
	getTrackCacheSize = func(*player.Cache) int64 {
		scans <- struct{}{}
		return 0
	}
	t.Cleanup(func() { getTrackCacheSize = old })
	settings := route{page: pageSettings}
	other := route{page: pageCharts}
	v := ui.NewTester(a.settingsPage, 1000, 900)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	for range 6 {
		a.open(settings)
		v.Frame()
		a.open(other)
	}
	select {
	case <-scans:
		t.Fatal("opening Appearance initiated a track-cache disk scan")
	case <-time.After(100 * time.Millisecond):
	}
	a.open(settings)
	a.settingsSection = settingsSystem
	for range 4 {
		v.Frame()
	}
	select {
	case <-scans:
	case <-time.After(2 * time.Second):
		t.Fatal("showing storage controls never requested a cache measurement")
	}
	select {
	case <-scans:
		t.Fatal("redrawing storage controls requested a second cache measurement")
	case <-time.After(100 * time.Millisecond):
	}
}
