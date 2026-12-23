//go:build windows

package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func taskbarTimedFixture(text string) lyrics.Line {
	l := lyrics.Line{Text: text, At: time.Second, End: 5 * time.Second, Timed: true}
	l.Words = lyrics.SpreadWords(text, l.At, l.End)
	return l
}

func TestTaskbarLyricsRealWordsAndFallback(t *testing.T) {
	line := lyrics.Line{Text: "First, bright last!", At: time.Second, End: 4 * time.Second, Timed: true, Words: []lyrics.Word{{Text: "First,", Start: time.Second, End: 2 * time.Second}, {Text: "bright", Start: 2 * time.Second, End: 2500 * time.Millisecond}, {Text: "last!", Start: 3 * time.Second, End: 4 * time.Second}}}
	pos := 2250 * time.Millisecond
	pieces, active := taskbarWordPieces(line, pos)
	if active < 0 || pieces[active].text != "bright" || taskbarWordBoundary(line, pos) != 250*time.Millisecond {
		t.Fatalf("actual timestamp not respected: %v %d", pieces, active)
	}
	for _, mode := range taskbarLyricPresentations {
		spans := taskbarLyricColors(pieces, active, mode.id, 1)
		var all string
		for i, s := range spans {
			all += s.Text
			if i == active {
				if s.Color != ui.Hex("#FFFFFF") {
					t.Fatal("current word not white")
				}
			} else if s.Color.R >= spans[active].Color.R {
				t.Fatalf("nonactive word as bright as sung word: %v", s)
			}
		}
		if all != line.Text {
			t.Fatal("lost original punctuation or spacing")
		}
	}
	gap, idx := taskbarWordPieces(line, 2750*time.Millisecond)
	if idx != -1 || taskbarWordBoundary(line, 2750*time.Millisecond) != 250*time.Millisecond || len(gap) == 0 {
		t.Fatal("wrong timing in instrumental gap")
	}
	line.Timed = false
	pieces, active = taskbarWordPieces(line, pos)
	if len(pieces) != 1 || pieces[0].text != line.Text || active != -1 || taskbarWordBoundary(line, pos) != 0 {
		t.Fatal("fabricated word timing for line-only lyrics")
	}
	line.Timed = true
	line.Words[1].Text = "mismatch"
	pieces, active = taskbarWordPieces(line, pos)
	if len(pieces) != 1 || active != -1 {
		t.Fatal("misaligned provider words should fall back to whole line")
	}
}

func TestTaskbarLyricsStyleMatrix(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			im.SetRGBA(x, y, color.RGBA{R: uint8(50 + x*3), G: uint8(30 + y*2), B: uint8(180 - x), A: 255})
		}
	}
	cover := taskbarLyricArtwork{ui.NewBitmap(im), ui.Hex("#6040C0")}
	for _, bg := range taskbarLyricBackgrounds {
		for _, mode := range taskbarLyricPresentations {
			tag := fmt.Sprintf("%s-%s", bg.id, mode.id)
			l := taskbarTimedFixture("Music bright tonight")
			t.Run(tag, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					c.Root().Background(ui.Hex("#363943")).Center()
					drawTaskbarLyric(c, l, 3*time.Second, 1, 360, 42, bg.id, mode.id, "", cover)
				}, 360, 42)
				tt.Frame()
				im := tt.Image()
				bright := 0
				for y := 0; y < 42; y++ {
					for x := 0; x < 360; x++ {
						px := im.RGBAAt(x, y)
						if px.R > 230 && px.G > 230 && px.B > 230 {
							bright++
						}
					}
				}
				if bright < 6 {
					t.Fatalf("no bright word at %s: %d", tag, bright)
				}
				if !tt.HasText("bright") {
					t.Fatalf("no sung word at %s: %v", tag, tt.Texts())
				}
				saveTestFrame(t, tt, "taskbar-lyrics-"+tag+".png")
			})
		}
	}
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "fixture-rtl"}})
	line := taskbarTimedFixture("دع الموسيقى تعزف الآن")
	a.pl.SetLyrics([]lyrics.Line{line})
	a.pl.Hold(3 * time.Second)
	for _, dims := range [][2]int{{180, 23}, {42, 360}, {800, 42}} {
		a.settings.TaskbarLyricsBackground = "velvet"
		a.settings.TaskbarLyricsPresentation = "signal"
		tt := ui.NewTester(a.taskbarLyricsView, dims[0], dims[1])
		tt.SetDirection(ui.RightToLeft)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Frame()
		saveTestFrame(t, tt, fmt.Sprintf("taskbar-lyrics-rtl-%dx%d.png", dims[0], dims[1]))
		_, active := taskbarWordPieces(line, 3*time.Second)
		pieces, _ := taskbarWordPieces(line, 3*time.Second)
		if active < 0 || !tt.HasText(pieces[active].text) {
			t.Fatalf("RTL active word clipped at %v: %v", dims, tt.Texts())
		}
	}
}

func TestTaskbarLyricsStyleIndependentSettings(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.TaskbarTheme = "theme-velvet"
	a.settings.TaskbarMode = "timeline"
	tt := ui.NewTester(func(c *ui.Context) { a.taskbarLyricsOptions(c, paletteFor(c.Theme())) }, 800, 700)
	tt.Frame()
	for _, label := range []string{"Lyrics presentation", "Lyrics background", "Lyrics preview", "Lyrics position", "Word focus", "Nothing dots"} {
		if !tt.HasText(label) {
			t.Fatalf("missing %s", label)
		}
	}
	if err := tt.Click("Nothing dots"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Word focus"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.TaskbarLyricsBackground != "nothing" || a.settings.TaskbarLyricsPresentation != "focus" || a.settings.TaskbarTheme != "theme-velvet" || a.settings.TaskbarMode != "timeline" || a.settings.TaskbarLyrics {
		t.Fatalf("independent selection failed: %+v", a.settings)
	}
	data, _ := json.Marshal(a.settings)
	var saved settings
	_ = json.Unmarshal(data, &saved)
	if saved.TaskbarLyricsBackground != "nothing" || saved.TaskbarLyricsPresentation != "focus" {
		t.Fatal("not persisted")
	}
	if err := tt.Click("Frost"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.TaskbarLyricsPresentation != "focus" {
		t.Fatal("changing background changed presentation")
	}
	a.settingsSection = settingsTaskbar
	a.route = route{page: pageSettings}
	a.taskbarTab = 1
	page := ui.NewTester(a.view, 1500, 1000)
	page.Frame()
	if page.HasText("Lyrics background") || page.HasText("Show taskbar lyrics") {
		t.Fatal("controls still under Placement and behavior")
	}
	a.taskbarTab = 2
	page.Frame()
	if !page.HasText("Lyrics background") || !page.HasText("Show taskbar lyrics") {
		t.Fatal("missing dedicated lyric page")
	}
	saveTestFrame(t, page, "taskbar-lyrics-dedicated-settings.png")
	a.settingsQuery = "Lyrics presentation"
	page.Frame()
	if !page.HasText("Lyrics presentation") || !page.HasText("Open") {
		t.Fatalf("not discoverable in settings search: %s", strings.Join(page.Texts(), ","))
	}
}

func TestTaskbarLyricsPauseAndSilence(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "fixture-sleep"}})
	line := taskbarTimedFixture("Music bright tonight")
	a.pl.SetLyrics([]lyrics.Line{line})
	if taskbarLyricRepaintWait(false, 1, time.Second) != 0 || taskbarLyricRepaintWait(true, 2, time.Second) != 500*time.Millisecond {
		t.Fatal("wrong paused or playback rate timer")
	}
	tt := ui.NewTester(a.taskbarLyricsView, 360, 42)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("paused lyric view requested another frame")
	}
	a.pl.Hold(7 * time.Second)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("post-lyrics silence requested frames")
	}
}
