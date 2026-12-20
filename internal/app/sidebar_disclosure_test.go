package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func railControls(t *testing.T, view *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	n, ok := view.AccessByRole(ui.RoleButton, l10n.T(name))
	if !ok {
		t.Fatalf("missing sidebar control %q", name)
	}
	return n
}
func sidebarTestFixture(lang string) *app {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Language = lang
	a.settings.HideHomeShortcuts = true
	a.mine = []spotify.Playlist{{ID: "spotify:playlist:fixture-rail", Name: "Moon Deck"}, {ID: "spotify:playlist:fixture-rail-b", Name: "Sun Room"}}
	return a
}
func TestSidebarRailKeyboardAndRTL(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := sidebarTestFixture(lang)
			tt := ui.NewTester(a.view, 690, 820)
			rtl := lang == "ar"
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			first := railControls(t, tt, "Collapse sidebar")
			if a.settings.SidebarCollapsed {
				t.Fatal("the new behavior must not switch users to the rail")
			}
			if (first.Bounds.X > 345) != rtl {
				t.Fatalf("collapse button not inside the logical sidebar edge: %+v", first.Bounds)
			}
			for range 12 {
				if tt.Focused(l10n.T("Collapse sidebar")) {
					break
				}
				tt.Key(0, ui.KeyTab)
				tt.Frame()
			}
			if !tt.Focused(l10n.T("Collapse sidebar")) {
				t.Fatal("could not focus the disclosure by keyboard")
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			expand := railControls(t, tt, "Expand sidebar")
			if !a.settings.SidebarCollapsed || a.sidebarSize() != 60 || !tt.Focused(l10n.T("Expand sidebar")) {
				t.Fatalf("Space did not enter the rail with focus: width=%v bounds=%+v", a.sidebarSize(), expand.Bounds)
			}
			if (sidebarDisclosureIcon(true, rtl) == sidebarArrowLeft) != rtl || sidebarDisclosureIcon(false, rtl) == sidebarDisclosureIcon(true, rtl) {
				t.Fatal("directional disclosure does not mirror")
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if a.settings.SidebarCollapsed || a.sidebarSize() != sidebarWidth || !tt.Focused(l10n.T("Collapse sidebar")) {
				t.Fatal("Space did not restore the full sidebar and focus")
			}
			click(t, tt, l10n.T("Collapse sidebar"))
			tt.Frame()
			for _, label := range []string{"Search", "Search your library", "Settings", "Made for you", "Playlist folders"} {
				railControls(t, tt, label)
			}
			click(t, tt, l10n.T("Playlist folders"))
			tt.Frame()
			if a.route.page != pagePlaylistFolders || !a.settings.SidebarCollapsed {
				t.Fatal("opening playlist folders changed the rail or did not navigate")
			}
			click(t, tt, l10n.T("Search your library"))
			tt.Frame()
			if a.settings.SidebarCollapsed || !tt.Focused(l10n.T("Search your library")) {
				t.Fatal("library search did not expand and focus the actual field")
			}
			tt.Type("moon")
			tt.Frame()
			if a.libraryFilter != "moon" || tt.HasText("Sun Room") {
				t.Fatalf("typing did not narrow the existing local library field: %q", a.libraryFilter)
			}
			click(t, tt, l10n.T("Collapse sidebar"))
			tt.Frame()
			click(t, tt, l10n.T("Search"))
			tt.Frame()
			if a.settings.SidebarCollapsed || !tt.Focused(l10n.T("Search")) {
				t.Fatal("global Search expanded but did not focus typing")
			}
			tt.Advance(time.Second)
			tt.Frame()
		})
	}
}
func TestSidebarRailLeavesWideMaterialCommandsAlone(t *testing.T) {
	testLanguage(t, "en")
	a := sidebarTestFixture("en")
	a.settings.AppTheme = "material-dark"
	a.settings.SidebarCollapsed = true
	tt := ui.NewTester(a.view, 1360, 820)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	var search, folders, settings, library int
	for _, n := range tt.AccessAll() {
		switch n.Name {
		case "Search":
			search++
		case "Playlist folders":
			folders++
		case "Settings":
			settings++
		case "Search your library":
			library++
		case "Expand sidebar", "Collapse sidebar":
			t.Fatalf("duplicate rail command in wide Material: %+v", n)
		}
	}
	if search != 1 || folders != 1 || settings != 1 || library != 1 {
		t.Fatalf("search/folders/settings/library counts = %d/%d/%d/%d", search, folders, settings, library)
	}
	if !a.materialShell() || !a.settings.SidebarCollapsed {
		t.Fatal("Material changed an existing rail preference")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Moon Deck"); !ok {
		t.Fatal("Material desktop rail lost the existing library")
	}
	click(t, tt, "Search your library")
	tt.Frame()
	if !a.librarySearchOpen || !tt.Focused("Search your library") {
		t.Fatal("the persistent library filter could not take keyboard focus")
	}
}
