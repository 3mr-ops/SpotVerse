package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

type findTestOutput struct {
	thumbTestOutput
	position  time.Duration
	playCalls int
}

func (o *findTestOutput) Playing() bool           { return false }
func (o *findTestOutput) Play()                   { o.playCalls++ }
func (o *findTestOutput) Position() time.Duration { return o.position }
func (o *findTestOutput) Seek(pos time.Duration)  { o.position = pos }

func TestLyricsFindMatchingCacheAndLongLists(t *testing.T) {
	var s lyricsFindState
	lines := make([]lyrics.Line, 2000)
	for i := range lines {
		lines[i] = lyrics.Line{At: time.Duration(i) * time.Second, Text: fmt.Sprintf("Ligne %d", i)}
	}
	lines[1700].Translation = "نَجْـمة فوق البحر"
	lines[1701].Text = "نَجْمَة ثانية"
	s.query = "نجمة"
	s.update("same-track", lines)
	if len(s.matches) != 2 || s.matches[0] != 1700 || s.matches[1] != 1701 {
		t.Fatalf("Arabic matches = %v", s.matches)
	}
	s.page = 1
	s.update("same-track", lines)
	if s.page != 1 {
		t.Fatal("identical query and lyrics recomputed")
	}
	updated := append([]lyrics.Line(nil), lines...)
	updated[1700].Translation = ""
	s.update("same-track", updated)
	if s.page != 0 || len(s.matches) != 1 || s.matches[0] != 1701 {
		t.Fatalf("replacement lyrics not picked up")
	}
	s.query = "LIGNE 1999"
	s.update("same-track", updated)
	if len(s.matches) != 1 || s.matches[0] != 1999 {
		t.Fatalf("last line not found: %v", s.matches)
	}
	updated[0].Unsynced = true
	s.update("unsynced-track", updated)
	if len(s.matches) != 0 {
		t.Fatal("unsynced line showed as seek target")
	}
}

func TestLyricsFindKeyboardSeeksWithoutResuming(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			// Drive the real Now Playing shortcut and popover without
			// rendering unrelated glass and cover backdrops in software.
			a.settings.GlassIntensity = 0
			a.settings.LyricsTheme = "dark"
			a.nowPlaying = true
			a.npPane = paneLyrics
			a.pl.Cue([]spotify.Track{{ID: "fixture", Name: "Synthetic lyrics", Duration: 200000}})
			out := &findTestOutput{}
			a.pl.AttachFixtureOutput(out)
			a.pl.TogglePlay()
			a.pl.SetLyrics([]lyrics.Line{{At: 2 * time.Second, Text: "The rain fades"}, {At: 34 * time.Second, Text: "نَجْمَة في السماء"}})
			v := ui.NewTesterWith(a.view, 1080, 620, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true},
				Now:         time.Unix(1_700_000_000, 0),
			})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Key(ui.Cmd, ui.KeyF)
			v.Frame()
			if !a.lyricsFind.open || !v.Focused(l10n.T("Find in lyrics")) {
				t.Fatal("Find shortcut did not focus the lyric field")
			}
			v.Type("نجمة")
			v.Frame()
			if len(a.lyricsFind.matches) != 1 || out.position != 0 {
				t.Fatal("search did not match without seeking")
			}
			saveTestFrame(t, v, "lyrics-find-"+lang+".png")
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if out.position != 34*time.Second || out.playCalls != 0 || a.pl.Playing() || a.lyricsFind.open {
				t.Fatalf("seek/resume mismatch: pos %v, playCalls %d, playing %v, open %v", out.position, out.playCalls, a.pl.Playing(), a.lyricsFind.open)
			}
			v.Key(ui.Cmd, ui.KeyF)
			v.Frame()
			v.Key(0, ui.KeyEscape)
			v.Frame()
			if a.lyricsFind.open || !a.nowPlaying {
				t.Fatal("Escape should close Find only")
			}
			v.SetSize(730, 620)
			v.Frame()
			if v.HasText(l10n.T("Find in lyrics")) {
				t.Fatal("Find must not crowd the narrow player")
			}
		})
	}
}
