package app

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func carouselFixture(ar bool) (*app, []spotify.Track) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricsLanguage, a.settings.Fog, a.settings.Smoke = "off", false, false
	a.settings.GlassIntensity = 0
	a.nowPlaying = true
	names := []string{"Glass tide", "Soft orbit", "Night streets", "Paper skies", "Blue motion", "Red summer", "Afterlight", "Low clouds"}
	if ar {
		names = []string{"موج زجاجي", "مدار هادئ", "شوارع الليل", "سماء ورقية", "حركة زرقاء", "صيف أحمر", "بعد الضوء", "غيوم منخفضة"}
	}
	q := make([]spotify.Track, len(names))
	for i, name := range names {
		src := fmt.Sprintf("synthetic:carousel-fixture-%d", i)
		q[i] = spotify.Track{ID: fmt.Sprintf("carousel-fixture-%d", i), UID: fmt.Sprint(i), Name: name, Duration: 180000,
			Album: spotify.Album{PicURL: src, Name: name}, Artists: []spotify.Artist{{Name: "Studio North"}}}
		// The displayed art and the neutral blur MUST use exactly the same
		// source pixels. Use large abstract shapes, not a palette gradient.
		const side = 192
		img := image.NewRGBA(image.Rect(0, 0, side, side))
		base := editorialFixtureColors[i%len(editorialFixtureColors)]
		for y := range side {
			for x := range side {
				dx, dy := x-96, y-96
				col := base
				if dx*dx+dy*dy < 60*60 && i%3 == 0 {
					col = color.RGBA{242, 217, 162, 255}
				} else if dx*dx+dy*dy < 70*70 && i%3 == 1 && (x+y)%23 < 10 {
					col = color.RGBA{215, 241, 207, 255}
				} else if i%3 == 2 && x > 47 && x < 145 && y > 43 && y < 149 && (x+2*y)%15 < 7 {
					col = color.RGBA{242, 217, 162, 255}
				} else if (x+y+18*i)%89 < 18 {
					col = color.RGBA{uint8(int(base.R) * 3 / 4), uint8(int(base.G) * 3 / 4), uint8(int(base.B) * 3 / 4), 255}
				}
				img.SetRGBA(x, y, col)
			}
		}
		art := &artwork{bmp: ui.NewBitmap(img), tint: ui.RGB(base.R, base.G, base.B), matrixSource: shrink(img, 112), backdrop: ui.NewBitmap(blurImage(img))}

		for _, size := range []int{48, 64, 96, 120, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640} {
			a.art.art[regularCoverRequest(src, size)] = art
			a.art.art[regularCoverRequest(src, size)+"#backdrop"] = art
		}
	}
	a.pl.Cue(q)
	a.pl.Jump(3)
	if a.pl.Playing() {
		a.pl.TogglePlay()
	}
	a.pl.SetLyrics([]lyrics.Line{{At: time.Second, End: 4 * time.Second, Text: "A lantern on the water"}, {At: 6 * time.Second, End: 8 * time.Second, Text: "Blue echoes fill the sky"}, {At: 15 * time.Second, End: 18 * time.Second, Text: "The night returns to silence"}})
	a.pl.Seek(2 * time.Second)
	src := q[3].Album.PicURL
	a.art.original = activeOriginalArt{source: src, cover: a.art.art[regularCoverRequest(src, 640)], finished: true}
	id := "spotify:playlist:1234567890123456789012"
	a.playingFrom = id
	a.playlists[id] = &spotify.Playlist{ID: id, Name: "Evening collection", Tracks: q}
	return a, q
}

// Real gallery selection, the neighbor's exact queue index, lyrics toggle
// and queue tab all preserve the playing song and independent app theme.
func TestCoverCarouselGalleryAndLyrics(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, q := carouselFixture(lang == "ar")
			a.settings.AppTheme = "material-dark"
			tt := ui.NewTester(a.view, 1440, 840)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
				tt.SetTitleBar(ui.TitleBar{Left: 138})
			} else {
				tt.SetTitleBar(ui.TitleBar{Right: 138})
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Move(700, 300)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			click(t, tt, l10n.T("Visualizer"))
			click(t, tt, l10n.T("Cover Carousel"))
			tt.Advance(time.Second)
			tt.Frame()
			if a.npPane != paneCarousel || !a.coverCarouselActive(1440, 840) || a.settings.AppTheme != "material-dark" {
				t.Fatal("gallery did not select independent carousel")
			}
			center, ok := tt.Find(q[3].Name)
			before, okBefore := tt.Find(q[2].Name)
			after, okAfter := tt.Find(q[4].Name)
			if !ok || !okBefore || !okAfter || center.W < before.W || center.W < after.W {
				t.Fatalf("center or neighboring cover missing: %v %v %v", center, before, after)
			}
			if (before.X > center.X) != (lang == "ar") || (after.X < center.X) != (lang == "ar") {
				t.Fatalf("track order not mirrored: %v %v %v", before, center, after)
			}
			saveTestFrame(t, tt, "cover-carousel-"+lang+".png")
			want := -1
			a.pl.Control = func(kind string, value any) bool {
				if kind == "jump" {
					want = value.(int)
				}
				return true
			}
			// A perspective card's accessible box includes its projected
			// bounds. Click near its exposed outside edge, away from center.
			x := after.X + after.W*.80
			if lang == "ar" {
				x = after.X + after.W*.20
			}
			tt.ClickAt(x, after.Y+after.H*.5)
			tt.Frame()
			if want != 4 {
				t.Fatalf("neighbor selected %d instead of real queue index 4", want)
			}
			click(t, tt, l10n.T("Lyrics"))
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			if a.npPane != paneLyrics || a.pl.Current().ID != q[3].ID || !tt.HasText("A lantern on the water") {
				t.Fatal("Lyrics tab changed playback or lost the timed line")
			}
			if tt.HasText(q[2].Name) {
				t.Fatal("cover cards still overlay the centered lyric")
			}
			saveTestFrame(t, tt, "cover-carousel-lyrics-"+lang+".png")
			click(t, tt, l10n.T("Cover Carousel"))
			if a.npPane != paneCarousel || a.pl.Current().ID != q[3].ID {
				t.Fatal("carousel tab changed playback")
			}
			click(t, tt, l10n.T("List"))
			if a.npPane != paneQueue || a.settings.LyricsVisualizer != coverCarouselMode {
				t.Fatal("List removed selected visualizer")
			}
		})
	}
}

// Clicking uses the actual shuffled queue position, and stale or invalid
// positions are rejected instead of playing an unrelated row.
func TestCoverCarouselShuffledQueueIdentity(t *testing.T) {
	a, _ := carouselFixture(false)
	a.pl.ToggleShuffle()
	order, at := a.pl.PlayOrder()
	if at != 0 || len(order) < 2 {
		t.Fatal("fixture did not shuffle")
	}
	var got = -1
	a.pl.Control = func(kind string, value any) bool {
		if kind == "jump" {
			got = value.(int)
		}
		return true
	}
	if !a.carouselChoose(1, order[1], a.pl.Current().ID) || got != order[1] {
		t.Fatalf("shuffled slot selected %d, want %d", got, order[1])
	}
	if a.carouselChoose(1, order[2], a.pl.Current().ID) || a.carouselChoose(1, order[1], "stale") {
		t.Fatal("stale queue selection accepted")
	}
}

// Instrumental gaps are indicated only after a real line's timed end.
func TestCoverCarouselTimedQuiet(t *testing.T) {
	l := []lyrics.Line{{At: time.Second, End: 2 * time.Second, Text: "one"}, {At: 9 * time.Second, End: 10 * time.Second, Text: "two"}}
	for _, c := range []struct {
		cur   int
		pos   time.Duration
		quiet bool
	}{{-1, 0, true}, {0, time.Second, false}, {0, 3 * time.Second, true}, {1, 9 * time.Second, false}, {1, 11 * time.Second, true}} {
		if got, _ := carouselQuiet(l, c.cur, c.pos, 20*time.Second); got != c.quiet {
			t.Fatalf("quiet at %+v = %v", c, got)
		}
	}
}

// Paused carousel art settles without a continuous redraw request.
func TestCoverCarouselPausedIdle(t *testing.T) {
	a, _ := carouselFixture(false)
	a.npPane = paneCarousel
	a.settings.LyricsVisualizer = coverCarouselMode
	tt := ui.NewTester(a.view, 1200, 750)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true, ReduceTransparency: true})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("settled carousel requested frames")
	}
}

// A real Next moves an existing neighbor through intermediate positions;
// a drag and precision scroll use the same play-order navigation.
func TestCoverCarouselMotionAndDrag(t *testing.T) {
	a, q := carouselFixture(false)
	a.npPane = paneCarousel
	a.settings.LyricsVisualizer = coverCarouselMode
	tt := ui.NewTester(a.view, 1440, 840)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	center, ok := tt.Find(q[3].Name)
	before, okBefore := tt.Find(q[4].Name)
	if !ok || !okBefore {
		t.Fatal("missing moving neighbor")
	}
	tt.SetPreferences(ui.Preferences{})
	a.pl.Jump(4)
	if a.pl.Playing() {
		a.pl.TogglePlay()
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid, ok := tt.Find(q[4].Name)
	if !ok || mid.X >= before.X-5 || mid.X <= center.X+5 {
		t.Fatalf("neighbor jumped or did not move: from %v via %v toward %v", before, mid, center)
	}
	tt.Advance(time.Second)
	tt.Frame()
	settled, ok := tt.Find(q[4].Name)
	if !ok || carouselAbs(settled.X-center.X) > 3 {
		t.Fatalf("neighbor did not settle centered: %v vs %v", settled, center)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	got := -1
	a.pl.Control = func(kind string, value any) bool {
		if kind == "jump" {
			got = value.(int)
		}
		return true
	}
	drag(tt, settled, -settled.W*.45, 0)
	if got != 5 {
		t.Fatalf("drag selected %d, want queue 5", got)
	}
	got = -1
	// Precise horizontal trackpad scrolling accumulates one step.
	for range 5 {
		tt.Scroll(settled.X+settled.W*.5, settled.Y+settled.H*.5, settled.W*.055, 0)
		tt.Advance(16 * time.Millisecond)
	}
	tt.Frame()
	if got != 5 {
		t.Fatalf("precision swipe selected %d, want queue 5", got)
	}
}
