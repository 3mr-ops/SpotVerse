package app

import (
	"encoding/json"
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

// Actual playlist row selection creates the collection and queue; selecting
// carousel at the first track must show seven distinct, mirrored entries.
func TestCoverCarouselRealPlaylistEntry(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, q := carouselFixture(lang == "ar")
			id := a.playingFrom
			pl := a.playlists[id]
			a.playingFrom = ""
			a.nowPlaying = false
			a.route = route{page: pagePlaylist, playlist: id}
			a.settings.LyricsVisualizer = coverCarouselMode
			tt := ui.NewTester(a.view, 1440, 840)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			click(t, tt, q[0].Name)
			tt.Frame()
			if a.playingFrom != pl.ID || a.pl.Current().ID != q[0].ID {
				t.Fatalf("row did not actually play collection: %q, %v", a.playingFrom, a.pl.Current())
			}
			// The production bottom-left artwork opens the selected visualizer.
			click(t, tt, l10n.T("Open Now Playing"))
			if !a.nowPlaying || a.npPane != paneCarousel {
				t.Fatal("dock artwork did not open carousel")
			}
			if a.pl.Playing() {
				a.pl.TogglePlay()
			}
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			if !tt.HasText(pl.Name) {
				t.Fatalf("missing actual playlist title: %v", tt.Texts())
			}
			center, ok := tt.Find(q[0].Name)
			if !ok {
				t.Fatal("missing center")
			}
			for _, i := range []int{1, 2, 3, 5, 6, 7} {
				b, found := tt.Find(q[i].Name)
				if !found {
					t.Fatalf("missing wrapped or forward cover %d", i)
				}
				if ((b.X > center.X) != (i <= 3)) != (lang == "ar") {
					t.Fatalf("wrong side for %d: %v, center %v", i, b, center)
				}
			}
			// Click a wrapped real row, without changing queue order or repeat.
			o, at := a.pl.PlayOrder()
			if at != 0 {
				t.Fatal("not first slot")
			}
			before := append([]int(nil), o...)
			got := -1
			a.pl.Control = func(kind string, value any) bool {
				if kind == "jump" {
					got = value.(int)
				}
				return true
			}
			b, ok := tt.Find(q[7].Name)
			if !ok {
				t.Fatal("missing wrapped near cover")
			}
			x := b.X + b.W*.22
			if lang == "ar" {
				x = b.X + b.W*.78
			}
			tt.ClickAt(x, b.Y+b.H*.5)
			tt.Frame()
			if got != 7 {
				t.Fatalf("wrapped clicked real queue index %d, want 7", got)
			}
			o, _ = a.pl.PlayOrder()
			for i := range o {
				if o[i] != before[i] {
					t.Fatal("wrap changed queue order")
				}
			}
			saveTestFrame(t, tt, "carousel-first-"+lang+".png")
		})
	}
}

func TestCoverCarouselWordHighlight(t *testing.T) {
	testLanguage(t, "en")
	a, _ := carouselFixture(false)
	a.npPane = paneLyrics
	a.settings.LyricsVisualizer = coverCarouselMode
	l := lyrics.Line{At: time.Second, End: 5 * time.Second, Text: "Glimmer horizon above"}
	l.Words = []lyrics.Word{{Text: "Glimmer ", Start: time.Second, End: 2 * time.Second}, {Text: "horizon ", Start: 2 * time.Second, End: 4 * time.Second}, {Text: "above", Start: 4 * time.Second, End: 5 * time.Second}}
	// Word spans exist even on parser-derived line-timed lyrics. The
	// previous Timed-only check incorrectly skipped these entirely.
	a.pl.SetLyrics([]lyrics.Line{l, {At: 6 * time.Second, End: 10 * time.Second, Text: "Soft light"}})
	a.pl.Seek(1500 * time.Millisecond)
	tt := ui.NewTester(a.view, 1280, 720)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("Glimmer ") || !tt.HasText("horizon") {
		t.Fatalf("timed spans not built: %v", tt.Texts())
	}
	// The actual raster must change on seek, not only a theoretical ramp.
	b1 := append([]byte(nil), tt.Image().Pix...)
	a.pl.Seek(2500 * time.Millisecond)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	b2 := tt.Image()
	if string(b1) == string(b2.Pix) {
		t.Fatal("word color did not update along the playback clock")
	}
	for _, focused := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			past := carouselWordOpacity(2500*time.Millisecond, l.Words[0], focused, reduced)
			current := carouselWordOpacity(2500*time.Millisecond, l.Words[1], focused, reduced)
			if current <= past || current <= carouselWordOpacity(0, l.Words[1], focused, reduced) {
				t.Fatal("current word not brightest")
			}
		}
	}
	l.Timed = true
	a.pl.SetLyrics([]lyrics.Line{l, {At: 6 * time.Second, End: 10 * time.Second, Text: "Soft light"}})
	a.settings.LyricsStyle = "focused"
	tt.SetPreferences(ui.Preferences{})
	a.pl.Seek(3200 * time.Millisecond)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	saveTestFrame(t, tt, "carousel-word-highlight.png")
}

func TestCoverCarouselWrapUnique(t *testing.T) {
	for n := 1; n <= 40; n++ {
		for anchor := -2 * n; anchor < 2*n; anchor++ {
			lo, hi := carouselWindow(float32(anchor)+.2, n)
			seen := map[int]bool{}
			for virtual := lo; virtual <= hi; virtual++ {
				p := carouselWrap(virtual, n)
				if seen[p] {
					t.Fatalf("duplicate queue slot %d", p)
				}
				seen[p] = true
			}
			if len(seen) != min(7, n) || !seen[carouselWrap(anchor, n)] {
				t.Fatal("missing center or neighbors")
			}
		}
	}
}

func TestCoverCarouselConnectContext(t *testing.T) {
	a := testConnectApp(t)
	list := &spotify.Playlist{ID: "spotify:playlist:active", Name: "Remote evening collection", Tracks: []spotify.Track{{ID: "one", Name: "Current song"}}}
	a.playlists[list.ID] = list
	a.playingFrom = "spotify:playlist:stale"
	// Remote observation establishes an explicit context independently of
	// previous local route and the sliced current-first queue.
	a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(`{"active_device_id":"phone","server_timestamp_ms":"2000","player_state":{"is_playing":true,"is_paused":false,"context_uri":"spotify:playlist:active","track":{"uri":"spotify:track:one","metadata":{"title":"Current song"}}}}`)})
	if got := a.carouselContext(a.pl.Current()); got != list.Name {
		t.Fatalf("observed remote playlist title = %q", got)
	}
	a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(`{"active_device_id":"other","server_timestamp_ms":"3000","player_state":{"is_playing":true,"is_paused":false,"track":{"uri":"spotify:track:one","metadata":{"title":"Current song"}}}}`)})
	if got := a.carouselContext(a.pl.Current()); got != l10n.T("Queue") {
		t.Fatalf("anonymous queue borrowed stale context: %q", got)
	}
}

// This isolates the seven-cover stage CPU rendering cost. Both designs
// use the identical synthetic source textures and stage size, moving by a
// tiny sub-frame offset every build so a cached idle frame cannot win.
func BenchmarkCoverCarouselPlanes(b *testing.B) {
	for _, old := range []bool{true, false} {
		name := "affine"
		if old {
			name = "old-projective"
		}
		b.Run(name, func(b *testing.B) {
			a, q := carouselFixture(false)
			d := deepGlassColors(ui.Hex("#262f45"), ui.Preferences{})
			d.action = white
			phase := float32(0)
			tt := ui.NewTester(func(c *ui.Context) {
				width, side := float32(1356), float32(390)
				ui.Box(c).Size(width, side+50).Clip().Children(func() {
					for i := range 7 {
						offset := float32(i-3) + phase
						bmp := bitmap(a.art.getCover(q[i].Album.PicURL, 640, false))
						if !old {
							a.carouselCard(c, &q[i], bmp, d, width, side, offset, i, i, 3, q[3].ID, i != 3)
							continue
						}
						dist := carouselAbs(offset)
						dir := float32(1)
						if offset < 0 {
							dir = -1
						}
						near, far := min(1, dist), max(0, dist-1)
						x := dir * side * (near*.80 + far*.50)
						scale := 1 - .25*near - .045*min(far, 3)
						angle := -dir * (36*near + 5*min(far, 2))
						card := ui.Box(c.Key(i)).Absolute().Top(15).Left((width-side)*.5+x).Size(side, side).
							Radius(12).Background(d.reader).Border(2, d.rim).Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, .38)).
							Transform(ui.Scaling(scale, scale).Then(ui.RotationY(angle)).Then(ui.Perspective(1050)))
						card.Children(func() {
							ui.Box(c.Key("cover")).Absolute().Top(4).Left(4).Right(4).Bottom(4).Radius(9).Clip().Center().Children(func() {
								artImage(c, bmp, 9, 1)
							})
						})
					}
				})
			}, 1356, 440)
			tt.Frame()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				phase = float32(i%15) * .025
				tt.Frame()
				_ = tt.Image()
			}
		})
	}
}

// Isolate the actual seven-cover stage, match the same start/target and
// simulated 180Hz clock in both runs. No unrelated loading/header/dock
// animations can hide the carousel channel's own scheduling.
func TestCoverCarouselPacedMotion180Hz(t *testing.T) {
	for _, fps := range []float32{0, activePaintFPS} {
		t.Run(fmt.Sprint(fps), func(t *testing.T) {
			a, q := carouselFixture(false)
			old := carouselSlide
			carouselSlide.PacedFPS = fps
			defer func() { carouselSlide = old }()
			builds := 0
			d := deepGlassColors(ui.Hex("#262f45"), ui.Preferences{})
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				order, at := a.pl.PlayOrder()
				a.coverCarouselStage(c, a.pl.Current(), a.nowPlayingCover(a.pl.Current().Album.PicURL), d, 680, 160, a.pl.Queue(), order, at, true)
			}, 680, 200, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
			tt.Frame()
			a.pl.Jump(4)
			if a.pl.Playing() {
				a.pl.TogglePlay()
			}
			tt.Frame()
			start := builds
			tt.Advance(72 * (time.Second / 180))
			n := builds - start
			want := 69
			if fps > 0 {
				want = 35
			}
			if n < want-2 || n > want+2 {
				t.Fatalf("at 180Hz, %.0f target built %d frames, want near %d", fps, n, want)
			}
			center, ok := tt.Find(q[4].Name)
			if !ok || carouselAbs(center.X+center.W*.5-340) > 3 {
				t.Fatalf("failed to settle exact center: %+v", center)
			}
			start = builds
			tt.Advance(time.Second)
			if builds != start || tt.FramePending() {
				t.Fatal("carousel did not idle after motion")
			}
			t.Logf("target %.0f: %d scheduled moving full builds", fps, n)
		})
	}
}

// The glow and fill must be continuous at the real word boundaries,
// including the release; no abrupt 30%-to-86% jump or instant fade.
func TestCoverCarouselContinuousGlow(t *testing.T) {
	w := lyrics.Word{Start: time.Second, End: 1500 * time.Millisecond}
	for _, at := range []time.Duration{w.Start, w.End, w.End + 100*time.Millisecond, w.End + 240*time.Millisecond} {
		a := carouselWordOpacity(at-time.Millisecond, w, true, false)
		b := carouselWordOpacity(at+time.Millisecond, w, true, false)
		if carouselAbs(b-a) > .04 {
			t.Fatalf("jump at %v: %.3f -> %.3f", at, a, b)
		}
		g1, g2 := carouselWordGlow(at-time.Millisecond, w), carouselWordGlow(at+time.Millisecond, w)
		if carouselAbs(g2-g1) > .05 {
			t.Fatalf("glow jump at %v: %.3f -> %.3f", at, g1, g2)
		}
	}
	if carouselWordGlow(2*time.Second, w) != 0 || carouselWordGlow(1250*time.Millisecond, w) < .78 {
		t.Fatal("glow did not settle or peak")
	}
	for _, off := range []float32{-3.5, 3.5} {
		fade, _ := carouselEdgeTreatment(off)
		if fade != 0 {
			t.Fatal("departing edge not transparent")
		}
	}
	f, s := carouselEdgeTreatment(0)
	if f != 1 || s != 0 {
		t.Fatal("center artwork softened")
	}
}

// Real retained glyph painter at 180Hz: changing true playback clock
// only needs raster paint, not a series of full Now Playing view builds.
func TestCoverCarouselRetainedLyricsPacing(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.LyricsStyle = "focused"
			a.pl.Cue([]spotify.Track{{ID: "carousel-retained-lyrics-fixture", Duration: 90000}})
			lines := []lyrics.Line{
				{At: time.Second, End: 22 * time.Second, Text: "نور horizon قريب", Timed: true, Words: []lyrics.Word{{Text: "نور ", Start: 2 * time.Second, End: 4 * time.Second}, {Text: "horizon ", Start: 20 * time.Second, End: 21 * time.Second}, {Text: "قريب", Start: 21 * time.Second, End: 22 * time.Second}}},
				{At: 24 * time.Second, End: 27 * time.Second, Text: "Soft light", Words: []lyrics.Word{{Text: "Soft light", Start: 24 * time.Second, End: 27 * time.Second}}},
			}
			a.pl.SetLyrics(lines)
			out := &findTestOutput{position: 2 * time.Second}
			a.pl.AttachFixtureOutput(out)
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.Root().Background(ui.Hex("#151920"))
				a.carouselCenteredLyrics(c, a.pl.Current(), 720, 500)
			}, 720, 500, ui.TesterOptions{Dark: true, RefreshHz: 180})
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			start := builds
			cached := a.carouselLyrics.lines[0]
			before := append([]byte(nil), tt.Image().Pix...)
			changed := 0
			for i := 1; i <= 180; i++ {
				out.position = 2*time.Second + time.Duration(i)*time.Second/180
				tt.Advance(time.Second / 180)
				if string(before) != string(tt.Image().Pix) {
					changed++
					copy(before, tt.Image().Pix)
				}
			}
			if builds != start || a.carouselLyrics.lines[0] != cached || changed < 10 {
				t.Fatalf("word paint rebuilt layout or did not animate: builds=%d distinct pixel frames=%d", builds-start, changed)
			}
			t.Logf("180Hz one-second playback: %d semantic builds, %d changed raster frames", builds-start, changed)
			if !tt.HasText("نور horizon قريب") {
				t.Fatal("mixed-direction accessible text lost")
			}
			saveTestFrame(t, tt, "carousel-retained-bidi-"+lang+".png")
			out.position = 23650 * time.Millisecond
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			saveTestFrame(t, tt, "carousel-dissolve-"+lang+".png")
			out.position = 8 * time.Second
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			start = builds
			tt.Advance(time.Second)
			if builds != start {
				t.Fatal("silent lyric gap still built")
			}
			a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch())
			tt.Frame()
			start = builds
			tt.Advance(time.Second)
			if builds != start || tt.FramePending() {
				t.Fatal("paused lyric did not sleep")
			}
		})
	}
}

// Actual native metadata link hits route targets, not a queue action.
func TestCoverCarouselMetadataNavigation(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			for _, artist := range []bool{false, true} {
				a, q := carouselFixture(lang == "ar")
				albumID := "spotify:album:1234567890123456789012"
				artistID := "spotify:artist:4444444444444444444444"
				q[3].Album.ID = albumID
				q[3].Artists[0].ID = artistID
				a.pl.Current().Album.ID = albumID
				a.pl.Current().Artists[0].ID = artistID
				// Avoid background network/catalog work by supplying test pages.
				a.playlists[albumID] = &spotify.Playlist{ID: albumID, Name: "Fixture album", Tracks: q}
				a.artists[artistID] = &spotify.ArtistPage{}
				a.npPane = paneCarousel
				a.settings.LyricsVisualizer = coverCarouselMode
				// Invoke the native content view exactly; leave route request visible
				// before the outer app applies it.
				tt := ui.NewTester(func(c *ui.Context) {
					a.coverCarouselContent(c, a.pl.Current(), a.nowPlayingCover(a.pl.Current().Album.PicURL), ui.Hex("#293049"), white, 1000, 700)
				}, 1000, 700)
				if lang == "ar" {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Frame()
				label := l10n.T("Album") + ": " + q[3].Name
				want := route{page: pagePlaylist, playlist: albumID}
				if artist {
					label = q[3].Artists[0].Name
					want = route{page: pageArtist, artist: artistID}
				}
				click(t, tt, label)
				if a.next == nil || *a.next != want || a.nowPlaying || a.pl.Current().ID != q[3].ID {
					t.Fatalf("metadata link failed: got %+v want %+v", a.next, want)
				}
			}
		})
	}
}

// Compare an identical seven-card stage with the edge polish switched
// off/on, same trajectories, textures, refresh rate and dimensions.
// This estimates added CPU raster workload, not native frame delivery.
func BenchmarkCoverCarouselEdgePolish(b *testing.B) {
	for _, polished := range []bool{false, true} {
		b.Run(fmt.Sprint(polished), func(b *testing.B) {
			a, q := carouselFixture(false)
			d := deepGlassColors(ui.Hex("#262f45"), ui.Preferences{})
			d.action = white
			phase := float32(0)
			tt := ui.NewTesterWith(func(c *ui.Context) {
				width, side := float32(680), float32(160)
				stage := ui.Box(c).Size(width, 200).Clip()

				stage.Children(func() {
					for i := range 7 {
						offset := float32(i-3) + phase
						bmp := bitmap(a.art.getCover(q[i].Album.PicURL, 640, false))
						a.carouselCard(c, &q[i], bmp, d, width, side, offset, i, i, 3, q[3].ID, i != 3)
					}
				})
			}, 680, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: !polished}})
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				phase = float32(i%15) * .025
				tt.Frame()
				_ = tt.Image()
			}
		})
	}
}

// A recognizable stylized synthetic landscape rather than a palette or
// a single circle: navy skyline, amber sun, pink clouds and dark waves.
func TestCoverCarouselRecognizableArtwork(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricsVisualizer = coverCarouselMode
	a.settings.LyricsStyle = "focused"
	a.settings.LyricsLanguage = "off"
	a.nowPlaying = true
	a.npPane = paneLyrics
	src := "synthetic:carousel-complex-city"
	tr := spotify.Track{ID: "carousel-complex-city", Name: "After dusk", Album: spotify.Album{PicURL: src, Name: "City"}, Duration: 90000}
	const n = 240
	im := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			col := color.RGBA{31, 53, 102, 255}
			// Different clouds, a large sun and recognizably different towers.
			if y > 44 && y < 95 && ((x+y/5)%117) < 55 {
				col = color.RGBA{158, 86, 125, 255}
			}
			dx, dy := x-165, y-80
			if dx*dx+dy*dy < 34*34 {
				col = color.RGBA{240, 186, 87, 255}
			}
			towerTop := 110 + (x/20%4)*13
			if x%20 < 15 && y > towerTop && y < 190 {
				col = color.RGBA{14, 23, 48, 255}
				if y%12 < 4 && x%7 < 3 {
					col = color.RGBA{187, 135, 90, 255}
				}
			}
			if y >= 190 {
				col = color.RGBA{31, 88, 102, 255}
				if (x/4+y)%22 < 4 {
					col = color.RGBA{66, 139, 145, 255}
				}
			}
			im.SetRGBA(x, y, col)
		}
	}
	art := &artwork{bmp: ui.NewBitmap(im), tint: ui.Hex("#496baa"), matrixSource: shrink(im, 112)}
	a.pl.Cue([]spotify.Track{tr})
	a.art.original = activeOriginalArt{source: src, cover: art, finished: true}
	for _, sz := range []int{120, 320, 480, 640} {
		a.art.art[regularCoverRequest(src, sz)] = art
		a.art.art[regularCoverRequest(src, sz)+"#backdrop"] = art
	}
	a.pl.SetLyrics([]lyrics.Line{{At: time.Second, End: 8 * time.Second, Text: "Night lights turn slowly", Timed: true, Words: []lyrics.Word{{Text: "Night ", Start: time.Second, End: 2 * time.Second}, {Text: "lights ", Start: 2 * time.Second, End: 4 * time.Second}, {Text: "turn ", Start: 4 * time.Second, End: 6 * time.Second}, {Text: "slowly", Start: 6 * time.Second, End: 8 * time.Second}}}, {At: 10 * time.Second, End: 14 * time.Second, Text: "Morning waits"}})
	out := &findTestOutput{position: 3 * time.Second}
	a.pl.AttachFixtureOutput(out)
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) { builds++; a.pal = paletteFor(c.Theme()); a.nowPlayingView(c, false) }, 1280, 720, ui.TesterOptions{Dark: true, RefreshHz: 180})
	tt.Frame()
	line, ok := tt.Find("Night lights turn slowly")
	if !ok || line.W < 600 {
		t.Fatalf("lyrics did not open full-size: %v", line)
	}
	tt.Advance(100 * time.Millisecond)
	cached := art.carouselBackdrop
	if cached == nil {
		t.Fatal("missing cached recognizable art")
	}
	before := append([]byte(nil), tt.Image().Pix...)
	saveTestFrame(t, tt, "carousel-lyrics-recognizable-art.png")
	out.position = 7 * time.Second
	tt.Advance(100 * time.Millisecond)
	after := tt.Image()
	var pixelsChanged int
	for y := 90; y < 240; y++ {
		for x := 20; x < 260; x++ {
			i := y*after.Stride + x*4
			if string(before[i:i+4]) != string(after.Pix[i:i+4]) {
				pixelsChanged++
			}
		}
	}
	if art.carouselBackdrop != cached || pixelsChanged < 100 {
		t.Fatalf("art cache replaced or no background movement: %d changed background pixels", pixelsChanged)
	}
	t.Logf("art pan changed %d/36000 background-only pixels without rebuilding the blur", pixelsChanged)
	saveTestFrame(t, tt, "carousel-lyrics-recognizable-art-drift.png")
}

// Inspect the actual scene sent by the native UI renderer, not merely
// software frame times: transformed gradient clips force a full moving mask
// upload on D3D11. The cached edge variants must emit no alpha-mask clips
// and no bitmap-version changes after warm-up, in either physical direction.
func TestCoverCarouselRetainedEdgeResources(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, q := carouselFixture(lang == "ar")
			d := deepGlassColors(ui.Hex("#293049"), ui.Preferences{})
			d.action = white
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				order, at := a.pl.PlayOrder()
				a.coverCarouselStage(c, a.pl.Current(), a.nowPlayingCover(a.pl.Current().Album.PicURL), d, 680, 160, a.pl.Queue(), order, at, true)
			}, 680, 200, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: time.Unix(1000, 0)})
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			first, ok := tt.Find(q[3].Name)
			neighbor, found := tt.Find(q[4].Name)
			if !ok || !found || ((neighbor.X > first.X) != (lang == "en")) {
				t.Fatalf("logical order not mirrored %+v %+v", first, neighbor)
			}
			known := map[uint64]uint64{}
			var newBytes, updates, frames int
			read := func() {
				res, masks := tt.SceneImages()
				if masks != 0 {
					t.Fatalf("moving alpha-mask clip on actual scene: %d", masks)
				}
				for _, r := range res {
					if old, ok := known[r.ID]; ok {
						if old != r.Version {
							updates++
							t.Fatalf("bitmap %d version %d→%d", r.ID, old, r.Version)
						}
					} else {
						known[r.ID] = r.Version
						newBytes += r.Width * r.Height * 4
					}
				}
			}
			read()
			slide := func(i int) {
				a.pl.Jump(i)
				if a.pl.Playing() {
					a.pl.TogglePlay()
				}
				tt.Frame()
				read()
				start := builds
				for range 72 {
					tt.Advance(time.Second / 180)
					read()
				}
				n := builds - start
				if n < 33 || n > 37 {
					t.Fatalf("paced motion built %d frames instead of ~35", n)
				}
				frames += n
			}
			// Two warm-up slides introduce the real queue textures/variants.
			slide(4)
			slide(3)
			warmBytes := newBytes
			// Identical repeated trajectories must reuse every retained asset.
			for _, i := range []int{4, 3, 4, 3} {
				slide(i)
			}
			if updates != 0 || newBytes != warmBytes {
				t.Fatalf("repeated motion caused %d image version updates, %d bytes new", updates, newBytes-warmBytes)
			}
			t.Logf("%s: %d moving semantic builds; %d alpha masks, %d image updates, 0 bytes new after warm-up; initial bounded textures=%d bytes", lang, frames, 0, updates, warmBytes)
			saveTestFrame(t, tt, "carousel-retained-edge-"+lang+".png")
		})
	}
}
