package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
	"vinyl/internal/spotify"
)

func TestArtistFeaturedTracksTabsAndPlayback(t *testing.T) {
	testLanguage(t, "en")
	a := artistApp()
	a.route = route{page: pageArtist, artist: easonURI}
	pg := a.artists[easonURI]
	pg.AppearsOn = spotify.Releases{Kind: spotify.KindAppearsOn, Items: []spotify.Playlist{{ID: "spotify:album:guest-album", Name: "Fixture guest album"}}, Total: 1}
	pg.AppearsOnLoaded = true
	pg.GuestTracks = spotify.GuestTrackScan{ReleaseIndex: 1, Tracks: []spotify.Track{{ID: "guest-song", Name: "Fixture guest song", Duration: 180000}, {ID: "second-song", Name: "Second feature song", Duration: 175000}}}
	view := ui.NewTester(a.view, 1200, 1550)
	view.Frame()
	click(t, view, "Featured Tracks")
	if !view.HasText("Fixture guest song") || view.HasText("Fixture guest album") {
		t.Fatal("Featured Tracks did not show only the guest track")
	}
	first, firstOK := view.AccessByRole(ui.RoleButton, "Fixture guest song")
	second, secondOK := view.AccessByRole(ui.RoleButton, "Second feature song")
	if !firstOK || !secondOK || first.Bounds.Y != second.Bounds.Y || first.Bounds.X == second.Bounds.X || first.Bounds.H < 110 {
		t.Fatalf("guest songs are not art cards in a horizontal grid: %v / %v", first.Bounds, second.Bounds)
	}
	click(t, view, "Appears On")
	if !view.HasText("Fixture guest album") || view.HasText("Fixture guest song") {
		t.Fatal("Appears On did not retain the separate release view")
	}
	click(t, view, "Featured Tracks")
	click(t, view, "Second feature song")
	if now := a.pl.Current(); now == nil || now.ID != "second-song" || len(a.pl.Queue()) != 2 {
		t.Fatalf("track click did not play the guest track: %v", now)
	}
}

func TestArtistFeaturedTracksPrefetchFiresOncePerApproach(t *testing.T) {
	pg := &spotify.ArtistPage{}
	if guestPrefetchNearEnd(pg, true, false) {
		t.Fatal("prefetched while not ready")
	}
	if !guestPrefetchNearEnd(pg, true, true) {
		t.Fatal("did not prefetch on approach")
	}
	if guestPrefetchNearEnd(pg, true, true) {
		t.Fatal("sentinel staying visible caused repeat")
	}
	if guestPrefetchNearEnd(pg, false, true) {
		t.Fatal("prefetched offscreen")
	}
	if !guestPrefetchNearEnd(pg, true, true) {
		t.Fatal("second approach did not prefetch")
	}
	now := time.Now()
	noteArtistAppearanceThrottle(pg, &spotify.Throttled{Wait: 57 * time.Second}, now)
	if !pg.GuestTracksRetryAt.Equal(now.Add(57 * time.Second)) {
		t.Fatal("did not honor Spotify retry-after")
	}
}
