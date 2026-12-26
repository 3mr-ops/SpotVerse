package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func likedBrowserFixture() *spotify.Playlist {
	ar := func(id, name string) spotify.Artist { return spotify.Artist{ID: id, Name: name} }
	song := func(id, title, albumID, albumName string, artists ...spotify.Artist) spotify.Track {
		return spotify.Track{ID: id, Name: title, Artists: artists, Album: spotify.Album{ID: albumID, Name: albumName}, Duration: 120000}
	}
	return &spotify.Playlist{ID: spotify.LikedURI, Tracks: []spotify.Track{
		song("1", "Sky West", "spotify:album:a1", "Twin Record", ar("spotify:artist:a", "Atlas")),
		song("2", "Sky East", "a2", "Twin Record", ar("b", "Echo"), ar("a", "Atlas")),
		song("3", "Home", "a2", "Twin Record", ar("b", "Echo")),
		song("4", "Unknown", "a3", "Other Record", ar("c", "Atlas")),
		song("5", "No metadata", "", "", ar("", "Atlas")),
	}}
}
func TestLikedShelfBrowserLocalEvidence(t *testing.T) {
	pl := likedBrowserFixture()
	var b likedShelfBrowser
	if got := b.order(pl, "", sortNone, false); got != nil {
		t.Fatalf("unfiltered must preserve the nil/original playlist semantics: %v", got)
	}
	if len(b.artists.list) != 3 || len(b.albums.list) != 3 || b.artists.names["a"] == b.artists.names["c"] || b.albums.names["a1"] == b.albums.names["a2"] {
		t.Fatal("missing or ambiguous artist/album identities", b.artists, b.albums)
	}
	b.chooseArtist("a")
	if got := b.order(pl, "sky", sortTitle, false); !slices.Equal(got, []int{1, 0}) {
		t.Fatalf("featured artist+search+sort=%v", got)
	}
	if len(b.albums.list) != 2 {
		t.Fatal("unrelated album offered")
	}
	b.album = "a2"
	if got := b.order(pl, "sky", sortTitle, false); !slices.Equal(got, []int{1}) {
		t.Fatalf("album not applied: %v", got)
	}
	if got := b.order(pl, "ZZZZ", sortTitle, false); got == nil || len(got) != 0 {
		t.Fatal("empty result must not play the full library")
	}
	b.chooseArtist("c")
	if got := b.order(pl, "", sortNone, false); b.album != "" || !slices.Equal(got, []int{3}) {
		t.Fatalf("same-name artist incorrectly grouped: %v", got)
	}
	replace := *pl
	replace.Tracks = slices.Clone(pl.Tracks)
	replace.Tracks[3].Artists = []spotify.Artist{{ID: "d", Name: "Changed"}}
	if got := b.order(&replace, "", sortNone, false); got != nil || b.artist != "" || b.artists.names["c"] != "" {
		t.Fatal("same-size library refresh left stale selection")
	}
	replace.Tracks = append(replace.Tracks, pl.Tracks[3])
	b.order(&replace, "", sortNone, false)
	if b.artists.names["c"] == "" {
		t.Fatal("append did not invalidate")
	}
}
func TestLikedShelfBrowserFromLikedSongs(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			pl := likedBrowserFixture()
			a.playlists[spotify.LikedURI] = pl
			a.route = route{page: pagePlaylist, playlist: spotify.LikedURI}
			tt := ui.NewTester(a.view, 1220, 900)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			if a.likedBrowser.owner != nil || tt.HasText(l10n.T("All albums")) {
				t.Fatal("browser eagerly initialized")
			}
			click(t, tt, l10n.T("Browse artists and albums"))
			tt.Frame()
			ra, oka := tt.Find(l10n.T("All artists"))
			rb, okb := tt.Find(l10n.T("All albums"))
			if !oka || !okb || (ra.X > rb.X) != (lang == "ar") {
				t.Fatalf("facet order: %v %v", ra, rb)
			}
			click(t, tt, l10n.T("All artists"))
			tt.Frame()
			option, found := tt.AccessByRole(ui.RoleOption, "Echo")
			if !found {
				t.Fatal("artist was not an option")
			}
			r := option.Bounds
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if !slices.Equal(a.likedBrowser.rows, []int{1, 2}) || tt.HasText("Sky West") {
				t.Fatalf("selection incorrect: rows=%v artist=%q popup=%t route=%+v", a.likedBrowser.rows, a.likedBrowser.artist, a.likedBrowser.pickArtist, a.route)
			}
			click(t, tt, l10n.T("All albums"))
			tt.Frame()
			if tt.HasText("Other Record") {
				t.Fatal("non-artist album shown")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if a.likedBrowser.pickAlbum {
				t.Fatal("Escape did not close picker")
			}
			click(t, tt, "Sky East")
			tt.Frame()
			queue := a.pl.Queue()
			if len(queue) != 2 || queue[0].ID != "2" || queue[1].ID != "3" {
				t.Fatalf("row queued songs outside the current artist: %v", queue)
			}
			click(t, tt, l10n.T("Clear filters"))
			tt.Frame()
			if !tt.HasText("Sky West") || a.likedBrowser.rows != nil {
				t.Fatal("clear did not restore full playlist")
			}
			click(t, tt, l10n.T("Browse artists and albums"))
			tt.Frame()
			if a.likedBrowser.owner != nil {
				t.Fatal("closed browser retained the library")
			}
		})
	}
}
func TestLikedShelfBrowserSearchPaginationAndKeys(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	pl := &spotify.Playlist{ID: spotify.LikedURI}
	for i := range 23 {
		id := fmt.Sprintf("%02d", i)
		pl.Tracks = append(pl.Tracks, spotify.Track{ID: id, Name: "Song " + id, Artists: []spotify.Artist{{ID: id, Name: "Artist " + id}}, Album: spotify.Album{ID: id, Name: "Album " + id}})
	}
	a.likedBrowser.open = true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(12).Children(func() { a.likedBrowserPanel(c, pl) })
	}, 360, 640)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	ar, oka := tt.Find("All artists")
	al, okb := tt.Find("All albums")
	if !oka || !okb || al.Y <= ar.Y || ar.X < 0 || al.X+al.W > 361 {
		t.Fatalf("narrow panel doesn't stack: %v %v", ar, al)
	}
	click(t, tt, "All artists")
	tt.Frame()
	if tt.HasText("Artist 07") {
		t.Fatal("constructed off-page choices")
	}
	click(t, tt, "Next")
	tt.Frame()
	if !tt.HasText("Artist 07") || tt.HasText("Artist 00") {
		t.Fatal("missing or unbounded second page")
	}
	click(t, tt, "Find an artist")
	tt.Type("22")
	tt.Frame()
	if !tt.HasText("Artist 22") || tt.HasText("Artist 07") {
		t.Fatal("search doesn't reach past visible page")
	}
	for range 8 {
		if tt.Focused("Artist 22") {
			break
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("All artists") {
			tt.Key(0, ui.KeyDown)
			tt.Frame()
		}
	}
	if !tt.Focused("Artist 22") {
		t.Fatal("search result unreachable by keyboard")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if a.likedBrowser.artist != "22" || a.likedBrowser.pickArtist {
		t.Fatal("keyboard did not commit choice")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("idle browser requested another frame")
	}
}
func BenchmarkLikedShelfBrowserWarm10k(b *testing.B) {
	p := &spotify.Playlist{ID: spotify.LikedURI}
	for i := range 10000 {
		ar := fmt.Sprint(i % 1000)
		al := fmt.Sprint(i % 2000)
		p.Tracks = append(p.Tracks, spotify.Track{Name: "Night", Artists: []spotify.Artist{{ID: ar, Name: "Artist " + ar}}, Album: spotify.Album{ID: al, Name: "Album " + al}})
	}
	browser := likedShelfBrowser{open: true}
	browser.prepare(p)
	browser.chooseArtist("12")
	browser.album = "1012"
	browser.order(p, "night", sortTitle, false)
	browser.artists.searchFor("artist 9")
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		browser.order(p, "night", sortTitle, false)
		browser.artists.searchFor("artist 9")
	}
}
