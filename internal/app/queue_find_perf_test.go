package app

import (
	"fmt"
	"slices"
	"testing"

	"vinyl/internal/spotify"
)

// A query is edited in short steps on an already-open queue. The elapsed
// prefix stays loaded, but only upcoming rows can appear in the results.
func BenchmarkQueueFinderTyping(b *testing.B) {
	const size = 5000
	for _, lang := range []struct {
		name, title, album, artist, other, shared1, shared2 string
	}{
		{"en", "Night ferry between two cities", "Atlas of recording sessions", "Harbor Quartet", "Sessions in the old studio", "night", "harbor"},
		{"ar", "ليلة على رصيف الميناء", "أطلس التسجيلات الموسيقية", "فرقة القمر", "تسجيلات في الاستديو القديم", "ليلة", "القمر"},
	} {
		for _, at := range []int{50, 4500} {
			b.Run(fmt.Sprintf("%s/%d-of-%d-played", lang.name, at, size), func(b *testing.B) {
				queue := make([]spotify.Track, size)
				order := make([]int, len(queue))
				for i := range queue {
					tr := &queue[i]
					tr.ID = fmt.Sprint(i)
					tr.Name = lang.other
					if i%14 == 0 {
						tr.Name = lang.title
					}
					tr.Album.Name = lang.album
					tr.Artists = []spotify.Artist{{Name: lang.artist}}
					order[i] = (i * 3) % size
				}
				// Warm the result capacity; subsequent cycles represent a new
				// query per keystroke. Stable-query checks are tested separately.
				f := queueFinder{query: lang.shared1}
				many := len(f.matches(queue, order, at, 0))
				f.query = lang.shared1 + " " + lang.shared2
				few := len(f.matches(queue, order, at, 0))
				if many == 0 || few == 0 {
					b.Fatalf("invalid fixture: %d / %d", many, few)
				}
				queries := [2]string{lang.shared1, lang.shared1 + " " + lang.shared2}
				b.ReportAllocs()
				total := 0
				b.ResetTimer()
				for i := range b.N {
					f.query = queries[i%2]
					total += len(f.matches(queue, order, at, 0))
				}
				b.StopTimer()
				if want := (b.N/2)*(many+few) + (b.N%2)*many; total != want {
					b.Fatalf("got %d matches, want %d", total, want)
				}
			})
		}
	}
}

func TestQueueFinderSearchesOnlyUpcomingInPlaybackOrder(t *testing.T) {
	for _, lang := range []struct {
		name, title, album, artist, query string
	}{
		{"en", "Night crossing", "Live at the Harbor", "River Quartet", "NIGHT harbor river"},
		{"ar", "ليلة في الميناء", "تسجيل حي", "الفرقة النهرية", "ليلة حي النهرية"},
	} {
		t.Run(lang.name, func(t *testing.T) {
			queue := make([]spotify.Track, 6)
			for i := range queue {
				queue[i] = spotify.Track{ID: "duplicate", UID: fmt.Sprint(i), Name: lang.title,
					Artists: []spotify.Artist{{Name: "Unrelated artist"}, {Name: lang.artist}}}
				queue[i].Album.Name = lang.album
			}
			queue[3].Album.Name = "Not in the result"
			// A shuffle puts matches on either side of the cursor and in a
			// different order from backing tracks. Malformed indices are ignored.
			order := []int{1, 2, 5, -1, 3, 0, len(queue), 4}
			f := queueFinder{query: "  " + lang.query + "\u2003"}
			hits := f.matches(queue, order, 1, 0)
			want := []queueFindEntry{
				{row: 2, key: queueCoverKey{5, "duplicate", "5"}},
				{row: 5, key: queueCoverKey{0, "duplicate", "0"}},
				{row: 7, key: queueCoverKey{4, "duplicate", "4"}},
			}
			if !slices.Equal(hits, want) {
				t.Fatalf("got %+v, want %+v", hits, want)
			}
			if got := f.matches(queue, order, 2, 0); !slices.Equal(got, want[1:]) {
				t.Fatalf("advancing past a match kept it in search: %+v", got)
			}
			f.query = "\u2003 "
			if got := f.matches(queue, order, 2, 0); got != nil {
				t.Fatalf("blank query yielded matches: %+v", got)
			}
		})
	}
}
