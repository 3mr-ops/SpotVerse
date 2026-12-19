package app

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"vinyl/internal/spotify"
)

// An animated WebP cover, as some playlists have, shows its first frame,
// in the bitmap too, which decodes its data again once it drops its pixels.
func TestAnimatedWebPCover(t *testing.T) {
	b, err := os.ReadFile("testdata/animated.webp")
	if err != nil {
		t.Fatal(err)
	}
	bmp, img, err := decodeArt(b, 0)
	if err != nil {
		t.Fatal(err)
	}
	if r := img.Bounds(); r.Dx() != 24 || r.Dy() != 24 {
		t.Errorf("first frame is %v, want 24×24", r)
	}
	if w, h := bmp.Size(); w != 24 || h != 24 {
		t.Errorf("bitmap is %d×%d, want 24×24", w, h)
	}
}

// A cover larger than the size asked for is shrunk to it, keeping its
// shape and preserving transparency, without ever inventing extra pixels.
func TestCoverShrunkToSizeAsked(t *testing.T) {
	encode := func(img image.Image, enc func(io.Writer, image.Image) error) []byte {
		var buf bytes.Buffer
		if err := enc(&buf, img); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	photo := image.NewRGBA(image.Rect(0, 0, 640, 480))
	draw.Draw(photo, photo.Bounds(), image.NewUniform(color.RGBA{200, 40, 60, 255}), image.Point{}, draw.Src)
	b := encode(photo, func(w io.Writer, m image.Image) error { return jpeg.Encode(w, m, nil) })
	bmp, img, err := decodeArt(b, 400)
	if err != nil {
		t.Fatal(err)
	}
	if w, h := bmp.Size(); w != 400 || h != 300 || img.Bounds().Dx() != 400 {
		t.Errorf("shrunk to %d×%d (image %v), want 400×300", w, h, img.Bounds())
	}
	if bmp, _, _ := decodeArt(b, 800); bmp == nil {
		t.Fatal("no bitmap")
	} else if w, _ := bmp.Size(); w != 640 {
		t.Errorf("enlarged to %d, want it left at 640", w)
	}
	clear := image.NewNRGBA(image.Rect(0, 0, 640, 640))
	clear.SetNRGBA(1, 1, color.NRGBA{255, 0, 0, 255})
	bmp, img, err = decodeArt(encode(clear, png.Encode), 400)
	if err != nil {
		t.Fatal(err)
	}
	if w, _ := bmp.Size(); w != 400 {
		t.Errorf("transparent cover size %d, want 400", w)
	}
	if _, _, _, a := img.At(200, 200).RGBA(); a != 0 {
		t.Fatal("cover transparency lost")
	}
}

// Covers not asked for in a while go, so that a long session does not
// keep every cover it showed; the ones still showing stay.
func TestArtCacheDropsUnusedCovers(t *testing.T) {
	now := time.Unix(1e9, 0)
	c := newArtCache(func(func()) {})
	c.now, c.swept = func() time.Time { return now }, now
	c.art["shown"] = &artwork{used: now}
	c.art["gone"] = &artwork{used: now}
	for range 6 {
		now = now.Add(time.Minute)
		c.get("shown", false)
	}
	if _, ok := c.art["gone"]; ok {
		t.Error("kept a cover not asked for in 6 minutes")
	}
	if _, ok := c.art["shown"]; !ok {
		t.Error("dropped a cover asked for every minute")
	}
}

// A missing or undecodable master still shows the standard art.
func TestArtworkFallsBackFromOriginal(t *testing.T) {
	const prefix = "https://i.scdn.co/image/ab67616d0000"
	const id = "4cacd8997b3641fca4bbff99"
	source := prefix + "b273" + id
	var got []string
	var standard bytes.Buffer
	photo := image.NewRGBA(image.Rect(0, 0, 640, 640))
	draw.Draw(photo, photo.Bounds(), image.NewUniform(color.RGBA{20, 40, 60, 255}), image.Point{}, draw.Src)
	if err := jpeg.Encode(&standard, photo, nil); err != nil {
		t.Fatal(err)
	}
	oldClient := spotify.Client
	spotify.Client = &http.Client{Transport: artRoundTrip(func(r *http.Request) (*http.Response, error) {
		got = append(got, r.URL.String())
		body := standard.Bytes()
		if strings.Contains(r.URL.Path, "000082c1") {
			body = []byte("not an image")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body))}, nil
	})}
	defer func() { spotify.Client = oldClient }()
	bmp, _, err := loadArt(t.TempDir(), spotify.Sized(source, 1400), source)
	if err != nil {
		t.Fatal(err)
	}
	if w, h := bmp.Size(); w != 640 || h != 640 {
		t.Fatalf("fallback bitmap %dx%d, want unchanged 640x640", w, h)
	}
	if len(got) != 2 || got[0] != prefix+"82c1"+id || got[1] != source {
		t.Fatalf("unexpected cover requests: %v", got)
	}
}

type artRoundTrip func(*http.Request) (*http.Response, error)

func (f artRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Small images remain small even on a dense screen, while a large HiDPI
// cover asks for a real CDN source above the standard 640 pixels.
func TestArtPixelsTracksPhysicalDisplay(t *testing.T) {
	if got := artPixels(32, 2); got != 64 {
		t.Fatalf("HiDPI thumbnail requested %d pixels", got)
	}
	if got := artPixels(440, 2); got != 1024 {
		t.Fatalf("HiDPI album requested %d pixels", got)
	}
	if got := artPixels(1300, 4); got != 2304 {
		t.Fatalf("texture bound requested %d pixels", got)
	}
}

// Rapidly scrolling past hundreds of covers while the workers are occupied
// must not queue hundreds of stale jobs ahead of the new viewport.
func TestArtworkCacheSkipsOffscreenBacklog(t *testing.T) {
	posted := make(chan func(), 1)
	c := newArtCache(func(fn func()) { posted <- fn })
	c.dir = t.TempDir()
	for range cap(c.sem) {
		c.sem <- struct{}{}
	}
	for i := range 500 {
		c.get("https://i.scdn.co/image/offscreen"+strconv.Itoa(i), false)
	}
	if got := len(c.busy); got != 0 {
		t.Fatalf("%d stale covers queued while the workers were full", got)
	}

	// Simulate a worker finishing, then redraw into a different viewport.
	<-c.sem
	const visible = "https://i.scdn.co/image/synthetic-visible"
	fixture, err := os.ReadFile("testdata/animated.webp")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(coverFile(c.dir, visible), fixture, 0600); err != nil {
		t.Fatal(err)
	}
	c.get(visible, false)
	select {
	case complete := <-posted:
		complete()
	case <-time.After(5 * time.Second):
		t.Fatal("the current viewport did not use the free worker")
	}
	if a := c.get(visible, false); a == nil || a.bmp == nil {
		t.Fatal("the visible cover didn't load")
	}
}
