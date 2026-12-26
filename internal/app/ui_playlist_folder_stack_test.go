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

func folderStackSyntheticBitmap(layer int) *ui.Bitmap {
	im := image.NewRGBA(image.Rect(0, 0, 192, 192))
	colors := [...]color.RGBA{{233, 140, 31, 255}, {144, 241, 26, 255}, {66, 65, 194, 255}}
	for y := range 192 {
		for x := range 192 {
			px := colors[layer]
			switch {
			case y < 3 || x < 3 || x > 188 || y > 188:
				px = color.RGBA{px.R / 2, px.G / 2, px.B / 2, 255}
			case layer == 0 && y > 111 && y < 117 && x > 41 && x < 152,
				layer == 0 && y > 101 && y < 107 && x > 61 && x < 132,
				layer == 0 && y > 121 && y < 127 && x > 68 && x < 126:
				px = color.RGBA{255, 246, 225, 255}
			case layer == 1 && x+y > 163 && x+y < 190:
				px = color.RGBA{39, 87, 32, 255}
			case layer == 2 && x-y > 0 && x-y < 17:
				px = color.RGBA{165, 123, 246, 255}
			}
			im.SetRGBA(x, y, px)
		}
	}
	return ui.NewBitmap(im)
}

func folderStackFixtures(a *app, rtl bool) ([]playlistFolder, map[string]*spotify.Playlist) {
	known := map[string]*spotify.Playlist{}
	items := make([]folderEntry, 3)
	for i, key := range []string{"front", "left", "right"} {
		uri := "spotify:playlist:" + key
		source := "folder-fixture:" + key
		known[uri] = &spotify.Playlist{ID: uri, CoverURL: source, Name: key}
		items[i] = folderEntry{URI: uri, Name: key}
		a.art.art[regularCoverRequest(source, 192)] = &artwork{bmp: folderStackSyntheticBitmap(i)}
	}
	withLayers := "Sets"
	one := "One playlist"
	empty := "Empty folder"
	if rtl {
		withLayers = "تشكيلات"
		one = "قائمة واحدة"
		empty = "مجلّد فارغ"
	}
	return []playlistFolder{
		{ID: 1, Name: withLayers, Playlists: items}, {ID: 2, Name: one, Playlists: items[:1]}, {ID: 3, Name: empty},
	}, known
}

// Check cached image placement and mirrored screen-reader labels using
// generated fixtures only. The same fixture was used for the baseline render.
func TestFolderStackVisualComparison(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			rtl := lang == "ar"
			folders, known := folderStackFixtures(a, rtl)
			view := ui.NewTester(func(c *ui.Context) {
				theme := *c.Theme()
				theme.Font = appFont()
				c.SetTheme(&theme)
				a.pal = paletteFor(c.Theme())
				c.Root().Background(ui.Hex("#0e1014")).TextColor(ui.Hex("#e9e9eb"))
				ui.Grid(c).FillWidth().Columns(3).Gap(16).Padding(18).Children(func() {
					for _, f := range folders {
						a.playlistFolderCard(c.Key(f.ID), f, known)
					}
				})
			}, 860, 468)
			view.SetDark(true)
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			if rtl {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			saveTestFrame(t, view, "astra-folders-after-"+lang+".png")

			if _, ok := view.Find(folders[0].Name); !ok {
				t.Fatal("missing named folder")
			}
			b, ok := view.AccessByRole(ui.RoleButton, folders[0].Name)
			if !ok || b.Description != fmt.Sprintf(l10n.T("Playlists: %d"), 3) {
				t.Fatalf("folder title/count not exposed to assistive technology: %+v", b)
			}
			if view.HasText(b.Description) {
				t.Fatal("accessibility count rendered as visible chrome")
			}
			if b.Bounds.W < 220 || b.Bounds.H < b.Bounds.W+19 || b.Bounds.H > b.Bounds.W+44 {
				t.Fatalf("art square and external caption failed: %+v", b.Bounds)
			}
			img := view.Image()
			px := func(x, y float32) (uint32, uint32, uint32) {
				if rtl {
					x = 1 - x
				}
				box := b.Bounds
				r, g, bb, _ := img.At(int(box.X+x*box.W), int(box.Y+y*box.W)).RGBA()
				return r, g, bb
			}
			r, g, bb := px(.50, .45)
			if r < 44000 || g < 17000 || g > 46000 || bb > 15000 {
				t.Fatalf("front cover was clipped or covered: %d,%d,%d", r, g, bb)
			}
			r, g, bb = px(.16, .47)
			if g < 43000 || bb > 19000 {
				t.Fatalf("leading rear sleeve is missing: %d,%d,%d", r, g, bb)
			}
			r, g, bb = px(.83, .45)
			if bb < 30000 || r > 37000 {
				t.Fatalf("trailing rear sleeve is missing: %d,%d,%d", r, g, bb)
			}
			view.Advance(300 * time.Millisecond)
			if len(a.art.busy) != 0 || view.FramePending() {
				t.Fatal("gallery queued artwork or idle frames")
			}
			// A cache miss is just the empty tile. If the main app loads
			// that asset elsewhere, the existing bitmap appears on next paint.
			missing := known[folders[0].Playlists[0].URI].CoverURL
			cached := a.art.art[regularCoverRequest(missing, 192)]
			delete(a.art.art, regularCoverRequest(missing, 192))
			if _, n := a.folderGalleryImages(folders[1], known); n != 0 {
				t.Fatal("missing art was invented")
			}
			a.art.art[regularCoverRequest(missing, 192)] = cached
			if _, n := a.folderGalleryImages(folders[1], known); n != 1 {
				t.Fatal("single cached cover not restored")
			}
			if _, n := a.folderGalleryImages(folders[2], known); n != 0 {
				t.Fatal("empty folder acquired a decorative cover")
			}
			if a.pl.Current() != nil {
				t.Fatal("gallery changed playback")
			}
		})
	}
}
func TestFolderGalleryResponsiveWindow(t *testing.T) {
	a := newTestApp()
	folders, known := folderStackFixtures(a, false)
	view := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		ui.Column(c).Fill().Padding(10).
			Children(func() { a.playlistFolderGallery(c, folders, known) })
	}, 1180, 720)
	view.SetDark(true)
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	view.Frame()
	one, ok := view.Find(folders[0].Name)
	two, next := view.Find(folders[1].Name)
	if !ok || !next || one.Y != two.Y || one.X >= two.X {
		t.Fatalf("wide gallery did not use a row: %+v %+v", one, two)
	}
	for _, lang := range []string{"en", "ar"} {
		rtl := lang == "ar"
		if rtl {
			view.SetDirection(ui.RightToLeft)
		}
		view.SetSize(610, 720)
		view.Frame()
		a1, ok := view.Find(folders[0].Name)
		a2, nok := view.Find(folders[1].Name)
		if !ok || !nok || a2.Y <= a1.Y || a1.X < 0 || a1.X+a1.W > 610 || a1.W < 160 {
			t.Fatalf("compact gallery clipped (%s): %+v %+v", lang, a1, a2)
		}
		saveTestFrame(t, view, "astra-folders-compact-"+lang+".png")
	}
}

// The resting hit region stays put while the art springs out of the flap.
func TestFolderStackHoverRaisesExposedArtwork(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	f := playlistFolder{ID: 1, Name: "Hover folder", Playlists: []folderEntry{{URI: "spotify:playlist:hover-fixture"}}}
	pl := &spotify.Playlist{ID: f.Playlists[0].URI, CoverURL: "https://i.scdn.co/image/ab67616d00001e02000000000000000000000055"}
	a.art.art[regularCoverRequest(pl.CoverURL, 120)] = &artwork{bmp: folderStackSyntheticBitmap(0), used: a.art.now()}
	r := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(220).Children(func() {
			a.folderCard(c, f, map[string]*spotify.Playlist{pl.ID: pl}, func() {})
		})
	}, 360, 280)
	r.Frame()
	before := r.Image().At(110, 31)
	r.Move(110, 71)
	r.Frame()
	r.Advance(400 * time.Millisecond)
	r.Frame()
	lifted := r.Image().At(110, 31)
	if lifted == before {
		t.Fatal("hover did not lift the front cover out of the flap")
	}
	r.Move(305, 230)
	r.Frame()
	r.Advance(250 * time.Millisecond)
	r.Frame()
	if r.Image().At(110, 31) != before {
		t.Fatal("covers did not settle back into the flap")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Move(110, 71)
	r.Frame()
	r.Advance(400 * time.Millisecond)
	r.Frame()
	if r.Image().At(110, 31) != before {
		t.Fatal("reduced motion still moved the album artwork")
	}
}

func TestFolderStackBackingFollowsTheme(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	folders, known := folderStackFixtures(a, false)
	id := carbonThemeID
	v := ui.NewTester(func(c *ui.Context) {
		a.settings.AppTheme = id
		a.pal = a.themePalette(id, true)
		c.Root().Background(a.pal.bg)
		ui.Column(c).Width(220).Children(func() {
			a.folderCard(c.Key("folder"), folders[0], known, func() {})
		})
	}, 360, 275)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	in := func(x, y int) color.RGBA { return v.Image().RGBAAt(x, y) }
	carbonBed, sharp := in(110, 22), in(110, 95)
	for _, theme := range []string{y2kThemeID, chromeThemeID, ""} {
		id = theme
		v.Frame()
		pixel := in(110, 22)
		if pixel == carbonBed || in(110, 95) != sharp {
			t.Fatalf("theme %q did not recolor only the backing: bed %v (Carbon %v), cover %v (expected %v)", theme, pixel, carbonBed, in(110, 95), sharp)
		}
		if theme == y2kThemeID {
			if pixel.R < 150 || pixel.G < 150 || pixel.B < 150 {
				t.Fatalf("Y2K backing remains dark: %v", pixel)
			}
			saveTestFrame(t, v, "folder-backing-y2k.png")
		}
	}
}
