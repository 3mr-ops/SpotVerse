package app

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The first real Library click replaces the Material lead after returning
// Home, without updating listening history, and only for a valid route.
func TestMaterialHomeFollowsFirstLibraryOpen(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = "material-dark", lang
			a.settings.GlassIntensity, a.settings.Fog = 0, false
			previous := spotify.Playlist{ID: "spotify:album:previous", Name: "Previous listening"}
			shuffle := spotify.Playlist{ID: "spotify:playlist:first-shuffle", Name: "Shuffle",
				Tracks: []spotify.Track{{ID: "collection-track", Name: "Collection track"}}}
			second := spotify.Playlist{ID: "spotify:album:second-list", Name: "Second library album"}
			missing := spotify.Playlist{ID: "spotify:playlist:missing-list", Name: "Unavailable playlist"}
			cold := spotify.Playlist{ID: "spotify:playlist:cold-list", Name: "Newly loaded playlist"}
			a.mine, a.saved = []spotify.Playlist{shuffle, missing, cold}, []spotify.Playlist{second}
			a.setCachedPlaylist(shuffle.ID, &shuffle)
			a.setCachedPlaylist(second.ID, &second)
			a.playedFrom = []spotify.HomeItem{{List: &previous}}
			a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: previous.ID}
			a.pl.Cue([]spotify.Track{{ID: "unchanged-queue", Name: "Unrelated queued track"}})
			a.homeSections = testSections(2)
			for _, shelf := range a.homeSections {
				a.homeShortcuts = append(a.homeShortcuts, shelf.Items...)
			}

			w := 1340
			if lang == "ar" {
				w = 920
			}
			const height = 1000
			v := ui.NewTesterWith(a.view, w, height, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
				Now:         time.Unix(1_700_000_000, 0),
			})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			openPlaylist := func(pl spotify.Playlist) {
				t.Helper()
				// "Shuffle" also names a transport button. Click the
				// real in-rail row, not a shortcut in the center or the
				// transport button in the shell-wide footer.
				var row ui.Rect
				findRow := func() bool {
					for _, node := range v.AccessAll() {
						midX := node.Bounds.X + node.Bounds.W/2
						inRail := midX < a.sidebarSize()
						if lang == "ar" {
							inRail = midX > float32(w)-a.sidebarSize()
						}
						if node.Role == ui.RoleButton && node.Name == pl.Name && !node.Offscreen && inRail &&
							node.Bounds.Y+node.Bounds.H/2 < height-88 {
							row = node.Bounds
							return true
						}
					}
					return false
				}
				if !findRow() {
					x := float32(90)
					if lang == "ar" {
						x = float32(w) - x
					}
					v.Scroll(x, height*.6, 0, 500)
					v.Frame()
					findRow()
				}
				if row.W <= 0 || row.H <= 0 {
					t.Fatalf("no visible Library row for %q", pl.Name)
				}
				v.ClickAt(row.X+row.W/2, row.Y+row.H/2)
				v.Frame()
				if a.route.page != pagePlaylist || a.route.playlist != pl.ID {
					t.Fatalf("the first Library click went to %+v, want %s", a.route, pl.ID)
				}
			}
			backHome := func() {
				t.Helper()
				click(t, v, l10n.T("Made for you"))
				if a.route.page != pageHome {
					t.Fatalf("did not return Home: %+v", a.route)
				}
			}
			assertLead := func(pl spotify.Playlist) {
				t.Helper()
				items, id := a.materialHomeShortcutItems()
				label := l10n.T("Jump back in") + " · " + pl.Name
				if id != pl.ID || len(items) != shortcutsMax || items[0].ID() != pl.ID || !v.HasText(label) {
					t.Fatalf("real Home showed a stale lead: got %q; want %q (%t)", id, pl.ID, v.HasText(label))
				}
				if slices.ContainsFunc(items[1:], func(it spotify.HomeItem) bool { return it.ID() == pl.ID }) {
					t.Fatal("the opened collection is duplicated in the shortcuts")
				}
			}
			assertLead(previous)
			openPlaylist(shuffle)
			backHome()
			assertLead(shuffle)
			openPlaylist(second)
			backHome()
			assertLead(second)

			// A genuine late success may not clobber a newer explicit
			// Library selection. Loading the cached artwork/home feed or
			// receiving some other playlist has no browsing intent either.
			a.loadingPl[cold.ID] = true
			openPlaylist(cold)
			backHome()
			assertLead(second)
			openPlaylist(shuffle)
			backHome()
			assertLead(shuffle)
			a.finishMaterialLibraryOpen(a.accountGen, cold.ID, &cold, nil)
			a.finishMaterialLibraryOpen(a.accountGen, second.ID, &second, nil)
			v.Frame()
			assertLead(shuffle)
			openPlaylist(second)
			backHome()
			assertLead(second)

			// A pending/failed detail, and a response for an unrelated
			// playlist, cannot displace the last known successful open.
			a.loadingPl[missing.ID] = true
			openPlaylist(missing)
			backHome()
			assertLead(second)
			a.finishMaterialLibraryOpen(a.accountGen, shuffle.ID, &shuffle, nil)
			a.finishMaterialLibraryOpen(a.accountGen, missing.ID, nil, errors.New("fixture detail unavailable"))
			v.Frame()
			assertLead(second)

			// The cold success arrives after Home is already visible:
			// no second click is necessary to accept the original open.
			a.loadingPl[cold.ID] = true
			openPlaylist(cold)
			backHome()
			assertLead(second)
			a.receivePlaylist(cold.ID, &cold, nil, false, time.Time{})
			a.finishMaterialLibraryOpen(a.accountGen, cold.ID, &cold, nil)
			v.Frame()
			assertLead(cold)
			if a.pl.Playing() || a.pl.Current() == nil || a.pl.Current().ID != "unchanged-queue" ||
				len(a.pl.Queue()) != 1 || len(a.playedFrom) != 1 || a.playedFrom[0].ID() != previous.ID ||
				a.settings.HomeResume.URI != previous.ID || a.materialLibraryLead.item.Tracks != nil {
				t.Fatal("Library browsing mutated playback, history or retained a loaded queue")
			}

			// Synthetic owner transition while a known Library request is
			// still pending, without fetching or opening an account.
			openPlaylist(missing)
			backHome()
			assertLead(cold)
			old := a.accountGen
			a.accountGen++
			a.profile = &spotify.Profile{UserID: "other-fixture-account"}
			a.finishMaterialLibraryOpen(old, missing.ID, &missing, nil)
			v.Frame()
			if _, id := a.materialHomeShortcutItems(); id != "" || a.materialLibraryLead.item.ID != cold.ID ||
				v.HasText(l10n.T("Jump back in")+" · "+cold.Name) {
				t.Fatal("a different account inherited the old Material lead")
			}
		})
	}
}
