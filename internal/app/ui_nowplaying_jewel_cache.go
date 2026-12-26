package app

import (
	"github.com/egoist/mygo/ui"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type jewelQueueKey struct {
	first                 *spotify.Track
	orderFirst            *int
	count, orderCount, at int
	version               uint64
}

func jewelFirst[T any](s []T) *T {
	if len(s) == 0 {
		return nil
	}
	return &s[0]
}
func jewelQueueKeyFor(q []spotify.Track, order []int, at int, version uint64) jewelQueueKey {
	return jewelQueueKey{jewelFirst(q), jewelFirst(order), len(q), len(order), at, version}
}

type jewelDurationCache struct {
	key          jewelQueueKey
	ready, valid bool
	duration     time.Duration
}

func (s *jewelDurationCache) get(q []spotify.Track, order []int, at int, version uint64) (time.Duration, bool) {
	key := jewelQueueKeyFor(q, order, at, version)
	if s.ready && key == s.key {
		return s.duration, s.valid
	}
	s.key, s.ready, s.duration, s.valid = key, true, 0, at >= 0 && at < len(order)
	for i := at + 1; s.valid && i < len(order); i++ {
		k := order[i]
		if k < 0 || k >= len(q) || q[k].Length() <= 0 {
			s.valid = false
			break
		}
		s.duration += q[k].Length()
	}
	return s.duration, s.valid
}

type jewelBookKey struct {
	queue                                                                       jewelQueueKey
	track                                                                       *spotify.Track
	detail, meta                                                                *spotify.Playlist
	first                                                                       *spotify.Track
	length                                                                      int
	context, language, albumID, albumName, title, metadataName, metadataCreator string
	albumOnly, remote, queueOnly                                                bool
}
type jewelBookCache struct {
	key   jewelBookKey
	ready bool
	book  jewelBooklet
}

func (a *app) jewelCachedBook(el ui.Element, tr *spotify.Track, albumOnly bool, scope string, queueOnly bool) jewelBooklet {
	state := ui.Local(el, "jewel-book-cache", func() jewelBookCache { return jewelBookCache{} })
	uri := scope
	if queueOnly {
		uri = ""
	} else if albumOnly || (!jewelPlaylistContext(uri) && !(uri == "" && a.carouselProviderControlled())) {
		uri = tr.Album.ID
	}
	detail := a.playlists[uri]
	var first *spotify.Track
	var count int
	if detail != nil {
		first, count = jewelFirst(detail.Tracks), len(detail.Tracks)
	}
	var meta *spotify.Playlist
	var name, creator string
	if !albumOnly && jewelPlaylistContext(uri) {
		meta = a.jewelPlaylistMetadata(uri)
		if meta != nil {
			name, creator = meta.DisplayName(), meta.Creator.Nickname
		}
	}
	q := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	key := jewelBookKey{queue: jewelQueueKeyFor(q, order, at, a.pl.QueueOrderVersion()), track: tr, detail: detail, meta: meta,
		first: first, length: count, context: uri, language: l10n.Language(), albumID: tr.Album.ID, albumName: tr.Album.Name, title: tr.Name,
		metadataName: name, metadataCreator: creator, albumOnly: albumOnly, remote: a.isRemote(), queueOnly: queueOnly}
	if state.ready && state.key == key {
		return state.book
	}
	// Queue versions cover in-place shuffle and moves; pointer/length
	// cover replacement and append. Playlist edits replace Tracks slices.
	state.key, state.ready, state.book = key, true, a.jewelBookForView(tr, albumOnly, scope, queueOnly)
	return state.book
}
