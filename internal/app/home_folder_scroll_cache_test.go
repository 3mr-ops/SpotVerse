package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
)

func homeFolderScrollFixture(home bool) (*app, *ui.Tester) {
	a := newTestApp()
	a.settings = defaultSettings()
	if home {
		a.route = route{page: pageHome}
	} else {
		a.route = route{page: pagePlaylistFolders}
	}
	folders, known := folderStackFixtures(a, false)
	var sample []playlistFolder
	for i := 0; i < 5; i++ {
		f := folders[0]
		f.ID = i + 1
		f.Name = fmt.Sprintf("Folder %d", i+1)
		sample = append(sample, f)
	}
	v := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		ui.Scroll(c).TrackScroll(&a.pageScroll).Children(func() {
			ui.Box(c).Height(450)
			ui.Row(c).Gap(12).Children(func() {
				for _, f := range sample {
					ui.Column(c.Key(f.ID)).Width(178).Children(func() { a.folderCard(c.Key("pin"), f, known, func() {}) })
				}
			})
			ui.Box(c).Height(500)
		})
	}, 1000, 510)
	v.SetDark(true)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	return a, v
}

func TestHomeFolderScrollCachePreservesAppearance(t *testing.T) {
	a, v := homeFolderScrollFixture(true)
	b, plain := homeFolderScrollFixture(false)
	for _, s := range []float32{0, 80, 170, 260, 350, 460, 350, 260} {
		a.pageScroll.Y = s
		b.pageScroll.Y = s
		v.Frame()
		plain.Frame()
		p, q := v.Image().Pix, plain.Image().Pix
		if len(p) != len(q) {
			t.Fatal("different render dimensions")
		}
		changed := 0
		for i := 0; i < len(p); i++ {
			d := int(p[i]) - int(q[i])
			if d < -4 || d > 4 {
				changed++
			}
		}
		if changed > len(p)/200 {
			t.Fatalf("scroll %.0f: cached visual differs beyond edge-compositing tolerance: %d / %d channels", s, changed, len(p))
		}
	}
	if a.folders.homeFolderAccelerated {
		t.Fatal("software renderer must not enable retained layers")
	}
	if len(a.art.busy) != 0 || len(b.art.busy) != 0 {
		t.Fatal("scroll triggered network artwork work")
	}
}

func BenchmarkHomeFolderShelfScroll(b *testing.B) {
	for _, home := range []bool{false, true} {
		b.Run(fmt.Sprintf("home=%t", home), func(b *testing.B) {
			a, v := homeFolderScrollFixture(home)
			a.pageScroll.Y = 260
			v.Frame()
			_ = v.Image()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := 0; j < 8; j++ {
					a.pageScroll.Y = float32(180 + 24*j)
					v.Frame()
					_ = v.Image()
				}
			}
		})
	}
}
