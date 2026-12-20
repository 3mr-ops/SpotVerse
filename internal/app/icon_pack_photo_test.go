package app

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestPhotographicAtlasIsSmallAndTransparent(t *testing.T) {
	if len(photoAtlasPNG) == 0 || len(photoAtlasPNG) > 128<<10 || len(photoTiles) != photoTileCount {
		t.Fatalf("unexpected atlas budget: %d bytes, %d cells", len(photoAtlasPNG), len(photoTiles))
	}
	img, err := png.Decode(bytes.NewReader(photoAtlasPNG))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 288, 288) {
		t.Fatalf("unexpected PNG atlas dimensions: %v", img.Bounds())
	}
	tiles := photoIconBitmaps()
	if tiles == nil || tiles != photoIconBitmaps() {
		t.Fatal("photographs aren't cached as native bitmaps")
	}
	var seen [photoTileCount]bool
	for mark, i := range photoTiles {
		if i >= len(tiles) || i < 0 || tiles[i] == nil || seen[i] || mark == nil {
			t.Fatal("each mark must have one valid, distinct photographic cell")
		}
		seen[i] = true
		x0, y0 := i%photoTileColumns*photoTileSide, i/photoTileColumns*photoTileSide
		ink := 0
		for y := range photoTileSide {
			for x := range photoTileSide {
				_, _, _, a := img.At(x0+x, y0+y).RGBA()
				if (x < 4 || x >= 92 || y < 4 || y >= 92) && a != 0 {
					t.Fatalf("tile %d has a matte or bleed outside its safe crop", i)
				}
				if a > 32767 {
					ink++
				}
			}
		}
		if w, h := tiles[i].Size(); w != photoTileSide || h != photoTileSide || ink < 1400 {
			t.Fatalf("tile %d has bad native bitmap geometry or missing foreground", i)
		}
	}
	for _, mark := range []*ui.SVG{iconPause, iconPrev, iconNext, iconMute, iconRepeat} {
		if _, ok := photoTiles[mark]; ok {
			t.Fatal("the original atlas must not silently duplicate the transport supplement")
		}
	}
}

func TestPhotographicNativeAt17And40DIPs(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name, host, bg, ink := "light", ui.LightTheme(), ui.Hex("#f4efe5"), ui.Hex("#131313")
		if dark {
			name, host, bg, ink = "dark", ui.DarkTheme(), ui.Hex("#161b26"), white
		}
		t.Run(name, func(t *testing.T) {
			marks := [...]*ui.SVG{iconPlay, iconQueue, iconLyrics, folderIcon, iconSearch, iconHome, iconDevice, iconSettings, iconListen}
			extraMarks := [...]*ui.SVG{iconStop, iconMoveUp, iconSort, iconExitFullScreen}
			const gap, cell, w, h = 2, 25, 9 * 25, 115
			const extraTop = 30 + gap + 52 + gap
			pack, contrast := photographicIconPack, false
			converted, supplemental, bypassed := 0, 0, 0
			makePanel := func() *ui.Tester {
				return ui.NewTesterWith(func(c *ui.Context) {
					theme := *host
					theme.IconPack = pack
					c.SetTheme(&theme)
					converted, supplemental, bypassed = 0, 0, 0
					ui.Column(c).Size(w, h).Background(bg).Gap(gap).Children(func() {
						ui.Row(c).Direction(ui.LeftToRight).Width(w).Height(30).AlignItems(ui.Center).Children(func() {
							for n, mark := range marks {
								if photographicIcon(c, mark) != nil {
									converted++
								}
								ui.Box(c.Key(n)).Size(25, 26).Center().Children(func() {
									identityIcon(c, mark).Size(17, 17).TextColor(ink)
								})
							}
						})
						ui.Row(c).Width(w).Height(52).Gap(10).Center().Children(func() {
							for _, mark := range []*ui.SVG{iconPlay, iconQueue, iconListen} {
								identityIcon(c, mark).Size(40, 40).TextColor(ink)
							}
						})
						ui.Row(c.Key("supplement-and-fallback")).Direction(ui.LeftToRight).Width(w).Height(26).AlignItems(ui.Center).Children(func() {
							for n, mark := range extraMarks {
								if photographicIcon(c, mark) != nil {
									supplemental++
								} else if mark == iconExitFullScreen {
									bypassed++
								}
								ui.Box(c.Key(n)).Size(cell, 26).Center().Children(func() {
									identityIconAt(c, mark, 17).TextColor(ink)
								})
							}
						})
					})
				}, w, h, ui.TesterOptions{
					Preferences: ui.Preferences{ReduceMotion: true, HighContrast: contrast},
				})
			}
			panel := makePanel()
			if converted != len(marks) || supplemental != 3 || bypassed != 1 {
				t.Fatalf("wrong Photo cell or Exit fallback selection: %d originals, %d supplements, %d bypasses", converted, supplemental, bypassed)
			}
			photo := panel.Image()
			photographed := bytes.Clone(photo.Pix)
			saveTestFrame(t, panel, "photographic-native-"+name+".png")
			pack = ""
			standard := makePanel().Image()
			for i, mark := range extraMarks {
				rect := image.Rect(i*cell, extraTop, (i+1)*cell, extraTop+26)
				changed := iconRouteChangedPixels(photo, standard, rect)
				if mark == iconExitFullScreen && changed != 0 {
					t.Fatalf("Exit Full Screen should use the unchanged standard pixels: %d changed", changed)
				}
				if mark != iconExitFullScreen && changed < 4 {
					id, _ := iconIDForSVG(mark)
					t.Fatalf("%s did not get visibly different Photo pixels: %d changed", id, changed)
				}
			}
			pack, contrast = photographicIconPack, true
			hc := makePanel()
			if converted != 0 || supplemental != 0 || bypassed != 1 || bytes.Equal(photographed, hc.Image().Pix) {
				t.Fatal("High Contrast did not return to native contrast icons")
			}
			fallback := bytes.Clone(hc.Image().Pix)
			pack = ""
			if normal := makePanel(); !bytes.Equal(fallback, normal.Image().Pix) {
				t.Fatal("photo choice changed the native High Contrast fallback")
			}
		})
	}
}

func TestPhotographicAppearancePreservesNativeTransport(t *testing.T) {
	for _, tc := range []struct {
		lang string
		w, h int
		host *ui.Theme
	}{{"en", 1340, 900, ui.LightTheme()}, {"ar", 1060, 810, ui.DarkTheme()}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.route = route{page: pageSettings}
			a.settingsSection = settingsAppearance
			v := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(tc.host)
				a.view(c)
			}, tc.w, tc.h)
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Frame()
			home, homeOK := v.Find(l10n.T("Made for you"))
			previous, previousOK := v.Find(l10n.T("Previous"))
			next, nextOK := v.Find(l10n.T("Next"))
			if !homeOK || !previousOK || !nextOK || previous.X >= next.X {
				t.Fatal("expected labeled navigation and physical transport controls")
			}
			open := func() {
				t.Helper()
				button, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("Icon pack"))
				if !ok || button.Bounds.W <= 0 || button.Bounds.H <= 0 {
					t.Fatalf("icon pack control isn't in view: %+v", button)
				}
				v.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
				v.Frame()
				if expanded, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("Icon pack")); !ok || !expanded.Expanded {
					t.Fatal("icon picker didn't open")
				}
			}
			open()
			click(t, v, l10n.T("Photo (preview)"))
			if a.settings.IconPack != photographicIconPack || a.settings.AppTheme != "" {
				t.Fatal("Appearance didn't preserve the chosen app theme")
			}
			for label, before := range map[string]ui.Rect{
				l10n.T("Made for you"): home, l10n.T("Previous"): previous, l10n.T("Next"): next,
			} {
				if after, ok := v.Find(label); !ok || after != before {
					t.Fatalf("photo choice moved or removed %s: %v versus %v", label, after, before)
				}
			}
			saveTestFrame(t, v, "photographic-shell-"+tc.lang+".png")
			open()
			click(t, v, l10n.T("Standard icons"))
			if a.settings.IconPack != "" {
				t.Fatal("native pack should be reversible")
			}
		})
	}
}

func TestPhotographicControlDoesNotConsumeFocusOrClicks(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			var hits [3]int
			previous, play, next := l10n.T("Previous"), l10n.T("Play"), l10n.T("Next")
			panel := ui.NewTesterWith(func(c *ui.Context) {
				theme := *c.Theme()
				theme.IconPack = photographicIconPack
				c.SetTheme(&theme)
				ui.Row(c).Width(150).Height(44).Gap(5).Direction(ui.LeftToRight).AlignItems(ui.Center).Children(func() {
					iconButton(c.Key("prev"), iconPrev, 17, white, previous).OnClick(func() { hits[0]++ })
					iconButton(c.Key("play"), iconPlay, 17, white, play).OnClick(func() { hits[1]++ })
					iconButton(c.Key("next"), iconNext, 17, white, next).OnClick(func() { hits[2]++ })
				})
			}, 150, 44, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				panel.SetDirection(ui.RightToLeft)
				panel.Frame()
			}
			panel.Key(0, ui.KeyTab)
			if !panel.Focused(previous) {
				t.Fatal("expected previous first in physical transport order")
			}
			panel.Key(0, ui.KeyTab)
			if !panel.Focused(play) {
				t.Fatal("raster stole focus from Play")
			}
			panel.Key(0, ui.KeySpace)
			if err := panel.Click(play); err != nil {
				t.Fatal(err)
			}
			if err := panel.Click(next); err != nil {
				t.Fatal(err)
			}
			if hits != [3]int{0, 2, 1} {
				t.Fatalf("raster stole keyboard or pointer action: %v", hits)
			}
		})
	}
}
