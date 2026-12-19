package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestMaterialCommandShell(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme = "material-dark"
			a.settings.HideHomeShortcuts = true
			a.route = route{page: pageHome}
			a.mine = []spotify.Playlist{{ID: "spotify:playlist:fixture", Name: "Fixture collection"}}
			a.profile.Nickname = "Listener"
			makeView := func(w int) *ui.Tester {
				v := ui.NewTester(a.view, w, 600)
				v.SetPreferences(ui.Preferences{ReduceMotion: true})
				v.SetTitleBar(ui.TitleBar{Height: 40, Right: 142})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				return v
			}
			wide := makeView(1280)
			if !a.materialShell() || !wide.HasText("SpotVerse") || a.materialLibraryOpen {
				t.Fatalf("expected top shell: layout %v, title %v, library open %v", a.materialShell(), wide.HasText("SpotVerse"), a.materialLibraryOpen)
			}
			saveTestFrame(t, wide, "material-shell-wide-"+lang+".png")
			home, ok := wide.Find(l10n.T("Made for you"))
			stats, found := wide.Find(l10n.T("Listening stats"))
			settings, settingsOK := wide.Find(l10n.T("Settings"))
			if !ok || !found || !settingsOK || home.Y != stats.Y || (home.X < stats.X) != (lang == "en") {
				t.Fatalf("navigation is not a mirrored horizontal row: Home %+v, Stats %+v", home, stats)
			}
			if settings.X+settings.W > 1280-142 {
				t.Fatalf("Settings overlaps native caption controls: %+v", settings)
			}
			click(t, wide, l10n.T("Made for you"))
			for i := 0; i < 16 && !wide.Focused(l10n.T("Listening stats")); i++ {
				wide.Key(0, ui.KeyTab)
				wide.Frame()
			}
			if !wide.Focused(l10n.T("Listening stats")) {
				t.Fatalf("Stats is missing from wide keyboard order, Home focus: %v", wide.Focused(l10n.T("Made for you")))
			}
			wide.Key(0, ui.KeyEnter)
			wide.Frame()
			if a.route.page != pageStats {
				t.Fatalf("Stats did not open: %v", a.route)
			}
			click(t, wide, l10n.T("Back"))
			if a.route.page != pageHome {
				t.Fatal("back did not return Home")
			}
			click(t, wide, l10n.T("Your Library"))
			if !a.materialLibraryOpen || !wide.HasText("Fixture collection") {
				t.Fatal("library unavailable from material shell")
			}
			click(t, wide, "Fixture collection")
			if a.route.playlist != "spotify:playlist:fixture" || a.materialLibraryOpen {
				t.Fatalf("library route or close failed: %+v", a.route)
			}
			click(t, wide, l10n.T("Settings"))
			if a.route.page != pageSettings {
				t.Fatal("settings unavailable")
			}
			a.route = route{page: pageHome}
			a.settings.AppTheme = "material-light"
			wide.SetSize(materialShellMinWidth, 600)
			wide.Frame()
			if !a.materialShell() || wide.HasText(l10n.T("Collapse sidebar")) {
				t.Fatal("Material breakpoint retained sidebar")
			}
			wide.SetSize(materialShellMinWidth-1, 600)
			wide.Frame()
			if a.materialShell() || !wide.HasText("Fixture collection") {
				t.Fatal("sidebar did not return below breakpoint")
			}
			wide.SetSize(1280, 600)
			wide.Frame()
			narrow := makeView(760)
			if a.materialShell() || narrow.HasText("SpotVerse") || !narrow.HasText("Fixture collection") {
				t.Fatal("narrow window did not keep sidebar")
			}
			saveTestFrame(t, narrow, "material-shell-narrow-"+lang+".png")
			a.settings.AppTheme = "studio-paper"
			wide.Frame()
			if a.materialShell() || !wide.HasText("Fixture collection") {
				t.Fatal("theme switch did not restore standard shell")
			}
			saveTestFrame(t, wide, "material-shell-standard-wide-"+lang+".png")
		})
	}
}
