package app

import (
	"log"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// trackDetail loads a track's page; tests replace it.
var trackDetail = spotify.TrackDetail

type streamRequest struct{ id, uri string }

func (a *app) trackRowMetadata(tr *spotify.Track) (spotify.Album, string) {
	album := tr.Album
	if tr.ID == "" || tr.Episode {
		return album, ""
	}
	info, requested := a.streamDetails[tr.ID]
	if page := a.tracks[tr.ID]; page != nil {
		if page.Plays > 0 {
			info.Plays = page.Plays
		}
		if page.Track.Album.Name != "" {
			info.Album = page.Track.Album
		}
	}
	if album.Name == "" && info.Album.Name != "" {
		album.Name = info.Album.Name
		if info.Album.ID != "" {
			album.ID = info.Album.ID
		}
	}
	if !requested && (info.Plays <= 0 || album.Name == "") && a.win != nil && len(a.streamRequests) < 48 {
		if a.streamDetails == nil {
			a.streamDetails = make(map[string]spotify.TrackRowInfo)
		}
		a.streamDetails[tr.ID] = spotify.TrackRowInfo{}
		a.streamRequests = append(a.streamRequests, streamRequest{tr.ID, tr.URI()})
		a.fetchStreamDetails()
	}
	return album, formatStreamCount(info.Plays)
}

func (a *app) fetchStreamDetails() {
	for a.streamFetching < 3 && len(a.streamRequests) > 0 {
		request := a.streamRequests[0]
		a.streamRequests = a.streamRequests[1:]
		a.streamFetching++
		go func() {
			details, _ := spotify.TrackRowDetails(request.uri)
			a.post(func() {
				a.streamFetching--
				a.streamDetails[request.id] = details
				a.fetchStreamDetails()
			})
		}()
	}
}

func formatStreamCount(count int64) string {
	if count <= 0 {
		return ""
	}
	digits := strconv.FormatInt(count, 10)
	var grouped strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	return grouped.String()
}

// loadTrack loads the page of track id, unless it has.
func (a *app) loadTrack(id string) {
	if a.tracks == nil {
		a.tracks, a.loadingTr, a.trErr = map[string]*spotify.TrackPage{}, map[string]bool{}, map[string]string{}
	}
	if a.tracks[id] != nil || a.loadingTr[id] {
		return
	}
	a.loadingTr[id] = true
	delete(a.trErr, id)
	go func() {
		pg, err := trackDetail(id)
		a.post(func() {
			delete(a.loadingTr, id)
			if err != nil {
				log.Printf("track %s: %v", id, err)
				a.trErr[id] = l10n.T("Could not load the song. Please try again later.")
				return
			}
			a.tracks[id] = pg
		})
	}()
}

// trackPage shows a track: who made it and when, songs like it, and its
// first artist's popular releases.
func (a *app) trackPage(c *ui.Context) {
	id := a.route.track
	pg := a.tracks[id]
	if pg == nil {
		if !a.loadingTr[id] {
			a.centered(c, a.trErr[id], func() { a.loadTrack(id) })
			return
		}
		s := a.pageShimmer(c)
		a.trackSkeleton(c, s, true, func(c *ui.Context) { a.playlistHeaderSkeleton(c, s) })
		return
	}
	a.trackRows(c, pg.Recommended, true, func(c *ui.Context) { a.trackHeader(c, pg) }, func(c *ui.Context) { a.trackFooter(c, pg) }, nil)
}

func (a *app) trackHeader(c *ui.Context, pg *spotify.TrackPage) {
	p := a.pal
	tr := &pg.Track
	ui.Row(c).Gap(28).AlignItems(ui.End).Padding(0, 0, 26, 0).Children(func() {
		collectionCover := ui.Box(c).Size(212, 212).Radius(14).Shadow(0, 18, 40, -10, p.cardShade)
		collectionCover.Children(func() { a.coverFill(c, tr.Album.PicURL, 600, 14) })
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).Children(func() {
			ui.Text(c, l10n.T("songKind")).FontSize(12).FontWeight(600).TextColor(p.accent)
			ui.Text(c, tr.Name).FontSize(30).FontWeight(800).LetterSpacing(-0.6).MaxLines(2).LineHeight(1.2)
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				a.artistLinks(c.Key("by"), tr.Artists, 13, p.muted, p.text)
				if tr.Album.Name != "" {
					ui.Text(c, " · ").FontSize(13).TextColor(p.muted).Shrink(0)
					clicked := link(c.Key("album"), tr.Album.Name, 13, p.muted, p.text).Clicked()
					if tr.Album.ID != "" && (clicked || a.collectionMotion != nil) {
						pl := &spotify.Playlist{ID: tr.Album.ID, Name: tr.Album.Name, CoverURL: tr.Album.PicURL}
						if !a.collectionOpenFromArtwork(c, pl, collectionCover, 14, clicked, nil, false, false) && clicked {
							a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
						}
					}
				}
				if count := formatStreamCount(pg.Plays); count != "" {
					ui.Text(c, count).Direction(ui.LeftToRight).FontFeatures("tnum").MarginStart(22).
						FontSize(13).TextColor(p.muted).SingleLine().Shrink(0)
				}
				var meta []string
				if pg.Year > 0 {
					meta = append(meta, strconv.Itoa(pg.Year))
				}
				meta = append(meta, clock(tr.Length()))
				ui.Text(c, " · "+strings.Join(meta, " · ")).FontSize(13).TextColor(p.muted).Shrink(0)
			})
			ui.Row(c).Gap(10).Margin(10, 0, 0, 0).AlignItems(ui.Center).Children(func() {
				if pillButton(c.Key("play"), iconPlay, l10n.T("Play"), p.accent, p.onAccent).Clicked() && tr.Playable() {
					// The track, then songs like it.
					a.playQueue(append([]spotify.Track{*tr}, pg.Recommended...), 0)
				}
				label := l10n.T("Radio")
				if a.radioStarting == radioName(tr.URI(), tr.Name) {
					label = l10n.T("Starting…")
				}
				if pillButton(c.Key("radio"), iconRadio, label, p.hover.Over(p.bg), p.text).Clicked() {
					a.startRadio(tr.URI(), tr.Name)
				}
				a.likeButton(c.Key("like"), tr, 20, p.muted).Margin(0, 0, 0, 4)
				a.songMenu(c.Key("more"), tr, 18, p.muted)
			})
		})
	})
	if len(pg.Recommended) > 0 {
		ui.Box(c).PaddingX(12).Children(func() { a.section(c, l10n.T("Recommended")) })
	}
}

// trackFooter follows the songs like a track: who made it, and its first
// artist's popular releases.
func (a *app) trackFooter(c *ui.Context, pg *spotify.TrackPage) {
	ui.Column(c).PaddingX(12).Children(func() {
		if cr := a.credits[pg.Track.ID]; cr != nil && len(cr.Groups) > 0 {
			a.section(c, l10n.T("Credits"))
			a.creditGroups(c.Key("credits"), cr, func(artist string) { a.goTo(route{page: pageArtist, artist: artist}) })
		}
		if len(pg.Popular) > 0 {
			a.section(c, pg.Artist.Name+l10n.T(": popular releases"))
			cols := a.columns(c, 150)
			ui.Grid(c).Columns(cols).GapX(20).GapY(28).Children(func() {
				for i := range pg.Popular[:min(len(pg.Popular), cols)] {
					a.playlistCard(c.Key(pg.Popular[i].ID), &pg.Popular[i])
				}
			})
		}
	})
}
