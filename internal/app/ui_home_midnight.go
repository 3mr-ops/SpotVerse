package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Midnight treats Home like a compact desk: the library and playback
// history are on the same row where both panes fit, not two stacked feeds.
func (a *app) midnightDesk(c *ui.Context) {
	items := a.gridItems()
	recent := homeRecentSongs(a.played)
	if len(items) == 0 && len(recent) == 0 {
		return
	}
	p := a.pal
	width, _ := c.Size()
	available := max(1, width-a.sidebarSize()-2*pagePad)
	wide := available >= 840 && len(items) != 0 && len(recent) != 0
	ui.Column(c).FillWidth().Gap(11).Margin(0, 0, 8, 0).Children(func() {
		ui.Row(c.Key("desk-heading")).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, l10n.T("Listening desk")).FontSize(30).FontWeight(760).TextColor(p.text).MaxLines(2)
			ui.Box(c).Grow(1).Height(1).Background(p.hairline)
		})
		var board ui.Element
		paneWidth := available
		if wide {
			board = ui.Row(c.Key("desk-panes-wide")).FillWidth().Gap(12).AlignItems(ui.Start)
			paneWidth = (available - 12) / 2
		} else {
			board = ui.Column(c.Key("desk-panes")).FillWidth().Gap(10)
		}
		board.Children(func() {
			panel := func(key string, content func()) {
				col := ui.Column(c.Key(key)).MinWidth(0).Padding(12).Gap(8).
					Radius(10).Background(p.bg.Mix(p.sidebar, .65)).Border(1, p.hairline)
				if wide {
					col.Grow(1).Basis(0)
				} else {
					col.FillWidth()
				}
				col.Children(content)
			}
			if len(items) != 0 {
				panel("desk-library", func() {
					ui.Text(c, l10n.T("Your shortcuts")).TextColor(p.accent.Mix(p.text, .22)).FontWeight(700).FontSize(14)
					cols := 1
					if paneWidth >= 350 {
						cols = 2
					}
					if !wide && paneWidth >= 760 {
						cols = 4
					}
					a.shortcutGridItems(c.Key("desk-shortcuts"), items, cols)
				})
			}
			if len(recent) != 0 {
				panel("desk-history", func() { a.midnightRecentSongs(c.Key("desk-recent"), recent) })
			}
		})
	})
}

func (a *app) midnightRecentSongs(c *ui.Context, tracks []spotify.Track) {
	const rowHeight, coverSize = 56, 40
	p := a.pal
	ui.Column(c).FillWidth().Gap(3).Children(func() {
		ui.Text(c, l10n.T("Recently played")).FontSize(16).FontWeight(700).TextColor(p.text).Margin(0, 0, 5, 0).
			Role(ui.RoleHeading).Level(2)
		for i := range tracks {
			tr := &tracks[i]
			ui.Row(c.Key(i)).Height(rowHeight).MinWidth(0).PaddingX(5).Gap(5).AlignItems(ui.Center).Children(func() {
				song := ui.ButtonBase(c.Key("song")).Grow(1).MinWidth(0).Height(rowHeight).
					PaddingX(5).Gap(10).Radius(7).AlignItems(ui.Center).FocusRing(true).Label(tr.Name).Tooltip(tr.Name)
				if song.Hovered() {
					song.Background(p.hover)
				}
				if song.Pressed() {
					song.Background(p.press)
				}
				song.Children(func() {
					ui.Box(c).Size(coverSize, coverSize).Shrink(0).Children(func() {
						a.cover(c, tr.Album.PicURL, 80, coverSize, 6)
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
						metadataText(c, tr.Name).FontSize(15).FontWeight(650).TextColor(p.text).SingleLine()
						metadataText(c, tr.ArtistNames()).FontSize(12).TextColor(p.muted).SingleLine()
					})
				})
				if song.Clicked() && tr.Playable() {
					a.playQueue(tracks, i)
				}
				if album := a.midnightKnownAlbum(tr); album.ID != "" {
					label := l10n.T("Album")
					if album.Name != "" {
						label = l10n.T("Go to album: ") + album.Name
					}
					if iconButton(c.Key("album"), iconDiscMode, 18, p.muted, label).Shrink(0).FocusRing(true).Tooltip(label).Clicked() {
						a.goTo(route{page: pagePlaylist, playlist: album.ID})
					}
				}
			})
		}
	})
}

// The desk shows the albums it already knows, rather than enriching every row
// with stream totals. Album navigation uses the ID, not a match on its title.
func (a *app) midnightKnownAlbum(tr *spotify.Track) spotify.Album {
	if tr.Album.ID != "" {
		return tr.Album
	}
	if page := a.tracks[tr.ID]; page != nil && page.Track.Album.ID != "" {
		return page.Track.Album
	}
	return a.streamDetails[tr.ID].Album
}
