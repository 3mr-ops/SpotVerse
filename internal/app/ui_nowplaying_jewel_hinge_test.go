package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func jewelActualHingeFixture(cache bool) (*app, func(*ui.Context)) {
	a, _ := jewelPlaylistFixture(false)
	tr := a.pl.Current()
	book := a.jewelBook(tr)
	d := jewelCaseColors(ui.RGB(92, 126, 180), ui.Preferences{})
	// Use the real booklet component (full actual playlist detail and
	// virtualized list), not a painted approximation of its contents.
	return a, func(c *ui.Context) {
		ui.Row(c).Fill().Background(d.bed).Center().Children(func() {
			book = a.jewelBook(a.pl.Current())
			a.jewelLid(c, tr, book, d, 490, cache)
		})
	}
}

func BenchmarkJewelCaseActualHingeOpening(b *testing.B) {
	for _, cache := range []bool{false, true} {
		name := "direct"
		if cache {
			name = "retained"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_, view := jewelActualHingeFixture(cache)
				v := ui.NewTesterWith(view, 1000, 700, ui.TesterOptions{RefreshHz: 90})
				v.Advance(480 * time.Millisecond)
			}
		})
	}
}

func TestJewelCaseHingeRetainedNativeInteraction(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, view := jewelActualHingeFixture(true)
			v := ui.NewTesterWith(view, 1000, 700, ui.TesterOptions{RefreshHz: 90})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			// The actual hinge still exists at half its unchanged 440ms duration,
			// then ends with the original fully readable, clickable booklet.
			v.Advance(220 * time.Millisecond)
			saveTestFrame(t, v, "jewel-hinge-mid-"+lang+".png")
			var jump = -1
			a.pl.Control = func(kind string, value any) bool {
				if kind == "jump" {
					jump = value.(int)
				}
				return true
			}
			v.Advance(280 * time.Millisecond)
			v.Frame()
			label := l10n.T("Playlist tracks")
			if _, ok := v.Find(label); !ok {
				t.Fatal("booklet content lost while caching hinge")
			}
			click(t, v, a.pl.Queue()[1].Name)
			if jump != 1 {
				t.Fatalf("real track click lost after hinge: %d", jump)
			}
			v.Advance(100 * time.Millisecond)
			v.Frame()
			if v.FramePending() {
				t.Fatal("hinge did not settle")
			}
			saveTestFrame(t, v, "jewel-hinge-settled-"+lang+".png")
		})
	}
}

func TestJewelCaseHingeSettledExact(t *testing.T) {
	_, old := jewelActualHingeFixture(false)
	_, fixed := jewelActualHingeFixture(true)
	t0 := time.Unix(1200, 0)
	a := ui.NewTesterWith(old, 1000, 700, ui.TesterOptions{RefreshHz: 90, Now: t0})
	b := ui.NewTesterWith(fixed, 1000, 700, ui.TesterOptions{RefreshHz: 90, Now: t0})
	a.Advance(500 * time.Millisecond)
	b.Advance(500 * time.Millisecond)
	a.Frame()
	b.Frame()
	x, y := a.Image(), b.Image()
	if x.Bounds() != y.Bounds() || !bytes.Equal(x.Pix, y.Pix) {
		t.Fatal("cached hinge changed fully settled booklet pixels")
	}
}

// The physical lid follows the same duration, easing and final geometry
// at the display's 90 Hz divisor; a 180 Hz screen must not rebuild its
// booklet and full view twice as often merely because it can.
func TestJewelCaseHingePacedMotion180Hz(t *testing.T) {
	saved := jewelHingeMotion
	defer func() { jewelHingeMotion = saved }()
	var count [2]int
	for i, fps := range []float32{0, activePaintFPS} {
		jewelHingeMotion.PacedFPS = fps
		_, view := jewelActualHingeFixture(true)
		tt := ui.NewTesterWith(func(c *ui.Context) {
			count[i]++
			view(c)
		}, 600, 540, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1200, 0)})
		tt.Advance(550 * time.Millisecond)
		tt.Frame()
		if _, ok := tt.Find(l10n.T("Playlist tracks")); !ok {
			t.Fatal("opening no longer settles to the real booklet")
		}
		before := count[i]
		tt.Advance(time.Second)
		if tt.FramePending() || count[i] != before {
			t.Fatal("hinge did not idle")
		}
	}
	if count[1] >= count[0]*2/3 || count[1] < 35 {
		t.Fatalf("expected near half the semantic builds, got full=%d paced=%d", count[0], count[1])
	}
	t.Logf("full 180 Hz = %d builds; paced 90 Hz = %d builds", count[0], count[1])
}
