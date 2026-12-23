//go:build windows

package app

import (
	"crypto/sha256"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestTaskbarThemeConceptsIndependent(t *testing.T) {
	if len(taskbarConcepts) != 12 || len(taskbarThemes) != 20 {
		t.Fatalf("want 12 new appearances and 20 total, got %d / %d", len(taskbarConcepts), len(taskbarThemes))
	}
	ids := map[string]bool{}
	for _, theme := range taskbarThemes {
		if ids[theme.id] {
			t.Fatalf("duplicate taskbar ID: %q", theme.id)
		}
		ids[theme.id] = true
	}
	for _, spec := range taskbarConcepts {
		first := taskbarWidgetColors(spec.id, "theme-default", "", ui.Hex("#FF0000"))
		second := taskbarWidgetColors(spec.id, "theme-default", "", ui.Hex("#00FF00"))
		if first != second || first.button != ui.Hex(spec.accent) {
			t.Fatalf("theme preset coupled to track: %s", spec.id)
		}
		custom := taskbarWidgetColors(spec.id, "theme-default", "#3479D9", ui.Hex("#FF0000"))
		if custom.accent != ui.Hex("#3479D9") || custom.body == first.body || custom.surface == first.surface || custom.edge == first.edge {
			t.Fatalf("explicit color did not tint all surfaces: %s", spec.id)
		}
	}
}

func TestTaskbarThemeConceptsRealRenderer(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "fixture", Name: "Track title", Duration: 180000}})
	seenHorizontal := map[[32]byte]string{}
	seenVertical := map[[32]byte]string{}
	for _, spec := range taskbarConcepts {
		t.Run(spec.id, func(t *testing.T) {
			a.settings.TaskbarTheme = spec.id
			a.settings.TaskbarPalette = "theme-default"
			for _, mode := range []string{"", "minimal", "timeline"} {
				a.settings.TaskbarMode = mode
				for _, vertical := range []bool{false, true} {
					w, h := 368, 46
					f := a.taskbarView
					if vertical {
						w, h = 46, 368
						f = a.sideTaskbarView
					}
					view := ui.NewTester(f, w, h)
					view.Frame()
					var last float32
					for _, name := range []string{"Previous", "Play/Pause", "Next", "Volume", "Settings"} {
						r, ok := view.Find(name)
						if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > float32(w) || r.Y+r.H > float32(h) || r.W <= 0 || r.H <= 0 {
							t.Fatalf("%s %t %s: out of bounds %v", mode, vertical, name, r)
						}
						start, end := r.X, r.X+r.W
						if vertical {
							start, end = r.Y, r.Y+r.H
						}
						if start < last {
							t.Fatalf("%s %t %s overlaps: %v", mode, vertical, name, r)
						}
						last = end
					}
					if mode == "" {
						suffix := "horizontal"
						if vertical {
							suffix = "vertical"
						}
						saveTestFrame(t, view, spec.id+"-"+suffix+".png")
						hash := sha256.Sum256(view.Image().Pix)
						seen := seenHorizontal
						if vertical {
							seen = seenVertical
						}
						if prev, ok := seen[hash]; ok {
							t.Fatalf("duplicate visual with %s", prev)
						}
						seen[hash] = spec.id
					}
				}
			}
			for _, dims := range [][2]int{{164, 23}, {46, 220}} {
				f := a.taskbarView
				if dims[0] < dims[1] {
					f = a.sideTaskbarView
				}
				a.settings.TaskbarMode = ""
				view := ui.NewTester(f, dims[0], dims[1])
				view.Frame()
				for _, name := range []string{"Previous", "Play/Pause", "Next", "Settings"} {
					r, ok := view.Find(name)
					if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > float32(dims[0]) || r.Y+r.H > float32(dims[1]) {
						t.Fatalf("compact %v %s: out of bounds %v", dims, name, r)
					}
				}
			}
		})
	}
}

func TestTaskbarThemeConceptsSelectionDoesNotChangeApp(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = "carbon"
	original := a.settings.AppTheme
	a.settingsSection = settingsTaskbar
	a.open(route{page: pageSettings})
	view := ui.NewTester(a.view, 1160, 850)
	view.Frame()
	if err := view.Click("Theme appearances"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("Metallic Chrome"); err != nil {
		t.Fatal(err)
	}
	if a.settings.TaskbarTheme != "theme-chrome" || a.settings.AppTheme != original {
		t.Fatalf("appearance selection modified app theme: %q / %q", a.settings.TaskbarTheme, a.settings.AppTheme)
	}
	view.Frame()
	a.settings.AppTheme = "simple"
	view.Frame()
	if a.settings.TaskbarTheme != "theme-chrome" {
		t.Fatal("app theme change changed selected taskbar appearance")
	}
}

func TestTaskbarThemeConceptFullColorPalette(t *testing.T) {
	for _, spec := range taskbarConcepts {
		a := taskbarWidgetColors(spec.id, "cover", "", ui.Hex("#E44555"))
		b := taskbarWidgetColors(spec.id, "cover", "", ui.Hex("#3979EA"))
		if a.surface == b.surface || a.body == b.body || a.edge == b.edge || a.button == b.button || !a.tinted || !b.tinted {
			t.Fatalf("cover palette did not change each surface of %s", spec.id)
		}
		for _, s := range []taskbarStyle{a, b} {
			if d := taskbarLuma(s.body) - taskbarLuma(ui.Hex(spec.body)); d < -2 || d > 2 {
				t.Fatalf("changed %s tone hierarchy: %.2f", spec.id, d)
			}
		}
	}
}

func TestNothingTaskbarOverlayFadesLeft(t *testing.T) {
	for _, dims := range [][2]int{{368, 46}, {46, 368}} {
		vertical := dims[1] > dims[0]
		v := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#161616")).DrawOver(func(p *ui.Painter, r ui.Rect) { drawConceptTaskbarOverlay(p, r, "theme-nothing", 10) })
		}, dims[0], dims[1])
		v.Frame()
		im := v.Image()
		var left, right int
		for y := 5; y < dims[1]-5; y++ {
			for x := 5; x < dims[0]-5; x++ {
				p := im.RGBAAt(x, y)
				axis, span := x, dims[0]
				if vertical {
					axis, span = y, dims[1]
				}
				if axis < span/4 {
					left += max(0, int(p.R)-22)
				}
				if axis >= 3*span/4 {
					right += max(0, int(p.R)-22)
				}
			}
		}
		if right <= 5*max(1, left) {
			t.Fatalf("dot sweep did not fade to leading edge (%v): %d vs %d", dims, left, right)
		}
	}
}
