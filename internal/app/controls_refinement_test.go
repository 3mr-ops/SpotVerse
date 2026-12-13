package app

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestSidebarResizeAndCollapsedAlignment(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	tt := ui.NewTester(a.view, 1200, 820)
	tt.Frame()
	edge, ok := tt.Find("Drag to resize the sidebar")
	if !ok {
		t.Fatal("sidebar has no resize grip")
	}
	x, y := edge.X+edge.W/2, edge.Y+edge.H/2
	tt.Press(x, y)
	tt.Move(x+105, y)
	tt.Frame()
	tt.Release(x+105, y)
	tt.Frame()
	if a.settings.SidebarWidth < 300 {
		t.Fatalf("drag left width at %.0f", a.settings.SidebarWidth)
	}
	click(t, tt, "Collapse sidebar")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	search, searchOK := tt.Find("Search")
	home, homeOK := tt.Find("Made for you")
	if !searchOK || !homeOK || math.Abs(float64(search.X+search.W/2-home.X-home.W/2)) > 1 {
		t.Fatalf("collapsed icons are misaligned: search %v; home %v", search, home)
	}
	click(t, tt, "Expand sidebar")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if a.sidebarSize() != a.settings.SidebarWidth {
		t.Fatal("expanding lost the resized width")
	}
}

func TestMiniVolumeWheelOnSpeaker(t *testing.T) {
	testLanguage(t, "en")
	a, _, _ := playingApp()
	a.volume = 0.50
	tt := ui.NewTester(a.miniView, 368, 104)
	tt.Frame()
	mute, ok := tt.Find("Volume")
	if !ok {
		t.Fatal("no mini-player volume button")
	}
	tt.Scroll(mute.X+mute.W/2, mute.Y+mute.H/2, 0, -120)
	tt.Frame()
	if a.volume <= 0.50 {
		t.Fatalf("scroll on the mini speaker left volume at %g", a.volume)
	}
}

func TestFeaturedArtistHasVisibleHoverUnderline(t *testing.T) {
	a := newTestApp()
	ink, hover := ui.RGB(30, 30, 30), ui.RGB(225, 20, 70)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Children(func() {
			a.artistLinks(c, []spotify.Artist{{ID: "lead", Name: "Lead artist"}, {Name: "Featured artist"}}, 15, ink, hover)
		})
	}, 360, 120)
	tt.Frame()
	feature, ok := tt.Find("Featured artist")
	if !ok {
		t.Fatal("featured artist has no hover target")
	}
	tt.Move(feature.X+feature.W/2, feature.Y+feature.H/2)
	tt.Frame()
	saveTestFrame(t, tt, "featured-artist-hover.png")
	img := tt.Image()
	for y := int(feature.Y+feature.H) - 4; y < int(feature.Y+feature.H); y++ {
		active := 0
		for x := int(feature.X + 3); x < int(feature.X+feature.W)-3; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r > 45000 && g < 18000 && b < 27000 {
				active++
			}
		}
		if active > int(feature.W)/2 {
			return
		}
	}
	t.Fatalf("no visible underline on hovered featured artist at %v", feature)
}

// A quieter copy of the same signal should produce the same spectrum, and silence stays flat.
func TestSpectrumNormalizesVolume(t *testing.T) {
	loud := [4]float64{12, 4, 2, 1}
	quiet := loud
	for i := range quiet {
		quiet[i] *= 0.0004
	}
	var loudRef, quietRef float64
	a := normalizedSpectrum(loud, 480, 48000, &loudRef)
	b := normalizedSpectrum(quiet, 480, 48000, &quietRef)
	if a != b || a[0] <= a[1] {
		t.Fatalf("same mix at different volumes: %v and %v", a, b)
	}
	for i := 0; i < 250; i++ {
		b = normalizedSpectrum(quiet, 480, 48000, &loudRef)
	}
	if b[0] < a[0]-0.03 {
		t.Fatalf("meter did not adapt to a volume change: %v vs %v", b, a)
	}
	if got := normalizedSpectrum([4]float64{}, 480, 48000, &loudRef); got != ([4]float32{}) {
		t.Fatalf("silence moved the meter: %v", got)
	}
}
