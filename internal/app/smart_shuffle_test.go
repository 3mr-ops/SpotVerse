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

func TestSmartShuffleQueueActionWorksOnSingleTrack(t *testing.T) {
	testLanguage(t, "en")
	a := portraitTestApp(false)
	a.pl.Cue([]spotify.Track{{ID: "seed", Name: "Seed", Duration: 180000}})
	a.npPane = paneQueue
	oldLookup, oldPost := smartRelatedTracks, smartShufflePost
	t.Cleanup(func() { smartRelatedTracks, smartShufflePost = oldLookup, oldPost })
	requests := 0
	posted := make(chan func(), 1)
	smartRelatedTracks = func(seed string) ([]spotify.Track, error) {
		requests++
		return []spotify.Track{{ID: "suggestion", Name: "Suggestion", Duration: 180000}}, nil
	}
	smartShufflePost = func(_ *app, fn func()) { posted <- fn }
	v := ui.NewTester(a.queuePane, 340, 600)
	v.Frame()
	label := l10n.T("Smart Shuffle")
	if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || button.Disabled || button.Checked {
		t.Fatal("single-track queue has no usable Smart Shuffle action")
	}
	click(t, v, label)
	select {
	case complete := <-posted:
		complete()
	case <-time.After(2 * time.Second):
		t.Fatal("did not load queue recommendations")
	}
	v.Frame()
	if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || !button.Checked || len(a.pl.Queue()) != 2 {
		t.Fatal("turning Smart Shuffle on did not update the queue and toggle")
	}
	click(t, v, label)
	v.Frame()
	if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || button.Checked || len(a.pl.Queue()) != 1 || requests != 1 {
		t.Fatal("second click fetched more suggestions or failed to turn Smart Shuffle off")
	}
}

func TestSmartShuffleDoesNotModifyAReplacedOrSpotifyOwnedQueue(t *testing.T) {
	a := portraitTestApp(false)
	oldLookup, oldPost := smartRelatedTracks, smartShufflePost
	t.Cleanup(func() { smartRelatedTracks, smartShufflePost = oldLookup, oldPost })
	posted := make(chan func(), 1)
	smartRelatedTracks = func(seed string) ([]spotify.Track, error) {
		return []spotify.Track{{ID: "suggestion", Name: "Suggestion"}}, nil
	}
	smartShufflePost = func(_ *app, fn func()) { posted <- fn }
	letPlay := []spotify.Track{{ID: "same", Name: "Same", Duration: 180000}}
	a.pl.Cue(letPlay)
	a.smartShuffle()
	a.pl.Cue(letPlay)
	select {
	case complete := <-posted:
		complete()
	case <-time.After(2 * time.Second):
		t.Fatal("did not load recommendations")
	}
	if a.smartShuffling || a.pl.Shuffle() || len(a.pl.Queue()) != 1 {
		t.Fatal("recommendations leaked into another playback session with the same song")
	}
	a.connect = &connectState{ref: &spotify.ConnectRef{}}
	a.smartShuffle()
	if a.smartShuffling || a.pl.Shuffle() || len(a.pl.Queue()) != 1 {
		t.Fatal("Spotify Connect ownership was ignored")
	}
}
