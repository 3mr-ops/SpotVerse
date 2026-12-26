package app

import (
	"context"
	"testing"
	"vinyl/internal/player"
)

func TestTranslationDemandNeedsARealLyricsSurface(t *testing.T) {
	for _, tc := range []struct {
		surfaces            lyricSurfaceDemand
		enabled, song, want bool
	}{
		{lyricSurfaceDemand{}, true, true, false},
		{lyricSurfaceDemand{main: true}, true, true, true},
		{lyricSurfaceDemand{desktop: true}, true, true, true},
		{lyricSurfaceDemand{mini: true}, true, true, true},
		{lyricSurfaceDemand{main: true, desktop: true}, true, true, true},
		{lyricSurfaceDemand{main: true}, false, true, false},
		{lyricSurfaceDemand{desktop: true}, true, false, false},
	} {
		if got := tc.surfaces.wantsTranslation(tc.enabled, tc.song); got != tc.want {
			t.Errorf("%+v => %t, want %t", tc, got, tc.want)
		}
	}
}

// The desktop overlay is the visible consumer even when the main window
// is absent. Closing that last surface cancels its existing owned cycle.
func TestTranslationLeavesDesktopCycleRunningUntilLastSurfaceCloses(t *testing.T) {
	if !bundledTranslationSupported {
		t.Skip("no bundled runtime on this platform")
	}
	a, _, _ := playingApp()
	a.settings.LyricsLanguage, a.settings.LyricsEndpoint = "ar", player.BundledTranslationURL
	a.desk = &desk{a: a, shown: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.translationLifecycle = &bundledTranslationLifecycle{cycle: &translationCycle{cancel: cancel}}
	a.win = nil
	a.syncTranslationDemand()
	if ctx.Err() != nil {
		t.Fatal("hidden main window canceled the visible desktop lyric consumer")
	}
	a.desk.shown = false
	a.syncTranslationDemand()
	if ctx.Err() != context.Canceled {
		t.Fatal("the last lyrics surface closed but its owned cycle kept running")
	}
}
