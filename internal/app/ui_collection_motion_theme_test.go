package app

import (
	"fmt"
	"testing"
	"time"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestCollectionFlightAllSelectableThemes(t *testing.T) {
	ids := []string{""}
	for _, theme := range appearanceThemeOptions {
		ids = append(ids, theme.id)
	}
	ids = append(ids, materialDarkAppID)
	for _, id := range ids {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/RTL=%v", id, rtl), func(t *testing.T) {
				a, v, pl := collectionFlightFixture(t, rtl, false, false)
				a.settings.AppTheme = id
				v.Frame()
				v.Advance(650 * time.Millisecond)
				v.Frame()
				from := collectionClickArt(t, v)
				m := a.collectionMotion
				if a.route.playlist != pl.ID || m == nil {
					t.Fatalf("no artwork flight: source=%v route=%+v", from, a.route)
				}
				v.Frame()
				v.Advance(190 * time.Millisecond)
				v.Frame()
				mid := collectionFlightInkBounds(v)
				if m.settled || mid.Empty() || mid == from {
					t.Fatalf("flight not painted: source=%v mid=%v", from, mid)
				}
				v.Advance(collectionFlightDuration)
				v.Frame()
				end := collectionFlightInkBounds(v)
				if !m.settled || end.Empty() || end == mid {
					t.Fatalf("flight did not settle: mid=%v end=%v", mid, end)
				}
			})
		}
	}
}

func TestCollectionFlightReusedBackdropThumbnail(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a, v, pl := collectionFlightFixture(t, rtl, false, false)
			for _, px := range []int{32, 48, 64, 80, 96, 120, 128, 160, 192, 200, 240, 256, 320, 400, 480, 600, 640} {
				key := regularCoverRequest(pl.Cover(), px)
				if art := a.art.art[key]; art != nil {
					a.art.art[key+"#backdrop"] = art
					delete(a.art.art, key)
				}
			}
			v.Frame()
			v.Advance(650 * time.Millisecond)
			v.Frame()
			collectionClickArt(t, v)
			if a.route.playlist != pl.ID || a.collectionMotion == nil {
				t.Fatalf("visible reused backdrop thumbnail failed flight: route=%+v", a.route)
			}
		})
	}
}

func TestCollectionFlightNothingPlaylistAndResize(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a, v, pl := collectionFlightFixture(t, rtl, false, false)
			a.settings.AppTheme = carbonThemeID
			a.settings.CarbonHome = carbonGridHome
			a.settings.HideHomeShortcuts = false
			delete(a.playlists, pl.ID)
			pl.ID = "spotify:playlist:collection-flight"
			a.playlists[pl.ID] = pl
			a.homeSections = nil
			a.homeShortcuts = []spotify.HomeItem{{List: pl}}
			v.Frame()
			v.Advance(650 * time.Millisecond)
			v.Frame()
			// The feature has distinct Open and Play actions; never
			// guess that its decorative image starts playback.
			if err := v.Click(l10n.T("Open playlist")); err != nil {
				t.Fatal("Broadcast Grid feature open action missing")
			}
			v.Frame()
			if a.route.playlist != pl.ID || a.collectionMotion == nil {
				t.Fatalf("Nothing playlist failed flight: route=%+v", a.route)
			}
			v.Advance(100 * time.Millisecond)
			v.Frame()
			if a.collectionMotion == nil || a.collectionMotion.blackoutSource {
				t.Fatal("intentional shell change wasn't accepted")
			}
			v.SetSize(1300, 780)
			v.Frame()
			if a.collectionMotion != nil {
				t.Fatal("real resize didn't cancel flight")
			}
		})
	}
}
