package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestOnboardingSettingsMigration(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(name, dir)
	}
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(dir, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatalf("fixture outside its isolated profile: %q, %v", path, err)
	}
	s := loadSettings()
	if s.OnboardingTourCompleted {
		t.Fatal("fresh profile must be offered the tour")
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	if loadSettings().OnboardingTourCompleted {
		t.Fatal("an interrupted first-run tour must remain available")
	}
	if err := os.WriteFile(path, []byte(`{"language":"ar"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s = loadSettings()
	if !s.OnboardingTourCompleted || s.Language != "ar" {
		t.Fatalf("existing user's settings interrupted or changed: %v / %q", s.OnboardingTourCompleted, s.Language)
	}
}

func TestOnboardingTourNativeENAR(t *testing.T) {
	// All screenshots come from the production view with invented data,
	// no Spotify session, network playback, or user profile.
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			for _, theme := range []string{"", "carbon", "material-dark", "liquid-glass", "pixel-deck-theme", "y2k-desktop", "metallic-chrome"} {
				t.Run(theme, func(t *testing.T) {
					a := newTestApp()
					a.settings = defaultSettings()
					a.settings.AppTheme = theme
					a.settings.Language = lang
					a.settings.path = filepath.Join(t.TempDir(), "settings.json")
					a.homeSections = testSections(1)
					a.profile.Nickname = "Fixture"
					a.tour.begin()
					v := ui.NewTesterWith(a.view, 1240, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					if lang == "ar" {
						v.SetDirection(ui.RightToLeft)
					}
					v.Frame()
					check := func(step int) {
						t.Helper()
						v.Frame()
						if a.tour.step != step || !a.tour.open || step < int(tourTargetCount) && (a.tour.highlight.W <= 0 || a.tour.highlight.H <= 0) {
							t.Fatalf("step %d missing highlight or closed: step %d, open %v, spotlight %+v", step, a.tour.step, a.tour.open, a.tour.highlight)
						}
						if !v.HasText(l10n.T(onboardingSteps[step].title)) || !v.HasText(l10n.T(onboardingSteps[step].summary)) {
							t.Fatal("dialog title or instruction not rendered")
						}
						if lang == "ar" && l10n.T(onboardingSteps[step].summary) == onboardingSteps[step].summary {
							t.Fatal("Arabic instruction not localized")
						}
						dialog, ok := v.AccessByRole(ui.RoleDialog, l10n.T("Vynero quick tour"))
						if !ok || dialog.Bounds.W <= 0 || dialog.Bounds.H <= 0 || dialog.Bounds.X < 0 || dialog.Bounds.Y < 0 ||
							dialog.Bounds.X+dialog.Bounds.W > 1240.5 || dialog.Bounds.Y+dialog.Bounds.H > 820.5 {
							t.Fatalf("dialog inaccessible or outside viewport: %+v", dialog.Bounds)
						}
						r := a.tour.highlight
						d := dialog.Bounds
						if min(r.X+r.W, d.X+d.W) > max(r.X, d.X) && min(r.Y+r.H, d.Y+d.H) > max(r.Y, d.Y) {
							t.Fatalf("dialog covers the highlighted target %+v / %+v", r, d)
						}
						if _, ok := v.AccessByRole(ui.RoleButton, l10n.T("Skip tour")); !ok {
							t.Fatal("skip missing from accessibility")
						}
						if v.HasText(l10n.T("Tour sounds off")) {
							t.Fatal("sound toggle exposed in reduced motion")
						}
						if a.tour.layoutPending {
							t.Fatal("idle spotlight still requests frames")
						}
					}
					for n := range int(tourTargetCount) {
						check(n)
						if theme == "carbon" && (n == 0 || n == 2 || n == 4) {
							saveTestFrame(t, v, "tour-"+lang+"-"+[]string{"search", "home", "playback", "tools", "settings"}[n]+".png")
						}
						if n == 1 {
							click(t, v, l10n.T("Tour back"))
							check(0)
							click(t, v, l10n.T("Tour next"))
							check(1)
						}
						if n == int(tourTargetCount)-1 {
							click(t, v, l10n.T("Skip tour"))
						} else {
							click(t, v, l10n.T("Tour next"))
						}
					}
					if a.tour.open || !a.settings.OnboardingTourCompleted {
						t.Fatal("finish did not dismiss and record tour")
					}
					b, err := os.ReadFile(a.settings.path)
					if err != nil || !strings.Contains(string(b), `"onboardingTourCompleted": true`) {
						t.Fatalf("completion was not saved: %v", err)
					}
				})
			}
		})
	}
}

func TestOnboardingTourReplayKeyboardAndCompact(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.OnboardingTourCompleted = true
	a.settings.SidebarCollapsed = true
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.homeSections = testSections(1)
	a.route = route{page: pageSettings}
	a.settingsSection = settingsSystem
	a.settingsQuery = "tour"
	v := ui.NewTesterWith(a.view, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true, TextScale: 1.15}})
	v.Frame()
	if v.HasText(l10n.T("Vynero quick tour")) || a.tour.open {
		t.Fatal("existing user interrupted")
	}
	click(t, v, l10n.T("Replay tour"))
	v.Frame()
	if !a.tour.open || !v.HasText(l10n.T("Tour: Search")) || a.tour.highlight.W <= 0 {
		t.Fatal("settings replay failed or compact search anchor missing")
	}
	if !v.Focused(l10n.T("Tour next")) {
		t.Fatal("keyboard focus was not moved into tour")
	}
	for i := 0; i < 8; i++ {
		v.Key(0, ui.KeyTab)
		v.Frame()
		if v.Focused(l10n.T("Search")) || v.Focused(l10n.T("Settings")) {
			t.Fatal("focus escaped tour dialog")
		}
	}
	v.Key(0, ui.KeyEscape)
	v.Frame()
	if a.tour.open || a.route.page != pageSettings || !a.settings.OnboardingTourCompleted {
		t.Fatal("escape did not return to same settings page")
	}
}

func TestOnboardingSpotlightGeometryAndSound(t *testing.T) {
	for _, spot := range []ui.Rect{{X: 30, Y: 12, W: 160, H: 30}, {X: 1100, Y: 600, W: 50, H: 35}, {X: 800, Y: 750, W: 245, H: 55}, {X: 100, Y: 450, W: 30, H: 38}} {
		r := onboardingSpotlight(spot, 1240, 820)
		if r.W <= 0 || r.H <= 0 {
			t.Fatal("valid target lost")
		}
		g := placeOnboardingCard(1240, 820, r, 220)
		if g.width < 320 || g.y < 0 || g.y+220 > 820 || g.x+g.width > 1240 {
			t.Fatalf("dialog out of window: %+v", g)
		}
	}
	for _, spot := range []ui.Rect{{}, {X: 1200, Y: 900, W: 20, H: 20}, {X: -50, Y: -40, W: 30, H: 30}} {
		if r := onboardingSpotlight(spot, 1240, 820); r.W != 0 || r.H != 0 {
			t.Fatal("missing or offscreen target was marked")
		}
	}
	for _, tc := range []struct {
		on, reduce, playing bool
		volume              float64
		want                bool
	}{
		{false, false, false, 1, false},
		{true, true, false, 1, false},
		{true, false, true, 1, false},
		{true, false, false, 0, false},
		{true, false, false, .35, true},
	} {
		if got := tourMaySound(tc.on, tc.reduce, tc.playing, tc.volume); got != tc.want {
			t.Fatalf("sound policy mismatch in %+v", tc)
		}
	}
}
