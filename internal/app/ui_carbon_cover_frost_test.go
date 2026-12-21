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
	for _, opt := range carbonScreenLayouts {
		click(t, v, opt.name)
		v.Frame()
		if a.settings.CarbonFullscreen != opt.id || opt.id != "" && a.carbonScreenArtwork.bitmap == nil {
			t.Fatalf("layout not selected or drawn: %s", opt.name)
		}
		_, hasVolume := v.AccessByRole(ui.RoleSlider, l10n.T("Volume"))
		if !hasVolume {
			t.Fatalf("missing volume slider for %s", opt.name)
		}
		play, havePlay := v.AccessByRole(ui.RoleButton, l10n.T("Play/Pause"))
		seek, haveSeek := v.AccessByRole(ui.RoleSlider, l10n.T("Playback position"))
		delta := play.Bounds.X + play.Bounds.W/2 - seek.Bounds.X - seek.Bounds.W/2
		if !havePlay || !haveSeek || delta < -3 || delta > 3 {
			t.Fatalf("play button does not center on the seek track in %s: %v / %v", opt.name, play.Bounds, seek.Bounds)
		}
		if opt.id == carbonBlackoutGrille {
			_, generic := v.AccessByRole(ui.RoleHeading, "Blackout")
			if _, ok := v.AccessByRole(ui.RoleHeading, a.pl.Current().Name); !ok || generic {
				t.Fatal("Blackout still uses a generic heading instead of the song title")
			}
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

// Widget Deck keeps the metadata above a full-width lyric reader in both
// directions rather than giving the cover a full-height sidebar.
func TestCarbonWidgetDeckCompactHeader(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.settings.AppTheme = carbonThemeID
			a.settings.CarbonFullscreen = carbonWidgetDeck
			a.settings.Language = lang
			a.pal = a.themePalette(carbonThemeID, true)
			tr := a.pl.Current()
			art := a.art.original.cover
			tile := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Gradient(ui.Hex("#313951"), ui.Hex("#e5d7c8"), 45)
			}, 48, 48)
			tile.Frame()
			art.matrixSource = tile.Image()
			r := ui.NewTesterWith(func(c *ui.Context) {
				w, h := c.Size()
				a.carbonFocusArt(c, tr, art, w, h)
			}, 1440, 850, ui.TesterOptions{Dark: true})
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				r.SetDirection(ui.RightToLeft)
			}
			for _, w := range []int{1440, 600} {
				r.SetSize(w, 850)
				r.Frame()
				if _, ok := r.AccessByRole(ui.RoleSlider, l10n.T("Volume")); !ok {
					t.Fatalf("missing Widget Deck volume slider at width %d", w)
				}
				header, ok := r.AccessByRole(ui.RoleHeading, tr.Name)
				trackLine := "We follow where the colors go"
				reader, shown := r.AccessByRole(ui.RoleButton, trackLine)
				if !ok || !shown || reader.Bounds.Y <= header.Bounds.Y ||
					header.Bounds.Y > 165 || absWidget(reader.Bounds.X+reader.Bounds.W/2-float32(w)/2) > 4 {
					t.Fatalf("Widget Deck is not a compact header above centered lyrics: %v / %v", header.Bounds, reader.Bounds)
				}
				if w == 1440 {
					saveTestFrame(t, r, "widget-deck-header-"+lang+".png")
				}
			}
		})
	}
}

func absWidget(x float32) float32 { return max(x, -x) }
