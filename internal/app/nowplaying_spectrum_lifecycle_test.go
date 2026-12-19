package app

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/shazam"
	"vinyl/internal/spotify"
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

// Seed the loopback worker to count its lifetime without recording system
// audio. Fog can be enabled in preferences even when no visible effect reads it.
func TestNowPlayingKeepsAudioWorkerOnlyForVisibleEffects(t *testing.T) {
	if !shazam.CanRecord {
		t.Skip("no spectrum capture on this platform")
	}
	cases := []struct {
		label, theme, backdrop, visualizer string
		pane                               int
		speed                              float64
		wantWorker                         bool
	}{
		{label: "dark lyrics hide fog", backdrop: "dark", speed: .45},
		{label: "dark stage hides fog", backdrop: "dark", pane: paneStage, speed: .45},
		{label: "frozen fog", visualizer: "album", speed: 0},
		{label: "Studio Paper replaces fog", theme: "studio-paper", speed: .45},
		{label: "Signal replaces fog", theme: "signal", speed: .45},
		{label: "Deep Glass replaces fog", visualizer: deepGlassMode, speed: .45},
		{label: "moving visible fog", speed: .45, wantWorker: true},
		{label: "queue with dark lyrics still shows fog", backdrop: "dark", pane: paneQueue, speed: .45, wantWorker: true},
		{label: "visible spectrum without fog", backdrop: "dark", visualizer: "bars", wantWorker: true},
		{label: "Signal still shows the mosaic over the cover", theme: "signal", visualizer: "spectrum", wantWorker: true},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			a, v, _ := playingApp()
			a.nowPlaying, a.npPane = true, tc.pane
			a.settings.AppTheme, a.settings.LyricsTheme = tc.theme, tc.backdrop
			a.settings.LyricsVisualizer, a.settings.GlassIntensity = tc.visualizer, 0
			a.settings.Fog, a.settings.FogSpeed = true, tc.speed
			meter, ctx := seedSpectrumMeter(a)
			t.Cleanup(func() { a.syncSpectrum(false) })
			v.Frame()
			if got := a.spectrum == meter && ctx.Err() == nil; got != tc.wantWorker {
				t.Fatalf("audio worker still running=%v, want %v", got, tc.wantWorker)
			}
			if !tc.wantWorker && (a.spectrum != nil || ctx.Err() != context.Canceled) {
				t.Fatal("the unused worker was not canceled")
			}
			if !a.pl.Playing() {
				t.Fatal("changing the visual effect interrupted playback")
			}
		})
	}
}

// Use the real main player layout and an inert monitor. Changing album
// preferences must change what draws, not merely the picker or capture gate.
func TestAlbumVisualizerAndSpectrumDemandAgree(t *testing.T) {
	if !shazam.CanRecord {
		t.Skip("no spectrum capture on this platform")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricsVisualizer = "album"
	a.settings.LyricsLanguage, a.settings.LyricsTheme = "off", "dark"
	a.settings.Fog, a.settings.FogSpeed, a.settings.GlassIntensity = true, .45, 0
	a.nowPlaying, a.npPane = true, paneLyrics
	a.albumVisualizer = albumVisualizerState{
		account: a.profile.UserID,
		modes:   map[string]string{albumFixtureA: "spectrum", albumFixtureB: deepGlassMode},
	}
	view := ui.NewTester(a.view, 950, 620)
	t.Cleanup(func() { a.syncSpectrum(false) })
	frame := func(label string, wantMode string, wantWorker bool) {
		t.Helper()
		a.syncSpectrum(false)
		meter, ctx := seedSpectrumMeter(a)
		view.Frame()
		if got := a.lyricsVisualizerMode(); got != wantMode {
			t.Fatalf("%s: effective visualizer %q, want %q", label, got, wantMode)
		}
		if active := a.spectrum == meter && ctx.Err() == nil; active != wantWorker {
			t.Fatalf("%s: audio worker active=%v, want %v", label, active, wantWorker)
		}
		if !wantWorker && (a.spectrum != nil || ctx.Err() != context.Canceled) {
			t.Fatalf("%s: metering worker was not canceled", label)
		}
	}
	song := func(id string) {
		a.pl.Cue([]spotify.Track{{ID: id, Name: id, Duration: 200_000, Album: spotify.Album{ID: id}}})
		a.pl.SetLyrics(nil)
	}
	song(albumFixtureA)
	frame("A, paused", "spectrum", false)
	song(albumFixtureB)
	frame("B, paused", deepGlassMode, false)
	song(albumFixtureA)
	if a.pl.Playing() {
		t.Fatal("changing the album while paused restarted playback")
	}
	a.pl.Hold(time.Second)
	frame("A, playing; live cover spectrum ignores the dark lyric backdrop", "spectrum", true)
	song(albumFixtureB)
	frame("B, playing; Deep Glass replaces fog and spectrum", deepGlassMode, false)
	song(albumFixtureA)
	frame("back to A without restarting playback", "spectrum", true)
	view.SetSize(540, 620)
	frame("automatic portrait takes precedence", "spectrum", false)
	if !a.portraitShowing {
		t.Fatal("not in portrait")
	}
	view.SetSize(950, 620)
	a.settings.LyricsVisualizer = artworkGlowMode
	frame("global Vertical Player takes precedence", artworkGlowMode, false)
	a.settings.LyricsVisualizer = "album"
	view.SetWindowHidden(true)
	frame("hidden window stays idle", "spectrum", false)
	view.SetWindowHidden(false)
	song("spotify:album:123456789012345678901C")
	frame("global fallback on C with dark lyrics", "album", false)
	a.settings.LyricsTheme = "cover"
	frame("global fallback on C with visible moving fog", "album", true)
	a.settings.FogSpeed = 0
	frame("global fallback on C with frozen fog", "album", false)
	if !a.pl.Playing() {
		t.Fatal("changing the visualization interrupted playback")
	}
}
