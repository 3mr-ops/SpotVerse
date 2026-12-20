package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func backgroundPixel(v *ui.Tester, x, y int) ui.Color {
	r, g, b, _ := v.Image().At(x, y).RGBA()
	return ui.RGB(uint8(r>>8), uint8(g>>8), uint8(b>>8))
}

func backgroundNear(a, b ui.Color) bool {
	near := func(x, y uint8) bool { return int(x)-int(y) <= 1 && int(y)-int(x) <= 1 }
	return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B)
}

func TestOriginalAppThemeBackdropPaintAndRetarget(t *testing.T) {
	carbon := selectedAppTheme(carbonThemeID).colors()
	pixel := selectedAppTheme(pixelAppThemeID).colors()
	var m appThemeBackgroundMotion
	current := carbon
	builds := 0
	v := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		m.sync(c.Now(), current, appThemeBackgroundMotionAllowed(c.Preferences()))
		main := ui.Box(c.Key("test-main")).Fill().Background(current.bg)
		if m.running() {
			main.Draw(func(p *ui.Painter, r ui.Rect) { m.paint(p, r, 0) })
		}
	}, 110, 75, ui.TesterOptions{Now: time.Unix(1_700_000_000, 0)})
	pixelAt := func() ui.Color { return backgroundPixel(v, 42, 48) }
	v.Frame()
	v.Advance(300 * time.Millisecond)
	if m.running() || v.FramePending() || !backgroundNear(pixelAt(), carbon.bg) {
		t.Fatal("initial surface did not rest on its first color")
	}

	current, m.requested = pixel, true
	v.Frame()
	if !m.running() || !backgroundNear(pixelAt(), carbon.bg) {
		t.Fatalf("first paint jumped from the old background: %+v", pixelAt())
	}
	firstBuilds := builds
	v.Advance(80 * time.Millisecond)
	if !m.running() || builds != firstBuilds || backgroundNear(pixelAt(), carbon.bg) || backgroundNear(pixelAt(), pixel.bg) ||
		!backgroundNear(pixelAt(), m.shown) {
		t.Fatalf("mid-motion was not a paint-only interpolation: builds=%d/%d shown=%+v pixel=%+v", builds, firstBuilds, m.shown, pixelAt())
	}
	started := m.start
	m.requested = true // Same chosen target must not restart even mid-flight.
	v.Frame()
	if m.start != started {
		t.Fatal("repeated choice restarted the current target")
	}
	lastDrawn := pixelAt()
	current, m.requested = carbon, true
	v.Frame()
	if !m.running() || !backgroundNear(pixelAt(), lastDrawn) {
		t.Fatalf("reversing skipped the last actual rendered color: old=%+v new=%+v", lastDrawn, pixelAt())
	}
	afterReversal := builds
	v.Advance(300 * time.Millisecond)
	if m.running() || v.FramePending() || builds != afterReversal || !backgroundNear(pixelAt(), carbon.bg) {
		t.Fatal("reversal did not stop at the exact requested color without another build")
	}
	v.Advance(time.Second)
	if v.FramePending() || builds != afterReversal {
		t.Fatal("the settled backdrop still schedules work")
	}

	current, m.requested = pixel, true
	v.Frame()
	v.Advance(50 * time.Millisecond)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	if m.running() || !backgroundNear(pixelAt(), pixel.bg) {
		t.Fatal("enabling Reduce Motion during a flip should snap immediately")
	}
	m.requested = true
	v.Frame()
	if m.running() || v.FramePending() {
		t.Fatal("a repeated choice added work at rest")
	}
}

func TestOriginalAppThemeBackdropSafetyGate(t *testing.T) {
	carbon := selectedAppTheme(carbonThemeID).colors()
	pixel := selectedAppTheme(pixelAppThemeID).colors()
	light := selectedAppTheme(materialLightAppID).colors()
	for _, tc := range []struct {
		name      string
		target    palette
		eligible  bool
		requested bool
	}{
		{"unrequested-color-edit", pixel, true, false},
		{"unsafe-light-dark", light, true, true},
		{"frosted-or-covered", selectedAppTheme(liquidGlassThemeID).colors(), false, true},
		{"high-contrast-disabled", pixel, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m appThemeBackgroundMotion
			now := time.Unix(1_700_000_000, 0)
			m.sync(now, carbon, true)
			m.requested = tc.requested
			m.sync(now, tc.target, tc.eligible)
			if m.running() || m.requested || m.shown != tc.target.bg {
				t.Fatalf("ineligible background should snap: %+v", m)
			}
		})
	}
	lowContrast := pixel
	lowContrast.text = carbon.bg
	if themeBackgroundPathReadable(carbon.bg, lowContrast) {
		t.Fatal("the transition would keep unsafe incoming text on the outgoing background")
	}
}

func TestOriginalAppThemeBackdropPickerENAR(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("APPDATA", profile)
	t.Setenv("LOCALAPPDATA", profile)
	t.Setenv("XDG_CONFIG_HOME", profile)
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			for _, highContrast := range []bool{false, true} {
				t.Run(fmt.Sprint("high-contrast-", highContrast), func(t *testing.T) {
					a := newTestApp()
					a.settings = defaultSettings()
					a.settings.AppTheme, a.settings.IconPack, a.settings.MiniTheme = carbonThemeID, pinpointIconPack, "midnight"
					a.settings.LyricsVisualizer = sleeveMode
					a.settings.Language = lang
					a.settings.GlassIntensity = 0
					a.route = route{page: pageSettings}
					a.history = []route{{page: pageHome}}
					a.pl.Cue([]spotify.Track{{ID: "theme-motion-fixture", Name: "Fixture record", Duration: 180000}})
					out := &findTestOutput{position: 5 * time.Second}
					a.pl.AttachFixtureOutput(out)
					if a.pl.Playing() {
						a.pl.TogglePlay()
					}
					blockThemeFixtureArtwork(a)
					const w, h = 1320, 940
					v := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{
						Dark: true, Preferences: ui.Preferences{HighContrast: highContrast},
						Now: time.Unix(1_700_000_000, 0),
					})
					if rtl {
						v.SetDirection(ui.RightToLeft)
					}
					uiState := func() ui.AccessInfo {
						t.Helper()
						for _, node := range v.AccessAll() {
							if node.Name == l10n.T("App theme") && node.Focusable && !node.Offscreen {
								return node
							}
						}
						t.Fatal("the original App theme chooser lost keyboard access")
						return ui.AccessInfo{}
					}
					v.Frame()
					v.Advance(time.Second)
					x := int(a.sidebarSize()) + 12
					if rtl {
						x = w - x
					}
					at := func() ui.Color { return backgroundPixel(v, x, h-playerBarHeight-25) }
					before := at()
					if !backgroundNear(before, a.pal.bg) {
						t.Fatalf("test pixel must be in the actual page bed: pixel=%+v bed=%+v", before, a.pal.bg)
					}
					route, history, forward := a.route, slices.Clone(a.history), slices.Clone(a.forward)
					click(t, v, l10n.T("Carbon"))
					v.Advance(250 * time.Millisecond)
					opt, ok := v.AccessByRole(ui.RoleOption, l10n.T("Pixel Deck"))
					if !ok || opt.Offscreen {
						t.Fatalf("could not select the real Pixel Deck option: %+v", opt)
					}
					v.ClickAt(opt.Bounds.X+opt.Bounds.W/2, opt.Bounds.Y+opt.Bounds.H/2)
					v.Frame()
					if a.settings.AppTheme != pixelAppThemeID || a.appThemeBackdrop.running() == highContrast {
						t.Fatal("real selection did not obey the background motion preference")
					}
					immediate := uiState()
					if highContrast && !backgroundNear(at(), a.pal.bg) || !highContrast && !backgroundNear(at(), before) {
						t.Fatalf("incorrect first background paint: %+v", at())
					}
					if !highContrast {
						saveTestFrame(t, v, "app-theme-background-first-"+lang+".png")
					}
					v.Advance(80 * time.Millisecond)
					middle := uiState()
					if !highContrast {
						if backgroundNear(at(), before) || backgroundNear(at(), a.pal.bg) {
							t.Fatalf("real setting did not paint an intermediate background: %+v", at())
						}
						saveTestFrame(t, v, "app-theme-background-mid-"+lang+".png")
					}
					v.Advance(300 * time.Millisecond)
					final := uiState()
					if !backgroundNear(at(), a.pal.bg) || a.appThemeBackdrop.running() ||
						immediate.Bounds != middle.Bounds || middle.Bounds != final.Bounds ||
						middle.Focused != final.Focused || middle.Role != final.Role ||
						a.route != route || !slices.Equal(a.history, history) || !slices.Equal(a.forward, forward) ||
						a.settings.IconPack != pinpointIconPack || a.settings.MiniTheme != "midnight" ||
						a.settings.LyricsVisualizer != sleeveMode || a.pl.Current().ID != "theme-motion-fixture" ||
						a.pl.Position() != 5*time.Second || a.pl.Playing() || out.playCalls != 0 || len(a.art.busy) != 0 {
						t.Fatalf("background transition changed state: pixel=%+v target=%+v active=%t controls=%+v/%+v/%+v route=%+v history=%+v forward=%+v icon=%q mini=%q visualizer=%q track=%q at=%v playing=%t calls=%d art=%v",
							at(), a.pal.bg, a.appThemeBackdrop.running(), immediate, middle, final, a.route, a.history, a.forward,
							a.settings.IconPack, a.settings.MiniTheme, a.settings.LyricsVisualizer, a.pl.Current().ID,
							a.pl.Position(), a.pl.Playing(), out.playCalls, a.art.busy)
					}
					if !highContrast {
						saveTestFrame(t, v, "app-theme-background-final-"+lang+".png")
					}
				})
			}
		})
	}
}
