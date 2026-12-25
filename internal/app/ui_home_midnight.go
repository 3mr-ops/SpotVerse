package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Midnight pairs adjacent Home sections, but the same panes are first-class
// sections when hidden or moved independently.
func (a *app) midnightDeskSections(c *ui.Context, wantShortcuts, wantRecent, recentFirst bool, edit *inlineHomeEdit) {
	var items []spotify.HomeItem
	var recent []spotify.Track
	if wantShortcuts {
		items = a.gridItems()
	}
	if wantRecent {
		recent = homeRecentSongs(a.played)
	}
	if len(items) == 0 && len(recent) == 0 {
		return
	}
	p := a.pal
	width, _ := c.Size()
	available := max(1, width-a.sidebarSize()-2*pagePad)
	paired := len(items) != 0 && len(recent) != 0
	wide := available >= 840 && paired
	rowHeight := float32(defaultHomeShortcutHeight)
	if paired {
		// The same setting drives native suggestion rectangles. Align the
		// actual row bounds, not only the outside panels.
		rowHeight = a.homeShortcutHeight()
	}
	ui.Column(c).FillWidth().Gap(11).Margin(0, 0, 8, 0).Children(func() {
		if paired {
			ui.Row(c.Key("desk-heading")).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, l10n.T("Listening desk")).FontSize(30).FontWeight(760).TextColor(p.text).MaxLines(2)
				ui.Box(c).Grow(1).Height(1).Background(p.hairline)
			})
		}
		var board ui.Element
		paneWidth := available
		if wide {
			board = ui.Row(c.Key("desk-panes-wide")).FillWidth().Gap(12).AlignItems(ui.Start)
			paneWidth = (available - 12) / 2
		} else {
			board = ui.Column(c.Key("desk-panes")).FillWidth().Gap(10)
		}
		board.Children(func() {
			panel := func(key, label, id string, content func()) {
				col := ui.Column(c.Key(key)).MinWidth(0).Padding(12).Gap(8).
					Radius(10).Background(p.bg.Mix(p.sidebar, .65)).Border(1, p.hairline)
				if wide {
					col.Grow(1).Basis(0)
				} else {
					col.FillWidth()
				}
				if edit != nil {
					edit.dropTarget(col, id)
				}
				col.Children(func() {
					if edit != nil {
						edit.controls(c, id, true)
						a.homeDraftPreview(c.Key("desk-content-preview"), content)
						return
					}
					ui.Row(c.Key("desk-panel-title")).Height(22).AlignItems(ui.Center).Children(func() {
						ui.Text(c, l10n.T(label)).TextColor(p.accent.Mix(p.text, .22)).FontWeight(700).FontSize(14).
							SingleLine().MinWidth(0).Role(ui.RoleHeading).Level(2)
					})
					content()
				})
			}
			drawShortcuts := func() {
				if len(items) == 0 {
					return
				}
				panel("desk-library", "Your shortcuts", homeShortcutsID, func() {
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
			drawRecent := func() {
				if len(recent) != 0 {
					panel("desk-history", "Recently played", homeSongsID, func() {
						a.midnightRecentSongs(c.Key("desk-recent"), recent, rowHeight)
					})
				}
			}
			if recentFirst {
				drawRecent()
				drawShortcuts()
			} else {
				drawShortcuts()
				drawRecent()
			}
		})
	})
}

func (a *app) midnightRecentSongs(c *ui.Context, tracks []spotify.Track, rowHeight float32) {
	coverSize := min(rowHeight-10, rowHeight*.72)
	titleSize, artistSize := max(14, min(25, rowHeight*.29)), max(11, min(17, rowHeight*.22))
	p := a.pal
	ui.Column(c).FillWidth().Gap(8).Children(func() {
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
				var collectionCover ui.Element
				song.Children(func() {
					ui.Box(c).Size(coverSize, coverSize).Shrink(0).Children(func() {
						collectionCover = a.cover(c, tr.Album.PicURL, 80, coverSize, 6)
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
						metadataText(c, tr.Name).FontSize(titleSize).FontWeight(650).TextColor(p.text).SingleLine()
						metadataText(c, tr.ArtistNames()).FontSize(artistSize).TextColor(p.muted).SingleLine()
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
					clicked := iconButton(c.Key("album"), iconDiscMode, 18, p.muted, label).Shrink(0).FocusRing(true).Tooltip(label).Clicked()
					handled := false
					if album.ID == tr.Album.ID && collectionCover.Valid() && (clicked || a.collectionMotion != nil) {
						pl := &spotify.Playlist{ID: album.ID, Name: album.Name, CoverURL: tr.Album.PicURL}
						handled = a.collectionOpenFromArtwork(c, pl, collectionCover, 6, clicked, nil, false, false)
					}
					if clicked && !handled {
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
