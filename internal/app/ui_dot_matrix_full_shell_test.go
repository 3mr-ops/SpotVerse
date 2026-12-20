package app

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func matrixProofImage(v *ui.Tester) *image.Gray {
	img := v.Image()
	gray := image.NewGray(img.Bounds())
	draw.Draw(gray, gray.Bounds(), img, img.Bounds().Min, draw.Src)
	return gray
}

func saveMatrixGrayProof(t *testing.T, name string, standard, matrix *image.Gray) {
	t.Helper()
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		return
	}
	const gutter = 6
	size := standard.Bounds().Size()
	out := image.NewGray(image.Rect(0, 0, size.X*2+gutter, size.Y))
	draw.Draw(out, image.Rectangle{Max: size}, standard, standard.Bounds().Min, draw.Src)
	draw.Draw(out, image.Rect(size.X+gutter, 0, size.X*2+gutter, size.Y), matrix, matrix.Bounds().Min, draw.Src)
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, out)
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func seedMatrixProofCover(a *app, artworkURL string, style int) {
	cover := &artwork{bmp: folderStackSyntheticBitmap(style)}
	for px := 1; px <= 640; px++ {
		a.art.art[regularCoverRequest(artworkURL, px)] = cover
	}
}

func matrixProofShelves(a *app, rtl bool) []spotify.HomeSection {
	title := "After hours"
	names := [...]string{"Quiet signals", "Night roads", "Soft voltage", "Late arrivals", "First light"}
	if rtl {
		title = "بعد منتصف الليل"
		names = [...]string{"إشارات هادئة", "طرق ليلية", "ضوء ناعم", "وصول متأخر", "أول ضوء"}
	}
	out := []spotify.HomeSection{{URI: "spotify:section:matrix-fixture", Title: title, Total: len(names)}}
	for i, name := range names {
		url := "fixture:matrix-shelf-" + string(rune('a'+i))
		seedMatrixProofCover(a, url, i%3)
		list := &spotify.Playlist{ID: "spotify:playlist:MatrixShelf" + string(rune('a'+i)), Name: name, CoverURL: url}
		out[0].Items = append(out[0].Items, spotify.HomeItem{List: list})
	}
	return out
}

func TestDotMatrixFullShellGrayscale(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			fakePlaylistFolderPaths(t)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.settings.HideHomeShortcuts = true
			rtl := lang == "ar"
			a.homeSections = matrixProofShelves(a, rtl)
			const wide, compact, height = 1240, 680, 850
			v := ui.NewTesterWith(a.view, wide, height, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true},
			})
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetTitleBar(ui.TitleBar{Right: 132})

			const artworkURL = "fixture:matrix-library-art"
			const uri = "spotify:playlist:MatrixFixture"
			playlist, song := "Night-shift records", "Orbiting slowly"
			if rtl {
				playlist, song = "تسجيلات المساء", "في مدار هادئ"
			}
			seedMatrixProofCover(a, artworkURL, 2)
			a.setCachedPlaylist(uri, &spotify.Playlist{ID: uri, Name: playlist, CoverURL: artworkURL,
				Tracks: []spotify.Track{{ID: "fixture-track", Name: song, Duration: 173000}}})
			for _, surface := range []struct {
				name string
				r    route
			}{
				{"home", route{page: pageHome}},
				{"library", route{page: pagePlaylist, playlist: uri}},
				{"settings", route{page: pageSettings}},
			} {
				a.route, a.pageScroll, a.trackList = surface.r, ui.ScrollState{}, ui.ListState{}
				v.SetSize(wide, height)
				a.settings.AppTheme = ""
				v.Frame()
				v.Advance(300 * time.Millisecond)
				standard := matrixProofImage(v)
				a.settings.AppTheme = dotMatrixTheme
				v.Frame()
				v.Advance(300 * time.Millisecond)
				audit := func(narrow bool) {
					t.Helper()
					switch surface.name {
					case "home":
						windowWidth := float32(wide)
						if narrow {
							windowWidth = compact
						}
						names := []string{"Search", "Playlist folders", "Listening Console", "Now Playing"}
						commands := make(map[string]ui.Rect, len(names))
						for _, name := range names {
							for _, it := range v.AccessAll() {
								mainArea := it.Bounds.X >= a.sidebarSize()
								if rtl {
									mainArea = it.Bounds.X+it.Bounds.W <= windowWidth-a.sidebarSize()
								}
								if it.Role == ui.RoleButton && it.Name == l10n.T(name) && it.Bounds.Y >= 85 && mainArea {
									commands[name] = it.Bounds
									if name == "Now Playing" && !it.Disabled {
										t.Fatal("idle Home offered a fake Now Playing source")
									}
								}
							}
							if commands[name].W <= 0 {
								t.Fatalf("lost real Home command %s (%+v)", name, commands[name])
							}
						}
						if narrow && commands["Now Playing"].Y <= commands["Search"].Y {
							t.Fatal("commands did not wrap in a compact shell")
						}
						if home, ok := v.AccessByRole(ui.RoleButton, l10n.T("Made for you")); !ok || home.Current != ui.CurrentPage {
							t.Fatal("selected rail destination is not identifiable without its color")
						}
					case "library":
						art, ok := v.AccessByRole(ui.RoleButton, l10n.T("Enlarge cover art"))
						if !ok || art.Bounds.W <= 0 || !v.HasText(playlist) || !v.HasText(song) {
							t.Fatal("matrix catalog lost actual artwork, title or tracks")
						}
						transport, ok := v.Find(l10n.T("Play"))
						if !ok || transport.Y < art.Bounds.Y+art.Bounds.H {
							t.Fatalf("device control row did not clear the artwork: art=%+v play=%+v", art.Bounds, transport)
						}
					case "settings":
						appearance, ok := v.AccessByRole(ui.RoleTab, l10n.T("Appearance"))
						lyrics, lyricOK := v.AccessByRole(ui.RoleTab, l10n.T("Lyrics"))
						search, searchOK := v.Find(l10n.T("Search settings"))
						if !ok || !lyricOK || !searchOK || !appearance.Selected ||
							appearance.Bounds.W <= 0 || lyrics.Bounds.W <= 0 ||
							appearance.Bounds.Y <= search.Y || !v.HasText(l10n.T("Theme colors")) {
							t.Fatalf("Matrix Settings lost valid, reachable tab or content: %+v %+v", appearance, lyrics)
						}
					}
				}
				audit(false)
				saveMatrixGrayProof(t, "dot-matrix-grayscale-"+surface.name+"-"+lang+".png", standard, matrixProofImage(v))
				v.SetSize(compact, height)
				v.Frame()
				audit(true)
				saveTestFrame(t, v, "dot-matrix-compact-"+surface.name+"-"+lang+".png")
				v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
				v.Frame()
				audit(true)
				saveTestFrame(t, v, "dot-matrix-high-contrast-"+surface.name+"-"+lang+".png")
				v.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			a.route, a.pageScroll = route{page: pageHome}, ui.ScrollState{}
			for _, reduced := range []bool{true, false} {
				v.SetPreferences(ui.Preferences{ReduceMotion: reduced})
				v.Frame()
				v.Advance(400 * time.Millisecond)
				if got := framesAt(a, v, 2*time.Second); got > 3 {
					t.Fatalf("static rail/texture requested %d frames while idle (reduce motion: %t)", got, reduced)
				}
			}
		})
	}
}
