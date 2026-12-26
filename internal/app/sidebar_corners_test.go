package app

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestSidebarCornerIdentityAndGlassInset(t *testing.T) {
	for _, tc := range []struct {
		id             string
		panel, control float32
	}{
		{"", 12, 9}, {liquidGlassThemeID, 25, 16}, {pixelAppThemeID, 1, 1},
		{carbonThemeID, 0, 16}, {chromeThemeID, 17, 16}, {y2kThemeID, 5, 5},
		{materialLightAppID, 22, 16}, {materialDarkAppID, 22, 16},
		{"midnight", 12, 8}, {"signal", 14, 7},
	} {
		p := paletteFor(ui.DarkTheme())
		if theme := selectedAppTheme(tc.id); theme != nil {
			p = theme.colors()
		}
		got := sidebarHeaderCorners(p, tc.id)
		if got.panel != tc.panel || got.control != tc.control {
			t.Fatalf("%s radius mismatch: %+v", tc.id, got)
		}
		if got.clearance < got.panel-got.control+3 {
			t.Fatalf("%s clips the focus halo: %+v", tc.id, got)
		}
		if tinted := sidebarHeaderCorners(themePaletteWithColors(tc.id, p, themeColorSet{Secondary: "#207cba"}), tc.id); tinted != got {
			t.Fatalf("%s radius changed with custom colors: %+v -> %+v", tc.id, got, tinted)
		}
		if (got.insetY > 0) != (tc.id == liquidGlassThemeID) {
			t.Fatalf("%s applied glass inset to the wrong pane", tc.id)
		}
	}
}

func TestSidebarCornersActualThemeHeadersENARZoom(t *testing.T) {
	ids := []string{""}
	for _, theme := range appThemes {
		ids = append(ids, theme.id)
	}
	for _, id := range ids {
		for _, lang := range []string{"en", "ar"} {
			t.Run(fmt.Sprintf("%s/%s", id, lang), func(t *testing.T) {
				testLanguage(t, lang)
				rtl := lang == "ar"
				a := sidebarTestFixture(lang)
				a.settings.AppTheme = id
				a.settings.GlassIntensity = .75
				if rtl {
					a.settings.Zoom = 1.25
				}
				width, height := 880, 690
				if rtl {
					width, height = 1120, 780
				}
				tt := ui.NewTester(a.view, width, height)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Frame()
				search, ok := tt.Find(l10n.T("Search"))
				if !ok || search.W <= 0 {
					t.Fatal("search field not rendered")
				}
				railControls(t, tt, "Collapse sidebar")
				toggle, ok := tt.Find(l10n.T("Collapse sidebar"))
				if !ok {
					t.Fatal("missing disclosure layout bounds")
				}
				zoom := toggle.H / 32
				if zoom <= 0 || (rtl && zoom < 1.10) {
					t.Fatalf("zoom not applied: %v", zoom)
				}
				corners := sidebarHeaderCorners(a.pal, id)
				if toggle.Y+0.1 < (corners.insetY+corners.clearance)*zoom {
					t.Fatalf("disclosure intersects real sidebar corner at %v (shape %+v)", toggle, corners)
				}
				// Both controls remain in the physical leading sidebar and in the
				// same row; screen-space ordering reverses with RTL.
				if (toggle.X < search.X) != rtl || math.Abs(float64(toggle.Y+toggle.H/2-search.Y-search.H/2)) > 4*float64(zoom) {
					t.Fatalf("search and disclosure misaligned: %v %v", search, toggle)
				}
				if err := tt.Click(l10n.T("Search")); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if !tt.Focused(l10n.T("Search")) {
					t.Fatal("focused search was obstructed")
				}
				// Force the actual focused material and border through the headless
				// renderer, rather than only testing the pure radius helper.
				if id == liquidGlassThemeID {
					saveTestFrame(t, tt, "sidebar-corners-"+lang+".png")
				}
				if tt.Image().Bounds().Dx() == 0 {
					t.Fatal("missing rendered frame")
				}
				click(t, tt, l10n.T("Collapse sidebar"))
				tt.Frame()
				expand, ok := tt.Find(l10n.T("Expand sidebar"))
				if !ok || !a.settings.SidebarCollapsed || (expand.X > float32(width)/2) != rtl {
					t.Fatalf("collapsed control improperly clipped/mirrored: %v", expand)
				}
			})
		}
	}
}
