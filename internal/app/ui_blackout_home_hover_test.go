package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// The actual Nothing shortcut button, not its featured noninteractive text.
// Track the small interior ROI unchanged by artwork, labels and pointer position,
// and count view builds separately from device-color quantization.
func TestNothingShortcutHoverFade(t *testing.T) {
	for _, hz := range []float32{60, 90, 120, 180} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.AppTheme = carbonThemeID
		a.pal = selectedAppTheme(carbonThemeID).colors()
		item := spotify.HomeItem{List: &spotify.Playlist{ID: "spotify:playlist:hover-fixture", Name: "Night roads"}}
		builds := 0
		v := ui.NewTesterWith(func(c *ui.Context) {
			builds++
			c.Root().Background(a.pal.bg)
			a.blackoutCard(c.Key("actual-shortcut"), &item)
		}, 320, 190, ui.TesterOptions{Dark: true, RefreshHz: hz, Now: time.Unix(700, 0)})
		v.Advance(time.Second)
		r, ok := v.Find("Night roads")
		if !ok {
			t.Fatal("actual shortcut absent")
		}
		// Bottom-right corner of button interior, away from chevron at center and round border.
		x, y := int(r.X+r.W-15), int(r.Y+r.H-10)
		pixel := func() [4]uint8 { p := v.Image().RGBAAt(x, y); return [4]uint8{p.R, p.G, p.B, p.A} }
		before := pixel()
		step := time.Second / time.Duration(hz)
		if v.FramePending() {
			t.Fatal("idle card already schedules redraw")
		}
		move := func(enter bool) (int, int, [4]uint8) {
			prior := pixel()
			count := 0
			if enter {
				v.Move(r.X+r.W*.7, r.Y+r.H*.35)
			} else {
				v.Move(2, 175)
			}
			b0, activeBuilds := builds, 0
			for i := 0; i < int(hz/5); i++ {
				v.Advance(step)
				next := pixel()
				if prior != next {
					count++
				}
				prior = next
				if i+1 == int(hz/10) {
					activeBuilds = builds - b0
				}
			}
			v.Advance(time.Second / 4)
			if v.FramePending() {
				t.Fatal("settled card still requesting animation")
			}
			return count, activeBuilds, pixel()
		}
		enterChanged, enterBuilds, hover := move(true)
		exitChanged, exitBuilds, after := move(false)
		t.Logf("simulated Hz %.0f: enter pixel changes/200ms=%d builds/100ms=%d, exit pixel changes/200ms=%d builds/100ms=%d; colors=%v %v %v", hz, enterChanged, enterBuilds, exitChanged, exitBuilds, before, hover, after)
		if hover == before || after != before || enterChanged < 3 || exitChanged < 3 {
			t.Fatal("hover enter/leave did not interpolate and settle")
		}
		// Actual active semantic build frequency, distinct from quantized dark color steps.
		minimum := int(min(hz, 90)/10) - 1
		if enterBuilds < minimum || exitBuilds < minimum {
			t.Fatal("semantic hover build under target cadence")
		}
		v.SetPreferences(ui.Preferences{ReduceMotion: true})
		v.Advance(time.Second / 4)
		v.Move(r.X+r.W*.7, r.Y+r.H*.35)
		if pixel() != hover || v.FramePending() {
			t.Fatal("reduced motion did not snap to hover target")
		}
		v.Move(2, 175)
		if pixel() != before || v.FramePending() {
			t.Fatal("reduced motion did not snap to idle target")
		}
	}
}
