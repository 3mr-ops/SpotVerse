package app

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func appearanceTestPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, v := range []string{"HOME", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(v, dir)
	}
	p, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(dir, p)
	if err != nil || !filepath.IsLocal(rel) {
		t.Fatalf("invalid fixture path: %q", p)
	}
	return p
}
func appearanceTestImage(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "my-selected-poster.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 1800, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 1800; x++ {
			// Original fixture, a stylized sunset. Includes gradients and a mountain silhouette.
			c := color.RGBA{uint8(45 + x/12), uint8(95 + y/4), uint8(155 + y/5), 255}
			if (x-1280)*(x-1280)+(y-82)*(y-82) < 60*60 {
				c = color.RGBA{255, 201, 146, 255}
			}
			if y > 220-((x/8)%100)/2 {
				c = color.RGBA{28, 54, 76, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

// Real artist control and album More menu, native dialog widgets, committed form, persisted appearance & full reset.
// The native picker boundary receives an explicit generated PNG; no account or external image request is needed.
func TestCollectionAppearanceActualUI(t *testing.T) {
	for _, tc := range []struct{ lang, kind, title string }{{"en", "album", "My edition"}, {"ar", "artist", "الفنان المفضل"}, {"en", "artist", "My favorite artist"}, {"ar", "album", "نسختي الخاصة"}} {
		t.Run(tc.kind+"-"+tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			var a *app
			var uri, original string
			var originalArt, originalName func() string
			if tc.kind == "album" {
				var pl *spotify.Playlist
				a, pl = albumMenuFixture()
				uri, original = pl.ID, pl.Name
				originalName = func() string { return pl.Name }
				originalArt = pl.Cover
			} else {
				var pg *spotify.ArtistPage
				a, pg = spotlightTestApp(tc.lang)
				uri, original = pg.ID, pg.Name
				originalName = func() string { return pg.Name }
				originalArt = func() string { return pg.Banner }
			}
			a.settings.path = appearanceTestPath(t)
			a.settings.OnboardingTourCompleted = true
			providerArt := originalArt()
			callbacks := make(chan func(), 128)
			a.art.post = func(f func()) { callbacks <- f }
			before := a.pl.Current()
			selected := appearanceTestImage(t)
			oldPick := requestAppearancePicture
			defer func() { requestAppearancePicture = oldPick }()
			picks := 0
			requestAppearancePicture = func(_ *app, got func([]byte, *ui.Bitmap, error)) {
				picks++
				b, err := normalizeChosenPicture(selected)
				if err != nil {
					t.Fatal(err)
				}
				thumb, _, err := decodeArt(b, 160)
				got(b, thumb, err)
			}
			tt := ui.NewTester(a.view, 1200, 820)
			if tc.lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			ctl := func(name string) {
				t.Helper()
				tt.Frame()
				n, ok := tt.AccessByRole(ui.RoleButton, l10n.T(name))
				if !ok {
					t.Fatalf("button %q not found", name)
				}
				tt.ClickAt(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
				tt.Frame()
			}
			open := func() {
				if tc.kind == "album" {
					chooseAlbumItem(t, tt, l10n.T("Customize appearance"))
				} else {
					ctl("Customize appearance")
				}
				tt.Advance(300 * time.Millisecond)
				tt.Frame()
				if a.appearanceEditor == nil || !a.appearanceEditor.open {
					t.Fatal("not open")
				}
			}
			open()
			tt.Type(tc.title)
			if got := a.appearanceEditor.title; got != tc.title {
				t.Fatalf("keyboard: %q", got)
			}
			ctl("Choose picture")
			if picks != 1 || a.appearanceEditor.thumb == nil {
				t.Fatal("missing staged preview")
			}
			saveTestFrame(t, tt, "appearance-editor-"+tc.kind+"-"+tc.lang+".png")
			ctl("Save [2]")
			if a.appearanceTitle(uri, original) != tc.title {
				t.Fatalf("save failed: %+v", a.appearanceEditor)
			}
			source := a.appearanceArt(uri, providerArt)
			if !strings.HasPrefix(source, appearancePrefix) || originalName() != original || originalArt() != providerArt || a.pl.Current() != before {
				t.Fatal("provider/playback mutated")
			}
			if !tt.HasText(tc.title) {
				t.Fatal("override missing from actual heading")
			}
			// Only a real header request can populate this previously empty custom-image cache.
			ready := false
			deadline := time.Now().Add(4 * time.Second)
			for !ready && time.Now().Before(deadline) {
				tt.Frame()
				select {
				case f := <-callbacks:
					f()
				case <-time.After(5 * time.Millisecond):
				}
				for k, art := range a.art.art {
					if strings.HasPrefix(k, source+"#") && art.bmp != nil && !art.failed {
						ready = true
						break
					}
				}
			}
			if !ready {
				t.Fatal("header did not request/draw imported image")
			}
			tt.Frame()
			saveTestFrame(t, tt, "appearance-page-"+tc.kind+"-"+tc.lang+".png")
			dir := appearanceDir(a.settings.path)
			b, err := appearancePictureBytes(dir, source)
			if err != nil {
				t.Fatal(err)
			}
			cfg, _, _ := image.DecodeConfig(bytes.NewReader(b))
			if cfg.Width != 1400 || cfg.Height <= 0 {
				t.Fatalf("wrong stored pixels %v", cfg)
			}
			if err = os.Remove(selected); err != nil {
				t.Fatal(err)
			}
			b, err = os.ReadFile(filepath.Join(dir, "index.json"))
			if err != nil || bytes.Contains(b, []byte(filepath.Dir(selected))) || bytes.Contains(b, []byte("my-selected-poster")) {
				t.Fatal("picker path leaked into index")
			}
			a.settings.appearances = nil
			a.settings.appearances, err = readAppearanceIndex(dir)
			if err != nil || a.appearanceTitle(uri, original) != tc.title {
				t.Fatalf("reload: %v", err)
			}
			bmp, _, err := loadAppearanceArt(dir, spotify.Sized(source, 200), "")
			if err != nil || bmp == nil {
				t.Fatalf("import did not survive removal of chosen file: %v", err)
			}
			account := a.profile.UserID
			a.profile.UserID = "otherFixture"
			if a.appearanceArt(uri, providerArt) != providerArt || a.appearanceTitle(uri, original) != original {
				t.Fatal("account leak")
			}
			a.profile.UserID = account
			open()
			ctl("Reset to original")
			ctl("Cancel")
			if a.appearanceTitle(uri, original) != tc.title {
				t.Fatal("cancel persisted")
			}
			open()
			ctl("Reset to original")
			ctl("Save [2]")
			if a.appearanceArt(uri, providerArt) != providerArt || a.appearanceTitle(uri, original) != original {
				t.Fatal("reset failed")
			}
			if _, err = appearancePictureBytes(dir, source); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("stale image: %v", err)
			}
			index, err := readAppearanceIndex(dir)
			if err != nil || len(index) != 0 {
				t.Fatal("reset not saved")
			}
			if _, err = os.Stat(a.settings.path); !os.IsNotExist(err) {
				t.Fatal("unrelated settings were overwritten")
			}
		})
	}
}
func TestCollectionAppearanceSafeguards(t *testing.T) {
	for _, s := range []string{"spotify:playlist:record", "spotify:album:../../bad", "file:///tmp/x", "spotify:artist:", "spotify:artist:x?y"} {
		if validAppearanceURI(s) {
			t.Fatalf("invalid uri %q", s)
		}
	}
	for _, s := range []string{"\u202elist", strings.Repeat("x", 121), "a\nb"} {
		if validAppearanceTitle(s) {
			t.Fatalf("invalid title %q", s)
		}
	}
	for _, p := range []string{"../outside.png", "https://example.test/a.jpg", `\\server\share\pic.jpg`} {
		if _, err := normalizeChosenPicture(p); err == nil {
			t.Fatalf("invalid picker data %q", p)
		}
	}
	if _, err := normalizeAppearancePicture(strings.NewReader("not an image")); err == nil {
		t.Fatal("accepted invalid image")
	}
	var large bytes.Buffer
	_ = png.Encode(&large, image.NewRGBA(image.Rect(0, 0, 8193, 1)))
	if _, err := normalizeAppearancePicture(&large); err == nil {
		t.Fatal("oversized dimension")
	}
	dir := t.TempDir()
	if _, err := appearancePictureBytes(dir, appearancePrefix+"../../bad"); err == nil {
		t.Fatal("traversal")
	}
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readAppearanceIndex(dir); err == nil {
		t.Fatal("corrupt index silently reset")
	}
}

// Cache red and blue fixture bitmaps under the two identifiers; inspect the actual card pixels,
// not only the values returned by the override helper. Repeat after restoring the original.
func TestCollectionAppearanceCardsRestore(t *testing.T) {
	for _, kind := range []string{"album", "artist"} {
		t.Run(kind, func(t *testing.T) {
			a := newTestApp()
			a.settings.path = appearanceTestPath(t)
			uri := "spotify:" + kind + ":testCard"
			canonical := spotify.Playlist{ID: uri, Name: "Provider title", CoverURL: "fixture://original"}
			artist := spotify.ArtistCard{ID: uri, Name: canonical.Name, Avatar: canonical.CoverURL}
			seed := func(source string, col color.RGBA) {
				img := image.NewRGBA(image.Rect(0, 0, 8, 8))
				for i := 0; i < len(img.Pix); i += 4 {
					img.Pix[i] = col.R
					img.Pix[i+1] = col.G
					img.Pix[i+2] = col.B
					img.Pix[i+3] = 255
				}
				art := &artwork{bmp: ui.NewBitmap(img)}
				for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640} {
					a.art.art[spotify.Sized(source, px)] = art
				}
			}
			red, blue := color.RGBA{238, 60, 54, 255}, color.RGBA{49, 114, 240, 255}
			seed(canonical.CoverURL, red)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(220).Children(func() {
					if kind == "album" {
						a.playlistCard(c, &canonical)
					} else {
						a.artistCard(c, &artist)
					}
				})
			}, 245, 340)
			check := func(title string, col color.RGBA) {
				t.Helper()
				tt.Frame()
				tt.Advance(300 * time.Millisecond)
				tt.Frame()
				if !tt.HasText(title) {
					t.Fatalf("missing card title %q, got %v", title, tt.Texts())
				}
				got := color.RGBAModel.Convert(tt.Image().At(106, 66)).(color.RGBA)
				if got != col {
					t.Fatalf("card picture at center: got %v want %v", got, col)
				}
			}
			check(canonical.Name, red)
			key := appearanceKey(a.profile.UserID, uri)
			b, err := normalizeChosenPicture(appearanceTestImage(t))
			if err != nil {
				t.Fatal(err)
			}
			if err = a.saveAppearance(key, collectionAppearance{Title: "My title"}, b); err != nil {
				t.Fatal(err)
			}
			seed(a.appearanceArt(uri, canonical.CoverURL), blue)
			check("My title", blue)
			if err = a.saveAppearance(key, collectionAppearance{}, nil); err != nil {
				t.Fatal(err)
			}
			check("Provider title", red)
			if canonical.Name != "Provider title" || artist.Name != "Provider title" || canonical.CoverURL != "fixture://original" || artist.Avatar != "fixture://original" {
				t.Fatal("provider models changed")
			}
		})
	}
}
