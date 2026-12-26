package app

import (
	"bytes"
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

func pngReliabilityFixture(t *testing.T, name string, w, h int, r image.Rectangle, ink color.NRGBA) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetNRGBA(x, y, ink)
		}
	}
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestWordmarkPNGValidInputs(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h int
		r    image.Rectangle
		a    uint8
	}{
		{"WIDE.PNG", 600, 4, image.Rect(0, 0, 600, 4), 255},
		{"Tall.PnG", 4, 600, image.Rect(0, 0, 4, 600), 255},
		{"Tiny.png", 1, 1, image.Rect(0, 0, 1, 1), 255},
		{"Translucent.PNG", 120, 40, image.Rect(8, 7, 112, 33), 8},
		{"Padded.PNG", 1400, 600, image.Rect(690, 299, 710, 301), 255},
		{"Large.PNG", 1800, 800, image.Rect(400, 200, 1400, 550), 180},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := pngReliabilityFixture(t, tc.name, tc.w, tc.h, tc.r, color.NRGBA{250, 245, 242, tc.a})
			b, err := normalizeChosenWordmark(path)
			if err != nil {
				t.Fatalf("real visible PNG rejected: %v", err)
			}
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			_, r, visible := wordmarkDetails(img)
			if !visible || r.W <= 0 || r.H <= 0 {
				t.Fatal("visible alpha disappeared")
			}
			if img.Bounds().Dx() > 1400 || img.Bounds().Dy() > 1400 {
				t.Fatal("source not bounded")
			}
		})
	}
	for _, tc := range []struct {
		name string
		w, h int
		r    image.Rectangle
	}{
		{"blank.png", 80, 40, image.Rect(0, 0, 0, 0)},
		{"too-wide.png", 8193, 1, image.Rect(0, 0, 8193, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := normalizeChosenWordmark(pngReliabilityFixture(t, tc.name, tc.w, tc.h, tc.r, color.NRGBA{255, 0, 0, 255})); err == nil {
				t.Fatal("invalid title accepted")
			}
		})
	}
	var wrong bytes.Buffer
	_ = jpeg.Encode(&wrong, image.NewRGBA(image.Rect(0, 0, 20, 20)), nil)
	if _, err := normalizeAppearanceImage(&wrong, true); err == nil {
		t.Fatal("JPEG mistaken for PNG")
	}
	big := filepath.Join(t.TempDir(), "oversize.PNG")
	f, _ := os.Create(big)
	if err := f.Truncate(appearanceInputLimit + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err := normalizeChosenWordmark(big); err == nil {
		t.Fatal("file-size limit bypassed")
	}
}

// User opens the real artist pencil, chooses a visible but extremely wide
// PNG, and saves. No prior image or layout is needed. It must remain a PNG
// heading across subsequent navigation/cache sizes and persisted restart.
func TestWordmarkPNGReliableArtistRoute(t *testing.T) {
	testLanguage(t, "en")
	a, pg := spotlightTestApp("en")
	a.settings.path = appearanceTestPath(t)
	a.settings.OnboardingTourCompleted = true
	originalName := pg.Name
	selected := pngReliabilityFixture(t, "WIDE.PNG", 600, 4, image.Rect(0, 0, 600, 4), color.NRGBA{255, 250, 242, 255})
	originalPick := requestAppearanceWordmark
	defer func() { requestAppearanceWordmark = originalPick }()
	cancel := false
	picks := 0
	requestAppearanceWordmark = func(_ *app, got func([]byte, *ui.Bitmap, error)) {
		picks++
		if cancel {
			got(nil, nil, nil)
			return
		}
		b, err := normalizeChosenWordmark(selected)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		got(b, ui.BitmapFromDecoded(img, b), nil)
	}
	callbacks := make(chan func(), 128)
	a.art.post = func(f func()) { callbacks <- f }
	tt := ui.NewTester(a.view, 1240, 880)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	ctl := func(name string) {
		t.Helper()
		tt.Frame()
		n, ok := tt.AccessByRole(ui.RoleButton, l10n.T(name))
		if !ok {
			t.Fatalf("button missing %s", name)
		}
		tt.ClickAt(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
		tt.Frame()
	}
	open := func() { ctl("Customize appearance"); tt.Advance(300 * time.Millisecond); tt.Frame() }
	open()
	ctl("Choose title image (PNG)")
	if a.appearanceEditor.wordmarkThumb == nil {
		t.Fatal("picker did not stage PNG")
	}
	ctl("Save [2]")
	entry := a.appearanceFor(pg.ID)
	if entry.Wordmark == "" {
		t.Fatal("PNG not saved")
	}
	source := appearanceWordmarkPrefix + entry.Wordmark
	await := func() {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			tt.Frame()
			if ar := a.art.art[spotify.Sized(source, 1400)]; ar != nil && ar.bmp != nil && !ar.failed {
				tt.Frame()
				return
			}
			select {
			case cb := <-callbacks:
				cb()
			case <-time.After(5 * time.Millisecond):
			}
		}
		t.Fatal("valid stored PNG never loaded")
	}
	assertPNG := func() {
		t.Helper()
		await()
		n, ok := tt.AccessByRole(ui.RoleHeading, originalName)
		if !ok {
			t.Fatal("title missing")
		}
		b := n.Bounds
		if b.W < 60 || b.H > 12 {
			t.Fatalf("wide title fell back to text or stretched: %+v", b)
		}
		if a.art.badAppearances[source] {
			t.Fatal("valid image poisoned entire source")
		}
		nKeys := 0
		for key := range a.art.art {
			if strings.HasPrefix(key, source+"#") {
				nKeys++
			}
		}
		if nKeys != 1 {
			t.Fatalf("expected one shared PNG cache entry; got %d", nKeys)
		}
		shot := tt.Image()
		count := 0
		for y := int(b.Y); y < int(b.Y+b.H+1); y++ {
			for x := int(b.X + 5); x < int(b.X+b.W-5); x++ {
				c := color.NRGBAModel.Convert(shot.At(x, y)).(color.NRGBA)
				if c.R > 225 && c.G > 225 && c.B > 220 {
					count++
				}
			}
		}
		if count < 30 {
			t.Fatalf("no visible PNG pixels: %d", count)
		}
	}
	assertPNG()
	// Cancel a second file selection: leave the committed title untouched.
	cancel = true
	open()
	ctl("Choose title image (PNG)")
	ctl("Save [2]")
	if a.appearanceFor(pg.ID).Wordmark != entry.Wordmark || picks != 2 {
		t.Fatal("cancellation replaced prior PNG")
	}
	tt.SetSize(900, 760)
	assertPNG()
	// Recreate only the app-owned image cache and read the private index
	// as startup does. This proves we're not depending on picker pixels.
	index, err := readAppearanceIndex(appearanceDir(a.settings.path))
	if err != nil {
		t.Fatal(err)
	}
	a.settings.appearances = index
	// Keep deterministic fixture provider art, discard all local PNG caches.
	for k := range a.art.art {
		if strings.HasPrefix(k, appearanceWordmarkPrefix) {
			a.art.drop(k)
		}
	}
	a.art.badAppearances = nil
	a.art.appearanceDir = ""
	assertPNG()
	if pg.Name != originalName || a.pl.Current() != nil {
		t.Fatal("provider/playback mutated")
	}
	saveTestFrame(t, tt, "wordmark-reliable-wide.png")
}

// One bounded original cache object costs no more than the normal art
// budget's conservative pixel charge, even if repeatedly requested.
func TestWordmarkPNGBoundedCache(t *testing.T) {
	a := newTestApp()
	a.settings.path = appearanceTestPath(t)
	uri := "spotify:artist:BudgetFixture"
	raw, err := normalizeChosenWordmark(pngReliabilityFixture(t, "square.PNG", 1400, 1400, image.Rect(0, 0, 1400, 1400), color.NRGBA{255, 240, 240, 12}))
	if err != nil {
		t.Fatal(err)
	}
	if err = a.saveAppearanceImages(appearanceKey(a.profile.UserID, uri), collectionAppearance{}, nil, raw); err != nil {
		t.Fatal(err)
	}
	a.art.appearanceDir = appearanceDir(a.settings.path)
	source := appearanceWordmarkPrefix + a.appearanceFor(uri).Wordmark
	callbacks := make(chan func(), 4)
	a.art.post = func(f func()) { callbacks <- f }
	for i := 0; i < 20; i++ {
		a.art.appearanceWordmark(source)
	}
	select {
	case cb := <-callbacks:
		cb()
	case <-time.After(4 * time.Second):
		t.Fatal("bounded cache worker did not load")
	}
	art := a.art.appearanceWordmark(source)
	if art == nil || art.failed || art.bmp == nil || art.wordmarkInk.A == 0 || a.art.badAppearances[source] {
		t.Fatal("valid translucent source wrongly rejected")
	}
	w, h := art.bmp.Size()
	maxCharge := int64(1400*1400*8 + 256)
	if w != 1400 || h != 1400 || artworkCharge(art) > maxCharge || a.art.chargedBytes > maxCharge || len(a.art.art) != 1 || len(a.art.busy) != 0 {
		t.Fatalf("unbounded PNG cache: %dx%d, %d bytes, %d entries", w, h, a.art.chargedBytes, len(a.art.art))
	}
	if a.art.chargedBytes > artCacheBudgetBytes {
		t.Fatal("PNG bypassed shared cache budget")
	}
	t.Logf("bounded decoded bitmap: %dx%d, shared cache charge %d bytes, one cache entry", w, h, a.art.chargedBytes)
}
