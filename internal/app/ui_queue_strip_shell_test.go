package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestQueueStripActualAppShell(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.settings.LyricsTheme = "dark"
			a.settings.Fog = false
			a.settings.GlassIntensity = 0
			a.settings.LyricsLanguage = "off"
			a.nowPlaying, a.npPane = true, paneQueue
			a.queueCovers.open = true
			a.homeSections = testSections(1)
			a.settings.HideHomeShortcuts = true
			names := []string{"Bloom at midnight", "Paper moon", "Measured sky", "A room in light", "Long summer", "Northern lights"}
			if lang == "ar" {
				names = []string{"زهر منتصف الليل", "قمر من ورق", "سماء هادئة", "غرفة في الضوء", "صيف طويل", "أضواء الشمال"}
			}
			tracks := make([]spotify.Track, 0, len(names))
			for i, name := range names {
				source := fmt.Sprintf("synthetic:queue-shell-%d", i)
				by := fmt.Sprintf("Studio %02d", i+1)
				if lang == "ar" {
					by = fmt.Sprintf("استوديو %02d", i+1)
				}
				tr := spotify.Track{ID: fmt.Sprintf("queue-shell-%d", i), UID: fmt.Sprint(i), Name: name, Duration: int64(159000 + i*17000),
					Album: spotify.Album{PicURL: source, Name: name}, Artists: []spotify.Artist{{Name: by}}}
				tracks = append(tracks, tr)
				art := editorialFixtureArt(i)
				if i == 0 {
					a.art.original = activeOriginalArt{source: source, cover: art, finished: true}
				}
				for _, size := range [...]int{48, 64, 96, 120, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640} {
					a.art.art[regularCoverRequest(source, size)] = art
					a.art.art[regularCoverRequest(source, size)+"#backdrop"] = art
				}
			}
			a.pl.Cue(tracks)
			const width, height = 1160, 750
			v := ui.NewTester(a.view, width, height)
			v.SetDark(true)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(650 * time.Millisecond)
			v.Move(width/2, 24)
			v.Frame()
			saveTestFrame(t, v, "astra-queue-shell-after-"+lang+".png")
			if !v.HasText(l10n.T("Show queue list")) || !v.HasText(names[1]) || v.HasText(names[5]) || a.pl.Playing() {
				t.Fatal("wrong real queue surface or queue cap")
			}

			artist := "Studio 02"
			if lang == "ar" {
				artist = "استوديو 02"
			}
			if !v.HasText(artist) || !v.HasText(l10n.T("Show track in queue")) {
				t.Fatal("actual queue did not reveal the artist or exact-list action")
			}
			v.SetSize(792, 650)
			v.Frame()
			v.Advance(100 * time.Millisecond)
			saveTestFrame(t, v, "astra-queue-shell-compact-"+lang+".png")
			if len(a.art.busy) != 0 {
				t.Fatalf("queue fixture requested nonresident art: %v", a.art.busy)
			}
		})
	}
}
