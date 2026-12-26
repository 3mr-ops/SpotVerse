package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"vinyl/internal/spotify"
)

type shelfChoice struct{ id, name, hint, label, search string }

type shelfChoices struct {
	list  []shelfChoice
	names map[string]string
	// Never rerun a linear label search on animation frames.
	query string
	hits  []shelfChoice
}

func (s *shelfChoices) searchFor(query string) []shelfChoice {
	if query == "" {
		return s.list
	}
	if s.hits != nil && query == s.query {
		return s.hits
	}
	q := strings.ToLower(strings.TrimSpace(query))
	s.query = query
	s.hits = make([]shelfChoice, 0)
	for _, o := range s.list {
		if strings.Contains(o.search, q) {
			s.hits = append(s.hits, o)
		}
	}
	return s.hits
}

func makeShelfChoices(values map[string]shelfChoice) shelfChoices {
	s := shelfChoices{list: make([]shelfChoice, 0, len(values)), names: make(map[string]string, len(values))}
	for _, v := range values {
		s.list = append(s.list, v)
	}
	slices.SortFunc(s.list, func(a, b shelfChoice) int {
		if c := foldCompare(a.name, b.name); c != 0 {
			return c
		}
		if c := foldCompare(a.hint, b.hint); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	})
	for lo := 0; lo < len(s.list); {
		hi := lo + 1
		for hi < len(s.list) && strings.EqualFold(s.list[lo].name, s.list[hi].name) {
			hi++
		}
		for i := lo; i < hi; i++ {
			v := &s.list[i]
			v.label = v.name
			if hi-lo > 1 {
				if v.hint != "" {
					v.label += " · " + v.hint
				}
				if v.hint == "" || (i > lo && strings.EqualFold(s.list[i-1].hint, v.hint)) || (i+1 < hi && strings.EqualFold(s.list[i+1].hint, v.hint)) {
					v.label += fmt.Sprintf(" (%d)", i-lo+1)
				}
			}
			v.search = strings.ToLower(v.label)
			s.names[v.id] = v.label
		}
		lo = hi
	}
	return s
}

func shelfID(id, kind string) string { return strings.TrimPrefix(id, "spotify:"+kind+":") }
func shelfHasArtist(t *spotify.Track, id string) bool {
	if id == "" {
		return true
	}
	for _, ar := range t.Artists {
		if shelfID(ar.ID, "artist") == id {
			return true
		}
	}
	return false
}
func shelfAdd(m map[string]shelfChoice, id, name, hint string) {
	if id == "" || strings.TrimSpace(name) == "" {
		return
	}
	if _, exists := m[id]; !exists {
		m[id] = shelfChoice{id: id, name: name, hint: hint}
	}
}

type likedShelfBrowser struct {
	open                    bool
	owner                   *spotify.Playlist
	first                   *spotify.Track
	size                    int
	artist, album           string
	artists, albums         shelfChoices
	albumScope              string
	queryArtist, queryAlbum string
	pickArtist, pickAlbum   bool
	pageArtist, pageAlbum   int
	resultValid             bool
	last                    struct {
		artist, album, term string
		sort                sortKey
		desc                bool
	}
	rows []int
}

func (b *likedShelfBrowser) prepare(pl *spotify.Playlist) {
	var first *spotify.Track
	if len(pl.Tracks) > 0 {
		first = &pl.Tracks[0]
	}
	// Liked Songs reloads replace the playlist; also cover slice replacement and append.
	if b.owner != pl || b.size != len(pl.Tracks) || b.first != first {
		*b = likedShelfBrowser{open: b.open, owner: pl, first: first, size: len(pl.Tracks), artist: b.artist, album: b.album}
		artists := map[string]shelfChoice{}
		for i := range pl.Tracks {
			t := &pl.Tracks[i]
			for _, ar := range t.Artists {
				shelfAdd(artists, shelfID(ar.ID, "artist"), ar.Name, t.Album.Name)
			}
		}
		b.artists = makeShelfChoices(artists)
		if _, ok := b.artists.names[b.artist]; !ok {
			b.artist = ""
		}
	}
	if b.albums.names != nil && b.albumScope == b.artist {
		return
	}
	albums := map[string]shelfChoice{}
	for i := range pl.Tracks {
		t := &pl.Tracks[i]
		if shelfHasArtist(t, b.artist) {
			shelfAdd(albums, shelfID(t.Album.ID, "album"), t.Album.Name, firstArtist(t))
		}
	}
	b.albums = makeShelfChoices(albums)
	b.albumScope = b.artist
	if _, ok := b.albums.names[b.album]; !ok {
		b.album = ""
	}
}
func (b *likedShelfBrowser) chooseArtist(id string) {
	if b.artist != id {
		b.artist = id
		b.album = ""
		b.pageAlbum = 0
		b.queryAlbum = ""
	}
}
func (b *likedShelfBrowser) order(pl *spotify.Playlist, term string, by sortKey, desc bool) []int {
	b.prepare(pl)
	key := struct {
		artist, album, term string
		sort                sortKey
		desc                bool
	}{b.artist, b.album, term, by, desc}
	if b.resultValid && b.last == key {
		return b.rows
	}
	out := filterTracks(pl.Tracks, term)
	if b.artist != "" || b.album != "" {
		keep := func(i int) bool {
			t := &pl.Tracks[i]
			return shelfHasArtist(t, b.artist) && (b.album == "" || shelfID(t.Album.ID, "album") == b.album)
		}
		if out == nil {
			out = make([]int, 0)
			for i := range pl.Tracks {
				if keep(i) {
					out = append(out, i)
				}
			}
		} else {
			out = slices.DeleteFunc(out, func(i int) bool { return !keep(i) })
		}
	}
	if by != sortNone && (out == nil || len(out) > 1) {
		out = sortTracks(pl.Tracks, out, by, desc)
	}
	b.last = key
	b.resultValid = true
	b.rows = out
	return out
}
