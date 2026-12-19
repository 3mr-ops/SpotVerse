package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// When manual tracks are interleaved with originals and unknown tracks,
// headers follow actual playback position rather than regrouping the queue.
func TestUpNextSectionsUseActualOrder(t *testing.T) {
	testLanguage(t, "en")
	rows := []player.QueueSource{player.QueueSourceCollection, player.QueueSourceCollection, player.QueueSourceManual, player.QueueSourceUnknown, player.QueueSourceManual}
	order := []int{0, 2, 4, 1, 3}
	var got []string
	for i := range order {
		got = append(got, upNextSection(func(k int) player.QueueSource { return rows[k] }, order, 0, i))
	}
	want := []string{"", "Queued by you", "", "From the collection", "Up next"}
	if !slices.Equal(got, want) {
		t.Fatalf("headers %q; want %q", got, want)
	}
}

// Both real queue surfaces keep navigation working with localized section
// labels; the Spotify-owned path never advertises local provenance/reorder.
func TestUpNextLocalAndSpotifyQueues(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			for _, mini := range []bool{false, true} {
				a := newTestApp()
				first := spotify.Track{ID: "songA", Name: "First"}
				current := spotify.Track{ID: "songB", Name: "Existing"}
				added := spotify.Track{ID: "songC", Name: "Added"}
				a.pl.Cue([]spotify.Track{first, current})
				if !a.pl.AddToQueue(added) {
					t.Fatal("could not queue test track")
				}
				v := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Grow(1).Children(func() {
						if mini {
							a.miniQueueView(c, a.pal)
						} else {
							a.queuePane(c)
						}
					})
				}, 330, 420)
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				sec, has := v.Find(l10n.T("Queued by you"))
				prior, priorOK := v.Find(current.Name)
				manual, manualOK := v.Find(added.Name)
				if !has || !priorOK || !manualOK || sec.Y <= prior.Y || manual.Y <= sec.Y {
					t.Fatalf("wrong relative layout, mini=%v: %v %v %v", mini, prior, sec, manual)
				}
				hit := -1
				a.pl.Control = func(action string, arg any) bool {
					if action == "jump" {
						hit = arg.(int)
						return true
					}
					return false
				}
				if err := v.Click(added.Name); err != nil {
					t.Fatal(err)
				}
				v.Frame()
				if hit != 2 {
					t.Fatalf("jump selected slot %d, want 2", hit)
				}
				hit = -1
				for range 6 {
					if v.Focused(added.Name) {
						break
					}
					v.Key(0, ui.KeyTab)
					v.Frame()
				}
				if !v.Focused(added.Name) {
					t.Fatalf("queued track is not keyboard reachable, mini=%v", mini)
				}
				v.Key(0, ui.KeyEnter)
				v.Frame()
				if hit != 2 {
					t.Fatalf("keyboard picked slot %d, want 2", hit)
				}
				if !mini && a.queueList.Reorder == nil {
					t.Fatal("local reorder disappeared")
				}
				restore := player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil })
				a.pl.MirrorConnect(first, 0, true)
				a.pl.ConnectQueue([]spotify.Track{first, current, added})
				restore()
				v.Frame()
				if _, ok := v.Find(l10n.T("Spotify Connect queue")); !ok {
					t.Fatalf("Spotify ownership label missing, mini=%v", mini)
				}
				if _, ok := v.Find(l10n.T("Queued by you")); ok || (!mini && a.queueList.Reorder != nil) {
					t.Fatalf("Spotify queue implied local editing, mini=%v", mini)
				}
			}
		})
	}
}
