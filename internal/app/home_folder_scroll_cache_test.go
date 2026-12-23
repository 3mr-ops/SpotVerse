package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func homeFolderScrollFixture(home bool) (*app, *ui.Tester) {
	return homeFolderScrollFixtureWith(home, "", true, false, 1, ui.Preferences{ReduceMotion: true})
}

func homeFolderScrollFixtureWith(home bool, theme string, dark, rtl bool, scale float32, prefs ui.Preferences) (*app, *ui.Tester) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = theme
	a.settings.GlassIntensity = 1
	if home {
		a.route = route{page: pageHome}
	} else {
		a.route = route{page: pagePlaylistFolders}
	}
	folders, known := folderStackFixtures(a, rtl)
	if theme == liquidGlassThemeID {
		front := a.cachedFolderArtwork(known[folders[0].Playlists[0].URI].CoverURL)
		front.tint, front.backdrop = ui.Hex("#B68C76"), liquidFrostFixture(true)
	}
	var sample []playlistFolder
	for i := 0; i < 5; i++ {
		f := folders[0]
		f.ID = i + 1
		f.Name = fmt.Sprintf("Folder %d", i+1)
		sample = append(sample, f)
	}
	v := ui.NewTester(func(c *ui.Context) {
		if theme != "" {
			a.pal = a.themePalette(theme, dark)
		} else {
			a.pal = paletteFor(c.Theme())
		}
		c.Root().Background(a.pal.bg)
		page := ui.Scroll(c).TrackScroll(&a.pageScroll)
		if home {
			v := &a.folders
			v.homeFolderRaster.beginFrame()
			v.homeFolderRaster.beginShelf(sample, 178)
			v.homeScrollMoving = a.pageScroll.Scrolling() || (v.homeScrollSeen && v.homeScrollY != a.pageScroll.Y)
			v.homeScrollSeen, v.homeScrollY = true, a.pageScroll.Y
			v.homeFolderRaster.moving = v.homeScrollMoving
			page.Draw(func(p *ui.Painter, _ ui.Rect) {
				if !v.homeScrollMoving {
					v.homeFolderRaster.warmOne(p)
				}
			})
		}
		page.Children(func() {
			ui.Box(c).Height(450)
			ui.Row(c).Gap(12).Children(func() {
				for _, f := range sample {
					ui.Column(c.Key(f.ID)).Width(178).Children(func() { a.folderCard(c.Key("pin"), f, known, func() {}) })
				}
			})
			ui.Box(c).Height(500)
		})
	}, 1000, 510)
	v.SetDark(dark)
	v.SetPreferences(prefs)
	if rtl {
		v.SetDirection(ui.RightToLeft)
	}
	if scale != 1 {
		v.SetScale(scale)
	}
	v.Frame()
	// Warm the visible Home page, one texture per idle repaint; the
	// timed scrolling and visual checks begin with stable artwork.
	v.Advance(500 * time.Millisecond)
	v.Frame()
	return a, v
}

func TestHomeFolderScrollCachePreservesAppearance(t *testing.T) {
	a, v := homeFolderScrollFixture(true)
	b, plain := homeFolderScrollFixture(false)
	for _, s := range []float32{0, 80, 170, 260, 350, 460, 350, 260} {
		a.pageScroll.Y = s
		b.pageScroll.Y = s
		v.Frame()
		plain.Frame()
		p, q := v.Image().Pix, plain.Image().Pix
		if len(p) != len(q) {
			t.Fatal("different render dimensions")
		}
		changed := 0
		for i := 0; i < len(p); i++ {
			d := int(p[i]) - int(q[i])
			if d < -4 || d > 4 {
				changed++
			}
		}
		if changed > len(p)/200 {
			t.Fatalf("scroll %.0f: cached visual differs beyond edge-compositing tolerance: %d / %d channels", s, changed, len(p))
		}
	}
	for _, req := range a.folders.homeFolderRaster.requests[:a.folders.homeFolderRaster.n] {
		if a.folders.homeFolderRaster.cached(req.id, req.key) == nil {
			t.Fatalf("temperature miss after scroll: id=%d key=%+v", req.id, req.key)
		}
	}
	if len(a.folders.homeFolderRaster.entries) != 5 {
		t.Fatalf("five static textures should be warmed offscreen, got %d", len(a.folders.homeFolderRaster.entries))
	}
	if len(a.art.busy) != 0 || len(b.art.busy) != 0 {
		t.Fatal("scroll triggered network artwork work")
	}
}

func BenchmarkHomeFolderShelfScroll(b *testing.B) {
	for _, home := range []bool{false, true} {
		b.Run(fmt.Sprintf("home=%t", home), func(b *testing.B) {
			a, v := homeFolderScrollFixture(home)
			a.pageScroll.Y = 260
			v.Frame()
			_ = v.Image()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := 0; j < 8; j++ {
					a.pageScroll.Y = float32(180 + 24*j)
					v.Frame()
					_ = v.Image()
				}
			}
		})
	}
}

func checkHomeFolderRasterPixels(t *testing.T, cached, direct *ui.Tester, context string) {
	t.Helper()
	p, q := cached.Image().Pix, direct.Image().Pix
	if len(p) != len(q) {
		t.Fatalf("%s: image dimensions differ", context)
	}
	changed := 0
	var delta uint64
	for i := range p {
		d := int(p[i]) - int(q[i])
		if d < 0 {
			d = -d
		}
		delta += uint64(d)
		if d > 4 {
			changed++
		}
	}
	// At fractional scrolling offsets, a native-resolution retained image
	// samples its already antialiased edge by a fraction of a pixel, while
	// the direct vector path samples each edge at the new offset. Bound
	// both the affected channel fraction and the total color error rather
	// than demand identical coverage of these subpixel edges.
	if changed > len(p)/50 || float64(delta)/float64(len(p)) > .80 {
		t.Fatalf("%s: differences %d/%d channels (mean absolute delta %.4f)", context, changed, len(p), float64(delta)/float64(len(p)))
	}
	t.Logf("%s: %d/%d differing channels >4; mean absolute delta %.4f", context, changed, len(p), float64(delta)/float64(len(p)))
}

func requireHomeFolderRasterSettled(t *testing.T, a *app, v *ui.Tester) {
	t.Helper()
	if len(a.folders.homeFolderRaster.entries) != 5 {
		t.Fatalf("wanted five warm canvases, got %d", len(a.folders.homeFolderRaster.entries))
	}
	for _, req := range a.folders.homeFolderRaster.requests[:a.folders.homeFolderRaster.n] {
		if a.folders.homeFolderRaster.cached(req.id, req.key) == nil {
			t.Fatalf("folder %d has mismatched warmed texture; wanted %+v, got %+v", req.id, req.key, a.folders.homeFolderRaster.entries[req.id].key)
		}
	}
	if v.FramePending() {
		t.Fatal("warmup did not become idle")
	}
}

func TestHomeFolderRasterThemesDPIAndDirection(t *testing.T) {
	for _, tt := range []struct {
		name, theme string
		dark, rtl   bool
		scale       float32
		prefs       ui.Preferences
	}{
		{"rtl", "", true, true, 1, ui.Preferences{ReduceMotion: true}},
		{"light-125dpi", "", false, false, 1.25, ui.Preferences{ReduceMotion: true}},
		{"chrome-150dpi", chromeThemeID, true, true, 1.5, ui.Preferences{ReduceMotion: true}},
		{"y2k", y2kThemeID, false, false, 1, ui.Preferences{ReduceMotion: true}},
		{"liquid-glass", liquidGlassThemeID, true, false, 1, ui.Preferences{ReduceMotion: true}},
		{"high-contrast", "", true, false, 1, ui.Preferences{ReduceMotion: true, HighContrast: true}},
		{"reduced-transparency", "", false, true, 1, ui.Preferences{ReduceMotion: true, ReduceTransparency: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a, v := homeFolderScrollFixtureWith(true, tt.theme, tt.dark, tt.rtl, tt.scale, tt.prefs)
			b, direct := homeFolderScrollFixtureWith(false, tt.theme, tt.dark, tt.rtl, tt.scale, tt.prefs)
			requireHomeFolderRasterSettled(t, a, v)
			warm := a.folders.homeFolderRaster.warmedAt
			for _, s := range []float32{180.25, 260.5, 350.75, 455.125, 350.75} {
				a.pageScroll.Y, b.pageScroll.Y = s, s
				v.Frame()
				direct.Frame()
				checkHomeFolderRasterPixels(t, v, direct, fmt.Sprintf("scroll %.3f", s))
				if s == 260.5 && (tt.name == "rtl" || tt.name == "chrome-150dpi" || tt.name == "liquid-glass") {
					saveTestFrame(t, v, "folder-cache-"+tt.name+".png")
					saveTestFrame(t, direct, "folder-direct-"+tt.name+".png")
				}
				if a.folders.homeFolderRaster.warmedAt != warm {
					t.Fatal("scroll triggered texture warmup")
				}
			}
		})
	}
}

func TestHomeFolderRasterChangesAndHover(t *testing.T) {
	a, v := homeFolderScrollFixtureWith(true, "", true, false, 1, ui.Preferences{})
	b, direct := homeFolderScrollFixtureWith(false, "", true, false, 1, ui.Preferences{})
	a.pageScroll.Y, b.pageScroll.Y = 420, 420
	v.Frame()
	v.Frame()
	direct.Frame()
	direct.Frame()
	v.Advance(500 * time.Millisecond)
	direct.Advance(500 * time.Millisecond)
	requireHomeFolderRasterSettled(t, a, v)
	first, ok := v.AccessByRole(ui.RoleButton, "Folder 1")
	if !ok {
		t.Fatal("lost first folder")
	}
	bounds := first.Bounds
	before := v.Image().RGBAAt(int(bounds.X+bounds.W*.50), int(bounds.Y+bounds.W*.12))
	v.Move(bounds.X+bounds.W*.50, bounds.Y+bounds.W*.44)
	v.Advance(400 * time.Millisecond)
	v.Frame()
	if after := v.Image().RGBAAt(int(bounds.X+bounds.W*.50), int(bounds.Y+bounds.W*.12)); after == before {
		t.Fatal("retained texture froze the hover lift")
	}
	v.Move(980, 490)
	v.Advance(400 * time.Millisecond)
	v.Frame()
	if after := v.Image().RGBAAt(int(bounds.X+bounds.W*.50), int(bounds.Y+bounds.W*.12)); after != before {
		t.Fatalf("hover did not settle to original artwork: %v != %v", after, before)
	}
	old := a.folders.homeFolderRaster.entries[1].key.art.covers[0]
	// Use a real changed bitmap identity, not stale artwork or a simulated
	// cache hit. The helper fixtures share these synthetic cover URLs.
	a.art.art[regularCoverRequest("folder-fixture:front", 192)].bmp = folderStackSyntheticBitmap(2)
	b.art.art[regularCoverRequest("folder-fixture:front", 192)].bmp = folderStackSyntheticBitmap(2)
	v.Frame()
	direct.Frame()
	v.Advance(500 * time.Millisecond)
	direct.Advance(500 * time.Millisecond)
	v.Frame()
	direct.Frame()
	if a.folders.homeFolderRaster.entries[1].key.art.covers[0] == old {
		t.Fatal("stale texture after real cover replacement")
	}
	checkHomeFolderRasterPixels(t, v, direct, "changed cover")
}

// Exercise the real Home page, with the folder shelf below other sections and
// outside the viewport. It should warm there using only synthetic cached
// artwork, invalidate at a new DPI, and release the cache if its shelf is hidden.
func TestActualHomeFolderRasterPrewarmsOffscreen(t *testing.T) {
	testLanguage(t, "en")
	fakePlaylistFolderPaths(t)
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.HideHomeShortcuts = true
	a.route = route{page: pageHome}
	a.folders.account, a.folders.loaded = a.profile.UserID, true
	folders, known := folderStackFixtures(a, false)
	for uri, pl := range known {
		a.setCachedPlaylist(uri, pl)
	}
	for i := range 5 {
		f := folders[0]
		f.ID = i + 1
		f.Name = fmt.Sprintf("Pinned cache fixture %d", i+1)
		f.ShowOnHome = true
		a.folders.store.Folders = append(a.folders.store.Folders, f)
	}
	prefs := defaultHomeLayout()
	for i := range 3 {
		s := spotify.HomeSection{URI: fmt.Sprintf("spotify:section:cache-fixture-%d", i), Title: fmt.Sprintf("Fixture shelf %d", i)}
		for j := range 4 {
			pl := &spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:shelf-fixture-%d-%d", i, j), Name: fmt.Sprintf("Fixture card %d-%d", i, j)}
			s.Items = append(s.Items, spotify.HomeItem{List: pl})
		}
		a.homeSections = append(a.homeSections, s)
		prefs.Order = append(prefs.Order, homeFeedPrefix+s.URI)
	}
	prefs.Order = append(prefs.Order, homePinnedID)
	a.homeLayout = homeLayoutPanel{account: a.profile.UserID, loaded: true, saved: prefs}
	v := ui.NewTesterWith(a.view, 1440, 520, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
	v.Advance(900 * time.Millisecond)
	v.Frame()
	first, ok := v.AccessByRole(ui.RoleButton, "Pinned cache fixture 1")
	if !ok || (!first.Offscreen && first.Bounds.Y < 520) {
		t.Fatalf("fixture did not put folder shelf below viewport: %+v", first)
	}
	requireHomeFolderRasterSettled(t, a, v)
	warm := a.folders.homeFolderRaster.warmedAt
	before := a.folders.homeFolderRaster.entries[1].key
	// Bring the real shelf into view with its cached row, not a navigation.
	a.pageScroll.Y = max(0, first.Bounds.Y-190)
	v.Frame()
	first, ok = v.AccessByRole(ui.RoleButton, "Pinned cache fixture 1")
	if !ok || first.Offscreen || a.folders.homeFolderRaster.warmedAt != warm {
		t.Fatalf("first visible scroll did not use warmed artwork: %+v", first)
	}
	if len(a.art.busy) != 0 || a.pl.Playing() {
		t.Fatal("cache triggered network or playback")
	}
	v.Frame()
	v.Advance(250 * time.Millisecond)
	v.SetScale(1.5)
	v.Advance(900 * time.Millisecond)
	v.Frame()
	requireHomeFolderRasterSettled(t, a, v)
	after := a.folders.homeFolderRaster.entries[1].key
	if after.scale == before.scale || after.pw == before.pw {
		t.Fatalf("DPI change retained old resolution: %+v vs %+v", before, after)
	}
	a.homeLayout.saved.Visible = map[string]bool{homePinnedID: false}
	v.Frame()
	if len(a.folders.homeFolderRaster.entries) != 0 {
		t.Fatal("hidden shelf retained texture memory")
	}
}
