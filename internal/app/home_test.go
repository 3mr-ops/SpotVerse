package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

// What the home page showed shows again on the next start, until signing
// out forgets it.
func TestHomeSnapshotShowsAgain(t *testing.T) {
	file := filepath.Join(t.TempDir(), "home.json")
	a := newTestApp()
	a.homeFile = file
	a.profile.Email = "listener@example.com"
	a.homeSections = testSections(1)
	a.homeShortcuts = a.homeSections[0].Items[:1]
	a.charts = []spotify.Playlist{{ID: "spotify:playlist:c", Preview: []spotify.ChartLine{{First: "歌", Second: "人"}}}}
	a.daily = []spotify.Track{{ID: "t1", Name: "一首"}}
	a.mine = []spotify.Playlist{{ID: spotify.LikedURI, Name: "Liked Songs"}}
	a.followed = []spotify.ArtistCard{{ID: "spotify:artist:a", Name: "Artist"}}
	a.keepHome()

	b := newTestApp()
	b.profile = nil
	b.homeFile = file
	b.restoreHome()
	if b.profile == nil || b.profile.UserID != "listener" || b.profile.Email != "listener@example.com" {
		t.Fatalf("profile = %+v", b.profile)
	}
	if len(b.homeSections) != 1 || len(b.homeSections[0].Items) != 6 || len(b.homeShortcuts) != 1 || len(b.charts) != 1 || b.charts[0].Preview[0].Second != "人" ||
		len(b.daily) != 1 || len(b.mine) != 1 || len(b.followed) != 1 {
		t.Fatalf("restored %+v %+v %+v %+v %+v", b.homeSections, b.charts, b.daily, b.mine, b.followed)
	}

	b.profile = nil
	b.keepHome()
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("signed out, home.json stays: %v", err)
	}
}

// Signing in as the one restoreHome showed keeps what shows, and the
// email its picture comes from, until they load again; as someone else,
// what was theirs goes.
func TestSignedInKeepsWhatShowedForTheSameListener(t *testing.T) {
	for _, tc := range []struct {
		user string
		keep bool
	}{{"listener", true}, {"someone-else", false}} {
		a := newTestApp()
		a.restored = true // no session.json to read
		a.profile.Email = "listener@example.com"
		a.homeSections = testSections(1)
		a.mine = []spotify.Playlist{{ID: spotify.LikedURI}}
		a.daily = []spotify.Track{{ID: "t1"}}
		a.signedIn(&spotify.Profile{UserID: tc.user})
		kept := len(a.homeSections) == 1 && len(a.mine) == 1 && len(a.daily) == 1
		if kept != tc.keep {
			t.Errorf("%s: kept = %v, want %v", tc.user, kept, tc.keep)
		}
		if email := a.profile.Email != ""; email != tc.keep {
			t.Errorf("%s: email kept = %v, want %v", tc.user, email, tc.keep)
		}
	}
}

// The grid over the sections shows what was played lately, then the liked
// songs and the listener's lists, topped up from the sections, each once,
// eight at most.
func TestGridShowsLatelyPlayedThenTopsUp(t *testing.T) {
	a := newTestApp()
	a.homeSections = testSections(2)
	a.homeShortcuts = []spotify.HomeItem{a.homeSections[1].Items[0]}
	a.mine = []spotify.Playlist{{ID: spotify.LikedURI, Name: "Liked Songs"}}
	var got []string
	for _, it := range a.gridItems() {
		got = append(got, it.ID())
	}
	want := []string{"spotify:playlist:1-0", spotify.LikedURI,
		"spotify:playlist:0-0", "spotify:playlist:0-1", "spotify:playlist:0-2", "spotify:playlist:0-3", "spotify:playlist:0-4", "spotify:playlist:0-5"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("grid\n got %v\nwant %v", got, want)
	}
}

// An episode's card says when it came out, and how long it is.
func TestEpisodeNote(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	// 2026-10-28 is a Wednesday; the week's Monday is 2026-10-26.
	now := time.Date(2026, 10, 28, 17, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		released string
		ms       int64
		want     string
	}{
		{"2026-10-26", 1285596, "Monday · 21 min"},
		{"2026-10-25", 1285596, "Oct 25 · 21 min"},
		{"2025-03-01", 3900000, "Mar 1, 2025 · 1 hr 5 min"},
		{"", 20000, ""},
	} {
		it := spotify.HomeItem{Episode: &spotify.Track{Episode: true, Duration: tc.ms}, Released: tc.released}
		if got := a.itemNote(&it, now); got != tc.want {
			t.Errorf("%s %d: %q, want %q", tc.released, tc.ms, got, tc.want)
		}
	}
}

// A chip loads its home once; chosen again, it goes back to all of it.
func TestChipChosenAgainShowsAll(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.homeSections = testSections(3)
	homeFeed = func(string) (*spotify.Home, error) { return &spotify.Home{}, nil }
	defer func() { homeFeed = spotify.HomeFeed }()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Podcasts"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.homeFacet != "podcasts-chip" || !a.loading["home:podcasts-chip"] {
		t.Fatalf("facet %q, loading %v", a.homeFacet, a.loading)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Podcasts"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.homeFacet != "" {
		t.Errorf("chosen again, facet = %q", a.homeFacet)
	}
	if !tt.HasText("分区 0") {
		t.Error("all of the home does not show again")
	}
}

// A playlist started in SpotVerse appears in Home shortcuts even while audio is loading.
func TestHomeShortcutsShowPlaylistOnPlay(t *testing.T) {
	a := newTestApp()
	a.profile = &spotify.Profile{UserID: "listener"}
	pl := &spotify.Playlist{ID: "spotify:playlist:active", Name: "Active Playlist", Tracks: []spotify.Track{{ID: "track", Name: "Song"}}}
	a.homeShortcuts = []spotify.HomeItem{{List: &spotify.Playlist{ID: "spotify:playlist:older", Name: "Older Playlist"}}}
	a.playFrom(spotify.HomeItem{List: pl}, pl.Tracks, 0)
	tiles := a.gridItems()
	if len(tiles) == 0 || tiles[0].ID() != pl.ID {
		t.Fatalf("first shortcut did not update when starting the playlist: %+v", tiles)
	}
	if a.playingFrom != pl.ID {
		t.Fatalf("playing source = %q, want %q", a.playingFrom, pl.ID)
	}
	a.playQueue([]spotify.Track{{ID: "different", Name: "Other Song"}}, 0)
	if a.playingFrom != "" {
		t.Fatal("a standalone song kept the old playlist's playing indicator")
	}
}

// Dragging the Home grip resizes the tiles and saves the height on release.
func TestHomeShortcutsResize(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.homeSections = testSections(2)
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	view := ui.NewTester(a.view, 1400, 900)
	view.Frame()
	grip, ok := view.Find("Drag to resize Home shortcuts")
	if !ok {
		t.Fatal("Home shortcuts have no resize handle")
	}
	x, y := grip.X+grip.W/2, grip.Y+grip.H/2
	view.Press(x, y)
	view.Move(x, y+64)
	view.Frame()
	view.Release(x, y+64)
	view.Frame()
	taller, ok := view.Find("Drag to resize Home shortcuts")
	if !ok || taller.Y <= grip.Y || a.homeShortcutHeight() <= defaultHomeShortcutHeight {
		t.Fatalf("drag did not make Home shortcuts taller: before %v, after %v, height %.1f", grip, taller, a.homeShortcutHeight())
	}
	if _, err := os.ReadFile(a.settings.path); err != nil {
		t.Fatal(err)
	}
}

// Only regional-indicator pairs become flags; literal country codes and other emoji stay in the title.
func TestHomeShortcutFlag(t *testing.T) {
	for _, tc := range []struct{ input, title, code string }{
		{"Ollie ! 🇪🇸", "Ollie !", "es"},
		{"أغاني 🇯🇵", "أغاني", "jp"},
		{"Ollie ! ES", "Ollie ! ES", ""},
		{"Shuffle 😌", "Shuffle 😌", ""},
	} {
		if title, code := shortcutFlag(tc.input); title != tc.title || code != tc.code {
			t.Errorf("%q became %q / %q", tc.input, title, code)
		}
	}
}

// Shortcut titles stay vertically centered at every height in each interface language.
func TestHomeShortcutTitlePlacement(t *testing.T) {
	names := map[string]string{"en": "Ollie !", "ar": "أغاني", "it": "Preferiti", "ja": "お気に入り"}
	for _, language := range languageOptions {
		t.Run(language.tag, func(t *testing.T) {
			testLanguage(t, language.tag)
			a := newTestApp()
			for _, height := range []float32{56, 112} {
				title := names[language.tag]
				view := ui.NewTester(func(c *ui.Context) {
					ui.Row(c).Width(350).Height(height).AlignItems(ui.Center).Children(func() {
						a.shortcutTitle(c, title, height, ui.Hex("#ffba59"), false, false)
					})
				}, 350, 160)
				if language.tag == "ar" {
					view.SetDirection(ui.RightToLeft)
				}
				view.Frame()
				bounds, ok := view.Find(title)
				middle := bounds.Y + bounds.H/2
				if !ok || middle < height/2-2 || middle > height/2+2 {
					t.Fatalf("height %v has title bounds %+v", height, bounds)
				}
			}
		})
	}
}

// The active shortcut shows its indicator before audio levels arrive and while hovered.
func TestHomeShortcutPlayingIndicator(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	pl := &spotify.Playlist{ID: "spotify:playlist:active", Name: "Active Shortcut", Tracks: []spotify.Track{{ID: "track", Name: "Song"}}}
	a.playFrom(spotify.HomeItem{List: pl}, pl.Tracks, 0)
	view := ui.NewTester(a.shortcutGrid, 900, 150)
	view.Frame()
	indicator, ok := view.Find("Now Playing")
	if !ok {
		t.Fatal("the active shortcut did not show an indicator")
	}
	view.Move(indicator.X+indicator.W/2, indicator.Y+indicator.H/2)
	view.Frame()
	if _, ok := view.Find("Now Playing"); !ok {
		t.Fatal("hover hid the indicator")
	}
	a.playQueue([]spotify.Track{{ID: "other", Name: "Other Song"}}, 0)
	view.Frame()
	if _, ok := view.Find("Now Playing"); ok {
		t.Fatal("playing an unrelated song left the old indicator visible")
	}
}

// The playing bars belong to the collection that started playback,
// regardless of other albums or playlists containing the exact same track.
func TestHomeCollectionPlayingIndicatorMirrorsAndFollowsSource(t *testing.T) {
	testLanguage(t, "en")
	for _, rtl := range []bool{false, true} {
		a := newTestApp()
		a.settings = defaultSettings()
		song := spotify.Track{ID: "same-track", Name: "Same track"}
		pl := spotify.Playlist{ID: "spotify:playlist:active", Name: "Active list", Tracks: []spotify.Track{song}}
		al := spotify.Playlist{ID: "spotify:album:other", Name: "Same song album", Tracks: []spotify.Track{song}}
		a.playlists[pl.ID], a.playlists[al.ID] = &pl, &al
		first, second := spotify.HomeItem{List: &pl}, spotify.HomeItem{List: &al}
		a.playItem(&first)
		var rendered *spotify.HomeItem
		rendered = &first
		view := ui.NewTester(func(c *ui.Context) { a.homeCard(c, rendered) }, 240, 390)
		if rtl {
			view.SetDirection(ui.RightToLeft)
		}
		view.Frame()
		if _, ok := view.Find("Now Playing"); !ok {
			t.Fatal("active collection card has no indicator")
		}
		titleView := ui.NewTester(func(c *ui.Context) { a.homeCardTitle(c, &first, first.List.DisplayName()) }, 240, 65)
		if rtl {
			titleView.SetDirection(ui.RightToLeft)
		}
		titleView.Frame()
		title, titleOK := titleView.Find("Active list")
		marker, markerOK := titleView.Find("Now Playing")
		if !titleOK || !markerOK {
			t.Fatalf("playback title or marker missing: %v %v", titleOK, markerOK)
		}
		if rtl && marker.X+marker.W > title.X+1 || !rtl && marker.X < title.X+title.W-1 {
			t.Fatalf("RTL=%v, title=%v indicator=%v", rtl, title, marker)
		}
		rendered = &second
		view.Frame()
		if _, ok := view.Find("Now Playing"); ok {
			t.Fatal("other collection has a false playing indicator")
		}
		a.playItem(&second)
		view.Frame()
		if _, ok := view.Find("Now Playing"); !ok {
			t.Fatal("album playback did not gain a playing indicator")
		}
		a.playQueue([]spotify.Track{song}, 0)
		view.Frame()
		if _, ok := view.Find("Now Playing"); ok {
			t.Fatal("playing a standalone track did not clear the collection indicator")
		}
	}
}
