package app

import (
	"crypto/sha256"
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// A frozen playback position isolates the smoke's moving pixels from the
// ordinary fill. The only route to a new image here is the real painter's
// own animation request: it must neither rebuild the view nor advance song time.
func TestActivePaintScrubberTrailCadence(t *testing.T) {
	for _, style := range []struct {
		name        string
		wave, pixel bool
	}{
		{"flat", false, false}, {"material", true, false}, {"pixel", false, true},
	} {
		for _, hz := range []int{90, 120, 180} {
			t.Run(fmt.Sprintf("%s/%dHz", style.name, hz), func(t *testing.T) {
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.Smoke = true
				const start = 80 * time.Second
				a.pl.Cue([]spotify.Track{{ID: "active-trail-fixture", Name: "Synthetic trail", Duration: 180000}})
				out := &momentFixtureOutput{playing: true, at: start}
				a.pl.AttachFixtureOutput(out)
				builds := 0
				v := ui.NewTesterWith(func(c *ui.Context) {
					builds++
					c.Root().Background(ui.Hex("#182129"))
					a.drawSeek(c, &a.npScrub, ui.Hex("#63758a"), white, 48, white, style.wave, style.pixel).Width(300)
				}, 320, 64, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: time.Unix(700, 0)})
				v.Move(319, 63)
				v.Advance(650 * time.Millisecond)
				baseline := builds
				sampleActiveMotion(t, v, hz, 200*time.Millisecond, image.Rectangle{}, nil)
				if builds != baseline || a.pl.Position() != start || !a.pl.Playing() {
					t.Fatalf("paint-only smoke rebuilt or changed playback: %d builds, %v", builds-baseline, a.pl.Position())
				}
				if hz != 180 {
					return
				}
				// With smoke disabled the same rail moves by screen pixel, not
				// on every refresh. Ordinary progress is preserved while idle.
				v.SetPreferences(ui.Preferences{ReduceMotion: true})
				v.Advance(650 * time.Millisecond)
				before := sha256.Sum256(v.Image().Pix)
				baseline = builds
				v.Advance(300 * time.Millisecond)
				if sha256.Sum256(v.Image().Pix) != before || builds != baseline || v.FramePending() {
					t.Fatal("reduced trail kept drawing at a held playback position")
				}
				out.at += time.Second
				v.Advance(700 * time.Millisecond)
				if sha256.Sum256(v.Image().Pix) == before || a.pl.Position() != start+time.Second {
					t.Fatal("reduced motion stopped normal per-pixel progress")
				}
				v.SetPreferences(ui.Preferences{})
				v.Advance(650 * time.Millisecond)
				if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
					t.Fatal("could not pause synthetic playback")
				}
				v.Frame()
				v.Advance(700 * time.Millisecond)
				paused := sha256.Sum256(v.Image().Pix)
				v.Advance(200 * time.Millisecond)
				if v.FramePending() || sha256.Sum256(v.Image().Pix) != paused || a.pl.Playing() {
					t.Fatal("paused trail failed to settle")
				}
			})
		}
	}
}

func TestActivePaintSettingsTrailPreviewCadence(t *testing.T) {
	for _, hz := range []int{90, 120, 180} {
		t.Run(fmt.Sprintf("%dHz", hz), func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			builds := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				a.pal = paletteFor(c.Theme())
				ui.Row(c).Padding(12).Children(func() { a.settingsEffectPreview(c, "trail") })
			}, 200, 84, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: time.Unix(700, 0)})
			v.Move(3, 3)
			v.Advance(100 * time.Millisecond)
			rest := sha256.Sum256(v.Image().Pix)
			bounds, ok := v.Find(l10n.T("Preview progress bar trail"))
			if !ok || bounds.W < 140 {
				t.Fatal("actual trail preview not visible")
			}
			v.Move(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
			v.Advance(100 * time.Millisecond)
			baseline := builds
			sampleActiveMotion(t, v, hz, 200*time.Millisecond, image.Rectangle{}, nil)
			if builds != baseline {
				t.Fatalf("continuous preview rebuilt the view %d times", builds-baseline)
			}
			v.Move(3, 3)
			v.Advance(settingsPreviewSettle + 100*time.Millisecond)
			if v.FramePending() || sha256.Sum256(v.Image().Pix) != rest {
				t.Fatal("preview did not settle to identical rest pixels")
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			still := sha256.Sum256(v.Image().Pix)
			v.Move(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
			v.Advance(300 * time.Millisecond)
			if v.FramePending() || sha256.Sum256(v.Image().Pix) != still {
				t.Fatal("reduced preview requested movement")
			}
		})
	}
}
