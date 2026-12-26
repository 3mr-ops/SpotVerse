package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

func TestSpinningCoversDoNotBuildFramesWithoutAPlaybackClock(t *testing.T) {
	const observe = 400 * time.Millisecond
	for _, tc := range []struct{ style, lang string }{
		{"cassette", "en"}, {"turntable", "ar"}, {"vinyl", "en"}, {"disc", "ar"},
	} {
		t.Run(tc.style+"/"+tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			tr := spotify.Track{ID: "spin-fixture", Name: "Cover clock", Duration: 180000}
			a.pl.Cue([]spotify.Track{tr})
			a.pl.Hold(12 * time.Second)
			// Start at the end of a synthetic radio. The explicit local
			// request to keep playing is real, but this feed returns nothing
			// until the fixture resumes it: there is no connected account,
			// media loader, or actual audio device.
			a.pl.Control = func(action string, _ any) bool { return action == "play" }
			a.pl.PlayRadio("Fixture", []spotify.Track{tr}, func(func([]spotify.Track)) {})
			a.pl.Next()
			a.pl.Control = nil
			if !a.pl.Playing() || !a.pl.Loading() || a.pl.Ready() {
				t.Fatal("fixture is not waiting without a playback clock")
			}
			const side = 132
			cover := folderStackSyntheticBitmap(1)
			builds := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.Root().Background(ui.Hex("#1B1E26"))
				a.pal = paletteFor(c.Theme())
				ui.Box(c).Size(side, side).Children(func() {
					a.styledCover(c, tc.style, cover, side, 1, true)
				})
			}, side, side, ui.TesterOptions{Dark: true, Now: time.Unix(400, 0)})
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(100 * time.Millisecond)
			stalled := builds
			v.Advance(observe)
			t.Logf("waiting for playback: %d view builds in %v", builds-stalled, observe)
			if builds != stalled {
				t.Errorf("a stationary cover kept rebuilding, %d extra builds", builds-stalled)
			}

			a.pl.EndRadio()
			out := &momentFixtureOutput{playing: true, at: 12 * time.Second}
			a.pl.AttachFixtureOutput(out)
			v.Frame()
			// Allow the tonearm's transition to settle, then verify the
			// rotating pixels move on the playback clock without timed view builds.
			v.Advance(650 * time.Millisecond)
			start := bytes.Clone(v.Image().Pix)
			advancing := builds
			moving := 0
			prev := start
			for range 24 {
				out.at += time.Second / 60
				v.Advance(time.Second / 60)
				pix := v.Image().Pix
				if !bytes.Equal(prev, pix) {
					moving++
				}
				prev = bytes.Clone(pix)
			}
			t.Logf("after playback resumes: %d moving samples/24, %d view builds in %v", moving, builds-advancing, observe)
			if builds != advancing || moving < 20 || bytes.Equal(start, v.Image().Pix) {
				t.Error("spinning should move at paint cadence without rebuilding the view")
			}

			if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
				t.Fatal("could not pause synthetic output")
			}
			v.Frame()
			v.Advance(100 * time.Millisecond)
			paused := builds
			v.Advance(observe)
			if builds != paused {
				t.Error("paused cover kept rebuilding")
			}
			beforeSeek := bytes.Clone(v.Image().Pix)
			a.pl.Seek(13 * time.Second)
			v.Frame()
			if a.pl.Playing() || out.at != 13*time.Second || bytes.Equal(beforeSeek, v.Image().Pix) {
				t.Error("paused seek did not reposition the cover without starting playback")
			}

			out.playing = true
			a.pl.AttachFixtureOutput(out)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Advance(100 * time.Millisecond)
			beforeReduced := bytes.Clone(v.Image().Pix)
			reduced := builds
			out.at += observe
			v.Advance(observe)
			if builds != reduced || !bytes.Equal(beforeReduced, v.Image().Pix) || !a.pl.Playing() {
				t.Error("Reduce Motion either kept spinning or changed playback")
			}

			// A mirrored Connect output provides a clock without local
			// audio. Its ordinary spin should not need a local device.
			a.pl.MirrorConnect(tr, 5*time.Second, true)
			v.SetPreferences(ui.Preferences{})
			v.Frame()
			v.Advance(650 * time.Millisecond)
			remote := builds
			pending := 0
			for range 24 {
				if v.FramePending() {
					pending++
				}
				v.Advance(time.Second / 60)
			}
			if !a.pl.IsRemote() || builds != remote || pending < 20 {
				t.Errorf("mirrored playback visualizer: %d pending opportunities, %d builds", pending, builds-remote)
			}
		})
	}
}
