package app

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestMaterialJumpBackInTileENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			const w, h = 1280, 850
			rtl := lang == "ar"
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = "material-dark", lang
			if rtl {
				a.settings.AppTheme = "material-light"
			}
			a.settings.Fog, a.settings.Smoke = false, false
			a.settings.HomeShortcutHeight = 67
			a.route = route{page: pageHome}
			a.profile.Nickname = "Listener"
			name, firstPeerName := "After the rain", "Quiet rooms"
			if rtl {
				a.profile.Nickname = "مستمع"
				name, firstPeerName = "بعد المطر", "غرف هادئة"
			}
			const uri = "spotify:playlist:illustrated-resume"
			const source = "spotverse-fixture:illustrated-resume"
			photo := image.NewRGBA(image.Rect(0, 0, 96, 96))
			for y := range 96 {
				for x := range 96 {
					u, v := float64(x)/95, float64(y)/95
					if x+y/3 < 54 {
						photo.SetRGBA(x, y, color.RGBA{R: uint8(200 + 45*v), G: uint8(80 + 95*u), B: uint8(25 + 25*v), A: 255})
					} else {
						photo.SetRGBA(x, y, color.RGBA{R: uint8(20 + 40*v), G: uint8(136 + 85*u), B: uint8(170 + 70*v), A: 255})
					}
				}
			}
			key := regularCoverRequest(source, artPixels(55, 1))
			tones := paletteOf(photo)
			prepared := &artwork{bmp: ui.NewBitmap(photo), tint: tones.c1, pal: &tones, used: a.art.now()}
			a.art.art[key] = prepared
			song := spotify.Track{ID: "resume-fixture-track", Name: "Pausing here", Duration: 180000}
			resume := &spotify.Playlist{ID: uri, Name: name, CoverURL: source, Tracks: []spotify.Track{song}}
			a.setCachedPlaylist(uri, resume)
			a.playedFrom = []spotify.HomeItem{{List: resume}}
			a.homeShortcuts = []spotify.HomeItem{{List: resume}}
			// Don't count the independent Recently played shelf's art
			// demand against this single lead card's cache contract.
			a.homeLayoutState().saved.setShown(homeCollectionsID, false)
			for i := range 7 {
				neighbor := fmt.Sprintf("Show %d", i+1)
				if rtl {
					neighbor = fmt.Sprintf("مجموعة %d", i+1)
				}
				if i == 0 {
					neighbor = firstPeerName
				}
				a.homeShortcuts = append(a.homeShortcuts, spotify.HomeItem{List: &spotify.Playlist{
					ID: fmt.Sprintf("spotify:playlist:home-neighbor-%d", i+1), Name: neighbor,
				}})
			}
			a.homeSections = testSections(1)
			a.homeSections[0].Title = "Archive"
			a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: uri}
			a.pl.Cue([]spotify.Track{song})
			v := ui.NewTester(a.view, w, h)
			v.SetTitleBar(ui.TitleBar{Height: 40, Right: 132})
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			stable := func() { v.Frame(); v.Advance(time.Second); v.Frame() }
			must := func(label string) ui.AccessInfo {
				t.Helper()
				el, ok := v.AccessByRole(ui.RoleButton, label)
				if !ok || !el.Focusable || el.Bounds.W < 2 || el.Bounds.H < 2 {
					t.Fatalf("missing accessible shortcut %q: %+v", label, el)
				}
				return el
			}
			stable()
			label := l10n.T("Jump back in") + " · " + name
			hero, peer := must(label).Bounds, must(firstPeerName).Bounds
			if hero.H < peer.H*3 || (hero.X < peer.X) == rtl || hero.X < 0 || hero.X+hero.W > w {
				t.Fatalf("wide lead order/bounds changed: featured=%+v regular=%+v", hero, peer)
			}
			// This deliberately selected screenshot mode also runs against
			// the original source through a temporary Go overlay.
			if os.Getenv("NM_RESUME_BEFORE") == "1" {
				saveTestFrame(t, v, "material-resume-before-"+lang+".png")
				return
			}
			sample := func(r ui.Rect, x, y float32) ui.Color {
				img := v.Image()
				pixel := img.RGBAAt(int(r.X+r.W*x), int(r.Y+r.H*y))
				return ui.RGB(pixel.R, pixel.G, pixel.B)
			}
			spread := func(c1, c2 ui.Color) int {
				return max(int(c1.R)-int(c2.R), int(c2.R)-int(c1.R)) +
					max(int(c1.G)-int(c2.G), int(c2.G)-int(c1.G)) +
					max(int(c1.B)-int(c2.B), int(c2.B)-int(c1.B))
			}
			left, right := sample(hero, .20, .20), sample(hero, .80, .20)
			if spread(left, right) < 70 {
				t.Fatalf("the tonal wash never used both cached cover hues: left=%v right=%v", left, right)
			}
			title, ok := v.Find(name)
			if !ok || title.Y < hero.Y+hero.H*.61 || title.Y+title.H > hero.Y+hero.H-3 {
				t.Fatalf("title did not anchor to the lower third: %+v vs %+v", title, hero)
			}
			tail := float32(.86)
			if rtl {
				tail = .14
			}
			if backdrop := sample(hero, tail, .94); paletteContrast(white, backdrop) < 7 {
				t.Fatalf("the text-side scrim is too bright: %v", backdrop)
			}
			// A foreground can have correct layout and contrast tokens,
			// yet still be obscured by a later absolute paint layer.
			img := v.Image()
			bright := 0
			for y := int(title.Y); y < int(title.Y+title.H); y++ {
				for x := int(title.X); x < int(title.X+title.W); x++ {
					pixel := img.RGBAAt(x, y)
					if min(pixel.R, pixel.G, pixel.B) > 180 {
						bright++
					}
				}
			}
			if bright < 28 {
				t.Fatalf("the real caption ink was obscured by the wash: %d bright pixels", bright)
			}
			saveTestFrame(t, v, "material-resume-after-"+lang+".png")
			if len(a.art.art) != 1 || len(a.art.busy) != 0 || a.art.art[key] != prepared {
				t.Fatal("the card made an extra artwork/disk/CDN request instead of reusing its foreground")
			}

			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			stable()
			high := must(label).Bounds
			if spread(sample(high, .20, .20), sample(high, .80, .20)) > 8 {
				t.Fatal("high contrast retained the tone wash behind the text")
			}
			saveTestFrame(t, v, "material-resume-high-contrast-"+lang+".png")
			v.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			stable()
			if spread(sample(must(label).Bounds, .20, .20), sample(must(label).Bounds, .80, .20)) > 8 {
				t.Fatal("reduced transparency retained the wash")
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			a.art.art[key] = &artwork{failed: true, used: a.art.now()}
			stable()
			fallback := must(label).Bounds
			if fallback != hero || spread(sample(fallback, .20, .20), sample(fallback, .80, .20)) > 8 || len(a.art.busy) != 0 {
				t.Fatal("an unavailable cover shrank the featured shortcut or changed its fallback")
			}
			a.art.art[key] = prepared
			stable()
			v.SetSize(850, 730)
			stable()
			small := must(label).Bounds
			if small.H >= hero.H || small.X < 0 || small.X+small.W > 851 {
				t.Fatalf("compact window no longer has the standard shortcut: %+v", small)
			}
			v.SetSize(w, h)
			stable()
			click(t, v, l10n.T("Edit Home"))
			stable()
			if !a.homeLayout.editing {
				t.Fatal("opening the editor failed")
			}
			delete(a.art.art, key)
			stable()
			if len(a.art.busy) != 0 {
				t.Fatal("an uncached preview requested artwork while editing")
			}
			if el, visible := v.AccessByRole(ui.RoleButton, label); visible && el.Focusable {
				t.Fatal("the featured collection was actionable in edit mode")
			}
			a.art.art[key] = prepared
			click(t, v, l10n.T("Cancel"))
			stable()
			if must(firstPeerName).Bounds != peer {
				t.Fatal("replacing the lead visual altered ordinary shortcut geometry")
			}
			v.Move(w*.5, h*.80)
			stable()
			if n := framesAt(a, v, 30*time.Second); n != 0 {
				t.Fatalf("the washed feature generated %d/60 extra idle frames", n)
			}
			found := false
			for range 50 {
				if must(label).Focused {
					found = true
					break
				}
				v.Key(0, ui.KeyTab)
				v.Frame()
			}
			if !found {
				t.Fatal("Tab cannot reach the single featured link")
			}
			v.Key(0, ui.KeyEnter)
			stable()
			if a.route.page != pagePlaylist || a.route.playlist != uri || a.pl.Playing() ||
				a.pl.Current() == nil || a.pl.Current().ID != song.ID {
				t.Fatalf("featured action did not open the correct collection without playback: %+v", a.route)
			}
		})
	}
}
