package app

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestEtchedDeckScale(t *testing.T) {
	for _, tc := range []struct {
		p, d time.Duration
		f    float64
		ok   bool
	}{{4, 0, 0, false}, {-1, 4, 0, true}, {1, 4, .25, true}, {5, 4, 1, true}} {
		f, ok := deckFraction(tc.p, tc.d)
		if f != tc.f || ok != tc.ok {
			t.Fatal(tc, f, ok)
		}
	}
	a, b := etchedPrint().base, etchedPrint().base
	w, h := a.Size()
	if a != b || w != deckGrid || h != deckGrid {
		t.Fatal("static artwork storage changed")
	}
}

func TestEtchedDeckRealSurface(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.GlassIntensity = 0
			a.settings.Fog = false
			baseArt := a.art.original.cover
			a.art.art[regularCoverRequest(a.pl.Current().Album.PicURL, 120)] = baseArt
			const w, h = 1100, 735
			tt := ui.NewTester(a.view, w, h)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Move(w/2, h-2)
			tt.Advance(time.Second)
			normal := framesAt(a, tt, 6*time.Second)
			tt.Move(w/2, 20)
			if err := tt.Click(l10n.T("Visualizer")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if err := tt.Click(l10n.T("Pixel Deck")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.settings.LyricsVisualizer != etchedDeckMode || a.npArt != baseArt {
				t.Fatal("gallery didn't choose original-cover deck")
			}
			art, artOK := tt.Find(l10n.T("Album cover"))
			v, volOK := tt.Find(l10n.T("Volume"))
			s, seekOK := tt.Find(l10n.T("Playback position"))
			play, playOK := tt.Find(l10n.T("Play"))
			next, nextOK := tt.Find(l10n.T("Next"))
			prev, prevOK := tt.Find(l10n.T("Previous"))
			if !playOK || !nextOK || !prevOK || play.Y != next.Y || prev.Y != next.Y || !(prev.X < play.X && play.X < next.X) {
				t.Fatalf("transport isn't actionable or in physical order: %v %v %v", prev, play, next)
			}
			if !tt.HasText(a.pl.Current().Name) {
				t.Fatal("track name not on instrument")
			}
			line := "Somewhere the night meets the blue"
			if rtl {
				line = "هنا يلتقي الليل بالأزرق"
			}
			lyric, lyOK := tt.Find(line)
			if !artOK || !volOK || !seekOK || !lyOK || art.W < 100 || art.H < 100 || art.Y+art.H > s.Y || v.Y < s.Y || (art.X < lyric.X) == rtl {
				t.Fatalf("bad bounds: art=%+v lyrics=%+v seek=%+v volume=%+v", art, lyric, s, v)
			}
			img := tt.Image()
			red, green, blue, _ := img.At(int(art.X+art.W*.5), int(art.Y+art.H*.5)).RGBA()
			if blue <= red+8000 || green <= red+6000 {
				t.Fatalf("fixture artwork must be visible at spindle centre: %v %v %v", red, green, blue)
			}
			if lyric.Y < 44 || lyric.Y+lyric.H > s.Y {
				t.Fatalf("transcript escapes its rack: %+v", lyric)
			}
			saveTestFrame(t, tt, "astra-pixel-instrument-"+lang+".png")
			tt.Move(w/2, h-2)
			tt.Advance(time.Second)
			paused := framesAt(a, tt, 6*time.Second)
			t.Logf("paused overlay: standard=%d, Pixel Deck=%d; shared texture 136x136", normal, paused)
			if paused > normal || paused != 0 {
				t.Fatal("additional idle work")
			}
			tt.ClickAt(v.X+v.W*.65, v.Y+v.H*.5)
			if a.volume < .56 || a.volume > .75 {
				t.Fatalf("volume did not follow input: %v", a.volume)
			}
			tt.ClickAt(s.X+s.W*.5, s.Y+s.H*.5)
			tt.Frame()
			got := a.pl.Position()
			if got < 80*time.Second || got > 100*time.Second {
				t.Fatalf("seek did not follow input: %v", got)
			}
			if !tt.HasText("50%") {
				t.Fatal("the elapsed readout didn't follow the seek")
			}
			// Catch the real actions at the player boundary; no audio source,
			// Spotify session, or device is needed for this fixture.
			var commands []string
			a.pl.Control = func(action string, _ any) bool {
				commands = append(commands, action)
				return true
			}
			for _, label := range []string{"Previous", "Play", "Next", "Shuffle", "Repeat"} {
				if err := tt.Click(l10n.T(label)); err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(commands, []string{"skip_prev", "toggle", "skip_next", "shuffle", "repeat"}) {
				t.Fatalf("transport did not forward real actions: %v", commands)
			}
			a.pl.Control = nil
			tt.Move(w/2, 20)
			if err := tt.Click(l10n.T("List")); err != nil || a.npPane != paneQueue {
				t.Fatalf("queue: %v", err)
			}
			if err := tt.Click(lyricsName(a.pl.Current())); err != nil {
				t.Fatal(err)
			}
			// Choose via the actual picker, which persists independently of the visualizer.
			picker := l10n.T("Pixel Deck color")
			if err := tt.Click(picker); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click(l10n.T("Acid Lime")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.settings.PixelDeckColor != "acid" || a.settings.LyricsVisualizer != etchedDeckMode {
				t.Fatal("palette picker didn't persist the independently selected color")
			}
			saveTestFrame(t, tt, "astra-pixel-acid-"+lang+".png")
			if err := tt.Click(picker); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click(l10n.T("Redline")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.settings.PixelDeckColor != "redline" {
				t.Fatal("redline wasn't selected")
			}
			saveTestFrame(t, tt, "astra-pixel-redline-"+lang+".png")
			tt.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			if _, ok := tt.Find(l10n.T("Pixel Deck color")); !ok {
				t.Fatal("high contrast lost hardware")
			}
			tt.SetSize(860, 560)
			tt.Frame()
			tt.Advance(time.Second)
			for _, label := range []string{l10n.T("Album cover"), l10n.T("Playback position"), l10n.T("Volume"), l10n.T("Next")} {
				box, ok := tt.Find(label)
				if !ok || box.W < 12 || box.X < 0 || box.X+box.W > 861 || box.Y < 0 || box.Y+box.H > 561 {
					t.Fatalf("instrument lost %q at supported minimum: %+v", label, box)
				}
			}
			tt.SetSize(540, 720)
			tt.Frame()
			tt.Advance(time.Second)
			if a.settings.LyricsVisualizer != etchedDeckMode || a.etchedDeckActive(540, 720) || !a.portraitShowing {
				t.Fatal("compact fallback lost selection")
			}
		})
	}
}

// Pixel Deck has a narrower lyric rack and different wrapping. The sung
// line must stay in view when changing layouts without advancing playback.
func TestPixelDeckKeepsCurrentLyricInView(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.Language = lang
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.LyricsStyle = "classic"
			a.settings.GlassIntensity, a.settings.Fog = 0, false
			words := "An orchestra across the river turned at midnight"
			if rtl {
				words = "\u0639\u0644\u0649 \u0636\u0641\u0629 \u0627\u0644\u0646\u0647\u0631 \u0627\u0644\u0642\u062f\u064a\u0645 \u0646\u0633\u0645\u0639 \u0645\u0648\u0633\u064a\u0642\u0649 \u0627\u0644\u0644\u064a\u0644"
			}
			lines := make([]lyrics.Line, 40)
			for i := range lines {
				text := words
				if rtl {
					text += strings.Repeat(" \u0642\u0645\u0631", i%7)
				}
				lines[i] = lyrics.Line{At: time.Duration(i) * 4 * time.Second, Text: fmt.Sprintf("%s #%02d", text, i)}
			}
			a.pl.SetLyrics(lines)
			const sung = 30
			at := lines[sung].At + time.Millisecond
			a.pl.Seek(at)
			const w, h = 1200, 680
			v := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true},
				Now: time.Unix(1_700_000_000, 0),
			})
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			settle(v)
			assertSung := func(index int, pos time.Duration) ui.Rect {
				t.Helper()
				if a.pl.SongPosition() != pos || a.lyricAt != index || a.pl.Playing() {
					t.Fatalf("changed paused lyric clock: got %d at %v (want %d at %v)", a.lyricAt, a.pl.SongPosition(), index, pos)
				}
				info, ok := v.AccessByRole(ui.RoleButton, lines[index].Text)
				if !ok || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H < 16 {
					t.Fatalf("sung lyric scrolled out of %s: index=%d scroll=%+v box=%+v", a.lyricsVisualizerMode(), index, a.lyricScroll, info.Bounds)
				}
				return info.Bounds
			}
			choose := func(label string) {
				t.Helper()
				v.Move(w/2, 20)
				click(t, v, l10n.T("Visualizer"))
				v.Advance(time.Second)
				click(t, v, l10n.T(label))
				settle(v)
			}
			assertSung(sung, at)
			standard := a.lyricScroll.Y
			choose("Pixel Deck")
			rect := assertSung(sung, at)
			if !v.HasText(l10n.T("Pixel Deck color")) || math.Abs(float64(a.lyricScroll.Y-standard)) < 100 {
				t.Fatalf("fixture didn't exercise a distinctly wrapped lyric rack; Standard %.1f, Deck %.1f", standard, a.lyricScroll.Y)
			}
			saveTestFrame(t, v, "pixel-deck-current-lyric-"+lang+".png")
			automatic := a.lyricScroll.Y
			v.Scroll(rect.X+rect.W/2, rect.Y+rect.H/2, 0, -180)
			settle(v)
			user := a.lyricScroll.Y
			if user == automatic {
				t.Fatal("wheel did not move the real lyrics viewport")
			}
			v.Move(w/2, h-2)
			settle(v)
			if a.lyricScroll.Y != user || a.lyricAt != sung {
				t.Fatal("another paint overrode manual lyric scrolling in a stable layout")
			}
			// A genuine seek still retargets the correct next line.
			next := lines[sung+1].At + time.Millisecond
			a.pl.Seek(next)
			settle(v)
			assertSung(sung+1, next)
			choose("Album cover")
			assertSung(sung+1, next)
			if v.HasText(l10n.T("Pixel Deck color")) {
				t.Fatal("did not return to Standard")
			}
			// Missing lyrics stay missing when the deck changes. Their next
			// arrival still anchors the same playback clock, not older lines.
			a.pl.SetLyrics(nil)
			choose("Pixel Deck")
			if !v.HasText(l10n.T("Lyrics unavailable")) || v.HasText(lines[sung+1].Text) {
				t.Fatal("Pixel Deck displayed stale lyrics while no lines were loaded")
			}
			a.pl.SetLyrics(lines)
			settle(v)
			assertSung(sung+1, next)
			v.Move(w/2, h-2)
			if frames := framesAt(a, v, next); frames != 0 {
				t.Fatalf("paused Deck still asks for %d frames after re-anchoring", frames)
			}
		})
	}
}

// An already-playing local fixture and a mirrored Connect snapshot both
// feed the same SongPosition used by Standard and the deck's lyrics rack.
func TestPixelDeckUsesSharedLyricClock(t *testing.T) {
	testLanguage(t, "en")
	for _, remote := range []bool{false, true} {
		name := "local"
		if remote {
			name = "connect"
		}
		t.Run(name, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.GlassIntensity, a.settings.Fog = 0, false
			a.settings.LyricsTheme = "dark"
			a.nowPlaying, a.npPane = true, paneLyrics
			tr := spotify.Track{ID: "pixel-clock-fixture", Name: "Clock fixture", Duration: 180000}
			lines := []lyrics.Line{
				{At: 400 * time.Millisecond, Text: "Initial lyric"},
				{At: 68 * time.Second, Text: "First observed lyric"},
				{At: 103 * time.Second, Text: "Second observed lyric"},
				{At: 159 * time.Second, Text: "Final lyric"},
			}
			out := &momentFixtureOutput{playing: true}
			setClock := func(at time.Duration) {
				if remote {
					// TestMain stubs lyric lookups, and this track has no cover URL.
					a.pl.MirrorConnect(tr, at, true)
				} else {
					out.at = at
				}
			}
			if !remote {
				a.pl.Cue([]spotify.Track{tr})
				a.pl.AttachFixtureOutput(out)
			}
			setClock(80 * time.Second)
			a.pl.SetLyrics(lines)
			v := ui.NewTesterWith(a.view, 1100, 680, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true},
			})
			for _, mode := range []string{"album", etchedDeckMode, "album"} {
				a.settings.LyricsVisualizer = mode
				for _, now := range []struct {
					at    time.Duration
					index int
				}{{80 * time.Second, 1}, {117 * time.Second, 2}} {
					setClock(now.at)
					settle(v)
					if !a.pl.Playing() || a.pl.IsRemote() != remote || a.lyricAt != now.index ||
						lyrics.Index(lines, a.pl.SongPosition()) != now.index {
						t.Fatalf("%s clock lost at %v: active %d, song %v", mode, now.at, a.lyricAt, a.pl.SongPosition())
					}
				}
			}
		})
	}
}
