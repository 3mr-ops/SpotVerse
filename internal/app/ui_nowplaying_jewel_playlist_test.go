package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

const jewelTestPlaylistID = "spotify:playlist:3333333333333333333333"

func jewelPlaylistFixture(ar bool) (*app, *spotify.Playlist) {
	a, songs := jewelFixture(ar)
	other := songs[1]
	other.Album.ID = "spotify:album:2222222222222222222222"
	other.Album.Name = "Other album"
	first, second := songs[0], songs[0]
	first.UID, second.UID = "entry-first", "entry-second"
	other.UID = "entry-other"
	songs[2].UID = "entry-third"
	name := "Midnight playlist"
	if ar {
		name = "قائمة منتصف الليل"
	}
	pl := &spotify.Playlist{ID: jewelTestPlaylistID, Name: name, Tracks: []spotify.Track{first, other, second, songs[2]}}
	pl.Creator.Nickname = "DJ North"
	a.playlists[pl.ID] = pl
	a.playingFrom = pl.ID
	// A partial queue starts on the second occurrence of the duplicated
	// track, then includes a song from a different album.
	a.pl.Cue([]spotify.Track{second, other})
	a.settings.LyricsVisualizer = jewelCaseMode
	return a, pl
}

// The actual booklet follows the playing playlist, not the current
// album, and clicking a song from another album jumps to its queue row.
func TestJewelCasePlaylistEntryAndSwitch(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, pl := jewelPlaylistFixture(lang == "ar")
			a.npPane = paneLyrics
			tst := ui.NewTester(a.view, 1440, 840)
			if lang == "ar" {
				tst.SetDirection(ui.RightToLeft)
				tst.SetTitleBar(ui.TitleBar{Left: 138})
			} else {
				tst.SetTitleBar(ui.TitleBar{Right: 138})
			}
			tst.SetPreferences(ui.Preferences{ReduceMotion: true})
			tst.Frame()
			tst.Advance(time.Second)
			tst.Frame()
			book := a.jewelBook(a.pl.Current())
			if book.collection != pl || !book.playlist || book.name != pl.Name || book.active != 2 || len(book.tracks) != 4 || !slices.Equal(book.queueIndices, []int{-1, 1, 0, -1}) {
				t.Fatalf("wrong playlist context/occurrence: %+v", book)
			}
			if _, ok := tst.Find(l10n.T("Playlist tracks")); !ok {
				t.Fatal("playlist tracks not shown")
			}
			var jump = -1
			a.pl.Control = func(kind string, value any) bool {
				if kind == "jump" {
					jump = value.(int)
				}
				return true
			}
			click(t, tst, pl.Tracks[1].Name)
			if jump != 1 {
				t.Fatalf("cross-album track jumped to %d", jump)
			}
			saveTestFrame(t, tst, "jewel-playlist-"+lang+".png")
			// An unrelated page route can't change the actual source.
			a.route = route{page: pagePlaylist, playlist: pl.Tracks[0].Album.ID}
			if a.jewelBook(a.pl.Current()).context != pl.ID {
				t.Fatal("browsing page changed actual playlist source")
			}
			// Actual album playback switches back, without changing mode.
			a.playingFrom = pl.Tracks[0].Album.ID
			album := a.playlists[a.playingFrom]
			a.pl.Cue(album.Tracks)
			tst.Frame()
			book = a.jewelBook(a.pl.Current())
			if book.playlist || book.collection != album || book.name != album.Name || len(book.tracks) != len(album.Tracks) || book.active != 0 {
				t.Fatal("album context did not restore album rows")
			}
			tst.SetSize(900, 620)
			tst.Frame()
			tst.Advance(time.Second)
			tst.Frame()
			if a.jewelCaseActive(900, 620) || a.settings.LyricsVisualizer != jewelCaseMode {
				t.Fatal("compact fallback lost saved Jewel mode")
			}
			if _, ok := tst.Find(l10n.T("Play/Pause")); !ok {
				t.Fatal("compact fallback lost playback controls")
			}
		})
	}
}

// When a selected canonical occurrence is not in this queue, start that
// exact cached collection and index; never jump to another duplicate.
func TestJewelCasePlaylistUnqueuedOccurrence(t *testing.T) {
	a, pl := jewelPlaylistFixture(false)
	var request player.QueueRequest
	var jumped bool
	a.pl.Control = func(kind string, value any) bool {
		if kind == "jump" {
			jumped = true
		}
		if kind == "play" {
			request = value.(player.QueueRequest)
		}
		return true
	}
	a.jewelPlayTrack(a.jewelBook(a.pl.Current()), 0)
	if jumped || request.ContextURI != pl.ID || request.Start != 0 || len(request.Tracks) != 4 || request.Tracks[0].UID != "entry-first" {
		t.Fatalf("wrong playback request %+v", request)
	}
}

// Shuffle changes play order but not canonical row-to-queue indexes; an
// uncached playlist shows that real order and preserves every duplicate.
func TestJewelCasePlaylistShuffleAndFallback(t *testing.T) {
	a, pl := jewelPlaylistFixture(false)
	a.pl.Cue(slices.Clone(pl.Tracks))
	a.pl.ToggleShuffle()
	book := a.jewelBook(a.pl.Current())
	if book.collection != pl || !slices.Equal(book.queueIndices, []int{0, 1, 2, 3}) || book.active != 0 {
		t.Fatalf("shuffle changed canonical row identity: %+v", book)
	}
	// Simulate absence of loaded detail while retaining exact metadata.
	delete(a.playlists, pl.ID)
	a.saved = []spotify.Playlist{{ID: pl.ID, Name: pl.Name}}
	order, at := a.pl.PlayOrder()
	book = a.jewelBook(a.pl.Current())
	if book.collection != nil || !book.playlist || book.name != pl.Name || !book.canLoad || book.active != at || !slices.Equal(book.queueIndices, order) {
		t.Fatalf("fallback not the actual queue order: %+v", book)
	}
	for i, k := range order {
		if book.tracks[i].UID != a.pl.Queue()[k].UID {
			t.Fatal("fallback lost occurrence identity")
		}
	}
	var jump = -1
	a.pl.Control = func(kind string, value any) bool {
		if kind == "jump" {
			jump = value.(int)
		}
		return true
	}
	row := (at + 1) % len(order)
	a.jewelPlayTrack(book, row)
	if jump != order[row] {
		t.Fatalf("fallback clicked %d instead of real queue index %d", jump, order[row])
	}
}

// Duplicate no-UID rows can be mapped only when the complete local
// canonical queue agrees. A partial/sliced queue cannot identify which
// duplicate is current. Relink aliases cannot share a queue occurrence.
func TestJewelCasePlaylistAmbiguousOccurrence(t *testing.T) {
	a, pl := jewelPlaylistFixture(false)
	pl.Tracks[0].UID, pl.Tracks[2].UID = "", ""
	dup := pl.Tracks[2]
	a.pl.Cue([]spotify.Track{dup})
	if actual := a.jewelBook(a.pl.Current()); actual.collection != nil || actual.active != 0 || len(actual.tracks) != 1 {
		t.Fatalf("invented active catalog occurrence: %+v", actual)
	}
	if actual := jewelQueueIndices(pl.Tracks, pl.Tracks, true); !slices.Equal(actual, []int{0, 1, 2, 3}) {
		t.Fatalf("verified full local list didn't map: %v", actual)
	}
	if actual := jewelQueueIndices(pl.Tracks, pl.Tracks, false); actual[0] >= 0 || actual[2] >= 0 {
		t.Fatalf("remote duplicate guessed by position: %v", actual)
	}
	if actual := jewelQueueIndices([]spotify.Track{{ID: "a"}, {ID: "b"}}, []spotify.Track{{ID: "a", LinkedFrom: "b"}}, false); actual[0] >= 0 || actual[1] >= 0 {
		t.Fatalf("relink aliases share occurrence: %v", actual)
	}
}

// The selected Liked Songs context has its own real booklet and is not
// mistaken for an album just because both contain the current song.
func TestJewelCaseLikedSongsContext(t *testing.T) {
	a, pl := jewelPlaylistFixture(false)
	pl.ID = spotify.LikedURI
	a.playlists[spotify.LikedURI] = pl
	a.playingFrom = spotify.LikedURI
	book := a.jewelBook(a.pl.Current())
	if !book.playlist || book.name != l10n.T("Liked Songs") || book.collection != pl || book.active != 2 {
		t.Fatalf("wrong Liked Songs context %+v", book)
	}
}
