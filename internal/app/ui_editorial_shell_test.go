package app

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

var editorialFixtureColors = [...]color.RGBA{{157, 63, 51, 255}, {75, 102, 102, 255}, {223, 169, 73, 255}, {42, 55, 113, 255}, {83, 104, 72, 255}, {152, 89, 116, 255}, {176, 136, 77, 255}, {32, 97, 128, 255}, {117, 54, 49, 255}, {57, 86, 98, 255}}

func editorialFixtureArt(i int) *artwork {
	const side = 192
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	base := editorialFixtureColors[i%len(editorialFixtureColors)]
	for y := range side {
		for x := range side {
			dx, dy := x-96, y-96
			tint := base
			if (dx*dx+dy*dy < 42*42 && i%3 == 0) ||
				(dx*dx+dy*dy < 64*64 && (x+y)%23 < 10 && i%3 == 1) ||
				(x > 58 && x < 139 && y > 47 && y < 145 && (x+2*y)%15 < 7 && i%3 == 2) {
				tint = color.RGBA{242, 217, 162, 255}
			} else if (x+y+18*i)%89 < 18 {
				tint = color.RGBA{uint8(int(base.R) * 3 / 4), uint8(int(base.G) * 3 / 4), uint8(int(base.B) * 3 / 4), 255}
			}
			img.SetRGBA(x, y, tint)
		}
	}
	return &artwork{bmp: ui.NewBitmap(img), tint: ui.RGB(base.R, base.G, base.B)}
}

func editorialShellFixture(kind, lang string) *app {
	a := newTestApp()
	a.profile.Nickname = "Mira"
	a.settings = defaultSettings()
	a.settings.Language = lang
	a.settings.GlassIntensity = 0
	a.settings.HideHomeShortcuts = true
	if kind == "Cover Wall" {
		a.homeFacet = coverWallFacet
		names := []string{"Bloom at midnight", "Paper moon", "Measured sky", "A room in light", "Long summer", "Northern lights", "Soft break", "Parallel lines", "Quiet streets", "Harbor weather"}
		if lang == "ar" {
			names = []string{"زهر منتصف الليل", "قمر من ورق", "سماء هادئة", "غرفة في الضوء", "صيف طويل", "أضواء الشمال", "لحظة هادئة", "خطوط متوازية", "شوارع ساكنة", "طقس المرفأ"}
		}
		s := spotify.HomeSection{URI: "spotify:section:fixture-editorial", Title: "Fixture releases", Total: len(names)}
		for i, name := range names {
			id := fmt.Sprintf("spotify:album:fixtureeditorial%d", i)
			uri := fmt.Sprintf("synthetic:wall-%d", i)
			artist := fmt.Sprintf("Studio %02d", i+1)
			if lang == "ar" {
				artist = fmt.Sprintf("استوديو %02d", i+1)
			}
			pl := &spotify.Playlist{ID: id, Name: name, CoverURL: uri, Artists: []spotify.Artist{{Name: artist}}, Note: "2025 · Album"}
			a.playlists[id] = pl
			s.Items = append(s.Items, spotify.HomeItem{List: pl})
			original := editorialFixtureArt(i)
			for _, size := range [...]int{48, 64, 96, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640} {
				a.art.art[regularCoverRequest(uri, size)] = original
			}
		}
		a.homeSections = []spotify.HomeSection{s}
	} else {
		folders, known := folderStackFixtures(a, lang == "ar")
		for i, entry := range folders[0].Playlists {
			pl := known[entry.URI]
			a.playlists[entry.URI] = pl
			a.mine = append(a.mine, *pl)
			// The full library sidebar uses ordinary thumbnails at more than one size.
			bmp := editorialFixtureArt(i + 2)
			for _, size := range [...]int{48, 64, 96, 120, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640} {
				a.art.art[regularCoverRequest(pl.CoverURL, size)] = bmp
			}
		}
		a.route = route{page: pagePlaylistFolders}
		a.folders = playlistFolderView{account: a.profile.UserID, loaded: true, store: playlistFolderStore{Version: 1, Folders: folders, NextID: 4}}
	}
	return a
}

func TestEditorialActualAppShell(t *testing.T) {
	for _, kind := range []string{"Cover Wall", "Playlist folders"} {
		for _, lang := range []string{"en", "ar"} {
			t.Run(kind+"/"+lang, func(t *testing.T) {
				testLanguage(t, lang)
				a := editorialShellFixture(kind, lang)
				v := ui.NewTester(a.view, 1150, 770)
				v.SetDark(true)
				v.SetPreferences(ui.Preferences{ReduceMotion: true})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				v.Advance(240 * time.Millisecond)
				if !v.HasText(l10n.T(kind)) {
					t.Fatal("actual app did not show the requested route")
				}
				surface := "wall"
				if kind == "Playlist folders" {
					surface = "folders"
				}
				saveTestFrame(t, v, "astra-"+surface+"-shell-after-"+lang+".png")
				checkWallCredit := func(height float32) {
					t.Helper()
					if kind != "Cover Wall" {
						return
					}
					credit := "Studio 02"
					if lang == "ar" {
						credit = "استوديو 02"
					}
					b, ok := v.Find(credit)
					if !ok || b.Y+b.H > height-83 {
						t.Fatalf("cover credit hidden below transport: %+v", b)
					}
				}
				checkWallCredit(770)
				if len(a.art.busy) != 0 || a.pl.Current() != nil || a.next != nil {
					t.Fatalf("fixture unexpectedly requested art or playback: %v", a.art.busy)
				}

				if kind == "Playlist folders" {
					if v.HasText(l10n.T("Folder name")) {
						t.Fatal("populated folder page still crowds the art with an open form")
					}
					// Exercise the real material against the full app, not
					// just the isolated headless square fixture.
					a.settings.GlassIntensity = .69
					v.Frame()
					saveTestFrame(t, v, "astra-folders-shell-glass-"+lang+".png")
					a.settings.GlassIntensity = 0
					v.Frame()
				}
				v.SetSize(730, 680)
				v.Frame()
				v.Advance(80 * time.Millisecond)
				saveTestFrame(t, v, "astra-"+surface+"-shell-compact-"+lang+".png")
				checkWallCredit(680)
				if kind == "Playlist folders" {
					click(t, v, l10n.T("Create folder"))
					if !v.Focused(l10n.T("Folder name")) {
						t.Fatal("create did not focus the folder field")
					}
					v.Key(0, ui.KeyEscape)
					v.Frame()
					if !v.Focused(l10n.T("Create folder")) || v.HasText(l10n.T("Folder name")) {
						t.Fatal("cancel did not return focus")
					}
					first := a.folders.store.Folders[0]
					click(t, v, first.Name)
					if !v.HasText(fmt.Sprintf(l10n.T("Playlists: %d"), len(first.Playlists))) {
						t.Fatal("folder details lost the playlist count")
					}
				}
			})
		}
	}
}
