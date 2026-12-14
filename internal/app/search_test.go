package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

// Exact title and artist matches must outrank unrelated results and duplicates.
func TestSearchRanksExactSongAndArtist(t *testing.T) {
	tracks := []spotify.Track{
		{ID: "other", Name: "Bésame Mucho", Artists: []spotify.Artist{{Name: "Another Singer"}}},
		{ID: "right", Name: "Bésame Mucho", Artists: []spotify.Artist{{Name: "Consuelo Velázquez"}}},
		{ID: "right", Name: "Bésame Mucho", Artists: []spotify.Artist{{Name: "Consuelo Velázquez"}}},
	}
	result := rankSearchTracks("Consuelo Velazquez — Besame Mucho", tracks)
	if len(result) != 2 || result[0].ID != "right" {
		t.Fatalf("unexpected ranking: %v", result)
	}
}

// Search should keep typing focus when a cached suggestion opens.
func TestSearchShortcutAndSuggestions(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings.SidebarCollapsed = true
	a.suggestions.cache = map[string][]searchSuggestion{
		"be": {{name: "Bésame Mucho", destination: route{page: pageTrack, track: "song"}}},
	}
	tt := ui.NewTester(a.view, 1200, 820)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Type("be")
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if a.settings.SidebarCollapsed || a.query != "be" || !tt.HasText("Bésame Mucho") {
		t.Fatalf("shortcut or suggestions missing, query=%q, collapsed=%t", a.query, a.settings.SidebarCollapsed)
	}
	tt.Type("s")
	tt.Frame()
	if a.query != "bes" {
		t.Fatalf("suggestions stole input focus: %q", a.query)
	}
}

// searchApp is on the results of a search that found 25 songs, an artist,
// and an album, a playlist and a podcast.
func searchApp() *app {
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageSearch}
	a.searched = "陈奕迅"
	for i := range 25 {
		a.results = append(a.results, spotify.Track{ID: fmt.Sprint(i), Name: fmt.Sprint("歌", i+1),
			Artists: []spotify.Artist{{Name: "陳奕迅"}}, Album: spotify.Album{Name: "U87"}, Duration: 200000})
	}
	a.found = []spotify.ArtistCard{{ID: "spotify:artist:1", Name: "陳奕迅"}}
	a.foundAlbums = []spotify.Playlist{{ID: "spotify:album:1", Name: "U87", Note: "Album"}}
	a.foundLists = []spotify.Playlist{{ID: "spotify:playlist:1", Name: "陈奕迅精选"}}
	a.foundShows = []spotify.Playlist{{ID: "spotify:show:1", Name: "粤语时光"}}
	return a
}

// A search lists its first ten songs, which a click plays; "show all"
// lists the rest, and "show less" folds them again.
func TestSearchFoldsSongs(t *testing.T) {
	a := searchApp()
	tt := ui.NewTester(a.view, 1200, 900)
	tt.Frame()
	if _, ok := tt.Find("歌10"); !ok {
		t.Fatal("the tenth song does not show")
	}
	if _, ok := tt.Find("歌11"); ok {
		t.Fatal("the eleventh song shows before asking")
	}
	if err := tt.Click("歌3"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if cur := a.pl.Current(); cur == nil || cur.ID != "2" || len(a.pl.Queue()) != 10 {
		t.Fatalf("playing %v of %d, want 歌3 of the 10 shown", cur, len(a.pl.Queue()))
	}

	if err := tt.Click("Show all"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("歌11"); !ok {
		t.Fatal("the eleventh song does not show after asking")
	}
	if err := tt.Click("Show less"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("歌11"); ok {
		t.Error("the eleventh song still shows after folding")
	}
}

// With NM_FRAMES set, saves a search's results, folded and in full, light
// and dark.
func TestSearchFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	for _, dark := range []bool{false, true} {
		a := searchApp()
		tt := ui.NewTester(a.view, 1200, 1500)
		tt.SetDark(dark)
		tt.Advance(time.Second)
		tt.Frame()
		mode := "light"
		if dark {
			mode = "dark"
		}
		f, _ := os.Create(filepath.Join(dir, "search-"+mode+".png"))
		png.Encode(f, tt.Image())
		f.Close()
	}
}

// Choosing a mixed-script suggestion from an RTL search opens the right track.
func TestArabicSearchSuggestionOpensTrack(t *testing.T) {
	testLanguage(t, "ar")
	a := newTestApp()
	a.suggestions.cache = map[string][]searchSuggestion{
		"ليل": {{name: "ليل (Live)", subtitle: "فنان", destination: route{page: pageTrack, track: "night-track"}}},
	}
	view := ui.NewTester(a.view, 1000, 700)
	view.SetDirection(ui.RightToLeft)
	click(t, view, "بحث")
	view.Type("ليل")
	view.Frame()
	view.Advance(300 * time.Millisecond)
	view.Frame()
	saveTestFrame(t, view, "ar-search-suggestions.png")
	click(t, view, "ليل (Live)")
	if a.route.page != pageTrack || a.route.track != "night-track" {
		t.Fatalf("the RTL suggestion opened %+v", a.route)
	}
}

// Artist and album names should rank ahead of songs whose credits happen to match.
func TestSearchSuggestionDirectMatches(t *testing.T) {
	tracks := []spotify.Track{{ID: "track", Name: "Hits (Live)", Artists: []spotify.Artist{{Name: "Beyoncé"}}}}
	artists := []spotify.ArtistCard{{ID: "artist", Name: "Beyoncé"}}
	albums := []spotify.Playlist{{ID: "album", Name: "Hits"}}
	for _, test := range []struct {
		query string
		want  route
	}{
		{"beyonce", route{page: pageArtist, artist: "artist"}},
		{"beyo", route{page: pageArtist, artist: "artist"}},
		{"hits", route{page: pagePlaylist, playlist: "album"}},
		{"hits live", route{page: pageTrack, track: "track"}},
	} {
		results := rankSuggestions(test.query, tracks, artists, albums)
		if len(results) == 0 || results[0].destination != test.want {
			t.Errorf("search %q ranked %+v, want %+v first", test.query, results, test.want)
		}
	}
}

// Selecting an artist suggestion opens the artist page directly.
func TestSearchSuggestionOpensArtist(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	artist := spotify.ArtistCard{ID: "spotify:artist:beyonce", Name: "Beyoncé"}
	a.suggestions.cache = map[string][]searchSuggestion{
		"beyo": rankSuggestions("beyo", nil, []spotify.ArtistCard{artist}, nil),
	}
	view := ui.NewTester(a.view, 1000, 700)
	view.Frame()
	view.Key(ui.Cmd, ui.KeyK)
	view.Frame()
	view.Type("beyo")
	view.Frame()
	view.Advance(300 * time.Millisecond)
	view.Frame()
	click(t, view, artist.Name)
	if a.route.page != pageArtist || a.route.artist != artist.ID {
		t.Fatalf("artist suggestion opened %+v", a.route)
	}
}

// A matching song title outranks artist and album names that contain extra words.
func TestSearchSuggestionsRankByWords(t *testing.T) {
	artists := []spotify.ArtistCard{{ID: "artist", Name: "Midnight Echo"}}
	albums := []spotify.Playlist{{ID: "album", Name: "Midnight Drive Deluxe"}}
	tracks := []spotify.Track{{ID: "song", Name: "Midnight Drive", Artists: []spotify.Artist{{Name: "Night Shift"}}}}
	for _, query := range []string{"midnight drive", "drive midnight", "midnight drive night shift"} {
		results := rankSuggestions(query, tracks, artists, albums)
		if len(results) == 0 || results[0].destination.track != "song" {
			t.Errorf("%q ranked %+v, want the song first", query, results)
		}
	}
}

// Live Spotify suggestions should return the entity that best matches each query.
func TestLiveSearchSuggestions(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("set LIVE to run the public Spotify search smoke test")
	}
	spotify.SetIdentity(spotify.Identity{})
	spotify.SignOut()
	oldRenew := spotify.RenewGuest
	spotify.RenewGuest = spotify.AnonymousIdentity
	defer func() { spotify.RenewGuest = oldRenew; spotify.SignOut() }()
	for _, test := range []struct {
		query string
		page  pageKind
	}{
		{"Taylor Swift", pageArtist},
		{"Blinding Lights", pageTrack},
		{"Abbey Road", pagePlaylist},
	} {
		results, complete := fetchSearchSuggestions(test.query)
		if !complete || len(results) == 0 {
			t.Errorf("%q: incomplete Spotify results", test.query)
			continue
		}
		top := results[0]
		t.Logf("%s -> %s (%s)", test.query, top.name, top.subtitle)
		if top.destination.page != test.page || searchText(top.name) != searchText(test.query) {
			t.Errorf("%q: unexpected top suggestion %+v", test.query, top)
		}
	}
}
