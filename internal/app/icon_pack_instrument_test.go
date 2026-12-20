package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestInstrumentPanelSourceAndLookup(t *testing.T) {
	// Verify the four primary transport states and the remaining panel inventory
	// use independent symbols, but a fixed external mark remains intact.
	if got := len(instrumentMarks); got != 44 {
		t.Fatalf("%d marks, want 44", got)
	}
	seen := map[*ui.SVG]bool{}
	for source, mark := range instrumentMarks {
		if mark == nil || seen[mark] || mark == source || iconForPack("instrument", source) != mark || mark == iconForPack("studio-line", source) || mark == iconForPack("rounded", source) {
			t.Fatal("missing or reused instrument mark")
		}
		seen[mark] = true
	}
	if iconForPack("instrument", artistInstagramIcon) != artistInstagramIcon {
		t.Fatal("unknown mark replaced")
	}
	var selected *ui.SVG
	if got := testing.AllocsPerRun(30, func() { selected = iconForPack("instrument", iconNext) }); got != 0 || selected != instrumentMarks[iconNext] {
		t.Fatalf("icon resolver allocs=%g", got)
	}
}

func TestInstrumentPanelTransportGeometry(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			old := i18n.Locale()
			i18n.SetLocaleFunc(func() string { return lang })
			t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return old }) })
			if lang == "ar" && l10n.T("Instrument Panel") == "Instrument Panel" {
				t.Fatal("Arabic pack title missing")
			}
			play, next := l10n.T("Play"), l10n.T("Next")
			pack := ""
			clicks := [2]int{}
			builds := 0
			panel := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				theme := *c.Theme()
				theme.IconPack = pack
				c.SetTheme(&theme)
				ui.Row(c).Width(160).Background(ui.Hex("#101010")).Children(func() {
					iconButton(c.Key("play"), iconPlay, 22, ui.Hex("#f0f0f0"), play).OnClick(func() { clicks[0]++ })
					iconButton(c.Key("next"), iconNext, 22, ui.Hex("#f0f0f0"), next).OnClick(func() { clicks[1]++ })
				})
			}, 160, 52, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				panel.SetDirection(ui.RightToLeft)
			}
			a, ok := panel.Find(play)
			if !ok {
				t.Fatal("missing play button")
			}
			b, ok := panel.Find(next)
			if !ok || a == b {
				t.Fatal("missing distinct next button")
			}
			before := bytes.Clone(panel.Image().Pix)
			pack = "instrument"
			panel.Frame()
			if got, ok := panel.Find(play); !ok || got != a {
				t.Fatal("play hit box changed")
			}
			if got, ok := panel.Find(next); !ok || got != b {
				t.Fatal("next hit box changed")
			}
			if bytes.Equal(before, panel.Image().Pix) {
				t.Fatal("instrument art didn't visibly replace transport")
			}
			for _, name := range []string{next, play} {
				if err := panel.Click(name); err != nil {
					t.Fatal(err)
				}
			}
			if clicks != [2]int{1, 1} {
				t.Fatalf("wrong actions: %v", clicks)
			}
			panel.Move(156, 49)
			panel.Frame()
			panel.Advance(time.Second)
			settled := builds
			panel.Advance(time.Second)
			if builds != settled {
				t.Fatal("idle instrument transport scheduled new frames")
			}
		})
	}
}

// The shared appearance pack reaches launcher/navigation, player tools,
// window controls, the device popup, and list actions independent of theme.
func TestPackMajorSurfaceGlyphsAreDistinct(t *testing.T) {
	for name, glyph := range map[string]*ui.SVG{
		"settings": iconSettings, "library-calendar": iconDaily, "devices": iconDevice,
		"favorites": iconHeartFill, "lyrics-overlay": iconDesk, "visualizer": iconSpectrum,
		"add-to-collection": iconPlus, "window-mini": iconMini, "window-full": iconFullScreen,
	} {
		t.Run(name, func(t *testing.T) {
			seen := map[*ui.SVG]bool{glyph: true}
			for _, pack := range []string{"instrument", "studio-line", "rounded"} {
				variant := iconForPack(pack, glyph)
				if variant == nil || seen[variant] {
					t.Fatalf("%s didn't change %s independently", pack, name)
				}
				seen[variant] = true
			}
		})
	}
}
