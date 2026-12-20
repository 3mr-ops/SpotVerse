package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Keep the production layer, pose, and real Material layout in the comparison.
// For an open Material sheet only, holding its settled flag false keeps the
// old undercoat without changing its pose, controls, or content.
func materialUndercoatFixture(rtl, nonMaterial bool) (*app, func(*ui.Context, bool, bool)) {
	a, _ := materialExpandedFixture(rtl)
	a.settings.LyricsTheme = "dark"
	if nonMaterial {
		a.settings.AppTheme = "midnight"
	}
	a.npPane = paneLyrics
	return a, func(c *ui.Context, settled, forceBase bool) {
		t := *c.Theme()
		a.pal = a.themePalette(a.settings.AppTheme, t.Dark)
		applyThemePalette(&t, a.pal)
		t.Font = appFont()
		c.SetTheme(&t)
		c.Root().Background(a.pal.bg)
		if nonMaterial {
			// A permissive hint cannot remove the undercoat of another route.
			a.nowPlayingView(c, !forceBase)
			return
		}
		a.nowPlayingLayer(c, a.nowPlaying, settled && !(forceBase && a.nowPlaying))
	}
}

func TestMaterialRestingUndercoatPixelsENAR(t *testing.T) {
	cases := []struct {
		name, lang               string
		high, still, nonMaterial bool
	}{{"motion", "en", false, false, false}, {"rtl-motion", "ar", false, false, false},
		{"rtl-high-contrast", "ar", true, true, false}, {"non-material", "en", false, true, true}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testLanguage(t, tc.lang)
			rtl := tc.lang == "ar"
			open, settled := false, false
			view := func(forceBase bool) *ui.Tester {
				a, draw := materialUndercoatFixture(rtl, tc.nonMaterial)
				v := ui.NewTesterWith(func(c *ui.Context) {
					a.nowPlaying = open
					draw(c, settled, forceBase)
				}, 941, 621, ui.TesterOptions{
					Now: time.Unix(1_700_000_000, 0), Preferences: ui.Preferences{ReduceMotion: tc.still, HighContrast: tc.high},
				})
				v.SetScale(1.25)
				caption := ui.TitleBar{Height: 40, Right: 142}
				if rtl {
					v.SetDirection(ui.RightToLeft)
					caption.Left, caption.Right = caption.Right, 0
				}
				v.SetTitleBar(caption)
				v.Frame()
				return v
			}
			old, next := view(true), view(false)
			check := func(at time.Duration, phase string) {
				t.Helper()
				old.Advance(at)
				next.Advance(at)
				old.Frame()
				next.Frame()
				orig, changed := old.Image(), next.Image()
				if orig.Bounds() != changed.Bounds() || !bytes.Equal(orig.Pix, changed.Pix) {
					t.Fatalf("%s changed the sheet or its antialiased edge", phase)
				}
			}
			check(20*time.Millisecond, "before open")
			open, settled = true, tc.still
			check(0, "opening target")
			check(157*time.Millisecond, "fractional opening edge")
			open, settled = false, false
			check(0, "close reversal target")
			check(113*time.Millisecond, "fractional reverse edge")
			open, settled = true, tc.still
			check(0, "reopen target")
			check(610*time.Millisecond, "moving past the coarse timer")
			settled = true
			check(0, "coarse timer still cannot cull a moving coat")
			check(1200*time.Millisecond, "at rest")
			check(16*time.Millisecond, "resting rebuild")
		})
	}
}

func TestMaterialRestingOpaqueUndercoatActuallyCulled(t *testing.T) {
	for _, tc := range []struct {
		high, translucent bool
		wantRemoved       int
	}{{false, false, 1}, {true, false, 1}, {false, true, 0}} {
		a, draw := materialUndercoatFixture(tc.high, false)
		a.nowPlaying = true
		if tc.translucent {
			a.art.original.cover.tint = ui.RGB(100, 145, 180).Alpha(.25)
		}
		forceBase := true
		r := ui.NewRecorder(func(c *ui.Context) { draw(c, true, forceBase) }, ui.RecorderOptions{
			Width: 1177, Height: 779, Scale: 1.25,
			Preferences: ui.Preferences{ReduceMotion: true, HighContrast: tc.high},
		})
		r.Frame(0)
		count := func(at time.Duration) int {
			s := r.Frame(at)
			base := a.pal.identity.nowPlaying
			n := 0
			for _, op := range s.Ops {
				rect := op.Rect
				if rect.X == 0 && rect.Y == 0 && rect.W == float32(s.Width) && rect.H == float32(s.Height) &&
					op.Color.A == 255 && op.Color.R == base.R && op.Color.G == base.G && op.Color.B == base.B {
					n++
				}
			}
			return n
		}
		before := count(20 * time.Millisecond)
		forceBase = false
		after := count(40 * time.Millisecond)
		r.Close()
		if before < 1 || before-after != tc.wantRemoved {
			t.Fatalf("full-client base fills (HC=%v, translucent=%v): %d -> %d; want %d removed",
				tc.high, tc.translucent, before, after, tc.wantRemoved)
		}
	}
}
