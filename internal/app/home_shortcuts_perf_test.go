package app

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"vinyl/internal/spotify"
)

func shortcutFixtureList(id string) spotify.HomeItem {
	return spotify.HomeItem{List: &spotify.Playlist{ID: id}}
}

func TestHomeShortcutsKeepPriorityAndDeduplicationWhenFull(t *testing.T) {
	a := &app{
		playedFrom:    []spotify.HomeItem{shortcutFixtureList("recent"), shortcutFixtureList("shared")},
		homeShortcuts: []spotify.HomeItem{shortcutFixtureList("shared"), shortcutFixtureList("recommended")},
		mine:          []spotify.Playlist{{ID: "mine"}, {ID: "shared"}},
		saved:         []spotify.Playlist{{ID: "saved"}, {ID: "mine"}},
		followed:      []spotify.ArtistCard{{ID: "artist"}},
		homeSections: []spotify.HomeSection{{Items: []spotify.HomeItem{
			shortcutFixtureList("fallback-1"), shortcutFixtureList("fallback-2"), shortcutFixtureList("not shown"),
		}}},
	}
	var got []string
	for _, item := range a.gridItems() {
		got = append(got, item.ID())
	}
	want := []string{"recent", "shared", "recommended", "mine", "saved", "artist", "fallback-1", "fallback-2"}
	if !slices.Equal(got, want) {
		t.Fatalf("shortcuts = %v, want %v", got, want)
	}
}

// A warm Home frame already has enough recommendations for every shortcut.
// A large saved library should not add work to that frame.
func BenchmarkHomeShortcutsWithWarmRecommendations(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		a := &app{}
		for i := range shortcutsMax {
			a.homeShortcuts = append(a.homeShortcuts, shortcutFixtureList("recommended-"+strconv.Itoa(i)))
		}
		a.saved = make([]spotify.Playlist, size)
		for i := range a.saved {
			a.saved[i].ID = "saved-" + strconv.Itoa(i)
		}
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if n := len(a.gridItems()); n != shortcutsMax {
					b.Fatalf("shortcuts count = %d", n)
				}
			}
		})
	}
}
