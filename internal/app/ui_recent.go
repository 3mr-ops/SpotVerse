package app

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Recently played: the songs Vinyl played, which it keeps itself, as
// Spotify hears nothing of them, and what the listener played in Spotify's
// own apps.

// maxPlayed is how many songs Vinyl keeps of those it played.
const maxPlayed = 100

// recentlyPlayed loads what the listener played in Spotify's apps; tests
// replace it.
var recentlyPlayed = spotify.RecentlyPlayed

// maxPlayedFrom is how many lists, artists and podcasts Vinyl keeps of
// those it played from.
const maxPlayedFrom = 20

// played.json keeps the songs Vinyl played, played-from.json what it
// played them from.
func playedPath(name string) (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// loadPlayed reads the songs Vinyl played, and what it played them from,
// as last kept.
func loadPlayed() (played []spotify.Track, from []spotify.HomeItem) {
	for name, v := range map[string]any{"played.json": &played, "played-from.json": &from} {
		if path, err := playedPath(name); err == nil {
			if b, err := os.ReadFile(path); err == nil {
				json.Unmarshal(b, v)
			}
		}
	}
	return played, from
}

// keepPlayed writes v down as name, unless in the scenes and tests, which
// keep the listener's as it was.
func (a *app) keepPlayed(name string, v any) {
	if a.settings.path == "" {
		return
	}
	b, _ := json.Marshal(v)
	go func() {
		path, err := playedPath(name)
		if err == nil {
			err = os.WriteFile(path, b, 0o600)
		}
		if err != nil {
			log.Printf("%s: %v", name, err)
		}
	}()
}

// notePlayed puts the song playing first among those played, once it
// plays, and what the queue was played from first among those: as the
// player says something changed.
func (a *app) notePlayed() {
	tr := a.pl.Current()
	if tr == nil || !a.pl.Playing() || !a.pl.Ready() {
		return
	}
	a.notePlayedFrom()
	a.confirmHomeResume()
	// Again if Connect named its artist since.
	if len(a.played) > 0 && a.played[0].ID == tr.ID && a.played[0].ArtistNames() == tr.ArtistNames() {
		return
	}
	t := *tr
	t.UID = "" // its place in a playlist, not here
	played := slices.DeleteFunc(slices.Clone(a.played), func(p spotify.Track) bool { return p.ID == t.ID })
	a.played = append([]spotify.Track{t}, played[:min(len(played), maxPlayed-1)]...)
	a.keepPlayed("played.json", a.played)
}

// queued is the collection requested from Spotify Connect, pending an
// observed matching playback context. Track IDs alone are never evidence.
type queued struct {
	from            spotify.HomeItem
	freshAlbum      bool
	previousMachine string
}

func collectionURI(uri string) string {
	switch {
	case uri == spotify.LikedURI, strings.HasPrefix(uri, "spotify:playlist:"), strings.HasPrefix(uri, "spotify:album:"):
		return uri
	}
	return ""
}

// observedCollectionURI takes explicit metadata from the active Connect
// queue, which can be sliced at the current song or shuffled. Titles,
// first-song matches, and the track's album are not collection context.
func (a *app) observedCollectionURI() string {
	state := a.connect
	if state == nil || state.lost || a.pl.Current() == nil {
		return ""
	}
	if state.user != "" && (a.profile == nil || state.user != a.profile.UserID) {
		return ""
	}
	if state.ref != nil && !a.pl.IsRemote() {
		if state.localCollectionHeld && !state.sourceChanging {
			return state.localCollection
		}
		if uri := collectionURI(state.machine.Attributes.ContextURI); uri != "" {
			return uri
		}
		return state.localCollection
	}
	state.mu.RLock()
	contextURI, trackURI, device := state.clusterCollectionURI(), state.cluster.Player.Track.URI, state.cluster.Active
	requestedURI := state.cluster.Player.Track.Metadata["requested_uri"]
	state.mu.RUnlock()
	cur := a.pl.Current()
	// Explicit region relinks can briefly differ between the current
	// player entry and the active context snapshot. Recognize only the
	// provider's exact URI/alias relationship, not matching names.
	matches := trackURI == cur.URI()
	if !matches && !cur.Episode {
		matches = cur.LinkedFrom != "" && trackURI == "spotify:track:"+cur.LinkedFrom ||
			strings.HasPrefix(trackURI, "spotify:track:") && requestedURI == cur.URI()
	}
	if device == "" || !matches {
		return ""
	}
	return collectionURI(contextURI)
}

// activeCollectionURI is the actual collection origin, not whichever
// other collection happens to contain the playing track.
func (a *app) activeCollectionURI() string {
	if a.isRemote() || (a.connect != nil && a.connect.ref != nil && !a.connect.lost) {
		return a.observedCollectionURI()
	}
	return a.playingFrom
}

// playFrom plays tracks as a collection and retains the exact source
// across both local playback and commands routed through Connect.
func (a *app) playFrom(from spotify.HomeItem, tracks []spotify.Track, start int) {
	a.playCollectionFrom(from, tracks, start, false)
}

func (a *app) playCollection(from spotify.HomeItem, tracks []spotify.Track, start int) {
	a.playCollectionFrom(from, tracks, start, true)
}

func (a *app) playCollectionFrom(from spotify.HomeItem, tracks []spotify.Track, start int, explicitStart bool) {
	if len(tracks) == 0 || !a.canPlay() {
		return
	}
	a.playingFrom, a.queuedFrom = "", nil
	id := from.ID()
	freshAlbum := explicitStart && collectionsAlbum(id)
	machineID := ""
	if a.connect != nil {
		machineID = a.connect.machine.ID
	}
	a.albumContextUpdating = true
	local := a.pl.PlayQueueInContext(tracks, start, collectionURI(id))
	a.albumContextUpdating = false
	if local && freshAlbum {
		a.endAlbumListen(false)
	}
	if id == "" {
		return
	}
	if local {
		a.rememberCollection(from)
	} else if collectionURI(id) != "" {
		a.queuedFrom = &queued{from: from, freshAlbum: freshAlbum, previousMachine: machineID}
		a.notePlayedFrom()
	}
	a.confirmHomeResume()
	a.heardAlbumNow(time.Now(), a.pl.Playing() && a.pl.Ready() && !a.isRemote())
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *app) notePlayedFrom() {
	if !a.pl.Playing() || !a.pl.Ready() {
		return
	}
	if !a.pl.IsRemote() && (a.connect == nil || a.connect.ref == nil || a.connect.lost) {
		return
	}
	id := a.observedCollectionURI()
	if q := a.queuedFrom; q != nil && id == q.from.ID() {
		if q.freshAlbum && q.previousMachine != "" && a.connect != nil && a.connect.machine.ID == q.previousMachine {
			return
		}
		a.queuedFrom = nil
		if q.freshAlbum {
			a.endAlbumListen(false)
		}
		a.rememberCollection(q.from)
		return
	}
	if strings.HasPrefix(id, "spotify:playlist:") || id == spotify.LikedURI {
		a.noteObservedPlaylist(id)
	}
}

// Connect's current playlist may have started on another device or before
// Vynero opened. Resolve the playlist by its explicit context URI, never
// by matching tracks, even if a different playlist was just requested.
func (a *app) noteObservedPlaylist(id string) {
	if len(a.playedFrom) > 0 && a.playedFrom[0].ID() == id {
		return
	}
	if pl := a.playlists[id]; pl != nil && pl.ID == id {
		a.addPlayedFrom(spotify.HomeItem{List: pl})
		return
	}
	for _, items := range [][]spotify.HomeItem{a.playedFrom, a.homeShortcuts} {
		for _, it := range items {
			if it.List != nil && it.ID() == id {
				a.addPlayedFrom(it)
				return
			}
		}
	}
	for _, lists := range [][]spotify.Playlist{a.mine, a.saved, a.recentLists} {
		for i := range lists {
			if lists[i].ID == id {
				a.addPlayedFrom(spotify.HomeItem{List: &lists[i]})
				return
			}
		}
	}
	for _, section := range a.homeSections {
		for _, item := range section.Items {
			if item.List != nil && item.ID() == id {
				a.addPlayedFrom(item)
				return
			}
		}
	}
	// The catalog fetch is deduplicated by loadPlaylist. Don't retry a
	// failed lookup on every playback update. Opening the page can retry.
	if a.win != nil && a.plErr[id] == "" {
		a.loadPlaylist(id, false)
	}
}

func (a *app) rememberCollection(from spotify.HomeItem) {
	a.playingFrom = from.ID()
	a.addPlayedFrom(from)
}

func (a *app) addPlayedFrom(from spotify.HomeItem) {
	id := from.ID()
	if len(a.playedFrom) > 0 && a.playedFrom[0].ID() == id {
		return
	}
	if from.List != nil {
		pl := *from.List
		pl.Tracks, pl.Preview = nil, nil
		from.List = &pl
	}
	rest := slices.DeleteFunc(slices.Clone(a.playedFrom), func(it spotify.HomeItem) bool { return it.ID() == id })
	a.playedFrom = append([]spotify.HomeItem{from}, rest[:min(len(rest), maxPlayedFrom-1)]...)
	a.keepPlayed("played-from.json", a.playedFrom)
}

// routeItem is what the page shows the songs of, to play them from: a
// list or an artist, or nothing.
func (a *app) routeItem() spotify.HomeItem {
	switch a.route.page {
	case pagePlaylist:
		if pl := a.playlists[a.route.playlist]; pl != nil {
			return spotify.HomeItem{List: pl}
		}
	case pageArtist:
		if pg := a.artists[a.route.artist]; pg != nil {
			return spotify.HomeItem{Artist: &pg.ArtistCard}
		}
	}
	return spotify.HomeItem{}
}

// loadRecent loads what the listener played in Spotify's apps.
func (a *app) loadRecent() {
	if a.profile == nil || a.recentLoading {
		return
	}
	a.recentLoading = true
	user := a.profile.UserID
	go func() {
		lists, artists, err := recentlyPlayed(user)
		a.post(func() {
			a.recentLoading = false
			if err != nil {
				log.Printf("recently played: %v", err)
				return
			}
			a.recentLists, a.recentArtists = lists, artists
		})
	}()
}

// recentPage lists the songs Vinyl played, the latest first, under what
// the listener played in Spotify's apps.
func (a *app) recentPage(c *ui.Context) {
	elsewhere := len(a.recentLists) > 0 || len(a.recentArtists) > 0
	title := func(c *ui.Context, s string) {
		ui.Text(c, s).FontSize(19).FontWeight(700).LetterSpacing(-0.3).Margin(4, 0, 14, 0)
	}
	header := func(c *ui.Context) {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1).Children(func() { a.heading(c, l10n.T("Recently played"), "") })
			p := a.pal
			if pillButton(c.Key("stats"), nil, l10n.T("Listening stats"), p.hover.Over(p.bg), p.text).Margin(0, 0, 18, 0).Clicked() {
				a.goTo(route{page: pageStats})
			}
		})
		if !elsewhere {
			return
		}
		ui.Column(c).PaddingX(12).Margin(0, 0, 8, 0).Children(func() {
			title(c, l10n.T("Other Spotify apps"))
			if lists := a.recentLists; len(lists) > 0 {
				cols := a.columns(c, 150)
				ui.Grid(c).Columns(cols).GapX(20).GapY(28).Children(func() {
					for i := range lists[:min(len(lists), cols)] {
						a.playlistCard(c.Key(lists[i].ID), &lists[i])
					}
				})
			}
			if len(a.recentArtists) > 0 {
				ui.Box(c).Height(24)
				a.artistRow(c, a.recentArtists)
			}
			ui.Box(c).Height(16)
			title(c, fmt.Sprintf(l10n.T("In %s"), l10n.T("Vynero")))
		})
	}
	if len(a.played) == 0 {
		top, bottom := a.insets(c)
		ui.Column(c).Grow(1).Padding(top+pageGap, pagePad, bottom, pagePad).Children(func() {
			header(c)
			a.centered(c, fmt.Sprintf(l10n.T("Songs you listen to in %s appear here"), l10n.T("Vynero")), nil)
		})
		return
	}
	a.trackRows(c, a.played, true, header, nil, nil)
}
