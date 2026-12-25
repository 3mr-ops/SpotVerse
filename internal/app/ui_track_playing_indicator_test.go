package app

import (
	"crypto/sha256"
	"fmt"
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestPlayingTrackRowIdentity(t *testing.T) {
	current := &spotify.Track{ID: "one", UID: "entry-2"}
	cases := []struct {
		name                 string
		row                  *spotify.Track
		sameCollection, want bool
	}{
		{"exact", &spotify.Track{ID: "one", UID: "entry-2"}, true, true},
		{"duplicate", &spotify.Track{ID: "one", UID: "entry-1"}, true, false},
		{"other collection containing the song", &spotify.Track{ID: "one", UID: "different"}, false, true},
		{"missing entry metadata", &spotify.Track{ID: "one"}, true, true},
		{"different song", &spotify.Track{ID: "two", UID: "entry-2"}, true, false},
		{"different kind", &spotify.Track{ID: "one", UID: "entry-2", Episode: true}, true, false},
		{"no row", nil, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isCurrentTrackRow(current, tc.row, tc.sameCollection); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	if isCurrentTrackRow(nil, current, true) || isCurrentTrackRow(&spotify.Track{}, &spotify.Track{}, false) {
		t.Fatal("empty playback identity marked a track")
	}
}

func TestPlayingTrackBarGeometryAndCurve(t *testing.T) {
	base := time.Unix(700, 0)
	still := trackPlayingBarHeights(base, false)
	if still != [4]float32{6, 11, 14, 8} {
		t.Fatalf("unrecognizable static geometry: %v", still)
	}
	for elapsed := time.Duration(0); elapsed < 1200*time.Millisecond; elapsed += time.Millisecond {
		at := base.Add(elapsed)
		h := trackPlayingBarHeights(at, true)
		next := trackPlayingBarHeights(at.Add(time.Millisecond), true)
		wrapped := trackPlayingBarHeights(at.Add(1200*time.Millisecond), true)
		for i := range h {
			if h[i] < 4 || h[i] > 14 || math.Abs(float64(h[i]-next[i])) > .04 || math.Abs(float64(h[i]-wrapped[i])) > .0001 {
				t.Fatalf("bar %d at %v violates bounds, continuity or repeat: %v %v %v", i, elapsed, h, next, wrapped)
			}
		}
		if trackPlayingBarHeights(at, false) != still {
			t.Fatal("paused or reduced-motion shape depends on time")
		}
	}
}

func TestPlayingTrackRowOnPlaylistAndAlbum(t *testing.T) {
	for _, kind := range []string{"playlist", "album"} {
		for _, lang := range []string{"en", "ar"} {
			t.Run(kind+"/"+lang, func(t *testing.T) {
				testLanguage(t, lang)
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.AppTheme = "material-dark"
				// Explicit accent so a generic static icon or inherited text
				// ink cannot masquerade as the theme-colored indicator.
				accent := ui.Hex("#29e18b")
				id := "spotify:" + kind + ":test"
				playlist := &spotify.Playlist{ID: id, Name: "Fixture collection", Tracks: []spotify.Track{
					{ID: "one", Name: "Fixture Alpha", Duration: 180000},
					{ID: "two", Name: "Fixture Beta", Duration: 180000},
					{ID: "three", Name: "Fixture Gamma", Duration: 180000},
				}}
				a.playlists[id] = playlist
				a.route = route{page: pagePlaylist, playlist: id}
				v := ui.NewTesterWith(func(c *ui.Context) {
					a.pal = paletteFor(c.Theme())
					a.pal.accent = accent
					c.Root().Background(a.pal.bg)
					a.playlistPage(c)
				}, 1200, 800, ui.TesterOptions{Dark: true, RefreshHz: 120, Now: time.Unix(700, 0)})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				label := l10n.T("Now Playing")
				if _, exists := v.Find(label); exists {
					t.Fatal("row indicator appeared before playback")
				}
				click(t, v, "Fixture Beta")
				v.Frame()
				v.Advance(150 * time.Millisecond)
				r, ok := v.Find(label)
				row, rowOK := v.Find("Fixture Beta")
				if !ok || !rowOK || r.W != 18 || r.H != 14 || r.Y < row.Y || r.Y+r.H > row.Y+row.H {
					t.Fatalf("marker not on current track: marker %v row %v", r, row)
				}
				// The row is 12 DIP padded; the number has a 26 DIP slot.
				wantX := row.X + 12 + 13
				if lang == "ar" {
					wantX = row.X + row.W - 12 - 13
				}
				if math.Abs(float64(r.X+r.W/2-wantX)) > 1 {
					t.Fatalf("marker did not occupy number column: %v vs %v", r, row)
				}
				if count := len(slices.DeleteFunc(slices.Clone(v.Texts()), func(text string) bool { return text != label })); count != 1 {
					t.Fatalf("expected one marker, got %d", count)
				}
				roi := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
				start := motionRegionHash(v, roi)
				marked := false
				for y := roi.Min.Y; y < roi.Max.Y; y++ {
					for x := roi.Min.X; x < roi.Max.X; x++ {
						p := v.Image().RGBAAt(x, y)
						if p.R == accent.R && p.G == accent.G && p.B == accent.B {
							marked = true
						}
					}
				}
				if !marked {
					t.Fatal("indicator lacks exact theme accent")
				}
				v.Advance(140 * time.Millisecond)
				if motionRegionHash(v, roi) == start {
					t.Fatal("visible playing indicator did not move")
				}
				a.pl.TogglePlay()
				v.Frame()
				v.Advance(150 * time.Millisecond)
				if _, exists := v.Find(label); exists {
					t.Fatal("playing label survived pause")
				}
				paused, exists := v.Find(l10n.T("Paused"))
				if !exists || paused != r {
					t.Fatalf("paused indicator moved or disappeared: %v, expected %v", paused, r)
				}
				still := motionRegionHash(v, roi)
				v.Advance(170 * time.Millisecond)
				if motionRegionHash(v, roi) != still {
					t.Fatal("paused indicator still moved")
				}
				click(t, v, "Fixture Gamma")
				v.Frame()
				moved, exists := v.Find(label)
				if !exists || moved.Y <= paused.Y || a.pl.Current() == nil || a.pl.Current().ID != "three" {
					t.Fatalf("indicator did not follow row click: %v", moved)
				}
			})
		}
	}
}

func TestPlayingTrackRowMotionLifecycle(t *testing.T) {
	a := newTestApp()
	a.pl.PlayQueue([]spotify.Track{{ID: "fixture", Name: "Fixture", Duration: 180000}}, 0)
	a.pal.accent = ui.Hex("#f05b8c")
	show := true
	builds := 0
	v := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		c.Root().Background(ui.Hex("#18212c"))
		if show {
			a.nowPlayingBars(c)
		}
	}, 26, 22, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: time.Unix(700, 0)})
	base, count := sha256.Sum256(v.Image().Pix), builds
	v.Advance(170 * time.Millisecond)
	if sha256.Sum256(v.Image().Pix) == base || builds != count {
		t.Fatal("paint-only indicator did not animate without rebuilding")
	}
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	still, count := sha256.Sum256(v.Image().Pix), builds
	v.Advance(200 * time.Millisecond)
	if sha256.Sum256(v.Image().Pix) != still || v.FramePending() || builds != count || !a.pl.Playing() {
		t.Fatal("Reduce Motion animated, rebuilt, or altered playback")
	}
	v.SetPreferences(ui.Preferences{})
	v.SetWindowHidden(true)
	v.Advance(50 * time.Millisecond)
	hidden, count := sha256.Sum256(v.Image().Pix), builds
	v.Advance(200 * time.Millisecond)
	if sha256.Sum256(v.Image().Pix) != hidden || builds != count {
		t.Fatal("hidden window kept animating")
	}
	v.SetWindowHidden(false)
	show = false // the virtual list stopped building this row
	v.Frame()
	v.Advance(50 * time.Millisecond)
	count = builds
	v.Advance(200 * time.Millisecond)
	if v.FramePending() || builds != count {
		t.Fatal("removed/virtualized-out indicator kept scheduling")
	}
}

func TestPlayingTrackRowFilteredOffscreen(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	id := "spotify:playlist:fixture"
	p := &spotify.Playlist{ID: id, Name: "Fixture", Tracks: make([]spotify.Track, 64)}
	for i := range p.Tracks {
		p.Tracks[i] = spotify.Track{ID: fmt.Sprint(i), Name: fmt.Sprintf("Fixture %02d", i), Duration: 180000}
	}
	a.playlists[id] = p
	a.route = route{page: pagePlaylist, playlist: id}
	a.playFrom(spotify.HomeItem{List: p}, p.Tracks, 63)
	v := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		a.trackRows(c, p.Tracks, false, func(c *ui.Context) {}, nil, filterTracks(p.Tracks, a.plFilter))
	}, 800, 320)
	v.Frame()
	v.Advance(150 * time.Millisecond)
	if _, exists := v.Find("Now Playing"); exists || v.FramePending() {
		t.Fatal("offscreen virtual row requested an animation")
	}
	a.plFilter = "Fixture 63"
	v.Frame()
	if _, exists := v.Find("Now Playing"); !exists {
		t.Fatal("filtered current track did not reclaim its marker")
	}
	a.plFilter = "Fixture 00"
	v.Frame()
	v.Advance(150 * time.Millisecond)
	if _, exists := v.Find("Now Playing"); exists || v.FramePending() {
		t.Fatal("filtered-out current song kept scheduling")
	}
}

// A current track can arrive from an already-playing provider context
// before the playlist page loads its separate catalog/entry IDs.
func TestPlayingTrackRowCatalogReconciliation(t *testing.T) {
	current := &spotify.Track{ID: "regional-track", LinkedFrom: "original-track", UID: "provider-context-uid"}
	rows := []spotify.Track{{ID: "other"}, {ID: "original-track", UID: "catalog-row-uid"}, {ID: "podcast", Episode: true}}
	if got := playingTrackRowIndex(current, rows); got != 1 {
		t.Fatalf("unique relink with provider UID mismatch: %d", got)
	}
	if !isCurrentTrackRow(current, &rows[1], false) {
		t.Fatal("relinked track not recognized in another collection")
	}
	rows = append(rows, spotify.Track{ID: "regional-track", UID: "provider-context-uid"})
	if got := playingTrackRowIndex(current, rows); got != 3 {
		t.Fatalf("exact occurrence should outrank relink aliases: %d", got)
	}
	current.UID = "unknown"
	if got := playingTrackRowIndex(current, rows); got != -1 {
		t.Fatalf("ambiguous duplicates must not be guessed: %d", got)
	}
	current.Episode = true
	if got := playingTrackRowIndex(current, rows); got != -1 {
		t.Fatal("track/episode identities must not cross")
	}
}

func TestHomeCollectionPlayingMarkAllIconPacks(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		for _, pack := range []string{"", "rounded", dotMatrixTheme, "instrument", lensIconPack, pinpointIconPack, presscutIconPack, "studio-line", y2kIconPackID} {
			t.Run(lang+"/"+pack, func(t *testing.T) {
				testLanguage(t, lang)
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.IconPack = pack
				accent := ui.Hex("#db96da")
				visible := true
				builds := 0
				v := ui.NewTesterWith(func(c *ui.Context) {
					builds++
					useEffectiveIconPack(c, &a.settings)
					a.pal = paletteFor(c.Theme())
					a.pal.accent = accent
					c.Root().Background(ui.Hex("#28222d"))
					if visible {
						a.homePlayingBars(c)
					}
				}, 27, 21, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: time.Unix(700, 0)})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.SetScale(3)
				v.Frame()
				first, n := sha256.Sum256(v.Image().Pix), builds
				v.Advance(170 * time.Millisecond)
				if sha256.Sum256(v.Image().Pix) == first || builds != n {
					t.Fatal("themed indicator was static or rebuilt the list")
				}
				v.SetPreferences(ui.Preferences{ReduceMotion: true})
				still, n := sha256.Sum256(v.Image().Pix), builds
				v.Advance(220 * time.Millisecond)
				if v.FramePending() || sha256.Sum256(v.Image().Pix) != still || builds != n {
					t.Fatal("reduced motion should be completely still")
				}
				v.SetPreferences(ui.Preferences{})
				visible = false
				v.Frame()
				v.Advance(30 * time.Millisecond)
				n = builds
				v.Advance(220 * time.Millisecond)
				if v.FramePending() || builds != n {
					t.Fatal("removed indicator still schedules frames")
				}
			})
		}
	}
}

func TestPlayingTrackRowAlreadyPlayingBeforePlaylistOpens(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			id := "spotify:playlist:fixture"
			list := &spotify.Playlist{ID: id, Name: "Fixture playlist", Tracks: []spotify.Track{
				{ID: "first", Name: "Fixture first", Duration: 180000},
				{ID: "original", UID: "catalog-uid", Name: "Fixture already playing", Duration: 180000},
				{ID: "third", Name: "Fixture next", Duration: 180000},
			}}
			a.playlists[id] = list
			// Start playback before the playlist UI is created, with the
			// exact same service song but its region-appropriate track ID
			// and a provider-supplied queue occurrence UID.
			a.pl.PlayQueue([]spotify.Track{{ID: "regional", LinkedFrom: "original", UID: "provider-queue-uid", Name: "Fixture already playing", Duration: 180000}}, 0)
			a.playingFrom = id
			a.route = route{page: pagePlaylist, playlist: id}
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				c.Root().Background(a.pal.bg)
				a.playlistPage(c)
			}, 1200, 800, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: time.Unix(700, 0)})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			mark, ok := v.Find(l10n.T("Now Playing"))
			if !ok {
				t.Fatal("the already-playing catalog row required a redundant click")
			}
			row, rowOK := v.Find("Fixture already playing")
			if !rowOK || mark.Y < row.Y || mark.Y+mark.H > row.Y+row.H {
				t.Fatalf("marker not on current row: %+v vs %+v", mark, row)
			}
			before := motionRegionHash(v, image.Rect(int(mark.X), int(mark.Y), int(mark.X+mark.W), int(mark.Y+mark.H)))
			v.Advance(170 * time.Millisecond)
			if motionRegionHash(v, image.Rect(int(mark.X), int(mark.Y), int(mark.X+mark.W), int(mark.Y+mark.H))) == before {
				t.Fatal("initial playing row did not animate")
			}
			if a.pl.Current().ID != "regional" || !a.pl.Playing() {
				t.Fatal("view recognition changed playback")
			}
		})
	}
}
