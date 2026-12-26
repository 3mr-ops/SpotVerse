//go:build windows

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestTaskbarLyricsFontScriptFallback(t *testing.T) {
	// Explicit escapes keep this a genuine Arabic/CJK fixture on any console.
	arabic := "\u062f\u0639 \u0627\u0644\u0645\u0648\u0633\u064a\u0642\u0649 \u062a\u0639\u0632\u0641"
	cjk := "\u97f3\u697d\u3092\u8074\u304f"
	id, content := "doto", "Music bright tonight"
	short := float32(42)
	var picked taskbarLyricTypeface
	tt := ui.NewTester(func(c *ui.Context) { picked = taskbarLyricsTypeface(c, id, content, short) }, 360, 42)
	tt.Frame()
	if !strings.HasPrefix(picked.family, carbonDisplayFamily) || picked.scale <= 1 {
		t.Fatalf("actual Doto not registered: %+v", picked)
	}
	for _, text := range []string{arabic, cjk, "Hello " + arabic} {
		content = text
		tt.Frame()
		if strings.Contains(picked.family, carbonDisplayFamily) || !strings.Contains(picked.family, appFontJapanese) {
			t.Fatalf("unsupported script lost fallback: %q %+v", text, picked)
		}
	}
	content = "Music"
	short = 23
	tt.Frame()
	if strings.Contains(picked.family, carbonDisplayFamily) {
		t.Fatal("tiny dots should use readable family")
	}
	short = 42
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	tt.Frame()
	if strings.Contains(picked.family, carbonDisplayFamily) {
		t.Fatal("high contrast used tiny dotted face")
	}
	for _, mode := range []string{"editorial", "mono"} {
		id = mode
		content = arabic
		tt.Frame()
		glyphs := ui.Shape(arabic, ui.Font{Family: picked.family, Size: 16, Weight: 650, Lang: "ar"})
		rtl := false
		for _, g := range glyphs {
			rtl = rtl || g.RTL
		}
		if !rtl || len(glyphs) < 3 {
			t.Fatalf("%s did not shape real Arabic: %v", mode, glyphs)
		}
	}
	id = ""
	tt.Frame()
	if picked.family != "" || picked.scale != 1 {
		t.Fatal("default changed inherited typeface")
	}
}

func TestTaskbarLyricsFontRenderedMatrix(t *testing.T) {
	line := taskbarTimedFixture("Music bright tonight")
	id := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.Root().Background(ui.Hex("#30343A")).Center()
		drawTaskbarLyric(c, line, 3*time.Second, 1, 360, 42, "velvet", "focus", id, taskbarLyricArtwork{})
	}, 360, 42)
	tt.Frame()
	defaultPixels := bytes.Clone(tt.Image().Pix)
	id = "unknown-imported-style"
	tt.Frame()
	if !bytes.Equal(defaultPixels, tt.Image().Pix) {
		t.Fatal("unknown font did not preserve default pixels")
	}
	var distinct = map[string][]byte{}
	for _, option := range taskbarLyricFonts {
		id = option.id
		tt.Frame()
		im := tt.Image()
		bright := 0
		for y := 0; y < 42; y++ {
			for x := 0; x < 360; x++ {
				p := im.RGBAAt(x, y)
				if p.R > 200 && p.G > 200 && p.B > 200 {
					bright++
				}
			}
		}
		if bright < 4 || !tt.HasText("bright") {
			t.Fatalf("lost sung word using %s: bright=%d labels=%v", option.label, bright, tt.Texts())
		}
		distinct[id] = bytes.Clone(im.Pix)
		saveTestFrame(t, tt, fmt.Sprintf("taskbar-font-%s.png", id))
	}
	for _, pair := range [][2]string{{"geist", "editorial"}, {"mono", "editorial"}, {"doto", "geist"}, {"inter", "mono"}} {
		if bytes.Equal(distinct[pair[0]], distinct[pair[1]]) {
			t.Fatalf("actual render indistinguishable: %v", pair)
		}
	}
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "fixture-lyrics-font"}})
	a.settings.TaskbarLyricsPresentation = "signal"
	a.settings.TaskbarLyricsBackground = "velvet"
	for _, tc := range []struct {
		name, text string
		dir        ui.Direction
	}{{"ar", "\u062f\u0639 \u0627\u0644\u0645\u0648\u0633\u064a\u0642\u0649 \u062a\u0639\u0632\u0641 \u0627\u0644\u0622\u0646", ui.LeftToRight}, {"ja", "\u97f3\u697d \u3092 \u8074\u304f", ui.RightToLeft}} {
		l := taskbarTimedFixture(tc.text)
		a.pl.SetLyrics([]lyrics.Line{l})
		a.pl.Hold(3 * time.Second)
		parts, active := taskbarWordPieces(l, 3*time.Second)
		if active < 0 {
			t.Fatal("fixture did not have current word")
		}
		for _, opt := range taskbarLyricFonts {
			a.settings.TaskbarLyricsFont = opt.id
			for _, dims := range [][2]int{{180, 23}, {360, 42}, {42, 360}} {
				tt := ui.NewTester(a.taskbarLyricsView, dims[0], dims[1])
				tt.SetDirection(tc.dir)
				tt.Frame()
				if !tt.HasText(parts[active].text) {
					t.Fatalf("lost current word %s %s %v", tc.name, opt.id, dims)
				}
				if dims == [2]int{360, 42} {
					saveTestFrame(t, tt, fmt.Sprintf("taskbar-font-%s-%s.png", tc.name, opt.id))
				}
			}
		}
	}
}

func TestTaskbarLyricsFontIndependentAndSearch(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.TaskbarTheme = "theme-nothing"
	a.settings.AppTheme = "material-dark"
	a.settings.TaskbarLyricsBackground = "album"
	a.settings.TaskbarLyricsPresentation = "focus"
	a.settings.TaskbarLyricsWidth = 560
	if a.settings.TaskbarLyricsFont != "" {
		t.Fatal("unexpected default")
	}
	tt := ui.NewTester(func(c *ui.Context) { a.taskbarLyricsOptions(c, paletteFor(c.Theme())) }, 800, 700)
	tt.Frame()
	for _, label := range []string{"Lyrics font", "Geist Sans", "Editorial Serif", "Nothing Doto"} {
		if !tt.HasText(label) {
			t.Fatalf("missing %s", label)
		}
	}
	if err := tt.Click("Nothing Doto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.TaskbarLyricsFont != "doto" || a.settings.TaskbarLyricsBackground != "album" || a.settings.TaskbarLyricsPresentation != "focus" || a.settings.TaskbarTheme != "theme-nothing" || a.settings.AppTheme != "material-dark" || a.settings.TaskbarLyricsWidth != 560 || a.settings.TaskbarLyrics {
		t.Fatal("font selection not independent")
	}
	data, _ := json.Marshal(a.settings)
	var restored settings
	_ = json.Unmarshal(data, &restored)
	if restored.TaskbarLyricsFont != "doto" {
		t.Fatal("font change not saved")
	}
	if err := tt.Click("Frost"); err != nil {
		t.Fatal(err)
	}
	if a.settings.TaskbarLyricsFont != "doto" {
		t.Fatal("background selection changed font")
	}
	a.settingsSection = settingsTaskbar
	a.taskbarTab = 2
	a.route = route{page: pageSettings}
	a.settingsQuery = "Lyrics font"
	page := ui.NewTester(a.view, 1500, 1000)
	page.Frame()
	if !page.HasText("Lyrics font") || !page.HasText("Open") {
		t.Fatal("font not discoverable from search")
	}
	if err := page.Click("Open"); err != nil {
		t.Fatal(err)
	}
	page.Frame()
	if a.taskbarTab != 2 || a.settingsQuery != "" || !page.HasText("Nothing Doto") {
		t.Fatal("font search did not open dedicated taskbar lyrics")
	}
	page.Advance(350 * time.Millisecond)
	saveTestFrame(t, page, "taskbar-font-settings.png")
}
