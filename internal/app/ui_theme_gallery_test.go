package app

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func themePreviewTestChoices() []appColorTheme {
	return append([]appColorTheme{{name: "Simple"}}, appearanceThemeOptions...)
}

func TestThemeGalleryVisualSelectionENAR(t *testing.T) {
	for _, tc := range []struct {
		lang          string
		width, height int
	}{{"en", 1320, 940}, {"ar", 780, 640}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme = carbonThemeID
			a.settings.Appearance = "dark"
			a.settings.Language = tc.lang
			a.settings.path = filepath.Join(t.TempDir(), "preview-settings.json")
			a.route = route{page: pageSettings}
			v := ui.NewTesterWith(a.view, tc.width, tc.height, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
			})
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			settle(v)
			trigger, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("App theme"))
			if !ok || !trigger.Focusable || trigger.Offscreen || trigger.Value != l10n.T("Nothing") {
				t.Fatalf("accessible theme trigger: %+v", trigger)
			}
			v.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
			settle(v)
			saveTestFrame(t, v, "theme-gallery-selector-"+tc.lang+".png")
			want := themePreviewTestChoices()
			for i, theme := range want {
				opt, ok := v.AccessByRole(ui.RoleOption, l10n.T(theme.name))
				if !ok || opt.PosInSet != i+1 || opt.SetSize != len(want) {
					t.Fatalf("option %s not in the native choice set: %+v", theme.name, opt)
				}
				if !opt.Offscreen && opt.Bounds.W < 110 {
					t.Fatalf("narrow option cannot contain its sample and label: %+v", opt)
				}
			}
			// Keyboard uses the standard SelectBase path, including scrolling
			// to the final option when the popup is short.
			v.Key(0, ui.KeyEnd)
			settle(v)
			last := want[len(want)-1]
			opt, ok := v.AccessByRole(ui.RoleOption, l10n.T(last.name))
			if !ok || opt.Offscreen || !opt.Selected || !opt.Focused {
				t.Fatalf("End did not reveal the final theme: %+v", opt)
			}
			v.Key(0, ui.KeyEscape)
			settle(v)
			if a.settings.AppTheme != carbonThemeID {
				t.Fatal("highlighting an option committed a theme")
			}
			if _, ok := v.AccessByRole(ui.RoleOption, l10n.T(last.name)); ok {
				t.Fatal("Escape did not close the theme gallery")
			}
			// Reopen with keyboard and commit the first (Simple) option.
			v.Key(0, ui.KeyDown)
			settle(v)
			v.Key(0, ui.KeyHome)
			settle(v)
			v.Key(0, ui.KeyEnter)
			settle(v)
			if a.settings.AppTheme != "" {
				t.Fatal("keyboard did not select Simple")
			}
		})
	}
}

func TestThemeThumbnailPaletteIdentityAndStillness(t *testing.T) {
	// All themes have a synthetic miniature, but no actual artwork, timers,
	// personalized data or external requests. Similar-layout palettes should
	// still have distinct pictures and custom color changes should update them.
	a := &app{settings: defaultSettings(), pal: paletteFor(ui.DarkTheme())}
	a.settings.AppTheme = carbonThemeID
	a.settings.Appearance = "dark"
	sample := func(id string, rtl bool) (*ui.Tester, [32]byte) {
		v := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).FillWidth().FillHeight().Background(ui.Hex("#222222")).Center().Children(func() {
				a.themeThumbnail(c.Key("test"), id, 120, 68)
			})
		}, 124, 72, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceTransparency: true, ReduceMotion: true}})
		if rtl {
			v.SetDirection(ui.RightToLeft)
		}
		settle(v)
		return v, sha256.Sum256(v.Image().Pix)
	}
	hashes := map[[32]byte]string{}
	for _, theme := range themePreviewTestChoices() {
		v, hash := sample(theme.id, false)
		if other, ok := hashes[hash]; ok {
			t.Fatalf("%s and %s painted identical thumbnails", other, theme.name)
		}
		hashes[hash] = theme.name
		v.Advance(time.Second)
		if v.FramePending() || hash != sha256.Sum256(v.Image().Pix) {
			t.Fatalf("static %s miniature kept changing", theme.name)
		}
		_, rtlHash := sample(theme.id, true)
		if rtlHash == hash {
			t.Fatalf("%s did not reflect the layout in RTL", theme.name)
		}
		saveTestFrame(t, v, fmt.Sprintf("theme-mini-%s.png", theme.name))
	}
	_, old := sample(carbonThemeID, false)
	a.settings.ThemeColors = map[string]themeColorSet{carbonThemeID: {Primary: "#56CD98"}}
	_, edited := sample(carbonThemeID, false)
	if edited == old {
		t.Fatal("custom palette did not change its representative thumbnail")
	}
	a.settings.MaterialVariant = materialLightAppID
	_, light := sample(materialLightAppID, false)
	a.settings.MaterialVariant = materialDarkAppID
	_, dark := sample(materialLightAppID, false)
	if light == dark {
		t.Fatal("Material family miniature did not follow its saved tone")
	}
}

func TestThemeComparisonCardsChooseTheme(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = carbonThemeID
	a.settings.path = filepath.Join(t.TempDir(), "preview-settings.json")
	a.pal = selectedAppTheme(carbonThemeID).colors()
	v := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().FillHeight().Background(a.pal.bg).Children(func() {
			a.themeComparison(c.Key("comparison"))
		})
	}, 860, 400)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	settle(v)
	initial, ok := v.AccessByRole(ui.RoleRadio, l10n.T("Nothing"))
	if !ok || !initial.Checked || !initial.Focusable {
		t.Fatalf("active theme missing in gallery: %+v", initial)
	}
	card, ok := v.AccessByRole(ui.RoleRadio, l10n.T("Metallic Chrome"))
	if !ok || card.Offscreen || !card.Focusable {
		t.Fatalf("chrome card missing: %+v", card)
	}
	v.ClickAt(card.Bounds.X+card.Bounds.W/2, card.Bounds.Y+card.Bounds.H/2)
	settle(v)
	if a.settings.AppTheme != chromeThemeID {
		t.Fatal("clicking the visual sample did not select the renderer")
	}
	card, ok = v.AccessByRole(ui.RoleRadio, l10n.T("Metallic Chrome"))
	if !ok || !card.Checked {
		t.Fatalf("selected state not updated: %+v", card)
	}
}
