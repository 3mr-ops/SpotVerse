package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// playingApp is an app playing a track with lyrics, at a position the test
// sets with pl.Seek, and the number of times its view was built.
func playingApp() (*app, *ui.Tester, *int) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := spotify.Track{ID: "7", Name: "宝船", Artists: []spotify.Artist{{Name: "DOUDOU"}}, Duration: 200000}
	a.pl.Cue([]spotify.Track{tr})
	// A line every 10 seconds, sung over the first 5 of them.
	var lrc string
	for i := range 12 {
		lrc += "[0" + string(rune('0'+i*10/60)) + ":" + string(rune('0'+i*10%60/10)) + "0.00]一二三四五六\n"
	}
	lines := lyrics.Build(lrc, "", "")
	for i := range lines {
		l := &lines[i]
		l.End = l.At + 5*time.Second
		l.Words = lyrics.SpreadWords(l.Text, l.At, l.End)
	}
	a.pl.SetLyrics(lines)
	a.pl.Hold(0)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; a.view(c) }, 1200, 800)
	return a, tt, &builds
}

// framesAt counts the frames the view asks for over a second, at 60 a
// second, with playback held at pos.
func framesAt(a *app, tt *ui.Tester, pos time.Duration) int {
	a.pl.Seek(pos)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	asked := 0
	for range 60 {
		tt.Advance(time.Second / 60)
		if tt.FramePending() {
			asked++
			tt.Frame()
		}
	}
	return asked
}

// Now Playing asks for frames only as fast as what it shows changes. The
// Tester runs timers as it settles a frame, so this counts only what does
// not change for a while: a frame log of the app (MYGO_FRAME_STATS) measures
// the rest.
func TestNowPlayingFrameBudget(t *testing.T) {
	a, tt, _ := playingApp()
	if n := framesAt(a, tt, 12*time.Second); n > 3 {
		t.Errorf("a page under the player: %d frames a second", n)
	}
	a.nowPlaying, a.npPane = true, paneStage
	if n := framesAt(a, tt, 18*time.Second); n > 12 {
		t.Errorf("the stage between lines: %d frames a second", n)
	}
}

// Another song's backdrop fades in over the last one's, which is then let
// go, so that the backdrop stops asking for frames.
func TestBackdropFadeEnds(t *testing.T) {
	a, tt, _ := coverApp(t)
	// coverApp disables motion for unrelated cover-gesture tests. This
	// test explicitly exercises the animated crossfade.
	tt.SetPreferences(ui.Preferences{})
	a.art.art[regularCoverRequest("a", 640)+"#backdrop"] = &artwork{tint: ui.RGB(200, 40, 40)}
	a.art.art[regularCoverRequest("b", 640)+"#backdrop"] = &artwork{tint: ui.RGB(40, 40, 200)}
	q := a.pl.Queue()
	q[1].Album.PicURL, q[2].Album.PicURL = "a", "b"
	tt.Frame()
	a.pl.Next()
	tt.Frame()
	if a.backdropCache.before == nil {
		t.Fatal("the backdrop changed songs without fading")
	}
	tt.Advance(backdropFade + 100*time.Millisecond)
	tt.Frame()
	if a.backdropCache.before != nil {
		t.Error("the last song's backdrop still fades after the fade")
	}
}

// The player keeps lighting sung words but leaves a completed line still through the interlude.
func TestNowPlayingSungLineRests(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricsStyle = "classic"
	a.pl.Cue([]spotify.Track{{ID: "word-schedule", Duration: 20000}})
	a.pl.SetLyrics([]lyrics.Line{
		{Text: "first", Words: []lyrics.Word{{Text: "first", Start: time.Second, End: 2 * time.Second}}},
		{Text: "second", At: 10 * time.Second, Words: []lyrics.Word{{Text: "second", Start: 10 * time.Second, End: 11 * time.Second}}},
	})
	a.pl.Hold(4 * time.Second)
	builds := 0
	view := ui.NewTester(func(c *ui.Context) {
		builds++
		a.lyricsPane(c, a.pl.Current(), 350)
	}, 600, 350)
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	view.Frame()
	view.Advance(time.Second)
	baseline := builds
	view.Advance(time.Second)
	if n := builds - baseline; n != 0 {
		t.Errorf("the interlude rebuilt a still lyrics pane %d times", n)
	}

	a.pl.Hold(1500 * time.Millisecond)
	view.Frame()
	baseline = builds
	view.Advance(160 * time.Millisecond)
	if n := builds - baseline; n < 2 {
		t.Errorf("sung words stopped refreshing mid-word: %d redraws", n)
	}
}

// A line shown early waits at the playback rate for its first word, and rests at its end.
func TestNowPlayingWordWait(t *testing.T) {
	line := lyrics.Line{Words: []lyrics.Word{
		{Start: 10 * time.Second, End: 11 * time.Second},
		{Start: 11 * time.Second, End: 12 * time.Second},
	}}
	for _, tc := range []struct {
		pos, want time.Duration
		rate      float64
		active    bool
	}{
		{7 * time.Second, 3 * time.Second, 1, true},
		{7 * time.Second, 1500 * time.Millisecond, 2, true},
		{7 * time.Second, 6 * time.Second, 0.5, true},
		{10500 * time.Millisecond, 40 * time.Millisecond, 2, true},
		{12 * time.Second, 0, 1, false},
		{15 * time.Second, 0, 1, false},
	} {
		if got, active := wordsWait(&line, tc.pos, tc.rate); got != tc.want || active != tc.active {
			t.Errorf("at %v (%gx): got %v, %v; want %v, %v", tc.pos, tc.rate, got, active, tc.want, tc.active)
		}
	}
}

// Closing Now Playing releases both canvases after its transition, and reopening draws a fresh backdrop.
func TestNowPlayingBackdropCanvasesReleasedOnClose(t *testing.T) {
	a, view, _ := coverApp(t)
	// Keep the fade and close animation enabled: this test must start
	// with both canvases alive.
	view.SetPreferences(ui.Preferences{})
	a.art.art[regularCoverRequest("a", 640)+"#backdrop"] = &artwork{tint: ui.RGB(200, 40, 40)}
	a.art.art[regularCoverRequest("b", 640)+"#backdrop"] = &artwork{tint: ui.RGB(40, 40, 200)}
	queue := a.pl.Queue()
	queue[1].Album.PicURL, queue[2].Album.PicURL = "a", "b"
	view.Frame()
	a.pl.Next()
	view.Frame()
	if a.backdropCache.canvas == nil || a.backdropCache.before == nil {
		t.Fatal("expected current and fading backdrops")
	}

	a.nowPlaying = false
	view.Frame()
	if a.backdropCache.canvas == nil {
		t.Fatal("the backdrop disappeared before the close animation finished")
	}
	view.Advance(npSettle + 50*time.Millisecond)
	view.Frame()
	if a.backdropCache.canvas != nil || a.backdropCache.before != nil {
		t.Fatal("closed Now Playing retained backdrop canvases")
	}

	a.nowPlaying = true
	view.Frame()
	if a.backdropCache.canvas == nil || a.backdropCache.before != nil {
		t.Fatal("reopening did not create a fresh backdrop without the stale fade")
	}
}
