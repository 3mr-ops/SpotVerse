package app

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// An Arabic sidebar search stays below the Windows title-bar buttons.
func TestArabicSearchClearsWindowControls(t *testing.T) {
	testLanguage(t, "ar")
	a := newTestApp()
	view := ui.NewTester(a.view, 1100, 660)
	view.SetDirection(ui.RightToLeft)
	view.SetTitleBar(ui.TitleBar{Height: 34, Right: 138})
	view.Frame()
	search, ok := view.AccessByRole(ui.RoleTextField, "بحث")
	if !ok || search.Bounds.Y < 34 {
		t.Fatalf("Arabic search overlaps the window controls: %+v", search.Bounds)
	}
	if err := view.Click("بحث"); err != nil {
		t.Fatal(err)
	}
}

// Full screen keeps the Stage and its whole Arabic line, and Escape leaves it.
func TestArabicStageFullScreen(t *testing.T) {
	testLanguage(t, "ar")
	a, _, _ := playingApp()
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.LyricsTheme = "reactive"
	a.settings.GlassIntensity = 0.7
	a.pl.SetLyrics(lyrics.Build("[00:00.00]فاتك كتير كلام محبوس وجوايا ولسه عندي كلام كتير عايز أقوله\n[00:04.00]حتى إنت مش نفس الشخص اللي معايا", "", ""))
	a.pl.Seek(400 * time.Millisecond)
	view := ui.NewTester(a.view, 1100, 660)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	view.Key(0, ui.KeyF11)
	view.Frame()
	text := strings.Join(view.Texts(), " ")
	if !a.lyricsFull || a.npPane != paneStage || !strings.Contains(text, "فاتك") || !strings.Contains(text, "جوايا") {
		t.Fatalf("Stage was lost in full screen: %v, %q", a.lyricsFull, text)
	}
	saveTestFrame(t, view, "betterspot-arabic-stage-full.png")
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if a.lyricsFull || !a.nowPlaying {
		t.Fatalf("Escape did not leave full screen while keeping Stage")
	}
}

// The mini window sends its play/pause click to the shared player.
func TestDesktopMiniPlayerControlsCurrentTrack(t *testing.T) {
	testLanguage(t, "en")
	a, _, _ := playingApp()
	var action string
	a.pl.Control = func(name string, _ any) bool {
		action = name
		return true
	}
	view := ui.NewTester(a.miniView, 430, 144)
	view.Frame()
	if !view.HasText(a.pl.Current().Name) {
		t.Fatal("mini player does not show the current track")
	}
	if err := view.Click("Play/Pause"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if action != "toggle" {
		t.Fatalf("mini player sent action %q, want toggle", action)
	}
	saveTestFrame(t, view, "betterspot-mini.png")
}

// Arabic mini-player seeking maps the left-to-right time rail to the same player.
func TestArabicMiniPlayerSeek(t *testing.T) {
	testLanguage(t, "ar")
	a, _, _ := playingApp()
	var sought time.Duration
	a.pl.Control = func(name string, value any) bool {
		if name == "seek" {
			sought = value.(time.Duration)
		}
		return true
	}
	view := ui.NewTester(a.miniView, 440, 158)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	rail, ok := view.AccessByRole(ui.RoleSlider, "تقدّم التشغيل")
	if !ok {
		t.Fatal("no Arabic seek slider")
	}
	view.ClickAt(rail.Bounds.X+rail.Bounds.W*0.75, rail.Bounds.Y+rail.Bounds.H/2)
	view.Frame()
	if frac := float64(sought) / float64(a.pl.Duration()); frac < 0.60 || frac > 0.90 {
		t.Fatalf("seek selected %.2f of the track, want about 0.75", frac)
	}
}

// The Arabic flyout switches between the shared lyrics, queue, and its own theme settings.
func TestArabicMiniPlayerTabs(t *testing.T) {
	testLanguage(t, "ar")
	a, _, _ := playingApp()
	a.pl.Cue([]spotify.Track{{ID: "preview", Name: "ليل (Live)", Artists: []spotify.Artist{{Name: "فنان"}}, Duration: 200000}})
	a.pl.SetLyrics(lyrics.Build("[00:00.00]سطر للتجربة", "", ""))
	view := ui.NewTester(a.miniView, 440, 348)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	if view.HasText("الكلمات") {
		t.Fatal("mini player tabs are visible before opening the gear")
	}
	saveTestFrame(t, view, "ar-mini-player.png")
	click(t, view, "الإعدادات")
	view.Advance(300 * time.Millisecond)
	view.Frame()
	for _, step := range []struct {
		label, text string
		page        int
	}{
		{"الكلمات", "سطر للتجربة", miniLyrics},
		{"قائمة التشغيل التالية", a.pl.Current().Name, miniQueue},
	} {
		view.Frame()
		if err := view.Click(step.label); err != nil {
			t.Fatal(err)
		}
		view.Frame()
		if a.miniPage != step.page || !view.HasText(step.text) {
			t.Fatalf("tab %q selected page %d, visible text: %q", step.label, a.miniPage, view.Texts())
		}
	}
}

// The Arabic Stage uses a left-to-right volume rail with matching pointer input.
func TestArabicStageVolume(t *testing.T) {
	testLanguage(t, "ar")
	a, _, _ := playingApp()
	a.volume = 0.25
	var sought time.Duration
	a.pl.Control = func(name string, value any) bool {
		if name == "seek" {
			sought = value.(time.Duration)
		}
		return true
	}
	view := ui.NewTester(func(c *ui.Context) {
		a.stageBar(c, a.pl.Current(), nil, white, white)
	}, 900, 120)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	rail, ok := view.AccessByRole(ui.RoleSlider, "مستوى الصوت")
	if !ok {
		t.Fatal("Stage volume slider is missing")
	}
	x, y := rail.Bounds.X+0.75*rail.Bounds.W, rail.Bounds.Y+rail.Bounds.H/2
	view.Move(x, y)
	view.Press(x, y)
	view.Frame()
	view.Release(x, y)
	view.Frame()
	if a.volume < 0.65 || a.volume > 0.85 {
		t.Fatalf("volume = %.2f after clicking at 75%% of the rail", a.volume)
	}
	progress, ok := view.AccessByRole(ui.RoleSlider, "تقدّم التشغيل")
	if !ok {
		t.Fatal("Stage seek slider is missing")
	}
	view.ClickAt(progress.Bounds.X+0.75*progress.Bounds.W, progress.Bounds.Y+progress.Bounds.H/2)
	if frac := float64(sought) / float64(a.pl.Duration()); frac < 0.65 || frac > 0.85 {
		t.Fatalf("seek selected %.2f of the track, want about 0.75", frac)
	}
}

// A timed Arabic line uses the Stage's word renderer while a mixed line keeps its shaping.
func TestArabicStageWords(t *testing.T) {
	testLanguage(t, "ar")
	a := newTestApp()
	line := lyrics.Build("[00:00.00]أول كلمة في السطر\n[00:04.00]والسطر التالي", "", "")[0]
	view := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).FillWidth().Grow(1).Background(ui.Hex("#23283b")).Children(func() {
			a.stageLine(c, &line, 1500*time.Millisecond, 42, 900, 400, 1, white)
		})
	}, 900, 400)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	if !view.HasText("أول") || !view.HasText("كلمة") || view.HasText(line.Text) {
		t.Fatalf("Stage did not build individual Arabic words: %q", view.Texts())
	}
	saveTestFrame(t, view, "arabic-stage-words.png")

	line.Text = "أول كلمة Stage في السطر"
	line.Words = lyrics.SpreadWords(line.Text, 0, 4*time.Second)
	view.Frame()
	if !view.HasText(line.Text) {
		t.Fatalf("Stage did not preserve the mixed-direction sentence: %q", view.Texts())
	}
}
