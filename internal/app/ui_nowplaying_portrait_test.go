package app

import (
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func portraitTestApp(arabic bool) *app {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricsVisualizer = "album"
	a.nowPlaying = true
	source := testArtPrefix + "b273" + testArtID
	title := "Midnight in Motion"
	lines := "[00:00.00]Light moves across the room\n[00:04.00]Somewhere the night meets the blue\n[00:08.00]We follow where the colors go\n[00:13.00]Don't let the quiet go\n[00:17.00]Back into the light\n[00:22.00]Stay until the morning"
	translation := ""
	if arabic {
		title = "\u0644\u064a\u0644\u064c \u064a\u062a\u062d\u0631\u0651\u0643"
		lines = "[00:00.00]\u064a\u0645\u0631\u0651 \u0627\u0644\u0636\u0648\u0621 \u0641\u064a \u0627\u0644\u063a\u0631\u0641\u0629\n[00:04.00]\u0647\u0646\u0627 \u064a\u0644\u062a\u0642\u064a \u0627\u0644\u0644\u064a\u0644 \u0628\u0627\u0644\u0623\u0632\u0631\u0642\n[00:08.00]We follow where the colors go\n[00:13.00]\u0644\u0627 \u062a\u062f\u0639 \u0627\u0644\u0647\u062f\u0648\u0621 \u064a\u0630\u0647\u0628\n[00:17.00]\u0646\u0639\u0648\u062f \u0625\u0644\u0649 \u0627\u0644\u0636\u0648\u0621"
		translation = "[00:00.00]Light moves across the room\n[00:04.00]Where the night meets the blue"
	}
	a.pl.Cue([]spotify.Track{{ID: "portrait-mock", Name: title, Album: spotify.Album{PicURL: source}, Duration: 180000}})
	a.pl.SetLyrics(lyrics.Build(lines, translation, ""))
	a.pl.Seek(5 * time.Second)
	img := image.NewRGBA(image.Rect(0, 0, 480, 480))
	for y := range 480 {
		for x := range 480 {
			u, v := float32(x)/480, float32(y)/480
			t := min(1, max(0, u*.82+v*.48))
			col := color.RGBA{uint8(12 + 90*t), uint8(210 - 154*t), uint8(223 - 25*t), 255}
			dx, dy := u-.47, v-.40
			if dx*dx+dy*dy < .07 {
				col = color.RGBA{25, uint8(90 + 80*v), 155, 255}
			}
			img.SetRGBA(x, y, col)
		}
	}
	pal := paletteOf(img)
	art := &artwork{bmp: ui.NewBitmap(img), tint: pal.c1, pal: &pal}
	a.art.original = activeOriginalArt{source: source, cover: art, finished: true}
	a.art.art[regularCoverRequest(source, 640)+"#backdrop"] = art
	return a
}

// Dragging through the breakpoint changes the main lyrics view, without replacing the selected visualizer or touching the mini player.
func TestArtworkGlowMainWindowResize(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			a := portraitTestApp(lang == "ar")
			view := ui.NewTester(a.view, 1000, 720)
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
				view.SetTitleBar(ui.TitleBar{Left: 130})
			} else {
				view.SetTitleBar(ui.TitleBar{Right: 130})
			}
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.Frame()
			view.Advance(time.Second)
			if a.portraitShowing {
				t.Fatal("portrait on wide default")
			}
			for _, width := range []int{635, 685, 350, 702} {
				view.SetSize(width, 720)
				view.Frame()
				if !a.portraitShowing {
					t.Fatalf("portrait inactive at %d", width)
				}
			}
			view.SetSize(350, 720)
			view.Frame()
			view.Move(168, 180)
			for _, label := range []string{l10n.T("Visualizer"), l10n.T("Close Now Playing"), l10n.T("Next"), l10n.T("Previous"), l10n.T("Volume")} {
				box, ok := view.Find(label)
				if !ok || box.X < 0 || box.X+box.W > 351 || box.Y < 0 || box.Y+box.H > 721 {
					t.Fatalf("%s escaped narrow bounds: %+v", label, box)
				}
			}
			volume, _ := view.Find(l10n.T("Volume"))
			view.ClickAt(volume.X+volume.W*.79, volume.Y+volume.H*.5)
			if a.volume < .71 || a.volume > .86 {
				t.Fatalf("volume slider did not set playback volume: %v", a.volume)
			}
			view.Move(170, 170)
			view.Frame()
			view.Advance(time.Second)
			saveTestFrame(t, view, "vertical-player-controls-"+lang+".png")
			line := "Somewhere the night meets the blue"
			if lang == "ar" {
				line = "\u0647\u0646\u0627 \u064a\u0644\u062a\u0642\u064a \u0627\u0644\u0644\u064a\u0644 \u0628\u0627\u0644\u0623\u0632\u0631\u0642"
			}
			if box, ok := view.Find(line); !ok || box.Y < 220 || box.Y+box.H > 690 {
				t.Fatalf("active lyrics do not fit below the artwork: %+v", box)
			}
			view.Move(170, 655)
			view.Advance(time.Second)
			saveTestFrame(t, view, "artwork-glow-blend-"+lang+".png")
			view.SetSize(900, 720)
			view.Frame()
			if a.portraitShowing || a.settings.LyricsVisualizer != "album" || a.portraitGlow.canvas != nil {
				t.Fatal("normal layout or cache not restored")
			}
			if err := view.Click(l10n.T("Visualizer")); err != nil {
				t.Fatal(err)
			}
			view.Advance(time.Second)
			if err := view.Click(l10n.T("Vertical Player")); err != nil {
				t.Fatal(err)
			}
			if a.settings.LyricsVisualizer != artworkGlowMode || !a.portraitShowing || !a.verticalPlayer.pending {
				t.Fatal("visualizer menu didn't select Artwork Glow")
			}
			view.Advance(time.Second)
			if err := view.Click(l10n.T("Close Now Playing")); err != nil {
				t.Fatal(err)
			}
			view.Advance(time.Second)
			view.Frame()
			view.Advance(time.Second)
			view.Frame()
			if a.nowPlaying || a.portraitGlow.canvas != nil {
				t.Fatalf("close: open=%v, transitionOpen=%v, retained=%v", a.nowPlaying, a.npOpen, a.portraitGlow.canvas != nil)
			}
		})
	}
}

// The GPU-only glow must compile even on machines that usually use the static fallback in tests.
func TestArtworkGlowShader(t *testing.T) {
	if _, err := shader.Compile(portraitGlowSource); err != nil {
		t.Fatal(err)
	}
}

type verticalPlayerTestWindow struct {
	rect                  mygo.Rectangle
	maximized, fullscreen bool
}

func (w *verticalPlayerTestWindow) IsFullScreen() bool                { return w.fullscreen }
func (w *verticalPlayerTestWindow) SetFullScreen(full bool)           { w.fullscreen = full }
func (w *verticalPlayerTestWindow) IsMaximized() bool                 { return w.maximized }
func (w *verticalPlayerTestWindow) Maximize()                         { w.maximized = true }
func (w *verticalPlayerTestWindow) Unmaximize()                       { w.maximized = false }
func (w *verticalPlayerTestWindow) ContentBounds() mygo.Rectangle     { return w.rect }
func (w *verticalPlayerTestWindow) SetContentBounds(b mygo.Rectangle) { w.rect = b }
func (w *verticalPlayerTestWindow) SetContentSize(width, height int) {
	w.rect.Width, w.rect.Height = width, height
}

// Selecting Vertical Player changes the main window bounds and leaving restores them, even if they were maximized.
func TestArtworkGlowNativeWindowRequest(t *testing.T) {
	original := mygo.Rectangle{X: 220, Y: 100, Width: 1120, Height: 900}
	w := verticalPlayerTestWindow{rect: original, maximized: true, fullscreen: true}
	s := verticalPlayerSize{pending: true}
	s.sync(&w, true)
	if w.fullscreen || w.rect != original || !s.pending {
		t.Fatalf("fullscreen exit did not defer resize: %+v", w)
	}
	s.sync(&w, true)
	if w.maximized || w.rect.Width != 392 || w.rect.Height != 780 || w.rect.X != original.X {
		t.Fatalf("expected a compact window: %+v", w)
	}
	w.SetContentSize(500, 700)
	s.sync(&w, true)
	if w.rect.Width != 500 {
		t.Fatal("the mode fought a manual resize")
	}
	s.sync(&w, false)
	if !w.maximized || w.rect != original || s.before.Width != 0 {
		t.Fatalf("expected restored bounds and maximized state: %+v", w)
	}
}

// A visually first toolbar must not follow every lyric in the keyboard order.
func TestVerticalPlayerQuoteKeyboardOrder(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.settings.Language = lang
			a.settings.GlassIntensity = 0
			a.settings.LyricsTheme = "dark"
			a.npPane = paneLyrics
			tr := a.pl.Current()
			tr.Artists = []spotify.Artist{{Name: "The Lantern Ensemble"}}
			excerpt := "Lanterns hang over the empty platform"
			lines := numberedLines(180)
			if lang == "ar" {
				tr.Name = "\u0627\u0644\u0645\u062d\u0637\u0629 \u0627\u0644\u0642\u062f\u064a\u0645\u0629 \u2013 Side B"
				tr.Artists[0].Name = "\u0641\u0631\u0642\u0629 \u0627\u0644\u0641\u0648\u0627\u0646\u064a\u0633"
				excerpt = "\u062a\u062a\u062f\u0644\u0649 \u0627\u0644\u0641\u0648\u0627\u0646\u064a\u0633 \u0641\u0648\u0642 \u0627\u0644\u0631\u0635\u064a\u0641 \u0627\u0644\u0641\u0627\u0631\u063a"
			}
			for i := range lines {
				lines[i].At, lines[i].End = time.Duration(i)*time.Second, time.Duration(i+1)*time.Second
				if i == 0 {
					lines[i].Text = excerpt
				}
				lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
			}
			a.pl.SetLyrics(lines)
			a.pl.Seek(2 * time.Second)
			const w, h, caption = 360, 540, 130
			view := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true},
				Now: time.Unix(1_700_000_000, 0),
			})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
				view.SetTitleBar(ui.TitleBar{Left: caption})
			} else {
				view.SetTitleBar(ui.TitleBar{Right: caption})
			}
			view.Frame()
			view.Advance(time.Second)
			view.Frame()
			if !a.portraitShowing || a.npPane != paneLyrics {
				t.Fatal("fixture did not open the main Vertical Player")
			}
			saveTestFrame(t, view, "vertical-quote-toolbar-"+lang+".png")
			quote := l10n.T("Lyric Quote Studio")
			quoteAt, ok := view.Find(quote)
			if !ok || quoteAt.W == 0 || quoteAt.H == 0 || quoteAt.X < 0 || quoteAt.Y < 0 ||
				(lang == "ar" && quoteAt.X < caption) || (lang == "en" && quoteAt.X+quoteAt.W > w-caption) {
				t.Fatalf("quote tool conflicts with native caption bounds: %+v", quoteAt)
			}
			focusNext := func(name string) {
				t.Helper()
				view.Key(0, ui.KeyTab)
				view.Frame()
				if !view.Focused(name) {
					t.Fatalf("expected next tab to focus %q", name)
				}
			}
			focusNext(l10n.T("Close Now Playing"))
			focusNext(l10n.T("Visualizer"))
			focusNext(quote)
			view.Key(0, ui.KeyEnter)
			view.Frame()
			if !a.lyricQuote.open || !view.Focused(l10n.T("Close quote studio")) {
				t.Fatal("Quote did not open and focus its dialog")
			}
			title, titleOK := view.Access(tr.Name)
			cover, coverOK := view.Access(l10n.T("Album cover"))
			if !titleOK || !coverOK || title.Bounds.W <= 0 || cover.Bounds.W <= 0 || !view.HasText(tr.ArtistNames()) ||
				(lang == "ar") != (cover.Bounds.X > title.Bounds.X) {
				t.Fatalf("lost or misoriented the compact track identity: title=%+v cover=%+v", title, cover)
			}
			focusNext(excerpt)
			before, playing := a.pl.Position(), a.pl.Playing()
			view.Key(0, ui.KeySpace)
			view.Frame()
			if !slices.Equal(a.lyricQuote.selected, []int{0}) || a.pl.Position() != before || a.pl.Playing() != playing {
				t.Fatal("Space must select an excerpt without changing playback")
			}
			save := l10n.T("Save quote PNG")
			for i := 0; i < 28 && !view.Focused(save); i++ {
				view.Key(0, ui.KeyTab)
				view.Frame()
			}
			at, ok := view.AccessByRole(ui.RoleButton, save)
			b := at.Bounds
			if !ok || !view.Focused(save) || at.Disabled || b.W <= 0 || b.H <= 0 ||
				b.X < 0 || b.Y < 0 || b.X+b.W > w || b.Y+b.H > h {
				t.Fatalf("Save unavailable in the narrow dialog: %+v", at)
			}
			saveTestFrame(t, view, "vertical-quote-keyboard-"+lang+".png")
			view.Key(0, ui.KeyEscape)
			view.Frame()
			if a.lyricQuote.open || !a.nowPlaying || a.npPane != paneLyrics || !view.Focused(quote) {
				t.Fatal("Escape did not return to Quote in the Lyrics view")
			}
			// The lyrics still receive keyboard focus, and the same toolbar is
			// clickable above the artwork's drag surface with its original box.
			focusNext(l10n.T("Sleep timer"))
			focusNext(excerpt)
			view.ClickAt(quoteAt.X+quoteAt.W/2, quoteAt.Y+quoteAt.H/2)
			view.Frame()
			if !a.lyricQuote.open {
				t.Fatal("pointer could not reopen Quote through the portrait artwork layer")
			}
		})
	}
}
