package app

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

var appThemeOmissions = [...]string{
	"Porcelain Radio", "Record Sleeve", "Fern Glass", "Material 3 Light", "Material 3 Dark",
}

func TestAppThemeFamilyRegistryAndSavedCompatibility(t *testing.T) {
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
		t.Fatalf("settings fixture would escape its synthetic directory: %v", err)
	}

	sample := map[string]themeColorSet{
		materialLightAppID: {Primary: "#405F90", Secondary: "#5BBAA6"},
		materialDarkAppID:  {}, // an explicit saved reset, not a missing value
		"fern-glass":       {Primary: "#39705D"},
		"record-sleeve":    {Secondary: "#C6957E"},
		"porcelain-radio":  {Primary: "#20616D"},
	}
	count := 0
	for _, theme := range appearanceThemeOptions {
		if theme.name == "Material 3" {
			count++
		}
		if slices.Contains(appThemeOmissions[:], theme.name) {
			t.Fatalf("old option still selectable: %q", theme.name)
		}
	}
	if count != 1 {
		t.Fatalf("Material chooser count = %d", count)
	}
	// The narrower request is only for the general App theme. The old
	// Mini picker and Album Sleeve visualizer still have all their choices.
	for _, name := range appThemeOmissions {
		if !slices.ContainsFunc(selectableAppThemes, func(t appColorTheme) bool { return t.name == name }) {
			t.Fatalf("the independent Mini selection changed: %q", name)
		}
	}
	if !albumVisualizerModeAllowed(sleeveMode) {
		t.Fatal("the unrelated Album Sleeve visualizer was removed")
	}
	for _, legacy := range []string{materialLightAppID, materialDarkAppID, "fern-glass", "record-sleeve", "porcelain-radio"} {
		t.Run(legacy, func(t *testing.T) {
			s := defaultSettings()
			s.AppTheme, s.MiniTheme, s.path = legacy, materialDarkAppID, path
			s.ThemeColors, s.LyricsVisualizer = maps.Clone(sample), sleeveMode
			s.IconPack = "rounded"
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			got := loadSettings()
			if got.AppTheme != legacy || got.MaterialVariant != "" || got.MiniTheme != s.MiniTheme ||
				got.LyricsVisualizer != sleeveMode || got.IconPack != "rounded" || !maps.Equal(got.ThemeColors, sample) {
				t.Fatalf("load altered previously saved choices: %s %s %+v", got.AppTheme, got.MaterialVariant, got.ThemeColors)
			}
			if raw, err := os.ReadFile(path); err != nil || !bytes.Equal(raw, before) {
				t.Fatalf("open rewrote legacy preferences: %v", err)
			}
			a := newTestApp()
			a.settings = got
			if materialAppVariant(legacy) {
				if a.settings.preferredMaterialVariant() != legacy {
					t.Fatal("existing Material tone was changed")
				}
			} else if a.savedAppThemeNotice() == "" || selectedAppTheme(legacy) == nil {
				t.Fatal("hidden saved palette did not retain its render and notice")
			}
			a.applyAppAppearanceTheme(materialDarkAppID)
			a.applyAppAppearanceTheme(carbonThemeID)
			got = loadSettings()
			if got.AppTheme != carbonThemeID || got.preferredMaterialVariant() != materialDarkAppID ||
				!maps.Equal(got.ThemeColors, sample) || got.MiniTheme != s.MiniTheme ||
				got.LyricsVisualizer != sleeveMode || got.IconPack != "rounded" {
				t.Fatal("switch-away did not preserve all existing palettes or the chosen tone")
			}
		})
	}
}

func TestAppThemeMaterialSelectorENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language, a.settings.IconPack, a.settings.LyricsVisualizer = lang, "rounded", sleeveMode
			a.settings.AppTheme, a.settings.MiniTheme = "fern-glass", materialLightAppID
			a.settings.ThemeColors = map[string]themeColorSet{
				materialLightAppID: {Primary: "#B0506A", Secondary: "#DCE7DE"},
				materialDarkAppID:  {Primary: "#FFAA76", Secondary: "#263B5B"},
				"fern-glass":       {Primary: "#39705D"},
			}
			a.route = route{page: pageSettings}
			const width, height = 975, 940
			v := ui.NewTesterWith(a.view, width, height, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
			})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
				v.SetTitleBar(ui.TitleBar{Left: 130})
			} else {
				v.SetTitleBar(ui.TitleBar{Right: 130})
			}
			visible := func(role ui.Role, name string) ui.AccessInfo {
				t.Helper()
				found, ok := v.AccessByRole(role, name)
				if !ok || found.Offscreen || found.Bounds.W <= 0 || found.Bounds.H <= 0 {
					t.Fatalf("missing visible %q control: %+v", name, found)
				}
				return found
			}
			press := func(role ui.Role, name string) {
				t.Helper()
				b := visible(role, name).Bounds
				v.ClickAt(b.X+b.W/2, b.Y+b.H/2)
				settle(v)
			}
			assertMode := func(id, key string) {
				t.Helper()
				if btn := visible(ui.RoleRadio, l10n.T(key)); !btn.Checked || !btn.Focusable ||
					a.settings.AppTheme != id || a.pal.dark != (id == materialDarkAppID) {
					t.Fatalf("wrong Material tone %q / %+v", a.settings.AppTheme, btn)
				}
			}
			legacyMap := maps.Clone(a.settings.ThemeColors)
			settle(v)
			notice := fmt.Sprintf(l10n.T("Using %s until you choose another theme."), l10n.T("Fern Glass"))
			if !v.HasText(notice) || a.settings.AppTheme != "fern-glass" || a.materialTheme() {
				t.Fatal("a saved hidden theme was not clearly preserved while active")
			}
			if _, ok := v.AccessByRole(ui.RoleRadio, l10n.T("Dark")); ok {
				t.Fatal("Material mode controls leaked into another theme")
			}
			click(t, v, l10n.T("Saved theme"))
			settle(v)
			for _, name := range appThemeOmissions {
				if _, ok := v.AccessByRole(ui.RoleOption, l10n.T(name)); ok {
					t.Fatalf("%q still in the open App theme chooser", name)
				}
			}
			press(ui.RoleOption, l10n.T("Material 3"))
			assertMode(materialLightAppID, "Light")
			saveTestFrame(t, v, "appearance-material-single-light-"+lang+".png")
			press(ui.RoleRadio, l10n.T("Dark"))
			assertMode(materialDarkAppID, "Dark")
			saveTestFrame(t, v, "appearance-material-single-dark-"+lang+".png")
			if !maps.Equal(a.settings.ThemeColors, legacyMap) {
				t.Fatal("switching tones rewrote legacy palette values")
			}
			click(t, v, l10n.T("Edit"))
			settle(v)
			if well := visible(ui.RoleColorWell, l10n.T("Primary color")); well.Value != legacyMap[materialDarkAppID].Primary {
				t.Fatal("dark primary color was not restored")
			}
			press(ui.RoleColorWell, l10n.T("Primary color"))
			press(ui.RoleOption, l10n.T("Mint"))
			if got := a.settings.ThemeColors[materialDarkAppID]; got.Primary != "#49CEAA" || got.Secondary != legacyMap[materialDarkAppID].Secondary ||
				a.settings.ThemeColors[materialLightAppID] != legacyMap[materialLightAppID] {
				t.Fatal("one swatch changed the other mode or color role")
			}
			v.Key(0, ui.KeyEscape)
			settle(v)
			press(ui.RoleRadio, l10n.T("Light"))
			assertMode(materialLightAppID, "Light")
			if well := visible(ui.RoleColorWell, l10n.T("Primary color")); well.Value != legacyMap[materialLightAppID].Primary {
				t.Fatal("returning to Light did not recover its old edit")
			}
			press(ui.RoleRadio, l10n.T("Dark"))
			assertMode(materialDarkAppID, "Dark")
			click(t, v, l10n.T("Material 3"))
			settle(v)
			press(ui.RoleOption, l10n.T("Carbon"))
			if _, ok := v.AccessByRole(ui.RoleRadio, l10n.T("Dark")); ok {
				t.Fatal("leaving Material did not hide its tone choice")
			}
			click(t, v, l10n.T("Carbon"))
			settle(v)
			press(ui.RoleOption, l10n.T("Material 3"))
			assertMode(materialDarkAppID, "Dark")
			if a.settings.ThemeColors["fern-glass"] != legacyMap["fern-glass"] || a.settings.IconPack != "rounded" ||
				a.settings.LyricsVisualizer != sleeveMode || a.settings.MiniTheme != materialLightAppID {
				t.Fatal("App choices modified another mode, renderer, or hidden palette")
			}
		})
	}
}
