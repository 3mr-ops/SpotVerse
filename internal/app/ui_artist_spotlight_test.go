package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// A year-only release in the same year must not lose to a more precise
// date solely because its string is shorter. Ties are honest features.
func TestArtistSpotlightReleasePrecision(t *testing.T) {
	pg := &spotify.ArtistPage{Albums: spotify.Releases{Items: []spotify.Playlist{{ID: "a", Name: "A", ReleaseDate: "2026"}}}, Singles: spotify.Releases{Items: []spotify.Playlist{{ID: "s", Name: "S", ReleaseDate: "2026-03-05"}}}}
	if _, latest := spotlightRelease(pg); latest {
		t.Fatal("year-only release was falsely ruled out")
	}
	pg.Albums.Items[0].ReleaseDate = "2025"
	if pl, latest := spotlightRelease(pg); pl.ID != "s" || !latest {
		t.Fatal("newer single was not shown as latest")
	}
	pg.Compilations.Total = 2
	if _, latest := spotlightRelease(pg); latest {
		t.Fatal("missing advertised category was silently ruled out")
	}
	pg.Compilations.Total = 0
	pg.Singles.Items[0].ReleaseDate = ""
	if _, latest := spotlightRelease(pg); latest {
		t.Fatal("undated release was falsely ruled out")
	}
	if pl, _ := spotlightRelease(&spotify.ArtistPage{}); pl != nil {
		t.Fatal("empty catalog gained a release")
	}
}

// The image is a procedural landscape poster for a fictitious artist. It never
// requires a provider connection and is used only in renderer tests.
func spotlightTestImage(w, h, variant int) *artwork {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	colors := [][3]float64{{65, 128, 139}, {226, 134, 92}, {96, 143, 198}, {154, 97, 135}}
	base := colors[variant%len(colors)]
	for y := range h {
		for x := range w {
			u, v := float64(x)/float64(w), float64(y)/float64(h)
			light := .25 + .68*math.Max(0, 1.15-math.Hypot((u-.71)*1.6, (v-.53)*.92))
			grain := float64((x*217+y*131+(x*y)%113)%31-15) * .27
			r, g, b := 18+base[0]*light+grain, 29+base[1]*light+grain, 40+base[2]*light+grain
			shift := float64(variant) * .21
			px := (u - .72) * float64(w) / float64(h)
			py := v - .37
			if px*px+py*py < .21*.21 {
				bands := math.Mod(float64(y), 4) * .85
				r, g, b = 234+grain-bands, 185+grain-v*21, 141+grain+bands
			}
			ridge := .49 + .078*math.Sin(u*11+shift) + .056*math.Sin(u*20+.7) + .033*math.Cos(u*42)
			if v > ridge {
				r, g, b = 48+light*31+grain, 88+light*43+grain, 99+light*55+grain
			}
			ridge = .69 + .09*math.Sin(u*9+1+shift) + .059*math.Sin(u*17) + .019*math.Cos(u*49)
			if v > ridge {
				r, g, b = 25+light*17+grain, 49+light*28+grain, 63+light*35+grain
			}
			ridge = .88 + .075*math.Sin(u*7-1) + .04*math.Sin(u*24+1)
			if v > ridge {
				r, g, b = 18+grain, 30+grain, 37+grain
			}
			img.SetRGBA(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	pal := paletteOf(img)
	return &artwork{bmp: ui.NewBitmap(img), tint: pal.c1, pal: &pal}
}

func spotlightTestApp(lang string) (*app, *spotify.ArtistPage) {
	a := artistApp()
	a.settings.Language = lang
	a.settings.AppTheme = "midnight"
	a.profile.Nickname = "Demo listener"
	pg := a.artists[easonURI]
	pg.Name = "Palisade"
	if lang == "ar" {
		pg.Name = "باليسيد"
	}
	pg.Banner = "fixture://palisade-panorama"
	pg.MonthlyListeners = 12600
	pg.Followers = 5100
	pg.TopTracks = nil
	pg.Related = nil
	a.route = route{page: pageArtist, artist: easonURI}
	seed := func(source string, art *artwork) {
		for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640, 800, 1024, 1400} {
			a.art.art[spotify.Sized(source, px)] = art
		}
	}
	seed(pg.Banner, spotlightTestImage(1200, 480, 0))
	albums := []string{"Night Receiver", "The Far Shore", "North Exit", "After the Tide"}
	pg.Popular = nil
	for i, name := range albums {
		id := fmt.Sprintf("spotify:album:fixture-%d", i)
		src := fmt.Sprintf("fixture://palisade-album-%d", i)
		seed(src, spotlightTestImage(180, 180, i))
		pg.Popular = append(pg.Popular, spotify.Playlist{ID: id, Name: name, ReleaseDate: fmt.Sprintf("%d-09-11", 2026-i), Note: fmt.Sprintf("%d · Album", 2026-i), CoverURL: src})
		a.loadingPl[id] = true
	}
	pg.Albums.Items = pg.Popular
	for i, name := range []string{"Signal Fires", "Westbound", "Blue Hour", "Half Light", "Into the Sound", "Night Ferry", "Drift Lines", "Oceans Apart", "Beneath the Stars", "Still Here"} {
		pl := pg.Popular[i%len(pg.Popular)]
		pg.TopTracks = append(pg.TopTracks, spotify.Track{ID: fmt.Sprintf("fixture-%d", i), Name: name, Duration: int64(186+i) * 1000, Artists: []spotify.Artist{{ID: easonURI, Name: pg.Name}}, Album: spotify.Album{ID: pl.ID, Name: pl.Name, PicURL: pl.CoverURL}})
	}
	return a, pg
}

// Opening a real artist route must keep controls inside the viewport, mirror the
// columns, stack them on a narrow window, and open the feature without playing.
func TestArtistSpotlightRoute(t *testing.T) {
	for _, tc := range []struct {
		lang string
		w, h int
		wide bool
	}{{"en", 1600, 970, true}, {"ar", 1450, 900, true}, {"ar", 820, 900, false}} {
		t.Run(fmt.Sprintf("%s-%d", tc.lang, tc.w), func(t *testing.T) {
			testLanguage(t, tc.lang)
			a, pg := spotlightTestApp(tc.lang)
			tt := ui.NewTester(a.view, tc.w, tc.h)
			if tc.lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			bound := func(role ui.Role, name string) ui.Rect {
				n, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q", name)
				}
				return n.Bounds
			}
			heading := bound(ui.RoleHeading, pg.Name)
			play := bound(ui.RoleButton, l10n.T("Play"))
			follow := bound(ui.RoleButton, l10n.T("Follow"))
			radio := bound(ui.RoleButton, l10n.T("Artist Radio"))
			for _, box := range []ui.Rect{heading, play, follow, radio} {
				if box.W < 30 || box.H < 14 || box.X < 0 || box.Y < 0 || box.X+box.W > float32(tc.w)+1 || box.Y+box.H > float32(tc.h) {
					t.Fatalf("bad hero control bounds %+v", box)
				}
			}
			if (play.X > follow.X) != (tc.lang == "ar") {
				t.Fatalf("hero controls did not mirror: %+v %+v", play, follow)
			}
			feature := bound(ui.RoleButton, pg.Albums.Items[0].Name)
			song := bound(ui.RoleButton, pg.TopTracks[0].Name)
			if tc.wide {
				if math.Abs(float64(feature.Y-song.Y)) > 30 || (feature.X > song.X) != (tc.lang == "ar") {
					t.Fatalf("release not beside tracks in reading order: %+v %+v", feature, song)
				}
			} else if feature.Y+feature.H > song.Y+1 {
				t.Fatalf("narrow shelf overlapping: %+v %+v", feature, song)
			}
			saveTestFrame(t, tt, fmt.Sprintf("artist-spotlight-%s-%d-fixture.png", tc.lang, tc.w))
			tt.ClickAt(feature.X+16, feature.Y+feature.H/2)
			tt.Frame()
			if a.route.page != pagePlaylist || a.route.playlist != pg.Albums.Items[0].ID || a.pl.Current() != nil {
				t.Fatalf("feature click routed to %+v or played a song", a.route)
			}
		})
	}
}

// Missing photography must not hide the artist or clip the controls. Exercise
// this through the actual shells (rail, collapsed sidebar, wide sidebar) rather
// than treating the entire window as artist content.
func TestArtistProfileWithoutArtAcrossThemes(t *testing.T) {
	testLanguage(t, "en")
	for _, theme := range append([]appColorTheme{{id: ""}}, appThemes...) {
		t.Run(theme.id, func(t *testing.T) {
			a := artistApp()
			a.route = route{page: pageArtist, artist: easonURI}
			a.settings.AppTheme = theme.id
			a.settings.SidebarWidth = 280
			a.settings.SidebarCollapsed = theme.dark
			pg := a.artists[easonURI]
			pg.Name = "The Longwave Ensemble"
			tt := ui.NewTester(a.view, 875, 760)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			tt.Frame()
			for _, name := range []string{"Play", "Artist Radio", "Follow"} {
				n, ok := tt.AccessByRole(ui.RoleButton, name)
				if !ok || n.Bounds.X < 0 || n.Bounds.X+n.Bounds.W > 876 || n.Bounds.Y < 0 || n.Bounds.Y+n.Bounds.H > 760 {
					t.Fatalf("unreachable %s: %+v", name, n.Bounds)
				}
			}
			click(t, tt, "Enable shuffle")
			if !a.pl.Shuffle() {
				t.Fatal("visible shuffle switch did not toggle")
			}
		})
	}
}
