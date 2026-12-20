package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestScrubberTrailsRespectReducedMotionWithoutStoppingProgress(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Smoke = true
			const duration = 180 * time.Second
			const start = 80 * time.Second
			a.pl.Cue([]spotify.Track{{ID: "synthetic-progress", Duration: duration.Milliseconds()}})
			a.pl.Hold(start)
			view := ui.NewTesterWith(func(c *ui.Context) {
				a.drawScrubber(c, &a.npScrub, ui.Hex("#555555"), white, 24, white, lang == "ar").Width(300)
			}, 320, 44, ui.TesterOptions{Dark: true, Now: time.Unix(100, 0)})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			view.Advance(time.Second)
			countUpdates := func(playing bool) int {
				prev := bytes.Clone(view.Image().Pix)
				updates := 0
				for i := range 60 {
					if playing {
						// Feed visible progress without forcibly invalidating the
						// view; only its own paint timer may show these positions.
						a.pl.Hold(start + time.Duration(i+1)*time.Second)
					}
					view.Advance(time.Second / 60)
					next := view.Image().Pix
					if !bytes.Equal(prev, next) {
						updates++
						copy(prev, next)
					}
				}
				return updates
			}
			normal := countUpdates(true)
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.Frame()
			view.Advance(time.Second)
			reduced := countUpdates(true)
			t.Logf("smoke on: %d visible updates/s; Reduce Motion: %d visible updates/s", normal, reduced)
			if normal < 15 {
				t.Fatalf("the requested animated trails were not exercising their redraw loop: %d", normal)
			}
			if reduced < 1 || reduced > 4 {
				t.Errorf("reduced motion should paint only ordinary progress updates: %d", reduced)
			}
			if !a.pl.Playing() || a.pl.Position() != start+60*time.Second {
				t.Fatal("changing the motion preference altered playback")
			}
			if slider, ok := view.AccessByRole(ui.RoleSlider, l10n.T("Playback position")); !ok || slider.Bounds.W != 300 {
				t.Fatal("reduced motion hid or resized the playback position control")
			}
			view.SetPreferences(ui.Preferences{})
			view.Frame()
			view.Advance(time.Second)
			if restored := countUpdates(true); restored < 15 {
				t.Fatalf("restoring animation did not restore the chosen trail: %d", restored)
			}
			if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
				t.Fatal("could not pause synthetic playback")
			}
			view.Frame()
			view.Advance(time.Second)
			if paused := countUpdates(false); paused != 0 {
				t.Errorf("paused scrubber kept requesting paints after the trail settled: %d", paused)
			}
		})
	}
}
