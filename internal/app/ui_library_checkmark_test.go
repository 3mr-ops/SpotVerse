package app

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestDiscoverCardLibraryCheckmark(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			item := spotify.Playlist{ID: "spotify:album:owned", Name: "Same title"}
			a.profile = &spotify.Profile{UserID: "fixture-listener"}
			v := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Column(c).Width(140).Children(func() { a.playlistCard(c.Key(item.ID), &item) })
			}, 340, 400)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			read := func(want string) ui.Rect {
				t.Helper()
				v.Frame()
				node, ok := v.AccessByRole(ui.RoleButton, item.Name)
				if !ok || node.Description != want {
					t.Fatalf("card description %q, want %q (exists %v)", node.Description, want, ok)
				}
				return node.Bounds
			}
			unmarked := read("")
			a.setLibrarySaved([]spotify.Playlist{{ID: "spotify:album:other", Name: item.Name}})
			read("")
			a.setLibrarySaved(append(a.saved, item))
			if marked := read(l10n.T("In your library")); marked != unmarked {
				t.Fatal("checkmark moved or resized the card")
			}
			if err := v.Click(item.Name); err != nil {
				t.Fatal(err)
			}
			if a.next == nil || a.next.playlist != item.ID {
				t.Fatal("checkmark interfered with opening the card")
			}
			a.profile = nil
			read("")
		})
	}
}

func TestLibraryCheckmarkOnlyMarksKnownCollections(t *testing.T) {
	a := newTestApp()
	a.profile = &spotify.Profile{UserID: "fixture-listener"}
	a.setLibraryMine([]spotify.Playlist{{ID: "spotify:playlist:mine"}, {ID: "spotify:album:not-owned-album"}})
	a.setLibrarySaved([]spotify.Playlist{{ID: "spotify:playlist:kept"}, {ID: "spotify:album:kept"}, {ID: spotify.LikedURI}, {ID: "spotify:track:kept"}, {ID: "spotify:playlist:"}})
	for _, uri := range []string{"spotify:playlist:mine", "spotify:playlist:kept", "spotify:album:kept"} {
		if !a.knownLibraryCollection(uri) {
			t.Fatal("missing checkmark", uri)
		}
	}
	for _, uri := range []string{spotify.LikedURI, "spotify:track:kept", "spotify:playlist:missing", "spotify:playlist:", "spotify:album:not-owned-album"} {
		if a.knownLibraryCollection(uri) {
			t.Fatal("inferred checkmark", uri)
		}
	}
}

func TestLibraryCheckmarkIndexLargeAndMutable(t *testing.T) {
	a := newTestApp()
	saved := make([]spotify.Playlist, 16000)
	for i := range saved {
		saved[i].ID = "spotify:album:" + strconv.Itoa(i)
	}
	a.setLibrarySaved(saved)
	a.setLibraryMine([]spotify.Playlist{{ID: "spotify:playlist:before"}})
	if !a.knownLibraryCollection("spotify:album:15999") || len(a.libraryMembership.ids) != 16001 {
		t.Fatal("large snapshot was not indexed")
	}
	if got := testing.AllocsPerRun(100, func() {
		if !a.knownLibraryCollection("spotify:album:15999") {
			panic("index lost")
		}
	}); got != 0 {
		t.Fatalf("cached lookups allocated %v times per call", got)
	}
	a.setLibrarySaved([]spotify.Playlist{{ID: "spotify:album:before"}})
	a.setLibrarySaved([]spotify.Playlist{{ID: "spotify:album:after"}})
	a.setLibraryMine([]spotify.Playlist{{ID: "spotify:playlist:after"}})
	if a.knownLibraryCollection("spotify:album:before") || a.knownLibraryCollection("spotify:playlist:before") ||
		!a.knownLibraryCollection("spotify:album:after") || !a.knownLibraryCollection("spotify:playlist:after") {
		t.Fatal("same-size replacements left stale entries")
	}
	a.receiveMine("listener", a.mineGen, &spotify.Library{Saved: []spotify.Playlist{{ID: "spotify:album:refreshed"}}}, nil)
	if a.knownLibraryCollection("spotify:album:after") || !a.knownLibraryCollection("spotify:album:refreshed") {
		t.Fatal("refresh did not replace membership")
	}
	a.profile = nil
	a.resetLibraryCollections()
	if a.libraryMembership.ids != nil || a.knownLibraryCollection("spotify:album:refreshed") {
		t.Fatal("old index retained on sign-out")
	}
	a.profile = &spotify.Profile{UserID: "new-listener"}
	a.setLibrarySaved([]spotify.Playlist{{ID: "spotify:album:new-listener"}})
	if a.knownLibraryCollection("spotify:album:refreshed") || !a.knownLibraryCollection("spotify:album:new-listener") {
		t.Fatal("different account received old membership")
	}
}

func BenchmarkLibraryCheckmarkCached(b *testing.B) {
	a := newTestApp()
	saved := make([]spotify.Playlist, 16000)
	for i := range saved {
		saved[i].ID = "spotify:album:" + strconv.Itoa(i)
	}
	a.setLibrarySaved(saved)
	if !a.knownLibraryCollection("spotify:album:15999") {
		b.Fatal("missing seed")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.knownLibraryCollection("spotify:album:15999")
	}
}
