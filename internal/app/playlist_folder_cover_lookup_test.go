package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

var folderCoverLookupSink int

// Measures just the gallery's artwork selection for fixed folder counts;
// not layout, painting, I/O, or the cost of building the playlist index.
func BenchmarkFolderCoverLookup(b *testing.B) {
	for _, folderCount := range []int{3, maxPlaylistFolders} {
		for _, mode := range []string{"hot-192", "cold-miss"} {
			b.Run(fmt.Sprintf("%d-folders/%s", folderCount, mode), func(b *testing.B) {
				a := &app{art: newArtCache(nil)}
				folders := make([]playlistFolder, folderCount)
				known := make(map[string]*spotify.Playlist, folderCount*6)
				bmps := [3]*ui.Bitmap{{}, {}, {}}
				// Cover styles all seen in real fixtures: direct playlist art,
				// mosaic playlists, and album-style Spotify CDN renditions.
				for fi := range folders {
					for pi := range 6 {
						n := fi*6 + pi
						id := fmt.Sprintf("spotify:playlist:fixture%d", n)
						var cover string
						switch pi % 3 {
						case 0:
							cover = fmt.Sprintf("https://i.scdn.co/image/ab67706c0000da84%024x", n)
						case 1:
							cover = fmt.Sprintf("https://mosaic.scdn.co/640/ab67616d00001e02%024x", n)
						case 2:
							cover = fmt.Sprintf("https://i.scdn.co/image/ab67616d0000b273%024x", n)
						}
						known[id] = &spotify.Playlist{ID: id, CoverURL: cover}
						folders[fi].Playlists = append(folders[fi].Playlists, folderEntry{URI: id})
						if pi < 3 {
							suffix := ""
							if pi%2 == 1 {
								suffix = "#backdrop"
							}
							key := regularCoverRequest(cover, 192) + suffix
							if mode == "cold-miss" {
								key = "unrelated:" + key
							}
							a.art.art[key] = &artwork{bmp: bmps[pi]}
						}
					}
				}
				expectedMatches := 0
				if mode == "hot-192" {
					expectedMatches = folderCount * 3
				}
				b.ReportAllocs()
				total := 0
				b.ResetTimer()
				for range b.N {
					for _, folder := range folders {
						_, n := a.folderGalleryImages(folder, known)
						total += n
					}
				}
				b.StopTimer()
				if total != b.N*expectedMatches || len(a.art.busy) != 0 {
					b.Fatalf("incorrect matches or load started: matches %d, want %d", total, b.N*expectedMatches)
				}
				folderCoverLookupSink = total
			})
		}
	}
}

func TestCachedFolderCoverSelectsExactRenditionAndObservesCacheArrival(t *testing.T) {
	a := &app{}
	cover := "https://i.scdn.co/image/ab67616d0000b273112233445566778899001122"
	if got := a.cachedFolderCover(cover); got != nil {
		t.Fatal("folder cover created without an art cache")
	}
	a.art = newArtCache(nil)
	regular := regularCoverRequest(cover, 640)
	backdrop := regular + "#backdrop"
	small := regularCoverRequest(cover, 192)
	low, high, mixed := &ui.Bitmap{}, &ui.Bitmap{}, &ui.Bitmap{}
	check := func(want *ui.Bitmap) {
		t.Helper()
		if got := a.cachedFolderCover(cover); got != want || len(a.art.busy) != 0 {
			t.Fatalf("got cover %p, want %p; pending loads %d", got, want, len(a.art.busy))
		}
	}
	check(nil)
	a.art.art[small] = &artwork{bmp: low}
	check(low)
	a.art.art[backdrop] = &artwork{bmp: high}
	check(high) // larger backdrop precedes smaller ordinary art
	a.art.art[regular] = &artwork{bmp: mixed}
	check(mixed) // ordinary art precedes backdrop at the same size
	a.art.art[regular] = &artwork{failed: true}
	check(high)
	delete(a.art.art, backdrop)
	check(low)
	delete(a.art.art, small)
	check(nil)
}
