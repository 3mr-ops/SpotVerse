package app

import (
	"bytes"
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
	if !a.spectrumVisual.have || a.spectrumVisual.owner.meter != meter {
		t.Fatal("visible visualizer did not render its real inert sample")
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
	if a.spectrumVisual.have || a.spectrumVisual.owner.meter != nil || a.spectrumVisual.blocked != nil {
		t.Fatal("hidden visualizer retained an interpolation owner")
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
	if !a.spectrumVisual.have || a.spectrumVisual.owner.meter != meter {
		t.Fatal("restored visual did not use a fresh worker owner")
	}
	// Pause on the real shell after an active visual owner, using the
	// same pause-only local action as the cover-motion fixture.
	if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
		t.Fatal("could not pause synthetic local playback")
	}
	view.Frame()
	if a.spectrum != nil || ctx.Err() != context.Canceled || a.spectrumVisual != (spectrumVisualState{}) {
		t.Fatal("pause retained the visualizer worker or packet state")
	}
	a.pl.Hold(time.Second)
	meter, ctx = seedSpectrumMeter(a)
	view.Frame()
	if a.spectrum != meter || !a.spectrumVisual.have || a.spectrumVisual.owner.meter != meter {
		t.Fatal("resume did not use a new valid worker owner")
	}
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	view.Frame()
	if a.spectrum != nil || ctx.Err() != context.Canceled {
		t.Fatal("Reduce Motion kept audio spectrum capture alive")
	}
	if a.spectrumVisual.have || a.spectrumVisual.owner.meter != nil || a.spectrumVisual.blocked != nil {
		t.Fatal("Reduce Motion retained an interpolation owner")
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
		{label: "visible fog is static on software", speed: .45},
		{label: "queue with dark lyrics shows static fog on software", backdrop: "dark", pane: paneQueue, speed: .45},
		{label: "visible bars still need audio alongside static fog", backdrop: "cover", visualizer: "bars", speed: .45, wantWorker: true},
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
	frame("global fallback on C with visible software fog", "album", false)
	a.settings.FogSpeed = 0
	frame("global fallback on C with frozen fog", "album", false)
	if !a.pl.Playing() {
		t.Fatal("changing the visualization interrupted playback")
	}
}

// Exercise both capabilities without a live GPU, device, or audio worker.
// The production painter reads the same capability for drawing and demand.
func TestFogSpectrumDemandUsesMatchingPaintOnly(t *testing.T) {
	var d fogSpectrumDemand
	d.begin()
	first := d.offer()
	if first == 0 || d.finish(true) || d.fromPaint(first, false) {
		t.Fatal("an unobserved/lightweight software path requested an audio worker")
	}
	if !d.fromPaint(first, true) || d.fromPaint(first, true) || !d.finish(true) {
		t.Fatal("accelerated paint must wake the view exactly once and keep its demand")
	}
	d.begin()
	if next := d.offer(); next != first || !d.finish(true) {
		t.Fatal("an ordinary view build retired the live painter")
	}
	if !d.fromPaint(first, false) || d.fromPaint(first, false) || d.finish(true) {
		t.Fatal("a fallback to software must drop demand once, with no repeat wake")
	}

	d.begin()
	if d.offer() != first || d.finish(false) || d.fromPaint(first, true) {
		t.Fatal("pause or concealment left the old generation capable of starting audio")
	}
	d.begin()
	second := d.offer()
	if second == 0 || first == second || d.finish(true) || d.fromPaint(first, true) {
		t.Fatal("returning must wait for the new painter rather than inherit old acceleration")
	}
	if !d.fromPaint(second, true) || d.fromPaint(first, false) || !d.finish(true) {
		t.Fatal("stale software paint demoted the current accelerated owner")
	}
	d.begin()
	if d.finish(true) || d.fromPaint(second, true) {
		t.Fatal("removing Fog did not retire the generation")
	}
	d.begin()
	third := d.offer()
	d.reset()
	if third == second || d.finish(true) || d.fromPaint(third, true) {
		t.Fatal("closing the window left an observer that could invalidate")
	}
}

// Use the real main shell with the software tester and a seeded fake meter.
// No audio capture, transport, account or device is needed.
func TestSoftwareFogDemandStaysIdleAcrossViewLifecycle(t *testing.T) {
	if !shazam.CanRecord {
		t.Skip("no spectrum capture on this platform")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Fog, a.settings.FogSpeed, a.settings.GlassIntensity = true, .5, 0
	a.settings.LyricsTheme, a.settings.LyricsVisualizer = "cover", "album"
	a.nowPlaying, a.npPane = true, paneLyrics
	const position = 12 * time.Second
	a.pl.Cue([]spotify.Track{{ID: "fog-fixture", Name: "Fog fixture", Duration: 180000}})
	a.pl.SetLyrics(nil)
	view := ui.NewTester(a.view, 950, 620)
	t.Cleanup(func() { a.syncSpectrum(false) })
	frame := func(label string, wantPlaying bool) {
		t.Helper()
		_, ctx := seedSpectrumMeter(a)
		view.Frame()
		if a.spectrum != nil || ctx.Err() != context.Canceled {
			t.Fatalf("%s: software Fog retained an unused worker", label)
		}
		if a.pl.Playing() != wantPlaying || a.pl.Current() == nil || a.pl.Current().ID != "fog-fixture" {
			t.Fatalf("%s: visual demand affected playback or cleared the track", label)
		}
		if wantPlaying && a.pl.Position() != position {
			t.Fatalf("%s: visual demand moved the playhead", label)
		}
		if !a.settings.Fog || a.settings.FogSpeed != .5 || a.settings.LyricsVisualizer != "album" {
			t.Fatalf("%s: software rendering modified saved visual settings", label)
		}
	}
	frame("paused Now Playing", false)
	a.pl.Hold(position)
	frame("playing Now Playing", true)
	if a.backdropCache.canvas == nil || !a.backdropCache.fog {
		t.Fatal("visible software Fog stopped painting its backdrop")
	}
	// Seed a previously accelerated observation and an inert worker. The
	// actual software draw must revoke it, invalidate once, and let the
	// next build drop that worker. No accelerated device is used here.
	generation := a.fogSpectrum.observation.Load() &^ 1
	if !a.fogSpectrum.fromPaint(generation, true) {
		t.Fatal("visible Fog did not register a painter to exercise fallback")
	}
	frame("software demotes a prior accelerated observation", true)
	view.SetWindowHidden(true)
	frame("hidden while playing", true)
	view.SetWindowHidden(false)
	frame("visible again", true)
	a.nowPlaying = false
	frame("Home while playing", true)
	a.nowPlaying = true
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	frame("Now Playing with Reduce Motion", true)
	view.SetPreferences(ui.Preferences{})
	frame("motion preference restored", true)
}

func TestSoftwareFogPaintIsStaticWithOrWithoutMotion(t *testing.T) {
	render := func(fog bool, speed float64) []byte {
		t.Helper()
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.Fog, a.settings.FogSpeed = fog, speed
		a.pl.Cue([]spotify.Track{{ID: "fog-pixels", Duration: 180000}})
		a.pl.Hold(12 * time.Second)
		view := ui.NewTesterWith(func(c *ui.Context) {
			a.fogSpectrum.begin()
			a.backdrop(c, nil, ui.Hex("#795381"))
			if a.fogSpectrum.finish(true) {
				t.Fatal("a painted software backdrop requested audio")
			}
		}, 320, 220, ui.TesterOptions{Dark: true, Now: time.Unix(1_700_000_000, 0)})
		first := bytes.Clone(view.Image().Pix)
		view.Advance(time.Second)
		if !bytes.Equal(first, view.Image().Pix) || view.FramePending() {
			t.Fatal("software backdrop animated or kept a frame pending while held")
		}
		return first
	}
	// The enabled visual stays present, including its grain, and is exactly
	// the same software pixels at either Fog motion setting.
	soft := render(true, .5)
	if !bytes.Equal(soft, render(true, 0)) {
		t.Fatal("software Fog lost its static pixels when motion was enabled")
	}
	if bytes.Equal(soft, render(false, 0)) {
		t.Fatal("the test could not distinguish visible Fog from Fog being off")
	}
}
