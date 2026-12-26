package app

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

const (
	testArtPrefix = "https://i.scdn.co/image/ab67616d0000"
	testArtID     = "4cacd8997b3641fca4bbff99"
)

func nowPlayingFixtureJPEG(t *testing.T, size int, fill color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func nowPlayingFixtureResponse(data []byte) *http.Response {
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(data))}
}

// Selection compares real dimensions if Spotify's master and supplied
// source differ, and does not invent pixels when the master is smaller.
func TestNowPlayingSelectsHighestGenuineCover(t *testing.T) {
	oneFive := nowPlayingFixtureJPEG(t, 1500, color.RGBA{150, 25, 25, 255})
	two := nowPlayingFixtureJPEG(t, 2000, color.RGBA{25, 25, 150, 255})
	old := spotify.Client
	defer func() { spotify.Client = old }()
	spotify.Client = &http.Client{Transport: artRoundTrip(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.Path, "000082c1") {
			return nowPlayingFixtureResponse(oneFive), nil
		}
		return nowPlayingFixtureResponse(two), nil
	})}
	for _, tc := range []struct {
		source string
		want   int
	}{{testArtPrefix + "b273" + testArtID, 1500}, {testArtPrefix + "91ff" + testArtID, 2000}} {
		a, _ := loadNowPlayingCover(context.Background(), "", tc.source)
		if a == nil {
			t.Fatal("original not loaded")
		}
		if w, h := a.bmp.Size(); w != tc.want || h != tc.want {
			t.Fatalf("%dx%d instead of real %dx%d source", w, h, tc.want, tc.want)
		}
	}
}

// Render the actual Now Playing view, change visualizers and Fog, and
// confirm both the mask's pixels and the single original's lifetime.
func TestNowPlayingArtworkPromotionRendersAndReusesMaster(t *testing.T) {
	source := testArtPrefix + "b273" + testArtID
	master := nowPlayingFixtureJPEG(t, 2000, color.RGBA{205, 26, 34, 255})
	regular := nowPlayingFixtureJPEG(t, 640, color.RGBA{30, 56, 200, 255})
	old := spotify.Client
	defer func() { spotify.Client = old }()
	var originals atomic.Int32
	spotify.Client = &http.Client{Transport: artRoundTrip(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.Path, "000082c1") {
			originals.Add(1)
			return nowPlayingFixtureResponse(master), nil
		}
		return nowPlayingFixtureResponse(regular), nil
	})}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.GlassIntensity = 0
	a.settings.LyricsTheme = "dark"
	a.nowPlaying = true
	a.npPane = paneLyrics
	a.settings.LyricsVisualizer = "artwork-wash"
	a.pl.Cue([]spotify.Track{{ID: "lyric-song", Name: "Song", Album: spotify.Album{PicURL: source}, Duration: 200000}})
	posted := make(chan func(), 64)
	a.art = newArtCache(func(fn func()) { posted <- fn })
	c := a.art
	base, baseImage, err := decodeArt(regular, 640)
	if err != nil {
		t.Fatal(err)
	}
	pal := paletteOf(baseImage)
	c.art[regularCoverRequest(source, 640)+"#backdrop"] = &artwork{bmp: base, pal: &pal, tint: pal.c1}
	view := ui.NewTester(a.view, 1140, 860)
	view.Frame()
	view.Advance(time.Second)
	view.Frame()
	if p := view.Image().RGBAAt(130, 405); p.B <= p.R+30 {
		t.Fatalf("expected a blue loading fallback inside wash, got %+v", p)
	}
	deadline := time.After(4 * time.Second)
	for c.original.cover == nil {
		select {
		case fn := <-posted:
			fn()
		case <-deadline:
			t.Fatal("original art timed out")
		}
	}
	promoted := c.original.cover
	view.Frame()
	if p := view.Image().RGBAAt(130, 405); p.R <= p.B+30 {
		t.Fatalf("rendered wash never promoted to the red original: %+v", p)
	}
	if w, h := promoted.bmp.Size(); w != 2000 || h != 2000 {
		t.Fatalf("unexpected promoted size %dx%d", w, h)
	}
	for _, mode := range []string{"album", "turntable", "spectrum", "cassette", "artwork-wash"} {
		a.settings.LyricsVisualizer = mode
		a.settings.Fog = !a.settings.Fog
		view.Frame()
		if a.npArt != promoted || c.original.cover != promoted {
			t.Fatalf("%s discarded the active original", mode)
		}
	}
	a.npPane = paneStage
	view.Frame()
	if a.npArt != promoted {
		t.Fatal("Stage art discarded its original")
	}
	if originals.Load() != 1 {
		t.Fatalf("loaded %d originals while switching modes", originals.Load())
	}
	a.nowPlaying = false
	view.Frame()
	view.Advance(time.Second)
	view.Frame()
	if c.original.cover != nil || c.original.source != "" || a.npArt == promoted {
		t.Fatal("original stayed referenced after Now Playing closed")
	}
}

// A transient original request is remembered rather than retried on each
// frame and its delayed retry is canceled when Now Playing closes.
func TestNowPlayingOriginalFailureDoesNotHammerCDN(t *testing.T) {
	old := spotify.Client
	defer func() { spotify.Client = old }()
	var requests atomic.Int32
	spotify.Client = &http.Client{Transport: artRoundTrip(func(req *http.Request) (*http.Response, error) {
		requests.Add(1)
		return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	})}
	posted := make(chan func(), 8)
	c := newArtCache(func(fn func()) { posted <- fn })
	source := testArtPrefix + "b273" + testArtID
	c.nowPlayingOriginal(source)
	select {
	case fn := <-posted:
		fn()
	case <-time.After(time.Second):
		t.Fatal("original failure not delivered")
	}
	for range 50 {
		if c.nowPlayingOriginal(source) != nil {
			t.Fatal("failed result showed an original")
		}
	}
	if requests.Load() != 1 || c.original.retry == nil {
		t.Fatal("original failure wasn't backed off")
	}
	c.nowPlayingOriginal("")
	if c.original.retry != nil || c.original.source != "" {
		t.Fatal("close did not clear pending retry")
	}
}
