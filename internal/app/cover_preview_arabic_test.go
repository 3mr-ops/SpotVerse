package app

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestArabicCoverPreviewReturnsToOriginalThumbnail(t *testing.T) {
	testLanguage(t, "ar")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Language = "ar"
	title := "لوجي (2026) Live"
	pl := &spotify.Playlist{ID: "spotify:album:fixture", Name: title, CoverURL: "test-cover"}
	const width, height = 900, 700
	v := ui.NewTester(func(c *ui.Context) {
		a.playlistHeader(c, pl, nil)
		a.coverPreviewLayer(c)
	}, width, height)
	v.SetDirection(ui.RightToLeft)
	v.Frame()
	thumb := l10n.T("Enlarge cover art")
	preview := l10n.T("Cover preview")
	rect := func(name string) ui.Rect {
		t.Helper()
		b, ok := v.Find(name)
		if !ok {
			t.Fatalf("%q missing", name)
		}
		return b
	}
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) <= 2 }
	same := func(a, b ui.Rect) bool { return near(a.X, b.X) && near(a.Y, b.Y) && near(a.W, b.W) && near(a.H, b.H) }
	origin := rect(thumb)
	click(t, v, thumb)
	v.Frame()
	if a.coverPreview.title != title || !same(a.coverPreview.origin, origin) {
		t.Fatalf("preview lost title or physical RTL anchor: %+v, want %v", a.coverPreview, origin)
	}
	if start := rect(preview); !same(start, origin) {
		t.Fatalf("opening begins at %v instead of thumbnail %v", start, origin)
	}
	v.Advance(350 * time.Millisecond)
	v.Frame()
	center := rect(preview)
	if center.X < 0 || center.Y < 0 || center.X+center.W > width || center.Y+center.H > height ||
		!near(center.X+center.W/2, width/2) || !near(center.Y+center.H/2, height/2) || center.W <= origin.W {
		t.Fatalf("preview not enlarged and centered within viewport: %v", center)
	}
	if err := v.RightClick(preview); err != nil {
		t.Fatal(err)
	}
	want := []string{l10n.T("Save image as."), l10n.T("Zoom in"), l10n.T("Zoom out")}
	for i, key := range []string{"Save image as.", "Zoom in", "Zoom out"} {
		if want[i] == key {
			t.Errorf("Arabic menu label untranslated: %q", key)
		}
	}
	if got := v.Menu(); !slices.Equal(got, want) {
		t.Fatalf("RTL menu %q, want %q", got, want)
	}
	if err := v.ChooseMenuItem(want[1]); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	if a.coverPreview.zoom <= 1 {
		t.Fatal("Arabic Zoom in did not act on the cover")
	}
	v.Key(0, ui.KeyEscape)
	v.Frame()
	if a.coverPreview.closing.IsZero() {
		t.Fatal("Escape did not initiate return")
	}
	v.Advance(290 * time.Millisecond)
	v.Frame()
	if nearOrigin := rect(preview); !same(nearOrigin, origin) {
		t.Fatalf("return ended near %v instead of original thumbnail %v", nearOrigin, origin)
	}
	v.Advance(40 * time.Millisecond)
	v.Frame()
	if a.coverPreview.open || !same(rect(thumb), origin) {
		t.Fatal("preview stuck open or RTL thumbnail shifted")
	}
}
