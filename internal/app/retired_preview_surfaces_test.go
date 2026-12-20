package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestLoadSettingsRetiredStudioPaper(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("LOCALAPPDATA", dir)
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(dir, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatal("settings fixture is not confined to the test directory")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, appTheme, miniTheme, wantApp, wantMini string
	}{
		{"both retired", studioPaperTheme, studioPaperTheme, "", ""},
		{"app only", studioPaperTheme, "signal", "", "signal"},
		{"mini only", "midnight", studioPaperTheme, "midnight", ""},
		{"other themes", "liquid-glass", "signal", "liquid-glass", "signal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			paper := themeColorSet{Primary: "#123456", Secondary: "#654321"}
			signal := themeColorSet{Primary: "#F6E199"}
			before := settings{
				AppTheme: tc.appTheme, MiniTheme: tc.miniTheme,
				Appearance: "dark", Language: "ar", Volume: .37,
				ThemeColors: map[string]themeColorSet{studioPaperTheme: paper, "signal": signal},
				path:        path,
			}
			if err := before.save(); err != nil {
				t.Fatal(err)
			}
			old, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			got := loadSettings()
			if got.AppTheme != tc.wantApp || got.MiniTheme != tc.wantMini {
				t.Fatalf("theme fallback = %q/%q; want %q/%q", got.AppTheme, got.MiniTheme, tc.wantApp, tc.wantMini)
			}
			if got.Appearance != before.Appearance || got.Language != before.Language || got.Volume != before.Volume {
				t.Fatal("fallback changed other settings")
			}
			if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, old) {
				t.Fatalf("load rewrote saved choices: %v", err)
			}
			if err := got.save(); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var saved settings
			if err := json.Unmarshal(b, &saved); err != nil {
				t.Fatal(err)
			}
			if saved.AppTheme != tc.wantApp || saved.MiniTheme != tc.wantMini ||
				saved.ThemeColors[studioPaperTheme] != paper || saved.ThemeColors["signal"] != signal {
				t.Fatalf("normal save lost the compatible theme state: %+v", saved.ThemeColors)
			}
		})
	}
}

func TestStudioPaperAbsentFromThemePickers(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.route = route{page: pageSettings}
			a.pal = paletteFor(ui.DarkTheme())

			for _, tc := range []struct {
				name, current string
				view          func(*ui.Context)
				width, height int
				theme         *string
			}{
				{"Settings", "Standard colors", a.view, 1200, 1700, &a.settings.AppTheme},
				{"Mini Player", "Follow app theme", func(c *ui.Context) { a.miniOptionsView(c, a.pal) }, 360, 680, &a.settings.MiniTheme},
			} {
				t.Run(tc.name, func(t *testing.T) {
					v := ui.NewTester(tc.view, tc.width, tc.height)
					v.SetPreferences(ui.Preferences{ReduceMotion: true})
					if lang == "ar" {
						v.SetDirection(ui.RightToLeft)
					}
					v.Frame()
					click(t, v, l10n.T(tc.current))
					v.Advance(300 * time.Millisecond)
					v.Frame()
					if v.HasText(l10n.T("Studio Paper")) {
						t.Fatal("retired Studio Paper still appeared in the picker")
					}
					click(t, v, l10n.T("Signal"))
					if *tc.theme != "signal" {
						t.Fatalf("allowed theme did not apply: %q", *tc.theme)
					}
				})
			}
		})
	}
}

func TestRetiredCoverWallDoesNotRequestHomeFeed(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	calls := make(chan string, 1)
	old := homeFeed
	homeFeed = func(id string) (*spotify.Home, error) {
		calls <- id
		return &spotify.Home{}, nil
	}
	t.Cleanup(func() { homeFeed = old })
	failIfRequested := func() {
		t.Helper()
		if a.loading["home:"+coverWallFacet] || a.loading["home:"] {
			select {
			case id := <-calls:
				t.Fatalf("retired Cover Wall requested a Home feed: %q", id)
			case <-time.After(time.Second):
				t.Fatal("retired Cover Wall started loading")
			}
		}
	}
	a.homeFacet = "music-chip"
	a.chooseFacet(coverWallFacet)
	failIfRequested()
	if a.homeFacet != "" {
		t.Fatalf("stale click left Home on %q", a.homeFacet)
	}
	a.homeFacet = coverWallFacet
	a.loadFacet(a.homeFacet) // a language refresh may run before Home renders
	failIfRequested()
}
