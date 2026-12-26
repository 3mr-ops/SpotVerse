package app

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestJewelCaseStableGeometryAndHeaderToggle(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, pl := jewelPlaylistFixture(lang == "ar")
			a.npPane = paneLyrics
			a.settings.LyricsLanguage = "ar"
			// Actual translation notice can appear/disappear on song changes.
			a.translationSetup = "Translating lyrics."
			v := ui.NewTesterWith(a.view, 1440, 840, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(100 * time.Millisecond)
			case0, ok := v.Find(l10n.T("CD case"))
			if !ok {
				t.Fatal("case missing")
			}
			disc0, ok := v.Find(l10n.T("Album cover"))
			if !ok {
				t.Fatal("disc missing")
			}
			name, ok := v.Find(pl.Name)
			if !ok {
				t.Fatal("playlist heading missing")
			}
			button, ok := v.Find(l10n.T("Album"))
			if !ok {
				t.Fatal("heading toggle missing")
			}
			if button.Y > name.Y+name.H+4 || button.Y+button.H < name.Y-4 || button.Y < case0.Y || button.Y > case0.Y+case0.H*.25 {
				t.Fatalf("toggle not in booklet heading %+v title %+v case %+v", button, name, case0)
			}
			if lang == "en" && button.X < name.X || lang == "ar" && button.X > name.X {
				t.Fatalf("toggle not on logical heading end: %+v %+v", button, name)
			}
			check := func() {
				c, _ := v.Find(l10n.T("CD case"))
				d, _ := v.Find(l10n.T("Album cover"))
				if c != case0 || d != disc0 {
					t.Fatalf("case jumped after track/context update: case %+v -> %+v disc %+v -> %+v", case0, c, disc0, d)
				}
			}
			a.translationSetup = ""
			v.Frame()
			check()
			// Exact next-track replacement with radically different song,
			// artist, album and playlist title lengths.
			next := pl.Tracks[1]
			next.Name = "A considerably longer synthetic song title that should never move the case or the transport"
			next.Album.Name = "An unusually long synthetic album title for the physical spine"
			next.Artists = []spotify.Artist{{Name: "A very long synthetic artist name with several words"}}
			pl.Name = "A considerably longer synthetic playlist title that wraps within the physical booklet"
			if lang == "ar" {
				pl.Name = "قائمة تشغيل طويلة لا يجب أن تغير مكان علبة القرص المضغوط أو أي زر للتحكم بالموسيقى"
			}
			a.pl.Cue([]spotify.Track{next, pl.Tracks[2]})
			a.translationSetup = "Translating lyrics."
			v.Frame()
			check()
			a.translationSetup = ""
			v.Frame()
			check()
			click(t, v, l10n.T("Album"))
			v.Frame()
			check()
			click(t, v, l10n.T("Playlist"))
			v.Frame()
			check()
			click(t, v, l10n.T("Show queue list"))
			v.Frame()
			check()
			click(t, v, l10n.T("Show lyrics"))
			v.Frame()
			check()
			saveTestFrame(t, v, "jewel-v5-header-"+lang+".png")
		})
	}
}

func TestJewelCasePredictableActualNeighbors(t *testing.T) {
	q := []spotify.Track{
		{Album: spotify.Album{PicURL: "a"}},
		{Album: spotify.Album{PicURL: "b"}},
		{Album: spotify.Album{PicURL: "b"}},
		{Album: spotify.Album{PicURL: "c"}},
		{Album: spotify.Album{PicURL: "d"}},
		{Album: spotify.Album{PicURL: ""}},
	}
	cases := []struct {
		order []int
		at    int
		want  [4]string
	}{
		{[]int{0, 1, 2, 3, 4, 5}, 0, [4]string{"", "", "b", "b"}},
		{[]int{0, 1, 2, 3, 4, 5}, 2, [4]string{"b", "a", "c", "d"}},
		{[]int{0, 1, 2, 3, 4, 5}, 4, [4]string{"c", "b", "", ""}},
		{[]int{4, 2, 0, 3, 1, 5}, 2, [4]string{"b", "d", "c", "b"}},
		{[]int{0}, 0, [4]string{}},
	}
	for _, c := range cases {
		if got := jewelStackURLs(q, c.order, c.at, "current"); got != c.want {
			t.Fatalf("wrong neighbor positions at %d: %v want %v", c.at, got, c.want)
		}
	}
}

func TestJewelCaseDiscSmoothSkipAndIdle(t *testing.T) {
	a, out := jewelPerfFixture()
	a.pl.AttachFixtureOutput(out)
	q := a.pl.Queue()
	source := q[0].Album.PicURL
	first := a.art.original.cover
	nextSource := q[1].Album.PicURL
	second := a.homePreviewCover(nextSource, 640)
	if bitmap(first) == nil || bitmap(second) == nil {
		t.Fatal("fixture artwork missing")
	}
	art := first
	var state jewelDiscMotion
	d := jewelCaseColors(ui.Hex("#376491"), ui.Preferences{})
	v := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Background(d.bed).Draw(func(p *ui.Painter, _ ui.Rect) {
			a.paintJewelDiscMotion(p, ui.Rect{X: 40, Y: 40, W: 224, H: 224}, source, art, d, false, &state)
		})
	}, 320, 320, ui.TesterOptions{RefreshHz: 90})
	v.Advance(200 * time.Millisecond)
	oldAngle := state.angle
	if oldAngle <= 0 {
		t.Fatal("playing disc did not rotate")
	}
	// Real position resets on song skip; the physical spin does not.
	source, art, out.position = nextSource, second, 0
	v.Frame()
	if math.Abs(float64(state.angle-oldAngle)) > .01 || state.old != bitmap(first) || state.shown != bitmap(second) {
		t.Fatalf("skip snapped angle or lost prior print: %v -> %v", oldAngle, state.angle)
	}
	v.Advance(90 * time.Millisecond)
	if state.old == nil || state.angle <= oldAngle {
		t.Fatal("dissolve or spin did not continue")
	}
	v.Advance(jewelDissolve - 90*time.Millisecond + 60*time.Millisecond)
	if state.previous.canvas != nil || state.old != nil || !state.changedAt.IsZero() {
		t.Fatal("outgoing print leaked after transition")
	}
	a.pl.TogglePlay()
	v.Frame()
	frozen := state.angle
	v.Advance(300 * time.Millisecond)
	v.Frame()
	if state.angle != frozen || v.FramePending() {
		t.Fatal("paused disc still animated")
	}
	// A new unresolved cover gets bounded real previous art, never a
	// fabricated cover or indefinitely stale track artwork.
	source, art = "synthetic-not-loaded", nil
	v.Frame()
	if state.shown != bitmap(second) {
		t.Fatal("immediate blank flash while actual art loads")
	}
	v.Advance(jewelWaitForArt + jewelDissolve + 80*time.Millisecond)
	v.Frame()
	if state.shown != nil || state.old != nil || state.previous.canvas != nil || v.FramePending() {
		t.Fatal("unavailable cover didn't settle to neutral")
	}
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	source, art = nextSource, second
	v.Frame()
	if state.angle != 0 || state.old != nil || v.FramePending() {
		t.Fatal("reduced motion did not settle immediately")
	}
}

func TestJewelCaseColdStackBudget(t *testing.T) {
	var rasters [4]jewelDecorRaster
	stack := [4]*ui.Bitmap{jewelDamageTestArt(), jewelDamageTestArt(), jewelDamageTestArt(), jewelDamageTestArt()}
	d := jewelCaseColors(ui.Hex("#376491"), ui.Preferences{})
	count := func() int {
		n := 0
		for _, r := range rasters {
			if r.canvas != nil {
				n++
			}
		}
		return n
	}
	v := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Background(d.bed).Draw(func(p *ui.Painter, r ui.Rect) {
			paintJewelArtworkStack(p, r, d, 320, jewelStack{bitmaps: stack}, &rasters)
		})
	}, 760, 600, ui.TesterOptions{RefreshHz: 90})
	if n := count(); n > 1 {
		t.Fatalf("cold first paint generated %d neighbor rasters", n)
	}
	v.Advance(100 * time.Millisecond)
	v.Frame()
	if count() != 4 || v.FramePending() {
		t.Fatalf("deferred actual stacks didn't settle: %d", count())
	}
}

// Actual bottom-dock click, including the first time the full visualizer
// is entered. The same fixture/script can run on exact v4 for reference.
func BenchmarkJewelCaseColdDockOpen(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		a, _ := jewelPerfFixture()
		a.nowPlaying, a.npOpen = false, false
		a.npChangedAt = time.Time{}
		a.npPane = paneLyrics
		v := ui.NewTesterWith(a.view, 1440, 840, ui.TesterOptions{RefreshHz: 90})
		v.Frame()
		b.StartTimer()
		if err := v.Click(l10n.T("Open Now Playing")); err != nil {
			b.Fatal(err)
		}
		v.Advance(650 * time.Millisecond)
	}
}

func TestJewelCaseHoverColdOpenUsesBoundedCachedCover(t *testing.T) {
	a, _ := jewelPlaylistFixture(false)
	source := a.pl.Current().Album.PicURL
	actual := a.art.original.cover
	if bitmap(actual) == nil {
		t.Fatal("fixture cover missing")
	}
	// Existing authorized decoded artwork; no original fetch is necessary
	// just to present this small disc.
	a.art.original = activeOriginalArt{}
	for _, size := range []int{120, 320, 400, 480, 600, 640} {
		a.art.art[regularCoverRequest(source, size)] = actual
		a.art.art[regularCoverRequest(source, size)+"#backdrop"] = actual
	}
	a.nowPlaying, a.npOpen = false, false
	a.npChangedAt = time.Time{}
	builds := 0
	v := ui.NewTesterWith(func(c *ui.Context) { builds++; a.view(c) }, 1440, 840, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	v.Frame()
	info, ok := v.Find(l10n.T("Open Now Playing"))
	if !ok {
		t.Fatal("real bottom-dock cover button missing")
	}
	v.Move(info.X+info.W*.5, info.Y+info.H*.5)
	v.Frame()
	if a.art.original.source != "" || a.art.original.loading {
		t.Fatal("hover started a full original download")
	}
	click(t, v, l10n.T("Open Now Playing"))
	v.Frame()
	v.Advance(100 * time.Millisecond)
	if !a.nowPlaying || !a.jewelCaseActive(1440, 840) || a.art.original.source != "" || a.art.original.loading {
		t.Fatal("cold Jewel open requested full-size active original or failed")
	}
	if _, ok := v.Find(l10n.T("CD case")); !ok {
		t.Fatal("actual dock open did not render case")
	}
	if a.npArt != actual {
		t.Fatal("cold view failed to reuse existing genuine cached cover")
	}
	v.Move(720, 10)
	v.Advance(700 * time.Millisecond)
	v.Frame()
	before := builds
	v.Advance(time.Second)
	if builds != before || v.FramePending() {
		t.Fatalf("cold-open idle invalidation: builds %d→%d", before, builds)
	}
}

// When real playback advances, keep the same pre-rendered case face for
// covers that migrate between neighboring slots. The atlas must not
// mutate a shared face or accidentally display the departed cover.
func TestJewelCaseNeighborSlotTextureReuse(t *testing.T) {
	var rasters [4]jewelDecorRaster
	art := [6]*ui.Bitmap{jewelDamageTestArt(), jewelDamageTestArt(), jewelDamageTestArt(), jewelDamageTestArt(), jewelDamageTestArt(), jewelDamageTestArt()}
	stack := [4]*ui.Bitmap{art[0], art[1], art[2], art[3]}
	d := jewelCaseColors(ui.Hex("#376491"), ui.Preferences{})
	v := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Background(d.bed).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
			paintJewelArtworkStack(p, r, d, 320, jewelStack{bitmaps: stack}, &rasters)
		})
	}, 760, 600, ui.TesterOptions{RefreshHz: 90})
	v.Advance(100 * time.Millisecond)
	v.Frame()
	old := rasters
	for _, r := range old {
		if r.canvas == nil {
			t.Fatal("initial slot not settled")
		}
	}
	stack = [4]*ui.Bitmap{art[4], art[0], art[3], art[5]}
	v.Frame()
	v.Advance(100 * time.Millisecond)
	v.Frame()
	if rasters[1].face != old[0].face || rasters[2].face != old[3].face {
		t.Fatal("real adjacent artwork was unnecessarily rebuilt at its new angle")
	}
	for i, r := range rasters {
		if r.canvas == nil || r.key.arts[0] != stack[i] {
			t.Fatalf("slot %d did not retain the current real cover", i)
		}
	}
	stack = [4]*ui.Bitmap{art[0], art[0], art[3], nil}
	v.Frame()
	v.Advance(100 * time.Millisecond)
	v.Frame()
	if rasters[0].face != rasters[1].face || rasters[0].face == nil || rasters[3].canvas != nil {
		t.Fatal("duplicates should share an immutable face and absent tracks should release theirs")
	}
}
