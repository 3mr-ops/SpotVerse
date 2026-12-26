package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestMaterialExpressiveSurfaceContrast(t *testing.T) {
	a := newTestApp()
	for _, theme := range []string{"material-light", "material-dark"} {
		a.settings = defaultSettings()
		a.settings.AppTheme = theme
		for _, edits := range []themeColorSet{{}, {Primary: "#FFAA76", Secondary: "#5BBAA6"}, {Primary: "#C9CCFC", Secondary: "#5C438A"}} {
			a.settings.ThemeColors = map[string]themeColorSet{theme: edits}
			a.pal = a.themePalette(theme, true)
			for role := materialRail; role <= materialControl; role++ {
				if contrast := paletteContrast(a.pal.text, a.materialTone(role)); contrast < 4.5 {
					t.Fatalf("%s with %+v, role %v text contrast %.2f", theme, edits, role, contrast)
				}
			}
			if paletteContrast(a.pal.onAccent, a.pal.accent) < 4.5 {
				t.Fatalf("%s lost its primary control contrast", theme)
			}
		}
	}
}

// Real routes exercise both reading orders, the existing shortcut order,
// library navigation, the compact settings fallback and the main-window
// control path. No account, audio device, or network is needed.
func TestMaterialExpressiveApp(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			const w, h = 1280, 820
			rtl := lang == "ar"
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = "material-light", lang
			if rtl {
				a.settings.AppTheme = "material-dark"
			}
			a.settings.Fog, a.settings.Smoke = false, false
			a.route = route{page: pageHome}
			a.homeSections = testSections(1)
			art := portraitTestApp(rtl).art.original
			for _, px := range []int{32, 48, 64, 80, 96, 120, 128, 192, 256, 320, 400, 480, 600, 640} {
				a.art.art[regularCoverRequest(art.source, px)] = art.cover
			}
			a.art.original = art
			a.profile.Nickname = "Listener"
			a.homeSections[0].Title = "For the evening"
			names := []string{"Quiet rooms", "Distant light", "Roads at dusk", "In the city", "Day breaks", "Blue archive"}
			lead, track, artist := "After the rain", "Around midnight", "Lumen"
			if rtl {
				a.profile.Nickname = "مستمع"
				a.homeSections[0].Title = "موسيقى المساء"
				names = []string{"غرف هادئة", "ضوء بعيد", "طرق عند الغروب", "في المدينة", "بزوغ النهار", "الأرشيف الأزرق"}
				lead, track, artist = "بعد المطر", "قرب منتصف الليل", "لومن"
			}
			for i := range a.homeSections[0].Items {
				pl := a.homeSections[0].Items[i].List
				pl.Name, pl.CoverURL = names[i], art.source
			}
			const id = "spotify:playlist:material-expressive"
			song := spotify.Track{ID: "material-fixture", Name: track, Duration: 180000, Artists: []spotify.Artist{{Name: artist}},
				Album: spotify.Album{PicURL: art.source}}
			folder := spotify.Playlist{ID: id, Name: lead, CoverURL: art.source, Tracks: []spotify.Track{song}}
			a.mine, a.playlists[id] = []spotify.Playlist{folder}, &folder
			a.pl.Cue([]spotify.Track{song})
			out := &findTestOutput{position: 28 * time.Second}
			a.pl.AttachFixtureOutput(out)
			a.pl.TogglePlay()
			v := ui.NewTester(a.view, w, h)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.SetTitleBar(ui.TitleBar{Height: 40, Right: 142})
			if rtl {
				v.SetDirection(ui.RightToLeft)
				v.SetTitleBar(ui.TitleBar{Height: 40, Left: 142})
			}
			stable := func() { v.Frame(); v.Advance(time.Second); v.Frame() }
			must := func(role ui.Role, name string) ui.AccessInfo {
				t.Helper()
				el, ok := v.AccessByRole(role, name)
				if !ok || el.Bounds.W < 2 || el.Bounds.H < 2 {
					t.Fatalf("missing accessible %q: %+v", name, el)
				}
				return el
			}
			bodyButton := func(name string, width int) ui.AccessInfo {
				t.Helper()
				for _, node := range v.AccessAll() {
					r := node.Bounds
					inside := r.X >= a.sidebarSize()-1
					if rtl {
						inside = r.X+r.W <= float32(width)-a.sidebarSize()+1
					}
					if node.Role == ui.RoleButton && node.Name == name && inside && !node.Offscreen &&
						node.Focusable && r.W > 2 && r.H > 2 {
						return node
					}
				}
				t.Fatalf("no focusable %q in the main Material page", name)
				return ui.AccessInfo{}
			}
			stable()
			home := must(ui.RoleButton, l10n.T("Made for you"))
			hero := bodyButton(lead, w)
			secondary := bodyButton(names[0], w)
			if home.Current != ui.CurrentPage || !home.Focusable || hero.Bounds.H < secondary.Bounds.H+30 ||
				(hero.Bounds.X < secondary.Bounds.X) != !rtl {
				t.Fatalf("lost current destination or mirrored hierarchy: %+v / %+v / %+v", home.Bounds, hero.Bounds, secondary.Bounds)
			}
			saveTestFrame(t, v, "material-expressive-home-"+lang+".png")
			oldPlay := out.playCalls
			seek := must(ui.RoleSlider, l10n.T("Playback position"))
			play := must(ui.RoleButton, l10n.T("Play/Pause"))
			left := must(ui.RoleButton, l10n.T("Previous"))
			right := must(ui.RoleButton, l10n.T("Next"))
			volume := must(ui.RoleButton, l10n.T("Volume"))
			if !seek.Focusable || !play.Focusable || play.Bounds.H < 35 ||
				left.Bounds.X+left.Bounds.W > play.Bounds.X || play.Bounds.X+play.Bounds.W > right.Bounds.X ||
				seek.Bounds.W < 50 || volume.Bounds.X+volume.Bounds.W > w {
				t.Fatalf("unreachable dock controls: %+v %+v %+v %+v", left.Bounds, play.Bounds, right.Bounds, volume.Bounds)
			}
			click(t, v, l10n.T("Play/Pause"))
			if !a.pl.Playing() || out.playCalls != oldPlay+1 {
				t.Fatal("the page's styled transport did not reach the original output")
			}
			click(t, v, l10n.T("Play/Pause"))
			v.ClickAt(seek.Bounds.X+seek.Bounds.W*.43, seek.Bounds.Y+seek.Bounds.H*.5)
			if a.pl.Playing() || out.position < 71*time.Second || out.position > 84*time.Second {
				t.Fatalf("the page's seek failed or resumed playback: %v", out.position)
			}
			v.Move(w*.5, h*.43)
			stable()
			if n := framesAt(a, v, 30*time.Second); n != 0 {
				t.Fatalf("the paused Material page requested %d/60 extra frames", n)
			}
			clickMaterialRailButton(t, v, lead, w, a.sidebarSize(), rtl)
			saveTestFrame(t, v, "material-expressive-library-"+lang+".png")
			if a.route.page != pagePlaylist || a.route.playlist != id {
				t.Fatal("opening the library collection changed its route")
			}
			click(t, v, l10n.T("Settings"))
			stable()
			click(t, v, l10n.T("Playback & controls"))
			stable()
			if a.settingsSection != settingsAudio {
				t.Fatal("the Material Settings tab is unreachable")
			}
			saveTestFrame(t, v, "material-expressive-settings-"+lang+".png")
			v.SetSize(850, 730)
			stable()
			tab := must(ui.RoleTab, l10n.T("Playback & controls"))
			if a.materialShell() || !tab.Selected || tab.Bounds.X < 0 || tab.Bounds.X+tab.Bounds.W > 851 {
				t.Fatalf("compact settings lost its existing navigation: %+v", tab)
			}
			a.route = route{page: pageHome}
			stable()
			compactHero := bodyButton(l10n.T("Jump back in")+" · "+lead, 850)
			if compactHero.Bounds.H >= hero.Bounds.H || compactHero.Bounds.X < 0 || compactHero.Bounds.X+compactHero.Bounds.W > 851 {
				t.Fatalf("the lead did not fall back to the original compact shortcut: %+v", compactHero)
			}
			saveTestFrame(t, v, "material-expressive-home-compact-"+lang+".png")
			r := compactHero.Bounds
			v.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			v.Frame()
			if a.route.page != pagePlaylist || a.route.playlist != id || a.pl.Playing() {
				t.Fatal("narrow resume shortcut did not open its collection without playing")
			}
		})
	}
}
