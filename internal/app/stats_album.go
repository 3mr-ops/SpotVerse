package app

import (
	"cmp"
	"log"
	"slices"
	"strings"
	"time"
	"vinyl/internal/spotify"
)

const albumSessionKind = "album_session"
const albumTrackingStartKind = "album_tracking_started"
const minimumAlbumListening = 30 * time.Second

type albumListenNote struct {
	Kind    string           `json:"kind"`
	At      time.Time        `json:"at"`
	Album   spotify.Album    `json:"album"`
	Artists []spotify.Artist `json:"artists,omitempty"`
}

type listeningHistory struct {
	plays              []playNote
	albums             []albumListenNote
	albumTrackingStart time.Time
}

func (a *app) ensureAlbumTrackingStart() {
	path := a.playsFile
	v := &a.statsView
	if path == "" || a.settings.DisableStats || v.trackingStartPending {
		return
	}
	v.trackingStartPending = true
	started := time.Now()
	go func() {
		h, err := readListeningHistory(path)
		if err == nil && h.albumTrackingStart.IsZero() {
			// A pre-metadata build may already have genuine sessions.
			for _, note := range h.albums {
				if note.At.Before(started) {
					started = note.At
				}
			}
			err = appendListeningEvent(path, albumListenNote{Kind: albumTrackingStartKind, At: started})
		}
		if err != nil {
			log.Printf("album tracking start: %v", err)
		}
		a.post(func() {
			v.trackingStartPending = false
			if a.route.page == pageStats {
				a.loadStats()
			}
		})
	}()
}

type albumHearing struct {
	album                spotify.Album
	artists              []spotify.Artist
	start, soundingSince time.Time
	heard                time.Duration
	counted              bool
}

func collectionsAlbum(uri string) bool {
	return strings.HasPrefix(uri, "spotify:album:") && len(uri) > len("spotify:album:")
}

// One session is logged once, after 30 seconds actually sounding. Pauses
// never count, and a playlist never identifies a session by its track tags.
func (h *albumHearing) observe(now time.Time, album spotify.Album, artists []spotify.Artist, sounding bool) (albumListenNote, bool) {
	if !h.soundingSince.IsZero() {
		h.heard += max(0, now.Sub(h.soundingSince))
		h.soundingSince = time.Time{}
	}
	n, ok := albumListenNote{}, false
	if h.album.ID != "" && !h.counted && h.heard >= minimumAlbumListening && !h.start.IsZero() {
		h.counted = true
		n, ok = albumListenNote{Kind: albumSessionKind, At: h.start, Album: h.album, Artists: h.artists}, true
	}
	if h.album.ID != album.ID {
		*h = albumHearing{album: album, artists: artists}
	} else if h.album.ID != "" {
		h.album.Name = cmp.Or(album.Name, h.album.Name)
		h.album.PicURL = cmp.Or(album.PicURL, h.album.PicURL)
		if len(artists) > 0 {
			h.artists = artists
		}
	}
	if h.album.ID != "" && sounding && !h.counted {
		if h.start.IsZero() {
			h.start = now
		}
		h.soundingSince = now
	}
	return n, ok
}

func (a *app) resetAlbumTracking() {
	if a.albumListenTimer != nil {
		a.albumListenTimer.Stop()
		a.albumListenTimer = nil
	}
	a.albumHeard = albumHearing{}
}

func (a *app) albumForStats() (album spotify.Album, artists []spotify.Artist) {
	uri := a.activeCollectionURI()
	if !collectionsAlbum(uri) {
		return album, nil
	}
	album.ID = uri
	if pl := a.playlists[uri]; pl != nil {
		album.Name, album.PicURL = pl.Name, pl.Cover()
		artists = pl.Artists
	}
	if tr := a.pl.Current(); tr != nil && tr.Album.ID == uri {
		album.Name = cmp.Or(album.Name, tr.Album.Name)
		album.PicURL = cmp.Or(album.PicURL, tr.Album.PicURL)
		if len(artists) == 0 {
			artists = tr.Artists
		}
	}
	return album, artists
}

func (a *app) heardAlbumNow(now time.Time, sounding bool) {
	if a.albumContextUpdating || a.playsFile == "" || a.settings.DisableStats {
		return
	}
	album, artists := a.albumForStats()
	if a.isRemote() {
		album = spotify.Album{}
		artists = nil
	}
	if note, ok := a.albumHeard.observe(now, album, artists, sounding); ok {
		a.storeAlbumListen(note, false)
	}
	if a.albumListenTimer != nil {
		a.albumListenTimer.Stop()
		a.albumListenTimer = nil
	}
	if !a.albumHeard.soundingSince.IsZero() && a.win != nil {
		remaining := max(time.Millisecond, minimumAlbumListening-a.albumHeard.heard)
		var timer *time.Timer
		timer = time.AfterFunc(remaining, func() {
			a.post(func() {
				if a.albumListenTimer != timer {
					return
				}
				a.albumListenTimer = nil
				a.heardAlbumNow(time.Now(), a.pl.Playing() && a.pl.Ready() && !a.isRemote())
			})
		})
		a.albumListenTimer = timer
	}
}

func (a *app) storeAlbumListen(note albumListenNote, synchronous bool) {
	path := a.playsFile
	store := func() {
		if err := appendListeningEvent(path, note); err != nil {
			log.Printf("album session: %v", err)
			return
		}
		if !synchronous {
			a.post(func() {
				if a.route.page == pageStats {
					a.loadStats()
				}
			})
		}
	}
	if synchronous {
		store()
	} else {
		go store()
	}
}

func (a *app) finishAlbumListen() { a.endAlbumListen(true) }
func (a *app) endAlbumListen(synchronous bool) {
	if a.albumListenTimer != nil {
		a.albumListenTimer.Stop()
		a.albumListenTimer = nil
	}
	if a.playsFile == "" || a.settings.DisableStats {
		return
	}
	if note, ok := a.albumHeard.observe(time.Now(), spotify.Album{}, nil, false); ok {
		a.storeAlbumListen(note, synchronous)
	}
}

type albumStatsRow struct {
	list     spotify.Playlist
	sessions int
	last     time.Time
}

func rankAlbumSessions(notes []albumListenNote, selection statsDateRange, recent bool) (int, []albumStatsRow) {
	count := 0
	of := map[string]albumStatsRow{}
	for _, note := range notes {
		if !selection.contains(note.At) || !collectionsAlbum(note.Album.ID) {
			continue
		}
		r := of[note.Album.ID]
		r.sessions++
		count++
		if note.At.After(r.last) || r.list.ID == "" {
			r.last = note.At
			r.list = spotify.Playlist{ID: note.Album.ID, Name: cmp.Or(note.Album.Name, r.list.Name, note.Album.ID), CoverURL: cmp.Or(note.Album.PicURL, r.list.CoverURL), Artists: note.Artists}
		}
		of[note.Album.ID] = r
	}
	list := make([]albumStatsRow, 0, len(of))
	for _, r := range of {
		list = append(list, r)
	}
	slices.SortFunc(list, func(x, y albumStatsRow) int {
		if recent {
			return cmp.Or(y.last.Compare(x.last), cmp.Compare(x.list.ID, y.list.ID))
		}
		return cmp.Or(cmp.Compare(y.sessions, x.sessions), y.last.Compare(x.last), cmp.Compare(x.list.ID, y.list.ID))
	})
	return count, list
}
