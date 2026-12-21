package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// Frost uses the same track artwork as the sharp cover without keeping the paused reader rendering.
func TestCarbonCoverFrostPausedReader(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.settings.AppTheme = carbonThemeID
			a.settings.Language = lang
			a.npPane = paneLyrics
			a.lyricsFull = true
			// Independently supply a visibly colored, cached blurred companion.
			art := a.art.original.cover
			frame := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.Hex("#2894ad"))
			}, 48, 48)
			frame.Frame()
			art.backdrop = ui.NewBitmap(frame.Image())
			r := ui.NewTester(a.view, 1440, 880)
			if lang == "ar" {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			r.Frame()
			saveTestFrame(t, r, "frost-lyrics-"+lang+".png")
			before := r.Image()
			art.backdrop = nil
			r.Frame()
			after := r.Image()
			x := 260
			coverX := 1060
			if lang == "ar" {
				x = 1180
				coverX = 380
			}
			if before.At(coverX, 380) == after.At(coverX, 380) {
				t.Fatal("grainy backdrop did not replace the artwork inset")
			}
			if before.At(x, 245) == after.At(x, 245) {
				t.Fatal("whole-cover blur did not reach behind the lyrics")
			}
			art.backdrop = ui.NewBitmap(frame.Image())
			r.Frame()
			click(t, r, l10n.T("Exit full screen"))
			r.Frame()
			if a.lyricsFull || a.npPane != paneLyrics || !a.nowPlaying {
				t.Fatal("cover backdrop intercepted exiting the lyrics reader")
			}
			saveTestFrame(t, r, "frost-folio-"+lang+".png")
		})
	}
}

// Each preview layout is selectable, retains real seeking, and reuses a
// static texture as the playhead moves.
func TestCarbonSelectedFullscreenLayoutsRetainPlayback(t *testing.T) {
	testLanguage(t, "en")
	a := portraitTestApp(false)
	a.settings.AppTheme = carbonThemeID
	a.npPane = paneLyrics
	a.lyricsFull = true
	art := a.art.original.cover
	tile := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#A5B8C6"))
	}, 48, 48)
	tile.Frame()
	art.matrixSource = tile.Image()
	art.backdrop = ui.NewBitmap(art.matrixSource)
	v := ui.NewTester(a.view, 1440, 880)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	for _, opt := range carbonScreenLayouts[1:] {
		click(t, v, opt.name)
		v.Frame()
		if a.settings.CarbonFullscreen != opt.id || a.carbonScreenArtwork.bitmap == nil {
			t.Fatalf("layout not selected or drawn: %s", opt.name)
		}
		cached := a.carbonScreenArtwork.bitmap
		a.pl.Seek(8 * time.Second)
		v.Frame()
		if a.carbonScreenArtwork.bitmap != cached {
			t.Fatalf("album texture was regenerated at new lyric position for %s", opt.name)
		}
		if _, ok := v.AccessByRole(ui.RoleSlider, l10n.T("Playback position")); !ok {
			t.Fatalf("no seek slider in %s", opt.name)
		}
	}
	v.Key(0, ui.KeyEscape)
	v.Frame()
	if a.lyricsFull || a.carbonScreenArtwork.bitmap != nil {
		t.Fatal("leaving fullscreen did not clear the artwork cache")
	}
}
