package app

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/shazam"
)

// Seed an inert meter, not a real audio session, to exercise app demand.
func seedSpectrumMeter(a *app) (*spectrumMeter, context.Context) {
	ctx, cancel := context.WithCancel(context.Background())
	meter := &spectrumMeter{cancel: cancel}
	meter.sample.Store(&spectrumSample{bands: [4]float32{.2, .3, .4, .5}})
	a.spectrum = meter
	return meter, ctx
}

func TestNowPlayingSpectrumCapturesOnlyWhenVisible(t *testing.T) {
	if !shazam.CanRecord {
		t.Skip("no spectrum capture on this platform")
	}
	a, view, _ := playingApp()
	a.settings.GlassIntensity = 0
	view.SetSize(760, 420)
	a.nowPlaying, a.npPane = true, paneLyrics
	a.settings.LyricsVisualizer = "spectrum"
	meter, ctx := seedSpectrumMeter(a)
	t.Cleanup(func() { a.syncSpectrum(false) })
	view.Frame()
	view.Advance(time.Second)
	if a.spectrum != meter || ctx.Err() != nil {
		t.Fatal("visible visualizer lost its worker")
	}
	// Blur is not obscuring: keep a meter shown beside another active app.
	view.SetWindowActive(false)
	view.Frame()
	if a.spectrum != meter || ctx.Err() != nil {
		t.Fatal("blur removed a still-visible visualizer")
	}
	view.SetWindowHidden(true)
	view.Frame()
	if a.spectrum != nil || ctx.Err() != context.Canceled {
		t.Fatal("hidden Now Playing kept the audio monitor alive")
	}
	if !a.pl.Playing() {
		t.Fatal("hiding the visualizer interrupted playback")
	}
	view.Advance(time.Second)
	if view.FramePending() {
		t.Fatal("the hidden window retained a frame")
	}
	// Seed the next visible worker too, so no loopback capture can start in a test.
	meter, ctx = seedSpectrumMeter(a)
	view.SetWindowHidden(false)
	view.Frame()
	if a.spectrum != meter || ctx.Err() != nil {
		t.Fatal("restoring Now Playing did not retain visible spectrum demand")
	}
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	view.Frame()
	if a.spectrum != nil || ctx.Err() != context.Canceled {
		t.Fatal("Reduce Motion kept audio spectrum capture alive")
	}
	a.nowPlaying = false
	_, ctx = seedSpectrumMeter(a)
	view.SetPreferences(ui.Preferences{})
	view.Frame()
	if a.spectrum != nil || ctx.Err() != context.Canceled {
		t.Fatal("leaving Now Playing did not cancel its visualizer")
	}
}

func TestMainPlaybackVisualsSuspendWithoutWaitingForFrame(t *testing.T) {
	a := newTestApp()
	_, ctx := seedSpectrumMeter(a)
	a.suspendMainPlaybackVisuals()
	if ctx.Err() != context.Canceled || a.spectrum != nil {
		t.Fatal("the hide/minimize handler let the worker outlive the window")
	}
	// Windows may report both a minimize and a hide for the same action.
	a.suspendMainPlaybackVisuals()
}
