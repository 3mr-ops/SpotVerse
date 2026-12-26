package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"fmt"
	"vinyl/internal/spotify"
)

// statsSong is a song of the stats tests, by artist ar on album al.
func statsSong(id, name, ar, al string) spotify.Track {
	return spotify.Track{ID: id, Name: name, Duration: 200000,
		Artists: []spotify.Artist{{ID: ar, Name: "Artist " + ar}}, Album: spotify.Album{ID: "spotify:album:" + al, Name: "Album" + al}}
}

// A song counts once it has been heard 30 seconds, or half of a short one,
// pauses aside; one skipped before that does not, nor an episode.
func TestHearingCountsPlays(t *testing.T) {
	var h hearing
	at := time.Date(2026, 11, 1, 20, 0, 0, 0, time.Local)
	a, b := statsSong("a", "一张相片", "1", "x"), statsSong("b", "宝船", "2", "y")
	short := statsSong("s", "间奏", "1", "x")
	short.Duration = 40000
	ep := statsSong("e", "一集", "3", "z")
	ep.Episode = true
	step := func(d time.Duration, tr *spotify.Track, sounding bool) (playNote, bool) {
		at = at.Add(d)
		return h.hear(at, tr, sounding)
	}
	step(0, &a, true)
	step(20*time.Second, &a, false) // paused at 0:20
	step(time.Hour, &a, true)       // the hour paused is not heard
	n, ok := step(15*time.Second, &b, true)
	if !ok || n.Track.ID != "a" || n.Heard != 35*time.Second {
		t.Fatalf("after 35 seconds of a: counted %v, %+v", ok, n)
	}
	if _, ok := step(10*time.Second, &short, true); ok {
		t.Fatal("b counted after 15 seconds")
	}
	if n, ok := step(25*time.Second, &ep, true); !ok || n.Track.ID != "s" {
		t.Fatalf("25 seconds of a 40-second song did not count: %v", ok)
	}
	if _, ok := step(10*time.Minute, nil, false); ok {
		t.Fatal("an episode counted")
	}
}

// The tops go by plays, then by time heard, and a span counts its plays
// only; an artist named by URI and by ID is one.
func TestTallyTops(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.Local)
	a, b, c := statsSong("a", "一张相片", "1", "x"), statsSong("b", "宝船", "2", "y"), statsSong("c", "晴天", "3", "x")
	viaConnect := a
	viaConnect.Artists = []spotify.Artist{{ID: "spotify:artist:1", Name: "Artist One (Connect)"}}
	plays := []playNote{
		{At: now.AddDate(-1, 0, 0), Heard: time.Hour, Track: c},
		{At: now.AddDate(0, 0, -1), Heard: 3 * time.Minute, Track: a},
		{At: now.AddDate(0, 0, -2), Heard: time.Minute, Track: viaConnect},
		{At: now.AddDate(0, 0, -3), Heard: 3 * time.Minute, Track: b},
		{At: now.AddDate(0, 0, -4), Heard: 3 * time.Minute, Track: b},
		{At: now.AddDate(0, 0, -5), Heard: time.Minute, Track: c},
	}
	names := func(tracks []spotify.Track) []string {
		var out []string
		for _, tr := range tracks {
			out = append(out, tr.Name)
		}
		return out
	}
	month := tally(plays, now.AddDate(0, 0, -28))
	if got, want := names(month.songs), []string{"宝船", "一张相片", "晴天"}; !slices.Equal(got, want) {
		t.Errorf("the month's songs %v, want %v", got, want)
	}
	if month.plays != 5 || month.heard != 11*time.Minute {
		t.Errorf("the month counts %d plays over %v, want 5 over 11m", month.plays, month.heard)
	}
	if len(month.artists) != 3 || month.artists[0].Name != "Artist 2" || month.artists[1].ID != "spotify:artist:1" {
		t.Errorf("the month's artists %+v, want Artist 2 then Artist 1 once", month.artists)
	}
	if len(month.albums) != 2 || month.albums[0].ID != "spotify:album:x" {
		t.Errorf("the month's albums %+v, want x first, played thrice", month.albums)
	}
	all := tally(plays, time.Time{})
	if got := names(all.songs); got[0] != "晴天" {
		t.Errorf("all time, the songs go %v; 晴天, played as often for an hour more, comes first", got)
	}
}

// Plays kept are read back, past a line a crash cut short, and clearing
// forgets them.
func TestPlaysKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plays.jsonl")
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.Local)
	if err := writePlay(path, playNote{At: at, Heard: time.Minute, Track: statsSong("a", "一张相片", "1", "x")}); err != nil {
		t.Fatal(err)
	}
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"at":"2026-11-30T12:05:00+08:00","heard":6`)
	f.Close()
	if err := writePlay(path, playNote{At: at.Add(time.Hour), Heard: time.Minute, Track: statsSong("b", "宝船", "2", "y")}); err != nil {
		t.Fatal(err)
	}
	plays, err := readPlays(path)
	if err != nil || len(plays) != 2 || plays[0].Track.Name != "一张相片" || plays[1].Track.Name != "宝船" {
		t.Fatalf("read %v, %+v", err, plays)
	}
	if err := clearPlays(path); err != nil {
		t.Fatal(err)
	}
	if plays, _ := readPlays(path); len(plays) != 0 {
		t.Errorf("after clearing, %d plays are left", len(plays))
	}
}

// The dashboard keeps exact-range and ranking navigation separate.
func TestStatsPage(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	now := time.Now()
	old, recent := statsSong("o", "Old song", "3", "x"), statsSong("r", "Recent song", "1", "y")
	album := albumListenNote{Kind: albumSessionKind, At: now, Album: spotify.Album{ID: "spotify:album:qualified", Name: "Qualified album"}}
	a.statsView.history = &listeningHistory{
		plays:  []playNote{{At: now.AddDate(-1, 0, 0), Heard: time.Hour, Track: old}, {At: now, Heard: time.Minute, Track: recent}},
		albums: []albumListenNote{album},
	}
	a.route = route{page: pageStats}
	tt := ui.NewTester(a.view, 1200, 850)
	tt.Frame()
	if _, ok := tt.Find("Old song"); ok {
		t.Fatal("old track appeared in current week")
	}
	click(t, tt, "All time")
	click(t, tt, "Old song")
	if cur := a.pl.Current(); cur == nil || cur.ID != "o" {
		t.Fatalf("clicked ranking did not play its song: %v", cur)
	}
	click(t, tt, "Albums")
	if !tt.HasText("Qualified album") || tt.HasText("Albumx") {
		t.Fatal("rankings treated a legacy song's album tag as an actual album session")
	}
	click(t, tt, "Artists")
	click(t, tt, "Artist 3")
	if a.route.page != pageArtist || a.route.artist != "spotify:artist:3" {
		t.Fatalf("clicked artist opened %v", a.route)
	}
}

// The recent view ranks by last play, independently of total listening counts.
func TestStatsRecency(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	old := statsSong("old", "Old", "a", "x")
	newer := statsSong("new", "New", "b", "y")
	notes := []playNote{
		{At: now.Add(-time.Hour), Track: old},
		{At: now.Add(-time.Minute), Track: old},
		{At: now, Track: newer},
	}
	top, recent := tally(notes, time.Time{}), tallyBy(notes, time.Time{}, true)
	if top.songs[0].ID != old.ID || recent.songs[0].ID != newer.ID ||
		recent.artists[0].ID != artistURI(newer.Artists[0].ID) || recent.albums[0].ID != newer.Album.ID {
		t.Fatalf("the most-played and recent sorts disagree with the listen dates")
	}
}

func TestStatsCalendarRangesAreExact(t *testing.T) {
	loc := time.FixedZone("Fixture", 2*60*60)
	now := time.Date(2026, 12, 16, 22, 0, 0, 0, loc)
	for _, tc := range []struct {
		period      int
		first, last string
	}{
		{statsWeek, "2026-12-14", "2026-12-21"}, {statsMonth, "2026-12-01", "2027-01-01"}, {statsYear, "2026-01-01", "2027-01-01"},
	} {
		r, ok := statsPeriod(tc.period, now, time.Time{}, time.Time{})
		if !ok || r.from.Format(time.DateOnly) != tc.first || r.until.Format(time.DateOnly) != tc.last ||
			!r.contains(r.from) || r.contains(r.until) || r.contains(r.from.Add(-time.Nanosecond)) {
			t.Fatalf("period %d returned %+v without exact boundaries", tc.period, r)
		}
	}
	start, end := now.AddDate(0, 0, -2), now
	r, ok := statsPeriod(statsCustom, now, start, end)
	if !ok || !r.contains(now) || !r.contains(r.until.Add(-time.Nanosecond)) || r.contains(r.until) {
		t.Fatalf("custom range fails inclusive end of day: %+v", r)
	}
	if _, ok := statsPeriod(statsCustom, now, end, start); ok {
		t.Fatal("accepted reversed dates")
	}
}

func TestStatsAlbumSessionRequiresAudibleAlbumContext(t *testing.T) {
	var h albumHearing
	now := time.Date(2026, 12, 18, 19, 0, 0, 0, time.Local)
	album := spotify.Album{ID: "spotify:album:x", Name: "Album X"}
	step := func(d time.Duration, al spotify.Album, sound bool) (albumListenNote, bool) {
		now = now.Add(d)
		return h.observe(now, al, nil, sound)
	}
	step(0, album, true)
	if _, ok := step(15*time.Second, album, false); ok {
		t.Fatal("counted early")
	}
	if _, ok := step(time.Hour, album, true); ok {
		t.Fatal("counted paused time")
	}
	if event, ok := step(15*time.Second, album, true); !ok || event.At.Hour() != 19 || event.Album.ID != album.ID {
		t.Fatalf("30 seconds qualified incorrectly: %v %+v", ok, event)
	}
	if _, ok := step(time.Minute, album, true); ok {
		t.Fatal("double-counted one session")
	}
	if _, ok := step(time.Minute, spotify.Album{}, true); ok {
		t.Fatal("counted a playlist or standalone song")
	}
	step(0, album, true)
	if _, ok := step(30*time.Second, album, true); !ok {
		t.Fatal("new album session did not count")
	}
}

func TestStatsMixedHistoryKeepsLegacyTracksAndExplicitAlbumSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plays.jsonl")
	now := time.Date(2026, 12, 18, 19, 0, 0, 0, time.Local)
	tr := statsSong("song", "Legacy song", "ar", "album")
	if err := writePlay(path, playNote{At: now, Heard: time.Minute, Track: tr}); err != nil {
		t.Fatal(err)
	}
	pl := spotify.Album{ID: "spotify:album:direct", Name: "Direct album"}
	for _, at := range []time.Time{now, now.Add(time.Hour), now.AddDate(-1, 0, 0)} {
		if err := appendListeningEvent(path, albumListenNote{Kind: albumSessionKind, At: at, Album: pl}); err != nil {
			t.Fatal(err)
		}
	}
	h, err := readListeningHistory(path)
	if err != nil || len(h.plays) != 1 || len(h.albums) != 3 {
		t.Fatalf("mixed history lost records: %+v %v", h, err)
	}
	r, _ := statsPeriod(statsWeek, now, time.Time{}, time.Time{})
	n, albums := rankAlbumSessions(h.albums, r, false)
	if len(albums) != 1 || n != 2 || albums[0].sessions != 2 || albums[0].list.ID != pl.ID {
		t.Fatalf("album rankings counted legacy tags or other dates: %d %+v", n, albums)
	}
}

func TestStatsRenderedControlsFitNarrowAndWide(t *testing.T) {
	for _, test := range []struct {
		width    float32
		language string
	}{{700, "en"}, {1350, "en"}, {700, "ar"}} {
		t.Run(fmt.Sprintf("%.0f-%s", test.width, test.language), func(t *testing.T) {
			testLanguage(t, test.language)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = test.language
			a.route = route{page: pageStats}
			now := time.Now()
			a.statsView.history = &listeningHistory{albumTrackingStart: now.AddDate(0, 0, -1),
				plays:  []playNote{{At: now, Heard: 4*time.Minute + 11*time.Second, Track: statsSong("new", "A fixture song", "artist", "direct")}},
				albums: []albumListenNote{{Kind: albumSessionKind, At: now, Album: spotify.Album{ID: "spotify:album:direct", Name: "A fixture album"}}},
			}
			view := ui.NewTester(a.view, int(test.width), 900)
			if test.language == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			check := func(labels ...string) {
				t.Helper()
				for _, label := range labels {
					r, ok := view.Find(label)
					if !ok || r.X < 0 || r.X+r.W > test.width+1 || r.Y < 0 || r.Y+r.H > 900 {
						t.Errorf("%d: control %q clipped or absent: %v", int(test.width), label, r)
					}
				}
			}
			check(statsLabel("Previous period"), statsLabel("Next period"), statsLabel("Album sessions"))
			if test.width-a.sidebarSize()-2*pagePad < 650 {
				check(statsLabel("Date range"))
			} else {
				check(statsLabel("All time"))
			}
			nowR, _ := statsPeriod(statsWeek, now, time.Time{}, time.Time{})
			click(t, view, statsLabel("Previous period"))
			oldR, _ := statsPeriod(statsWeek, nowR.from.AddDate(0, 0, -1), time.Time{}, time.Time{})
			check(statsDateCaption(oldR))
			click(t, view, statsLabel("Next period"))
			check(statsDateCaption(nowR))
			if test.width-a.sidebarSize()-2*pagePad < 650 {
				click(t, view, statsLabel("Date range"))
				view.Advance(300 * time.Millisecond)
			}
			click(t, view, statsLabel("Custom"))
			check(statsLabel("Start date"), statsLabel("End date"), statsLabel("Albums"))
			saveTestFrame(t, view, fmt.Sprintf("stats-custom-%.0f-%s.png", test.width, test.language))
			click(t, view, statsLabel("Albums"))
			check("A fixture album")
			saveTestFrame(t, view, fmt.Sprintf("stats-albums-%.0f-%s.png", test.width, test.language))
		})
	}
}

func TestStatsRanksRenderAsResponsiveArtworkGrid(t *testing.T) {
	for _, test := range []struct {
		width, columns int
		lang           string
	}{{700, 2, "en"}, {1350, 6, "en"}, {700, 2, "ar"}} {
		t.Run(fmt.Sprintf("%d-%s", test.width, test.lang), func(t *testing.T) {
			testLanguage(t, test.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = test.lang
			a.route = route{page: pageStats}
			now := time.Now()
			a.statsView.history = &listeningHistory{}
			for i := 1; i <= 8; i++ {
				id := fmt.Sprint(i)
				title := fmt.Sprintf("Grid Song %d", i)
				tr := statsSong(id, title, id, id)
				a.statsView.history.plays = append(a.statsView.history.plays, playNote{At: now, Heard: time.Duration(90-i) * time.Second, Track: tr})
				a.statsView.history.albums = append(a.statsView.history.albums, albumListenNote{Kind: albumSessionKind, At: now, Album: spotify.Album{ID: "spotify:album:" + id, Name: fmt.Sprintf("Grid Album %d", i)}, Artists: tr.Artists})
			}
			v := ui.NewTester(a.view, test.width, 900)
			if test.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			for tab, entry := range [][2]string{{"Songs", "Grid Song"}, {"Artists", "Artist"}, {"Albums", "Grid Album"}} {
				if tab > 0 {
					click(t, v, statsLabel(entry[0]))
				}
				card := func(i int) ui.Rect {
					b, ok := v.AccessByRole(ui.RoleButton, fmt.Sprintf("%s %d", entry[1], i))
					if !ok {
						t.Fatalf("%s card %d missing", entry[1], i)
					}
					return b.Bounds
				}
				first, second, lastInRow, nextRow := card(1), card(2), card(test.columns), card(test.columns+1)
				if first.H < 125 || first.Y > 440 || first.Y != second.Y || first.Y != lastInRow.Y || nextRow.Y <= first.Y+90 ||
					(test.lang == "en" && first.X >= second.X) || (test.lang == "ar" && first.X <= second.X) {
					t.Fatalf("%s: incorrect %d-column grid: first %v second %v last %v next %v", entry[0], test.columns, first, second, lastInRow, nextRow)
				}
				v.Advance(360 * time.Millisecond)
				saveTestFrame(t, v, fmt.Sprintf("stats-grid-%s-%d-%s.png", entry[0], test.width, test.lang))
			}
		})
	}
}
