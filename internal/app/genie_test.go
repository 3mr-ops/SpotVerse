package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"

	"vinyl/internal/spotify"
)

// flatGenie has the genie run in a Tester, drawing its content unwarped, as the
// CPU draws the shader slowly.
func flatGenie(t *testing.T) {
	draw := genieDraw
	genieOnCPU = true
	genieDraw = func(p *ui.Painter, box ui.Rect, content *ui.Bitmap, _ ui.Point, _ float32, _ ui.Rect) {
		p.ImageRegion(content, ui.Rect{}, box, ui.ImageOptions{})
	}
	t.Cleanup(func() { genieOnCPU, genieDraw = false, draw })
}

// genieApp is an app playing a song, its page showing.
func genieApp(t *testing.T, w, h int) (*app, *ui.Tester) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.homeSections = testSections(4)
	a.pl.Cue([]spotify.Track{{ID: "1", Name: "Herman's Habit", Artists: []spotify.Artist{{Name: "Justin Hurwitz"}}, Duration: 200000}})
	a.pl.Hold(0)
	tt := ui.NewTester(a.view, w, h)
	tt.Frame()
	return a, tt
}

// Test through the real dock and Escape entry points. The shader spy captures
// the target supplied by the actual transition paint, while the independent
// synthetic artwork mask locates the thumbnail the footer really drew.
func TestGenieTargetsActualDockENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			for _, tc := range []struct {
				name, theme, visualizer string
				w                       int
				home, thumbnail         bool
			}{
				{"standard", "", "album", 1180, false, true},
				{"blackout-home", carbonThemeID, "album", 1440, true, true},
				{"pixel", pixelAppThemeID, "album", 1320, false, true},
				{"pixel-compact", pixelAppThemeID, "album", 880, false, false},
				{"carbon-compact", carbonThemeID, "album", 880, false, false},
				{"chrome", chromeThemeID, "album", 1320, false, true},
				{"y2k", y2kThemeID, "album", 1320, false, true},
				{"material-explicit", "material-dark", materialDeckMode, 1320, false, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					testGenieDockTarget(t, lang, tc.name, tc.theme, tc.visualizer, tc.w, tc.home, tc.thumbnail)
				})
			}
		})
	}
}

func testGenieDockTarget(t *testing.T, lang, name, theme, visualizer string, w int, home, thumbnail bool) {
	t.Helper()
	const h, scale = 780, 1.25
	a := portraitTestApp(lang == "ar")
	a.nowPlaying = false
	a.settings.Language = lang
	a.settings.AppTheme, a.settings.LyricsVisualizer = theme, visualizer
	a.settings.SidebarWidth = 280
	a.settings.GlassIntensity, a.settings.Fog, a.settings.Smoke = 0, false, false
	a.settings.LyricsTheme = "dark"
	a.route = route{page: pageSettings}
	if home {
		a.route = route{page: pageHome}
		a.homeSections = testSections(4)
	}
	pix := image.NewRGBA(image.Rect(0, 0, 80, 80))
	draw.Draw(pix, pix.Bounds(), image.NewUniform(color.RGBA{248, 6, 249, 255}), image.Point{}, draw.Src)
	source := a.pl.Current().Album.PicURL
	art := &artwork{bmp: ui.NewBitmap(pix), tint: ui.RGB(100, 110, 120)}
	a.art.art[regularCoverRequest(source, artPixels(48, scale))] = art
	blockThemeFixtureArtwork(a)
	v := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{Dark: true, Now: time.Unix(1_700_000_000, 0)})
	v.SetScale(scale)
	if lang == "ar" {
		v.SetDirection(ui.RightToLeft)
	}
	v.Frame()
	v.Advance(time.Second)
	v.Frame()

	if home && !a.blackoutShell() || a.materialExpandedActive(float32(w), h) || a.pl.VideoOn() {
		t.Fatal("fixture is not using the intended dock and genie route")
	}
	open := l10n.T("Open Now Playing")
	info, ok := v.Find(open)
	if !ok || info.W < 1 || info.H < 1 {
		t.Fatalf("no visible dock track button: %+v", info)
	}
	img := v.Image()
	bottom := img.Bounds()
	bottom.Min.Y = bottom.Max.Y - int(scale*playerBarHeight)
	var visible image.Rectangle
	for y := bottom.Min.Y; y < bottom.Max.Y; y++ {
		for x := bottom.Min.X; x < bottom.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 > 243 && g>>8 < 15 && b>>8 > 243 {
				visible = visible.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if thumbnail == visible.Empty() {
		t.Fatalf("diagnostic footer artwork visibility: got %v, want visible=%v", visible, thumbnail)
	}

	var anchor ui.Rect
	var paints int
	draw := genieDraw
	genieOnCPU = true
	genieDraw = func(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point, amount float32, target ui.Rect) {
		anchor = target
		paints++
		// Opt-in proof uses the real shader for the reported full-width
		// Blackout case, not screenshots of the unwarped test spy.
		if name == "blackout-home" && os.Getenv("NM_FRAMES") != "" && amount >= .55 && amount <= .85 {
			draw(p, box, content, inset, amount, target)
		}
	}
	t.Cleanup(func() { genieOnCPU, genieDraw = false, draw })
	assertTarget := func(phase string) {
		t.Helper()
		if paints == 0 {
			t.Fatalf("%s did not paint a genie target", phase)
		}
		if thumbnail {
			// A rounded mask can lose an antialiased edge pixel. Compare
			// all four DIP edges, not the wider track button or inferred X.
			got := [4]float32{anchor.X, anchor.Y, anchor.X + anchor.W, anchor.Y + anchor.H}
			want := [4]int{visible.Min.X, visible.Min.Y, visible.Max.X, visible.Max.Y}
			for i := range got {
				if math.Abs(float64(got[i]-float32(want[i])/scale)) > 1.5 {
					t.Fatalf("%s target %+v misses painted artwork %v at %.2fx", phase, anchor, visible, scale)
				}
			}
		} else if anchor != info {
			t.Fatalf("%s omitted the thumbnail but used %+v instead of actual track button %+v", phase, anchor, info)
		}
		t.Logf("%s target=%+v button=%+v actual cover (physical px)=%v", phase, anchor, info, visible)
	}
	click(t, v, open)
	v.Frame()
	if !a.nowPlaying {
		t.Fatal("actual dock button did not open Now Playing")
	}
	// The exact closed endpoint is invisible and intentionally skips the shader.
	v.Advance(25 * time.Millisecond)
	v.Frame()
	assertTarget("opening")
	v.Advance(npSettle + 50*time.Millisecond)
	v.Frame()
	if _, ok := v.Find(open); ok {
		t.Fatal("settled Now Playing did not omit the base dock")
	}
	paints = 0
	v.Key(0, ui.KeyEscape)
	v.Frame()
	if a.nowPlaying {
		t.Fatal("Escape did not close Now Playing")
	}
	assertTarget("first closing paint after unmount")
	if name == "blackout-home" && os.Getenv("NM_FRAMES") != "" {
		v.Advance(genieTime * 2 / 3)
		v.Frame()
		saveTestFrame(t, v, "genie-actual-blackout-closing-"+lang+".png")
		v.Advance(npSettle)
		v.Frame()
		saveTestFrame(t, v, "genie-actual-blackout-rest-"+lang+".png")
	}
}

// Clicking the cover pours Now Playing out and closing pours it back, with
// frames asked for only on the way once it is closed. Open, its lyrics ask for
// their own.
func TestGenieRunsAndRests(t *testing.T) {
	flatGenie(t)
	a, tt := genieApp(t, 1180, 780)
	if err := tt.Click(l10n.T("Open Now Playing")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.FramePending() {
		t.Error("opening asks for no frames")
	}
	tt.Advance(npSettle + 50*time.Millisecond)
	tt.Frame()
	if got := a.genieAmount(tt.Now()); got != 0 {
		t.Errorf("open, amount = %v", got)
	}
	a.back()
	tt.Frame()
	if !tt.FramePending() {
		t.Error("closing asks for no frames")
	}
	tt.Advance(npSettle + 50*time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Error("closed and at rest, it still asks for frames")
	}
	if got := a.genieAmount(tt.Now()); got != 1 {
		t.Errorf("closed, amount = %v", got)
	}
}

// Closed halfway through opening, it goes back from where it got to, without
// a jump.
func TestGenieTurnsBackFromWhereItIs(t *testing.T) {
	a, tt := genieApp(t, 1180, 780)
	a.nowPlaying = true
	tt.Frame()
	tt.Advance(genieTime / 2)
	before := a.genieAmount(tt.Now())
	if before <= 0 || before >= 1 {
		t.Fatalf("halfway, amount = %v", before)
	}
	a.nowPlaying = false
	tt.Frame()
	if after := a.genieAmount(tt.Now()); math.Abs(float64(after-before)) > 0.001 {
		t.Errorf("turning back jumped from %v to %v", before, after)
	}
}

// fixedGenie draws an element funneled by a set amount.
type fixedGenie float32

var testGenieTarget = ui.Rect{X: 310, Y: 231, W: 68, H: 42}

func (g fixedGenie) EffectMargin() ui.Point { return ui.Point{} }

func (g fixedGenie) PaintEffect(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point) {
	genieDraw(p, box, content, inset, float32(g), testGenieTarget)
}

// Nearly closed, the cover shows where the page goes in. It used to show the
// page squeezed into a dark square, which flashed as it turned into the cover.
func TestGenieEndsOnTheCover(t *testing.T) {
	const w, h = 400, 300
	coverAt := func(amount float32) uint32 {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.RGB(255, 255, 255)).Children(func() {
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(ui.RGB(0, 0, 0)).Effect(fixedGenie(amount))
			})
		}, w, h)
		tt.Frame()
		r, _, _, _ := tt.Image().At(int(testGenieTarget.X+testGenieTarget.W/2), int(testGenieTarget.Y+testGenieTarget.H/2)).RGBA()
		return r >> 8
	}
	if v := coverAt(0); v > 16 {
		t.Errorf("open, the page does not cover the cover: %d", v)
	}
	if v := coverAt(0.96); v < 240 {
		t.Errorf("nearly closed, the page still covers the cover: %d", v)
	}
}

// With NM_FRAMES set, saves Now Playing on its way out of a colored cover and
// back into it.
func TestGenieFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	genieOnCPU = true
	defer func() { genieOnCPU = false }()
	a, tt := genieApp(t, 1180, 780)
	pix := image.NewRGBA(image.Rect(0, 0, 8, 8))
	draw.Draw(pix, pix.Bounds(), image.NewUniform(color.RGBA{230, 60, 90, 255}), image.Point{}, draw.Src)
	for _, key := range []string{spotify.Sized("c", 120), spotify.Sized("c", 600), spotify.Sized("c", 600) + "#backdrop"} {
		a.art.art[key] = &artwork{bmp: ui.NewBitmap(pix), tint: ui.RGB(230, 60, 90)}
	}
	a.pl.Queue()[0].Album.PicURL = "c"
	save := func(name string) {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		png.Encode(f, tt.Image())
	}
	tt.Frame()
	a.nowPlaying = true
	tt.Frame()
	for i := range 6 {
		save(fmt.Sprintf("genie-%d.png", i))
		tt.Advance(genieTime / 5)
		tt.Frame()
	}
	tt.Advance(npSettle)
	tt.Frame()
	a.nowPlaying = false
	tt.Frame()
	for i := range 11 {
		if i >= 4 {
			save(fmt.Sprintf("close-%02d.png", i))
		}
		tt.Advance(genieTime / 10)
		tt.Frame()
	}
}

// The bottom player opens Lyrics, where the song title opens its album.
func TestLyricsTitleOpensAlbum(t *testing.T) {
	flatGenie(t)
	a := newTestApp()
	a.settings = defaultSettings()
	album := spotify.Album{ID: "spotify:album:one"}
	a.playlists[album.ID] = &spotify.Playlist{ID: album.ID, Name: "Album One"}
	a.pl.Cue([]spotify.Track{{ID: "one", Name: "Song One", Album: album}})
	view := ui.NewTester(a.view, 1200, 850)
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	view.Frame()
	if err := view.Click(l10n.T("Open Now Playing")); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !a.nowPlaying || a.npPane != paneLyrics {
		t.Fatal("bottom player did not open Lyrics")
	}
	if err := view.Click("Song One"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if a.nowPlaying || a.route.page != pagePlaylist || a.route.playlist != album.ID {
		t.Fatalf("song title opened %+v", a.route)
	}
}
