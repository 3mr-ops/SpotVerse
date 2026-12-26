package app

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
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

func wordmarkFixture(t *testing.T, light bool) string {
	t.Helper()
	// Transparent margin, 3:1 canvas. Original fictitious geometric monogram.
	img := image.NewNRGBA(image.Rect(0, 0, 900, 300))
	ink := color.NRGBA{19, 23, 27, 255}
	if light {
		ink = color.NRGBA{247, 244, 237, 255}
	}
	for y := 42; y < 258; y++ {
		for x := 70; x < 830; x++ {
			// Interlocked angular V shapes, with a transparent cutout.
			dx := (x - 70) % 253
			if (dx > 20 && dx < 60 && y < 210) || (dx > 65 && dx < 145 && y > 95 && y < 218) || (dx > 145 && dx < 205 && y < 258) {
				img.SetNRGBA(x, y, ink)
			}
		}
	}
	p := filepath.Join(t.TempDir(), "selected-title.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestCollectionWordmarkUI(t *testing.T) {
	for _, tc := range []struct {
		kind, lang, theme string
		w, h              int
		light             bool
	}{
		{"artist", "en", "midnight", 1280, 950, true}, {"artist", "ar", "midnight", 820, 800, false},
		{"album", "en", "", 1280, 950, true}, {"album", "ar", "midnight", 970, 830, false},
	} {
		t.Run(tc.kind+"-"+tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			var a *app
			var uri, original, originalArt string
			var artist *spotify.ArtistPage
			var album *spotify.Playlist
			if tc.kind == "album" {
				a, album = albumMenuFixture()
				uri, original, originalArt = album.ID, album.Name, album.CoverURL
			} else {
				a, artist = spotlightTestApp(tc.lang)
				uri, original, originalArt = artist.ID, artist.Name, artist.Banner
			}
			a.settings.path = appearanceTestPath(t)
			a.settings.OnboardingTourCompleted = true
			a.settings.AppTheme = tc.theme
			if tc.light && tc.kind == "album" {
				a.settings.Appearance = "light"
			}
			callbacks := make(chan func(), 128)
			a.art.post = func(f func()) { callbacks <- f }
			key := appearanceKey(a.profile.UserID, uri)
			backdrop, err := normalizeChosenPicture(appearanceTestImage(t))
			if err != nil {
				t.Fatal(err)
			}
			title := "My custom album"
			if tc.lang == "ar" {
				title = "عنواني الخاص"
			}
			if err = a.saveAppearance(key, collectionAppearance{Title: title}, backdrop); err != nil {
				t.Fatal(err)
			}
			old := a.appearanceFor(uri)
			selected := wordmarkFixture(t, tc.light)
			picks := 0
			originalPick := requestAppearanceWordmark
			defer func() { requestAppearanceWordmark = originalPick }()
			requestAppearanceWordmark = func(_ *app, got func([]byte, *ui.Bitmap, error)) {
				picks++
				b, err := normalizeChosenWordmark(selected)
				if err != nil {
					t.Fatal(err)
				}
				thumb, _, err := decodeArt(b, 400)
				got(b, thumb, err)
			}
			tt := ui.NewTester(a.view, tc.w, tc.h)
			if tc.lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			ctl := func(label string) {
				t.Helper()
				tt.Frame()
				n, ok := tt.AccessByRole(ui.RoleButton, l10n.T(label))
				if !ok {
					t.Fatalf("missing button %s; %v", label, tt.Texts())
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
			ctl("Choose title image (PNG)")
			if picks != 1 || a.appearanceEditor.wordmarkThumb == nil {
				t.Fatal("not staged by button")
			}
			saveTestFrame(t, tt, "wordmark-editor-"+tc.kind+"-"+tc.lang+".png")
			before := a.pl.Current()
			ctl("Save [2]")
			entry := a.appearanceFor(uri)
			if entry.Wordmark == "" || entry.Picture != old.Picture || entry.Title != old.Title {
				t.Fatalf("saved %+v", entry)
			}
			// Source file may move; only the private PNG copy is used.
			if err = os.Remove(selected); err != nil {
				t.Fatal(err)
			}
			a.settings.appearances, err = readAppearanceIndex(appearanceDir(a.settings.path))
			if err != nil || a.appearanceFor(uri) != entry {
				t.Fatal("not reloaded")
			}
			src := appearanceWordmarkPrefix + entry.Wordmark
			dir := appearanceDir(a.settings.path)
			raw, err := appearancePictureBytes(dir, src)
			if err != nil {
				t.Fatal(err)
			}
			pngImg, err := png.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			if pngImg.Bounds().Dx() != 900 || pngImg.Bounds().Dy() != 300 {
				t.Fatal("aspect altered")
			}
			_, _, _, alpha := pngImg.At(0, 0).RGBA()
			if alpha != 0 {
				t.Fatal("PNG alpha discarded")
			}
			_, _, _, alpha = pngImg.At(105, 100).RGBA()
			if alpha != 65535 {
				t.Fatal("PNG ink lost")
			}
			ready := false
			deadline := time.Now().Add(5 * time.Second)
			for !ready && time.Now().Before(deadline) {
				tt.Frame()
				select {
				case f := <-callbacks:
					f()
				case <-time.After(5 * time.Millisecond):
				}
				for k, art := range a.art.art {
					if strings.HasPrefix(k, src+"#") && art.bmp != nil && !art.failed {
						ready = true
					}
				}
			}
			if !ready {
				t.Fatal("real heading did not load PNG")
			}
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			heading, ok := tt.AccessByRole(ui.RoleHeading, title)
			if !ok {
				t.Fatalf("wordmark lost accessible title %q", title)
			}
			b := heading.Bounds
			if b.H < 15 || b.W < 30 || b.X < 0 || b.Y < 0 || b.X+b.W > float32(tc.w)+1 || b.Y+b.H > float32(tc.h) {
				t.Fatalf("wordmark invalid bounds: %+v", b)
			}
			// The main graphic is painted in its three-to-one ratio. A low contrast
			// graphic may have a six-pixel neutral plate; that plate is not a stretch.
			ratios := []float32{b.W / b.H, (b.W - 12) / (b.H - 12)}
			if !(ratios[0] > 2.95 && ratios[0] < 3.05 || ratios[1] > 2.95 && ratios[1] < 3.05) {
				t.Fatalf("wordmark stretched: %+v", b)
			}
			// Inspect the rendered PNG pixels through the real page, not just
			// the stored image. Sample away from every antialiased edge.
			pad := float32(0)
			if ratios[0] < 2.95 || ratios[0] > 3.05 {
				pad = 6
			}
			ink := color.NRGBA{19, 23, 27, 255}
			if tc.light {
				ink = color.NRGBA{247, 244, 237, 255}
			}
			frame := tt.Image()
			px := func(x, y float32) color.NRGBA {
				return color.NRGBAModel.Convert(frame.At(int(b.X+pad+x*(b.W-2*pad)), int(b.Y+pad+y*(b.H-2*pad)))).(color.NRGBA)
			}
			near := func(v, w uint8) bool { return int(v)-int(w) < 9 && int(w)-int(v) < 9 }
			sampled := px(105.0/900, 100.0/300)
			if !near(sampled.R, ink.R) || !near(sampled.G, ink.G) || !near(sampled.B, ink.B) {
				t.Fatalf("actual wordmark ink: %v want %v", sampled, ink)
			}
			clear := px(.025, .025)
			if near(clear.R, ink.R) && near(clear.G, ink.G) && near(clear.B, ink.B) {
				t.Fatalf("PNG margin no longer transparent: %v", clear)
			}
			saveTestFrame(t, tt, "wordmark-heading-"+tc.kind+"-"+tc.lang+".png")
			if tc.kind == "album" {
				if album.Name != original || album.CoverURL != originalArt {
					t.Fatal("album metadata changed")
				}
			} else if artist.Name != original || artist.Banner != originalArt {
				t.Fatal("artist metadata changed")
			}
			if before != a.pl.Current() {
				t.Fatal("playback changed")
			}
			open()
			ctl("Use text title")
			ctl("Cancel")
			if a.appearanceFor(uri).Wordmark != entry.Wordmark {
				t.Fatal("discarded on cancel")
			}
			open()
			ctl("Use text title")
			ctl("Save [2]")
			if got := a.appearanceFor(uri); got.Wordmark != "" || got.Title != old.Title || got.Picture != old.Picture {
				t.Fatalf("wordmark reset altered other fields %+v", got)
			}
			tt.Frame()
			if !tt.HasText(title) {
				t.Fatal("text did not return after reset")
			}
			if _, err = appearancePictureBytes(dir, src); !os.IsNotExist(err) {
				t.Fatalf("reset kept PNG: %v", err)
			}
		})
	}
}
func TestCollectionWordmarkLegacySafety(t *testing.T) {
	a := newTestApp()
	a.settings.path = appearanceTestPath(t)
	uri := "spotify:artist:Legacy"
	key := appearanceKey(a.profile.UserID, uri)
	dir := appearanceDir(a.settings.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	// An existing title/picture-only v1 document remains readable.
	raw, _ := json.Marshal(map[string]any{key: map[string]string{"title": "Local legacy title"}})
	if err := os.WriteFile(filepath.Join(dir, "index.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	var err error
	if a.settings.appearances, err = readAppearanceIndex(dir); err != nil || a.appearanceFor(uri).Title != "Local legacy title" {
		t.Fatal("legacy index unreadable")
	}
	var b bytes.Buffer
	_ = jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 20, 20)), nil)
	if _, err = normalizeAppearanceImage(&b, true); err == nil {
		t.Fatal("JPEG accepted for title image")
	}
	b.Reset()
	_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 20, 20)))
	if _, err = normalizeAppearanceImage(&b, true); err == nil {
		t.Fatal("blank title accepted")
	}
	if _, err = appearancePictureBytes(dir, appearanceWordmarkPrefix+"../../error"); err == nil {
		t.Fatal("traversal accepted")
	}
	raw, _ = normalizeChosenWordmark(wordmarkFixture(t, true))
	old := a.appearanceFor(uri)
	if err = a.saveAppearanceImages(key, old, nil, raw); err != nil {
		t.Fatal(err)
	}
	entry := a.appearanceFor(uri)
	if entry.Wordmark == "" || entry.Title != old.Title {
		t.Fatal("legacy label replaced")
	}
	a.profile.UserID = "otherFixture"
	if a.appearanceFor(uri).Wordmark != "" {
		t.Fatal("cross-account leak")
	}
	a.profile.UserID = "listener"
	if err = a.saveAppearanceImages(key, collectionAppearance{}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = appearancePictureBytes(dir, appearanceWordmarkPrefix+entry.Wordmark); !os.IsNotExist(err) {
		t.Fatal("full reset left PNG")
	}
}

func TestCollectionWordmarkMissingFileFallback(t *testing.T) {
	a, pg := spotlightTestApp("en")
	a.settings.path = appearanceTestPath(t)
	a.settings.OnboardingTourCompleted = true
	key := appearanceKey(a.profile.UserID, pg.ID)
	raw, err := normalizeChosenWordmark(wordmarkFixture(t, true))
	if err != nil {
		t.Fatal(err)
	}
	title := "Retained local label"
	if err = a.saveAppearanceImages(key, collectionAppearance{Title: title}, nil, raw); err != nil {
		t.Fatal(err)
	}
	src := appearanceWordmarkPrefix + a.appearanceFor(pg.ID).Wordmark
	if err = os.Remove(filepath.Join(appearanceDir(a.settings.path), a.appearanceFor(pg.ID).Wordmark+".wordmark.png")); err != nil {
		t.Fatal(err)
	}
	callbacks := make(chan func(), 128)
	a.art.post = func(f func()) { callbacks <- f }
	tt := ui.NewTester(a.view, 1080, 860)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	deadline := time.Now().Add(4 * time.Second)
	for !a.art.badAppearances[src] && time.Now().Before(deadline) {
		tt.Frame()
		select {
		case f := <-callbacks:
			f()
		case <-time.After(5 * time.Millisecond):
		}
	}
	tt.Frame()
	if !a.art.badAppearances[src] || !tt.HasText(title) {
		t.Fatal("missing logo did not fall back to text")
	}
}

// Exercise the title replacement within the actual specialized page layouts,
// not just the general title helper.
func TestCollectionWordmarkThemedHeaders(t *testing.T) {
	raw, err := normalizeChosenWordmark(wordmarkFixture(t, true))
	if err != nil {
		t.Fatal(err)
	}
	for i, theme := range []string{carbonThemeID, pixelAppThemeID, y2kThemeID, studioPaperTheme} {
		for _, kind := range []string{"album", "artist"} {
			t.Run(theme+"/"+kind, func(t *testing.T) {
				lang := "en"
				if i%2 == 1 {
					lang = "ar"
				}
				testLanguage(t, lang)
				var a *app
				var uri string
				if kind == "album" {
					var pl *spotify.Playlist
					a, pl = albumMenuFixture()
					uri = pl.ID
				} else {
					var pg *spotify.ArtistPage
					a, pg = spotlightTestApp(lang)
					uri = pg.ID
				}
				a.settings.path = appearanceTestPath(t)
				a.settings.OnboardingTourCompleted = true
				a.settings.AppTheme = theme
				const label = "Custom record logo"
				if err := a.saveAppearanceImages(appearanceKey(a.profile.UserID, uri), collectionAppearance{Title: label}, nil, raw); err != nil {
					t.Fatal(err)
				}
				src := appearanceWordmarkPrefix + a.appearanceFor(uri).Wordmark
				// Decode the persisted PNG using the normal loader then seed its real
				// distinct cache keys, so a themed-layout regression is independent of
				// worker scheduling and unrelated provider image requests.
				bmp, img, err := loadAppearanceArt(appearanceDir(a.settings.path), spotify.Sized(src, 640), "")
				if err != nil {
					t.Fatal(err)
				}
				ink, ok := wordmarkColor(img)
				if !ok {
					t.Fatal("empty fixture")
				}
				art := &artwork{bmp: bmp, wordmarkInk: ink}
				for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640} {
					a.art.art[regularCoverRequest(src, px)] = art
				}
				tt := ui.NewTester(a.view, 1210, 870)
				if lang == "ar" {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
				tt.Frame()
				tt.Advance(100 * time.Millisecond)
				tt.Frame()
				h, ok := tt.AccessByRole(ui.RoleHeading, label)
				if !ok || h.Bounds.W < 40 || h.Bounds.H < 20 || h.Bounds.X < 0 || h.Bounds.Y < 0 || h.Bounds.X+h.Bounds.W > 1211 || h.Bounds.Y+h.Bounds.H > 870 {
					t.Fatalf("invalid themed heading: %+v", h.Bounds)
				}
				// HasText also includes the accessible Label, so inspect real
				// pixels instead, on the mandatory high-contrast backing.
				b := h.Bounds
				ratio := (b.W - 12) / (b.H - 12)
				if ratio < 2.95 || ratio > 3.05 {
					t.Fatalf("theme distorted logo: %+v", b)
				}
				shot := tt.Image()
				pix := color.NRGBAModel.Convert(shot.At(int(b.X+6+(b.W-12)*105/900), int(b.Y+6+(b.H-12)*100/300))).(color.NRGBA)
				if pix.R < 235 || pix.G < 235 || pix.B < 225 {
					t.Fatalf("actual themed logo ink missing: %v", pix)
				}
			})
		}
	}
}
