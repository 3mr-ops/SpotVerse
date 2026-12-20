package app

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestStandardNowPlayingExitIsInertENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		for _, mode := range []struct {
			name          string
			reduced, high bool
		}{{"motion", false, false}, {"reduced", true, false}, {"high-contrast", false, true}} {
			t.Run(lang+"/"+mode.name, func(t *testing.T) {
				testLanguage(t, lang)
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.AppTheme = ""
				a.settings.GlassIntensity = 0
				a.settings.Fog, a.settings.Smoke = false, false
				a.settings.LyricsTheme = "dark"
				a.settings.LyricsLanguage = "off"
				a.settings.LyricsVisualizer = "album"
				a.route = route{page: pageHome}
				a.homeSections = testSections(10)
				a.pl.Cue([]spotify.Track{{ID: "closing-fixture", Name: "Night train", Duration: 180000}})
				out := &findTestOutput{position: 5 * time.Second}
				a.pl.AttachFixtureOutput(out)
				a.pl.SetLyrics(nil)
				const w, h = 1180, 760
				v := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{
					Now: time.Unix(1_700_000_000, 0), Preferences: ui.Preferences{ReduceMotion: mode.reduced, HighContrast: mode.high},
				})
				caption := ui.TitleBar{Height: 40, Right: 142}
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
					caption.Left, caption.Right = caption.Right, 0
				}
				v.SetTitleBar(caption)
				v.Frame()
				v.Wheel(w/2, 360, 0, 840)
				v.Advance(time.Second)
				v.Frame()
				firstFocused := func() ui.AccessInfo {
					for _, el := range v.AccessAll() {
						if el.Focused {
							return el
						}
					}
					return ui.AccessInfo{}
				}
				v.Key(0, ui.KeyTab)
				v.Frame()
				first := firstFocused()
				start, y := a.route, a.pageScroll.Y
				if y <= 0 || !first.Focusable || first.Name == "" || a.materialExpandedActive(w, h) || a.pl.VideoOn() || a.pl.ShowsVideo() {
					t.Fatalf("standard scrolled Home fixture was not ready: y=%g first=%+v", y, first)
				}
				open, closePanel := l10n.T("Open Now Playing"), l10n.T("Close Now Playing")
				dock, ok := v.AccessByRole(ui.RoleButton, open)
				if !ok || !dock.Focusable || dock.Offscreen {
					t.Fatalf("missing dock input: %+v", dock)
				}
				unchanged := func(phase string) {
					t.Helper()
					if a.route != start || a.pageScroll.Y != y || a.pl.Current() == nil || a.pl.Current().ID != "closing-fixture" || out.position != 5*time.Second || out.playCalls != 0 {
						t.Fatalf("%s changed the underlying route, scroll or transport: %v / %.2f / %v / %d", phase, a.route, a.pageScroll.Y, out.position, out.playCalls)
					}
				}

				click(t, v, open)
				v.Advance(npSettle + 100*time.Millisecond)
				v.Frame()
				if !a.nowPlaying {
					t.Fatal("opening the standard player stopped working")
				}
				for i := 0; i < 32 && !v.Focused(closePanel); i++ {
					v.Key(0, ui.KeyTab)
					v.Frame()
				}
				if !v.Focused(closePanel) {
					t.Fatal("the open panel's close button was not a keyboard target")
				}
				unchanged("open")
				v.Key(0, ui.KeyEscape)
				v.Frame()
				leftAt := a.npChangedAt
				if a.nowPlaying || a.npOpen || v.Now().Sub(leftAt) >= npSettle {
					t.Fatal("Escape did not leave a pre-settle closing frame")
				}
				// Old behavior: PassThrough only affected the container.
				// Even when Reduce Motion made the panel immediately blank,
				// the stale Close was still in the accessibility tree.
				if stale, ok := v.AccessByRole(ui.RoleButton, closePanel); ok {
					t.Errorf("closing panel still exposes an outgoing control: %+v", stale)
				}
				v.Key(0, ui.KeyTab)
				v.Frame()
				if got := firstFocused(); !got.Focusable || got.Role != first.Role || got.Name != first.Name || v.Focused(closePanel) {
					t.Errorf("first Tab after close should return to %q below the layer; got %q", first.Name, got.Name)
				}
				if err := v.Click(closePanel); err == nil {
					t.Error("the already dismissed Close still accepted a pointer click")
				}
				unchanged("pre-settle close")

				v.Advance(110 * time.Millisecond)
				v.Frame()
				if v.Now().Sub(leftAt) >= npSettle {
					t.Fatal("pointer reversal was not tested during dismissal")
				}
				from := a.genieAmount(v.Now())
				// Use the original actual dock position, not a model write.
				v.ClickAt(dock.Bounds.X+dock.Bounds.W/2, dock.Bounds.Y+dock.Bounds.H/2)
				v.Frame()
				if !a.nowPlaying || !a.npOpen {
					t.Fatal("departing panel blocked the underlying dock from reopening")
				}
				if !mode.reduced && math.Abs(float64(a.genieAmount(v.Now())-from)) > .001 {
					t.Fatal("reopening jumped from the current transition position")
				}
				v.Advance(npSettle + 100*time.Millisecond)
				v.Frame()
				if live, ok := v.AccessByRole(ui.RoleButton, closePanel); !ok || !live.Focusable {
					t.Fatal("reopened panel did not regain accessible controls")
				}
				click(t, v, closePanel)
				v.Advance(npSettle + 100*time.Millisecond)
				v.Frame()
				if a.nowPlaying || a.npOpen {
					t.Fatal("the reopened panel no longer dismissed normally")
				}
				unchanged("full round trip")
			})
		}
	}
}
