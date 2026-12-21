package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
	"vinyl/internal/l10n"

	"vinyl/internal/spotify"
)

// Keeps Smart Shuffle useful if the related endpoint returns only queued tracks.
func TestSmartShuffleFallsBackForDuplicateRecommendations(t *testing.T) {
	related, radio := smartRelatedTracks, radioTracks
	t.Cleanup(func() { smartRelatedTracks, radioTracks = related, radio })
	smartRelatedTracks = func(string) ([]spotify.Track, error) {
		return []spotify.Track{{ID: "queued"}}, nil
	}
	radioTracks = func(uri string) ([]spotify.Track, error) {
		if uri != "spotify:track:seed" {
			t.Fatalf("unexpected radio seed %q", uri)
		}
		return []spotify.Track{{ID: "new"}}, nil
	}
	got, err := smartShuffleTracks("spotify:track:seed", []spotify.Track{{ID: "queued"}})
	if err != nil || len(got) != 1 || got[0].ID != "new" {
		t.Fatalf("fallback returned %v, %v", got, err)
	}
	smartRelatedTracks = func(string) ([]spotify.Track, error) {
		return []spotify.Track{{ID: "related"}}, nil
	}
	got, err = smartShuffleTracks("spotify:track:seed", nil)
	if err != nil || len(got) != 1 || got[0].ID != "related" {
		t.Fatalf("related feed returned %v, %v", got, err)
	}
}

// The visible dock action starts recommendations with the current track,
// without requiring a context menu or toggling ordinary shuffle first.
func TestSmartShuffleDockButtonRunsCurrentTrack(t *testing.T) {
	testLanguage(t, "en")
	a := portraitTestApp(false)
	a.nowPlaying = false
	a.route = route{page: pageHome}
	a.homeSections = matrixProofShelves(a, false)
	a.pl.Cue([]spotify.Track{{ID: "visible-seed", Name: "Fixture", Duration: 180000}})
	seen := make(chan string, 1)
	prior := smartRelatedTracks
	smartRelatedTracks = func(s string) ([]spotify.Track, error) {
		seen <- s
		return []spotify.Track{{ID: "suggestion"}}, nil
	}
	defer func() { smartRelatedTracks = prior }()
	v := ui.NewTester(a.view, 1440, 880)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	click(t, v, l10n.T("Smart Shuffle"))
	select {
	case seed := <-seen:
		if seed != "spotify:track:visible-seed" {
			t.Fatalf("wrong recommendation seed %q", seed)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Smart Shuffle did not start recommendations")
	}
	if a.pl.Shuffle() {
		t.Fatal("button toggled plain shuffle before recommendations arrived")
	}
}
