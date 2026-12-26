package app

import (
	"bytes"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestOnboardingProductTourENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		for _, compact := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/compact=%v", lang, compact), func(t *testing.T) {
				testLanguage(t, lang)
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.Language = lang
				a.settings.AppTheme = carbonThemeID
				a.settings.LyricsVisualizer = jewelCaseMode
				a.settings.LyricsStyle = "focused"
				a.settings.DeskStyle = "alternate"
				a.settings.TaskbarLyricsPresentation = "signal"
				a.settings.path = filepath.Join(t.TempDir(), "settings.json")
				a.homeSections = testSections(1)
				a.profile.Nickname = "Fixture"
				a.pl.Cue([]spotify.Track{{ID: "tour-only-synthetic", Name: "Sample track", Duration: 180000}})
				a.pl.Hold(12)
				a.tour.begin()
				w, h := float32(1260), float32(820)
				prefs := ui.Preferences{ReduceMotion: true}
				if compact {
					w, h = 760, 560
					prefs.TextScale = 1.15
					prefs.HighContrast = true
				}
				v := ui.NewTesterWith(a.view, int(w), int(h), ui.TesterOptions{Preferences: prefs})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				before := a.settings
				current := a.pl.Current()
				click(t, v, l10n.T("Explore features first"))
				v.Frame()
				check := func(step int) {
					t.Helper()
					v.Frame()
					if !a.tour.open || a.tour.step != step || a.tour.highlight.W != 0 || a.tour.layoutPending {
						t.Fatalf("invalid showcase step %d: %+v", step, a.tour)
					}
					dialog, ok := v.AccessByRole(ui.RoleDialog, l10n.T("Vynero quick tour"))
					if !ok || dialog.Bounds.W <= 0 || dialog.Bounds.H <= 0 || dialog.Bounds.X < 0 || dialog.Bounds.Y < 0 || dialog.Bounds.X+dialog.Bounds.W > w+.5 || dialog.Bounds.Y+dialog.Bounds.H > h+.5 {
						t.Fatalf("dialog out of window %+v", dialog.Bounds)
					}
					if !v.HasText(l10n.T(onboardingSteps[step].title)) || !v.HasText(l10n.T("Interactive preview — your settings will not change.")) {
						t.Fatal("preview not rendered")
					}
					if lang == "ar" && l10n.T(onboardingSteps[step].summary) == onboardingSteps[step].summary {
						t.Fatal("missing Arabic translation")
					}
				}
				check(tourThemes)
				if !compact {
					saveTestFrame(t, v, "tour-feature-themes-initial-"+lang+".png")
				}
				for _, theme := range append([]appColorTheme{{name: "Simple"}}, appearanceThemeOptions...) {
					if _, ok := v.AccessByRole(ui.RoleRadio, l10n.T(theme.name)); !ok {
						t.Fatalf("theme missing: %s", theme.name)
					}
				}
				tourClickRadio(t, v, l10n.T(liquidGlassTheme.name), w, h)
				v.Frame()
				if a.tour.previewTheme != liquidGlassThemeID || a.settings.AppTheme != before.AppTheme {
					t.Fatal("preview mutated theme or selection lost")
				}
				if !compact {
					saveTestFrame(t, v, "tour-feature-themes-"+lang+".png")
				}
				click(t, v, l10n.T("Tour next"))
				check(tourVisualizers)
				labels, _ := visualizerChoices()
				for _, label := range labels {
					if _, ok := v.AccessByRole(ui.RoleRadio, label); !ok {
						t.Fatalf("visualizer missing: %s", label)
					}
				}
				tourClickRadio(t, v, l10n.T("Cassette"), w, h)
				if a.tour.previewVisualizer != "cassette" || a.settings.LyricsVisualizer != before.LyricsVisualizer {
					t.Fatal("visualizer preview leaked or did not select")
				}
				if !compact {
					saveTestFrame(t, v, "tour-feature-visualizers-"+lang+".png")
				}
				click(t, v, l10n.T("Tour next"))
				check(tourLyrics)
				click(t, v, l10n.T("Classic lyrics"))
				if a.tour.previewLyrics != 0 || a.settings.LyricsStyle != before.LyricsStyle {
					t.Fatal("lyrics preview leaked or did not change")
				}
				if !v.HasText(l10n.T("Lyrics translation")) || !v.HasText(l10n.T("Lyrics background")) || !v.HasText(l10n.T("Preferred lyrics provider")) {
					t.Fatal("lyrics options lost")
				}
				if !compact {
					saveTestFrame(t, v, "tour-feature-lyrics-"+lang+".png")
				}
				click(t, v, l10n.T("Tour next"))
				check(tourOverlays)
				click(t, v, l10n.T("Two lines"))
				if a.tour.previewDesk != 2 || a.settings.DeskStyle != before.DeskStyle {
					t.Fatal("desktop preview changed settings")
				}
				if !compact {
					saveTestFrame(t, v, "tour-feature-overlays-"+lang+".png")
				}
				click(t, v, l10n.T("Finish tour"))
				v.Frame()
				before.OnboardingTourCompleted = true
				if a.tour.open || !reflect.DeepEqual(before, a.settings) || a.pl.Current() != current || !a.pl.Playing() {
					x, y := reflect.ValueOf(before), reflect.ValueOf(a.settings)
					for i := range x.NumField() {
						if x.Type().Field(i).IsExported() && !reflect.DeepEqual(x.Field(i).Interface(), y.Field(i).Interface()) {
							t.Logf("changed setting %s: %v → %v", x.Type().Field(i).Name, x.Field(i).Interface(), y.Field(i).Interface())
						}
					}
					t.Fatalf("tour changed preferences or playback: open=%v currentChanged=%v playing=%v", a.tour.open, a.pl.Current() != current, a.pl.Playing())
				}
			})
		}
	}
}

func tourClickRadio(t *testing.T, v *ui.Tester, name string, w, h float32) {
	t.Helper()
	card, ok := v.AccessByRole(ui.RoleRadio, name)
	if !ok {
		t.Fatalf("missing radio %s", name)
	}
	if card.Offscreen {
		v.Scroll(w/2, h/2, 0, 320)
		v.Frame()
		card, ok = v.AccessByRole(ui.RoleRadio, name)
	}
	if !ok || card.Offscreen {
		t.Fatalf("radio offscreen %s: %+v", name, card)
	}
	v.ClickAt(card.Bounds.X+card.Bounds.W/2, card.Bounds.Y+card.Bounds.H/2)
	v.Frame()
}

func TestOnboardingLyricDemoStopsAndDoesNotSave(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.path = filepath.Join(t.TempDir(), "untouched.json")
			a.tour.begin()
			a.tour.step = tourLyrics
			before := a.settings
			builds := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				a.pal = paletteFor(c.Theme())
				ui.Column(c).FillWidth().FillHeight().Padding(15).Children(func() { a.onboardingShowcase(c, 800) })
			}, 840, 620, ui.TesterOptions{RefreshHz: 120, Dark: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			click(t, v, l10n.T("Play lyric demo"))
			if a.tour.previewLyricAt.IsZero() {
				t.Fatal("demo not started")
			}
			start := builds
			beforePixels := append([]byte(nil), v.Image().Pix...)
			changed := 0
			for range 24 {
				v.Advance(100 * time.Millisecond)
				if !bytes.Equal(beforePixels, v.Image().Pix) {
					changed++
					copy(beforePixels, v.Image().Pix)
				}
			}
			if changed < 12 || builds != start {
				t.Fatalf("demo did not use paint-only word motion: %d changed, %d builds", changed, builds-start)
			}
			v.Advance(time.Second)
			v.Advance(time.Second)
			if v.FramePending() {
				t.Fatal("demo kept requesting frames")
			}
			if !reflect.DeepEqual(before, a.settings) {
				t.Fatal("demo changed user settings")
			}
		})
	}
}

func TestOnboardingShowcaseOpenSettings(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "private.json")
	a.homeSections = testSections(1)
	a.profile.Nickname = "Fixture"
	a.tour.begin()
	v := ui.NewTesterWith(a.view, 900, 650, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	v.Frame()
	click(t, v, l10n.T("Explore features first"))
	before := a.settings.AppTheme
	click(t, v, l10n.T("Open Appearance settings"))
	v.Frame()
	if a.tour.open || a.route.page != pageSettings || a.settingsSection != settingsAppearance || a.settings.AppTheme != before {
		t.Fatal("explicit settings action failed or applied the preview")
	}
}
