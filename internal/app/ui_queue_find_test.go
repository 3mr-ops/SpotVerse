package app

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestQueueFinderTracksLoadedPlayOrderAndOccurrences(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]spotify.Track{
		{ID: "now", Name: "Night now"},
		{ID: "a", Name: "Night one"},
		{ID: "b", Name: "Another song", Artists: []spotify.Artist{{Name: "Night artist"}}},
		{ID: "a", UID: "second occurrence", Name: "Night one"},
	})
	f := queueFinder{query: "night"}
	order, at := a.pl.PlayOrder()
	hits := f.matches(a.pl.Queue(), order, at, a.pl.QueueOrderVersion())
	if len(hits) != 3 || hits[0].key.index != 1 || hits[2].key.uid != "second occurrence" {
		t.Fatalf("history, unknown indices, or repeated tracks mishandled: %+v", hits)
	}
	if allocs := testing.AllocsPerRun(30, func() { f.matches(a.pl.Queue(), order, at, a.pl.QueueOrderVersion()) }); allocs != 0 {
		t.Fatalf("unchanged query allocated %v", allocs)
	}
	old := hits[0]
	a.pl.PlayNext(a.pl.Queue()[2])
	changed, at := a.pl.PlayOrder()
	if &order[0] != &changed[0] {
		t.Fatal("fixture no longer exercises same backing slice")
	}
	hits = f.matches(a.pl.Queue(), changed, at, a.pl.QueueOrderVersion())
	if len(hits) != 3 || hits[0].key.index != 2 || old.stillAt(a.pl.Queue(), changed, at) {
		t.Fatalf("same-length reorder left a stale occurrence: %+v", hits)
	}
}
func TestQueueFinderReadOnlyFromListEnglishAndArabic(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.nowPlaying, a.npPane = true, paneQueue
			tracks := []spotify.Track{{ID: "now", Name: "Now playing fixture"}}
			title, term := "Final canal", "canal"
			if lang == "ar" {
				title, term = "قناة أخيرة", "قناة"
			}
			for i := 1; i <= 12; i++ {
				tr := spotify.Track{ID: fmt.Sprint(i), Name: fmt.Sprintf("Filler %02d", i)}
				if i == 6 || i == 11 {
					tr.ID, tr.UID, tr.Name = "duplicate", fmt.Sprint(i), title
				}
				tracks = append(tracks, tr)
			}
			a.pl.Cue(tracks)
			o, at := a.pl.PlayOrder()
			original := slices.Clone(o)
			globalSpace := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.Root().Background(ui.Hex("#17191c")).TextColor(white)
				a.pal = paletteFor(c.Theme())
				root := ui.Column(c).Fill()
				if !a.queueFinderHasFocus(c) {
					root.OnShortcut(0, ui.KeySpace, func() { globalSpace++ })
				}
				root.Children(func() { a.queuePane(c) })
			}, 375, 365)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			if a.queueFinder.open || a.queueList.Reorder == nil {
				t.Fatal("finder replaced the default queue list")
			}
			click(t, tt, l10n.T("Find in queue"))
			tt.Frame()
			if !tt.Focused(l10n.T("Search upcoming tracks")) {
				t.Fatal("search field not focused")
			}
			tt.Type(term)
			tt.Frame()
			first, ok1 := tt.AccessByRole(ui.RoleButton, "6. "+title)
			last, ok2 := tt.AccessByRole(ui.RoleButton, "11. "+title)
			if !ok1 || !ok2 || last.Bounds.X < 0 || last.Bounds.X+last.Bounds.W > 375 || first.Bounds.Y >= last.Bounds.Y {
				t.Fatalf("duplicate rows not distinguished or off-screen: %v %v", first.Bounds, last.Bounds)
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			if !tt.Focused("11. " + title) {
				t.Fatal("keyboard did not reach later occurrence")
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			f := &a.queueFinder
			if f.open || !f.highlight || f.located.row != 11 || f.located.key.uid != "11" || !tt.HasText(title) {
				t.Fatalf("did not reveal selected occurrence: %+v", f.located)
			}
			after, afterAt := a.pl.PlayOrder()
			if !slices.Equal(after, original) || at != afterAt || a.pl.Current().ID != "now" || a.pl.Playing() || a.pl.CanUndoQueueMove() || globalSpace != 0 {
				t.Fatal("opening finder or locating a song changed the queue or playback")
			}
			click(t, tt, l10n.T("Cover Strip"))
			tt.Frame()
			if !a.queueCovers.open || f.highlight {
				t.Fatal("Cover Strip did not remain separate")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, l10n.T("Find in queue")); ok {
				t.Fatal("finder overlapped Cover Strip")
			}
			click(t, tt, l10n.T("Show queue list"))
			tt.Frame()
			click(t, tt, l10n.T("Find in queue"))
			tt.Frame()
			tt.Type("qwertynotmatching")
			tt.Frame()
			if !tt.HasText(l10n.T("No upcoming tracks match")) {
				t.Fatal("missing honest empty state")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if f.open || !tt.Focused(l10n.T("Find in queue")) {
				t.Fatalf("Escape did not restore the finder trigger (open=%t, query=%q, input focused=%t)", f.open, f.query, tt.Focused(l10n.T("Search upcoming tracks")))
			}
		})
	}
}
