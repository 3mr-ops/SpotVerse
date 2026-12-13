package app

import (
	"testing"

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
