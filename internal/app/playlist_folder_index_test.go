package app

import (
	"strconv"
	"testing"
	"time"

	"vinyl/internal/spotify"
)

func TestFolderPlaylistIndexTracksCatalogChanges(t *testing.T) {
	a := newTestApp()
	const one = "spotify:playlist:first"
	const two = "spotify:playlist:second"
	const three = "spotify:playlist:third"
	made := []spotify.Playlist{{ID: one, Name: "Made"}, {ID: two, Name: "Another"}}
	saved := []spotify.Playlist{{ID: one, Name: "Saved"}, {ID: "spotify:album:ignore"}}
	a.setLibraryMine(made)
	a.setLibrarySaved(saved)
	if known := a.knownFolderPlaylists(); len(known) != 2 || known[one] != &saved[0] || known[two] != &made[1] {
		t.Fatal("folder index lost existing summary precedence or admitted an album")
	}

	// Reorder and replace on the same backing array: length and slice
	// identity alone would both miss this change.
	made[0], made[1] = made[1], made[0]
	made[0] = spotify.Playlist{ID: three, Name: "Last one"}
	a.setLibraryMine(made)
	if known := a.knownFolderPlaylists(); known[two] != nil || known[three] != &made[0] {
		t.Fatal("folder index kept a replaced entry from the same backing array")
	}
	a.setPlaylistName(three, "Now named")
	if p := a.knownFolderPlaylists()[three]; p == nil || p.Name != "Now named" {
		t.Fatal("in-place rename wasn't visible in the cached index")
	}

	// A resolved page can have a route key unlike its canonical URI. It
	// should still replace the sidebar credit and cover for the real entry.
	const route = "fixture-route"
	detail := &spotify.Playlist{ID: one, Name: "Loaded page", CoverURL: "fixture:cover"}
	a.receivePlaylist(route, detail, nil, false, time.Time{})
	if known := a.knownFolderPlaylists(); known[one] != detail || known[route] != nil {
		t.Fatal("arrival didn't update the canonical folder entry")
	}
	replacement := &spotify.Playlist{ID: one, Name: "Updated page"}
	a.setCachedPlaylist(route, replacement)
	if a.knownFolderPlaylists()[one] != replacement {
		t.Fatal("same-size detail replacement kept the old result")
	}
	a.deleteCachedPlaylist(route)
	if a.knownFolderPlaylists()[one] != &saved[0] {
		t.Fatal("forgetting a detail didn't restore the sidebar summary")
	}

	saved[0] = spotify.Playlist{ID: "spotify:playlist:fromSaved", Name: "Other saved item"}
	a.setLibrarySaved(saved)
	if known := a.knownFolderPlaylists(); known[one] != &made[1] || known[saved[0].ID] != &saved[0] {
		t.Fatal("same backing array replacement in saved items kept stale credits")
	}
	const refreshed = "spotify:playlist:fromLibrary"
	a.receiveMine(a.profile.UserID, a.mineGen, &spotify.Library{Saved: []spotify.Playlist{{ID: refreshed}}}, nil)
	if known := a.knownFolderPlaylists(); len(known) != 1 || known[refreshed] == nil || known[one] != nil {
		t.Fatal("a completed library load didn't refresh the known folder items")
	}

	// An unrelated loaded album cannot force a rebuild, even if a view
	// is currently rendering many folders.
	a.setCachedPlaylist("album-route", &spotify.Playlist{ID: "spotify:album:cover"})
	if a.folders.index.known == nil {
		t.Fatal("an album detail invalidated a playlist-only index")
	}
	if got := testing.AllocsPerRun(25, func() {
		if known := a.knownFolderPlaylists(); known[refreshed] == nil || known["spotify:album:cover"] != nil {
			panic("folder lookup changed")
		}
	}); got != 0 {
		t.Fatalf("warm lookup rebuilt its index: %.1f allocations", got)
	}
}

// Use the same synchronous collection resets as sign-in, without starting
// Spotify/network work or reading a stored profile/session on either side.
func TestFolderPlaylistIndexDoesNotCarryAnAccountAcrossSignIn(t *testing.T) {
	a := newTestApp()
	const first = "spotify:playlist:firstaccount"
	const second = "spotify:playlist:secondaccount"
	const detail = "spotify:playlist:loadedBefore"
	a.setLibraryMine([]spotify.Playlist{{ID: first}})
	a.setCachedPlaylist(detail, &spotify.Playlist{ID: detail})
	if len(a.knownFolderPlaylists()) != 2 {
		t.Fatal("fixture didn't populate the first profile")
	}
	a.profile = nil
	if a.knownFolderPlaylists() != nil || a.folders.index.known != nil {
		t.Fatal("signed-out lookup kept another profile's entries")
	}
	oldAccount := "listener"
	a.profile = &spotify.Profile{UserID: "fixture-new-account"}
	a.resetLibraryCollections()
	a.resetCachedPlaylists()
	if len(a.knownFolderPlaylists()) != 0 {
		t.Fatal("the second account saw the first account's details")
	}
	a.receiveMine(oldAccount, a.mineGen, &spotify.Library{Made: []spotify.Playlist{{ID: first}}}, nil)
	a.receiveMine(a.profile.UserID, a.mineGen, &spotify.Library{Made: []spotify.Playlist{{ID: second}}}, nil)
	if known := a.knownFolderPlaylists(); len(known) != 1 || known[second] == nil || known[first] != nil || known[detail] != nil {
		t.Fatal("account change mixed the profile's known playlists")
	}
}

func BenchmarkFolderPlaylistIndexPerFrame(b *testing.B) {
	a := newTestApp()
	const entries = 600
	mine, saved := make([]spotify.Playlist, entries/2), make([]spotify.Playlist, entries/2)
	for i := range mine {
		mine[i] = spotify.Playlist{ID: "spotify:playlist:mine" + strconv.Itoa(i)}
		saved[i] = spotify.Playlist{ID: "spotify:playlist:saved" + strconv.Itoa(i)}
		if i%6 == 0 {
			a.setCachedPlaylist(mine[i].ID, &spotify.Playlist{ID: mine[i].ID, Name: "Loaded detail"})
		}
	}
	a.setLibraryMine(mine)
	a.setLibrarySaved(saved)
	if len(a.knownFolderPlaylists()) != entries {
		b.Fatal("setup didn't create the exact source inventory")
	}
	type method struct {
		name string
		call func() map[string]*spotify.Playlist
	}
	for _, m := range []method{
		{"rebuild-each-frame", a.buildFolderPlaylistIndex},
		{"reuse-stable-snapshot", a.knownFolderPlaylists},
	} {
		b.Run(m.name, func(b *testing.B) {
			b.ReportAllocs()
			var got map[string]*spotify.Playlist
			for b.Loop() {
				got = m.call()
			}
			if len(got) != entries {
				b.Fatal("benchmark lost folder items")
			}
		})
	}
}
