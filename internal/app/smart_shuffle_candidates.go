package app

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"vinyl/internal/spotify"
)

const (
	localSmartScanLimit    = 20000
	localSmartContextLimit = 24
	localSmartLimit        = 5
)

// Match exact artist IDs (base ID and URI are equivalent). A name is a
// fallback only if one side has no artist ID; two known distinct artists
// sharing a display name must not count as similar.
type smartArtistSet struct {
	ids, names, namesWithoutID map[string]bool
	albums                     map[string]bool
}

func newSmartArtistSet() smartArtistSet {
	return smartArtistSet{map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}}
}

func smartArtistID(id string) string     { return strings.TrimPrefix(id, "spotify:artist:") }
func smartAlbumID(id string) string      { return strings.TrimPrefix(id, "spotify:album:") }
func smartArtistName(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func (s smartArtistSet) add(tr spotify.Track) {
	if tr.Episode || !tr.Playable() {
		return
	}
	if id := smartAlbumID(tr.Album.ID); id != "" {
		s.albums[id] = true
	}
	for _, ar := range tr.Artists {
		id, name := smartArtistID(ar.ID), smartArtistName(ar.Name)
		if id != "" {
			s.ids[id] = true
		} else if name != "" {
			s.namesWithoutID[name] = true
		}
		if name != "" {
			s.names[name] = true
		}
	}
}

func (s smartArtistSet) album(tr *spotify.Track) bool {
	id := smartAlbumID(tr.Album.ID)
	return id != "" && s.albums[id]
}

func (s smartArtistSet) artist(tr *spotify.Track) bool {
	for _, ar := range tr.Artists {
		id, name := smartArtistID(ar.ID), smartArtistName(ar.Name)
		if id != "" {
			if s.ids[id] || name != "" && s.namesWithoutID[name] {
				return true
			}
		} else if name != "" && s.names[name] {
			return true
		}
	}
	return false
}

// Only metadata already present in the current app's loaded collection
// and artist-page caches may supply suggestions. No new requests, no
// history or friends profile reads, no credentials. These account-scoped
// caches are cleared on profile changes by signedIn.
func (a *app) localSmartShuffleCandidates() []spotify.Track {
	if a.smartShuffleReason() != "" {
		return nil
	}
	current := a.pl.Current()
	queue := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	seed, context := newSmartArtistSet(), newSmartArtistSet()
	seed.add(*current)
	for _, index := range order[at+1 : min(len(order), at+1+localSmartContextLimit)] {
		if index >= 0 && index < len(queue) {
			context.add(queue[index])
		}
	}

	// Exclude every already queued ID or relink alias before considering
	// the candidates. Use small pointer/score entries rather than copies of
	// whole Track records and keep the scan bounded on large libraries.
	seen := make(map[string]bool, len(queue)*2)
	mark := func(tr *spotify.Track) {
		seen[tr.ID] = true
		if tr.LinkedFrom != "" {
			seen[tr.LinkedFrom] = true
		}
	}
	known := func(tr *spotify.Track) bool {
		return seen[tr.ID] || tr.LinkedFrom != "" && seen[tr.LinkedFrom]
	}
	for i := range queue {
		mark(&queue[i])
	}
	mark(current)

	type scored struct {
		track *spotify.Track
		score int
	}
	var ranked []scored
	scanned := 0
	inspect := func(tracks []spotify.Track) {
		n := min(len(tracks), localSmartScanLimit-scanned)
		for i := range n {
			tr := &tracks[i]
			if tr.ID == "" || strings.TrimSpace(tr.Name) == "" || tr.Duration <= 0 ||
				tr.Episode || !tr.Playable() || known(tr) {
				continue
			}
			score := 0
			switch {
			case seed.album(tr):
				score = 100
			case seed.artist(tr):
				score = 80
			case context.album(tr):
				score = 40
			case context.artist(tr):
				score = 20
			}
			if score > 0 {
				ranked = append(ranked, scored{tr, score})
			}
		}
		scanned += n
	}
	// The collection or artist page the listener explicitly opened is
	// scanned first, so even a very large loaded library cannot crowd
	// out the relevant page suggested by the empty-state message.
	visitedPlaylists, visitedArtists := map[string]bool{}, map[string]bool{}
	playlist := func(id string) {
		if id == "" || visitedPlaylists[id] {
			return
		}
		visitedPlaylists[id] = true
		if pl := a.playlists[id]; pl != nil {
			inspect(pl.Tracks)
		}
	}
	artist := func(id string) {
		if id == "" || visitedArtists[id] {
			return
		}
		visitedArtists[id] = true
		if pg := a.artists[id]; pg != nil {
			inspect(pg.TopTracks)
		}
	}
	if a.route.page == pagePlaylist {
		playlist(a.route.playlist)
	} else if a.route.page == pageArtist {
		artist(a.route.artist)
	}
	if id := smartAlbumID(current.Album.ID); id != "" {
		playlist("spotify:album:" + id)
	}
	for _, ar := range current.Artists {
		if id := smartArtistID(ar.ID); id != "" {
			artist("spotify:artist:" + id)
		}
	}
	inspect(a.daily)
	for _, id := range slices.Sorted(maps.Keys(a.artists)) {
		if scanned == localSmartScanLimit {
			break
		}
		artist(id)
	}
	for _, id := range slices.Sorted(maps.Keys(a.playlists)) {
		if scanned == localSmartScanLimit {
			break
		}
		playlist(id)
	}
	slices.SortStableFunc(ranked, func(a, b scored) int {
		if n := cmp.Compare(b.score, a.score); n != 0 {
			return n
		}
		return cmp.Compare(a.track.ID, b.track.ID)
	})
	out := make([]spotify.Track, 0, localSmartLimit)
	for _, choice := range ranked {
		if known(choice.track) {
			continue
		}
		track := *choice.track
		// Its playlist occurrence and contributor belong to that list,
		// never to a generated local queue entry.
		track.UID, track.AddedAt, track.AddedBy = "", "", nil
		out = append(out, track)
		mark(choice.track)
		if len(out) == localSmartLimit {
			break
		}
	}
	return out
}
