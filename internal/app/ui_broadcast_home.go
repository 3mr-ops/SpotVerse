package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) broadcastHomeActive() bool {
	return a.carbonActive() && a.homeFacet == "" && a.settings.CarbonHome == carbonGridHome
}

func (a *app) broadcastHome(c *ui.Context, items []spotify.HomeItem, hero int, rest []int, width float32, resuming bool) {
	p := a.pal
	v := a.homeLayoutState()
	layout := v.saved.broadcast()
	if v.editing {
		layout = v.draft.broadcast()
	}
	if (layout.Widget == broadcastWidgetWeather || layout.Widget == broadcastWidgetQuickLook) && !previewUtilitiesEnabled() {
		layout.Widget = broadcastWidgetFolders
	}
	g := broadcastLayoutFor(width, len(items) != 0, len(rest) != 0, layout)
	editor := broadcastHomeEdit{a: a, v: v, prefs: layout, board: g, width: width,
		hasFeature: len(items) != 0, hasPicks: len(rest) != 0}
	pinned := a.homePinnedFolders()
	picks := min(4, len(rest))

	ui.Column(c).FillWidth().MinWidth(0).Margin(2, 0, 18, 0).Gap(g.gap).Children(func() {
		carbonTitle(c.Key("heading"), l10n.T("Your shortcuts"), min(39, max(24, width*.043)), p.text).
			Role(ui.RoleHeading).Level(2)
		for y, row := range g.rows[:g.count] {
			height := g.height
			if row.count == 1 {
				switch row.slots[0].id {
				case broadcastPicks:
					height = 48 + float32(picks)*48
				case broadcastFolders:
					if layout.Widget == broadcastWidgetFolders {
						height = 112 + float32(min(2, len(pinned)))*38
					} else {
						height = 232
						if layout.Widget == broadcastWidgetWeather {
							height = 300
						}
					}
				}
			}
			if layout.Widget == broadcastWidgetWeather || layout.Widget == broadcastWidgetQuickLook {
				for _, cell := range row.modules() {
					if cell.id == broadcastFolders {
						height = max(height, 300)
						if layout.Widget == broadcastWidgetQuickLook && cell.width < broadcastQuickLookWide {
							height = max(height, 365)
							if !layout.City.valid() || v.weather.query != "" {
								height = max(height, 420)
							}
						}
					}
				}
			}
			ui.Row(c.Key("broadcast-row").Key(y)).FillWidth().MinWidth(0).AlignItems(ui.Stretch).
				Gap(g.gap).Children(func() {
				for i, slot := range row.modules() {
					key := c.Key(slot.id)
					body := func() {
						switch slot.id {
						case broadcastFeatured:
							a.broadcastFeature(key.Key("feature"), &items[hero], slot.width, height, resuming)
						case broadcastPicks:
							a.broadcastPicks(key.Key("quick-picks"), items, rest[:picks], slot.width, height)
						case broadcastFolders:
							if layout.Widget == broadcastWidgetFolders {
								a.broadcastPinned(key.Key("pins"), pinned, slot.width, height)
							} else {
								if layout.Widget == broadcastWidgetClock || layout.Widget == broadcastWidgetWeather || layout.Widget == broadcastWidgetQuickLook {
									a.broadcastUtilityWidget(key.Key("utility").Key(layout.Widget), layout.Widget, layout, slot.width, height)
								} else {
									a.broadcastTrackWidget(key.Key("track-widget").Key(layout.Widget), layout.Widget, slot.width, height)
								}
							}
						}
					}
					if v.editing {
						editor.module(key, slot, row, i, body)
					} else {
						body()
					}
				}
			})
		}
		if spare := rest[picks:]; len(spare) != 0 {
			draw := func() { a.broadcastShelf(c.Key("more"), items, spare, width) }
			if v.editing {
				a.homeDraftPreview(c.Key("broadcast-more-preview"), draw)
			} else {
				draw()
			}
		}
	})
}
func (a *app) broadcastPanel(c *ui.Context, e ui.Element, bed ui.Color, radius float32) ui.Element {
	line := a.pal.hairline
	if c.Preferences().HighContrast {
		line = a.pal.text
	}
	return e.Background(bed).Radius(radius).Border(1, line)
}

func (a *app) broadcastFeature(c *ui.Context, it *spotify.HomeItem, width, height float32, resume bool) {
	p := a.pal
	frame := ui.Column(c).Width(width).MinWidth(0).Shrink(1).Height(height).Clip()
	a.broadcastPanel(c, frame, p.sidebar, 15).Children(func() {
		// The panel stays readable without drawing text over a light cover.
		// It also avoids a floating caption with a fixed-width gutter.
		cover := ui.Box(c.Key("featured-art")).FillWidth().Grow(1).MinHeight(65).Clip().Background(p.identity.raised).
			PassThrough().AccessHidden(true)
		cover.Children(func() {
			if cover := itemCover(it); cover != "" || it.List != nil && it.List.Liked() {
				a.itemArt(c.Key("art"), it, 480, 0)
				ui.Box(c.Key("fade")).Absolute().Start(0).End(0).Top(0).Bottom(0).PassThrough().
					LinearGradient(ui.LinearGradient{Angle: 180, From: p.bg.Alpha(0), To: p.bg.Alpha(.36)})
			} else {
				// Lightweight graphic when the real collection has no
				// cover; not an empty rectangular slot.
				ui.Box(c.Key("fallback")).Fill().Center().Children(func() {
					identityIconAt(c.Key("mark"), iconRecordMode, 52).TextColor(p.accent).AccessHidden(true)
				})
			}
		})
		caption := l10n.T("Featured collection")
		if resume {
			caption = l10n.T("Jump back in")
		}
		name := itemName(it)
		ui.Column(c.Key("caption")).FillWidth().Padding(10, 14, 13, 14).Gap(5).Children(func() {
			ui.Row(c.Key("eyebrow")).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Box(c.Key("signal")).Size(6, 6).Radius(4).Background(p.accent).Shrink(0).AccessHidden(true)
				ui.Text(c.Key("caption"), caption).FontSize(11).FontWeight(650).TextColor(p.muted).SingleLine()
			})
			carbonTitle(c.Key("name"), name, min(31, max(20, width*.077)), p.text).
				Role(ui.RoleHeading).Level(3).SingleLine().Tooltip(name)
			ui.Row(c.Key("actions")).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
				if a.homeCollectionPlaying(it) {
					ui.Text(c.Key("playing"), l10n.T("Playing")).FontSize(12).Padding(6, 9).TextColor(p.accent)
				} else {
					b := a.carbonHomeTool(c.Key("play"), l10n.T("Play"), true).Background(p.accent).Border(1, p.accent)
					if b.Hovered() {
						b.Background(p.accent.Mix(p.text, .15))
					}
					b.Children(func() {
						identityIconAt(c.Key("play-symbol"), iconPlay, 13).TextColor(p.onAccent).Shrink(0).AccessHidden(true)
						ui.Text(c.Key("play-label"), l10n.T("Play")).FontSize(12).FontWeight(700).SingleLine().TextColor(p.onAccent).AccessHidden(true)
					})
					if b.Clicked() {
						a.playItem(it)
					}
				}
				open := l10n.T("Open")
				if it.List != nil {
					switch {
					case strings.HasPrefix(it.List.ID, "spotify:album:"):
						open = l10n.T("Open album")
					case it.List.Liked() || strings.HasPrefix(it.List.ID, "spotify:playlist:"):
						open = l10n.T("Open playlist")
					}
				}
				clicked := a.carbonChoice(c.Key("open"), open, false, ui.Color{})
				if !a.collectionOpenFromArtwork(c, it.List, cover, 0, clicked, nil, false, false, 80) && clicked {
					a.openItem(it)
				}
			})
		})
	})
}

func (a *app) broadcastPicks(c *ui.Context, items []spotify.HomeItem, chosen []int, width, height float32) {
	p := a.pal
	panel := ui.Column(c).Width(width).MinWidth(0).Shrink(1).Height(height).Padding(13).Gap(5)
	a.broadcastPanel(c, panel, p.sidebar, 15).Children(func() {
		ui.Text(c.Key("picks-title"), l10n.T("Quick picks")).Role(ui.RoleHeading).Level(3).
			FontWeight(700).FontSize(14).TextColor(p.text).MinWidth(0).SingleLine()
		const reserved = 51 // panel padding, title and Arabic line metrics
		rowH := min(100, max(40, (height-reserved-5*float32(len(chosen)))/float32(len(chosen))))
		for ix, i := range chosen {
			a.broadcastItem(c.Key(items[i].ID()), &items[i], rowH, ix+1)
		}
	})
}

func (a *app) broadcastPinned(c *ui.Context, pinned []playlistFolder, width, height float32) {
	p := a.pal
	bright, ink := p.identity.selected, p.identity.onSelected
	fg := ink
	label := l10n.T("Playlist folders")
	account := a.folders.account
	panel := ui.Column(c).Width(width).MinWidth(0).Shrink(1).Height(height).
		Padding(12).Gap(8).AlignItems(ui.Start)
	a.carbonSheet(c, panel, bright, 15).Children(func() {
		ui.Row(c.Key("pin-header")).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
			identityIconAt(c.Key("pin-mark"), folderIcon, 17).Shrink(0).TextColor(fg).AccessHidden(true)
			metadataText(c.Key("title"), label).Role(ui.RoleHeading).Level(3).TextColor(fg).
				FontSize(14).FontWeight(700).SingleLine().MinWidth(0)
		})
		ui.Column(c.Key("shortcut-folders")).FillWidth().Grow(1).MinHeight(0).Justify(ui.Center).Gap(5).Children(func() {
			if len(pinned) == 0 {
				metadataText(c.Key("none"), l10n.T("No pinned folders")).TextColor(fg).FontSize(13).MaxLines(2)
			}
			for _, folder := range pinned[:min(2, len(pinned))] {
				b := ui.ButtonBase(c.Key(folder.ID)).Row().FillWidth().MinWidth(0).MinHeight(36).
					AlignItems(ui.Center).Padding(3, 6).Gap(6).Radius(7).FocusRing(true).
					Label(l10n.T("Pinned folders") + ": " + folder.Name).Tooltip(folder.Name).Background(bright.Mix(ink, .085))
				if b.Hovered() || b.FocusVisible() {
					b.Background(bright.Mix(ink, .19))
				}
				b.Children(func() {
					identityIconAt(c.Key("item"), folderIcon, 15).TextColor(ink).Shrink(0).AccessHidden(true)
					metadataText(c.Key("folder-title"), folder.Name).FontSize(13).FontWeight(650).
						SingleLine().MinWidth(0).Grow(1).TextColor(ink).AccessHidden(true)
					_, arrow := navChevrons(c)
					identityIconAt(c.Key("open"), arrow, 11).TextColor(ink).Shrink(0).AccessHidden(true)
				})
				if b.Clicked() {
					a.folderHomeLink(account, folder.ID)
				}
			}
		})
		a.broadcastFolderButton(c.Key("folders"), len(a.folders.store.Folders) == 0, bright, ink)
	})
}

func (a *app) broadcastFolderButton(c *ui.Context, first bool, bright, ink ui.Color) {
	label := l10n.T("Manage folders")
	if first {
		label = l10n.T("Create folder")
	}
	base := bright.Mix(ink, .085)
	b := ui.ButtonBase(c).Row().AlignItems(ui.Center).Gap(4).MinHeight(32).Padding(2, 8).
		Radius(6).MinWidth(0).FocusRing(true).Background(base).Border(1, ink.Alpha(.32)).Label(label)
	if b.Hovered() {
		b.Background(base.Mix(ink, .12))
	}
	b.Children(func() {
		symbol := folderIcon
		if first {
			symbol = iconPlus
		}
		identityIconAt(c.Key("folder-symbol"), symbol, 13).Shrink(0).TextColor(ink).AccessHidden(true)
		metadataText(c.Key("folder-action"), label).TextColor(ink).FontSize(12).SingleLine().MinWidth(0).AccessHidden(true)
	})
	if b.Clicked() {
		a.selectPlaylistFolder(0)
		a.goTo(route{page: pagePlaylistFolders})
	}
}
func (a *app) broadcastShelf(c *ui.Context, items []spotify.HomeItem, remaining []int, width float32) {
	p := a.pal
	cols := min(4, max(1, int((width+11)/220)))
	rows := (len(remaining) + cols - 1) / cols
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c.Key("more-title"), l10n.T("More for you")).Role(ui.RoleHeading).Level(3).
			FontSize(15).FontWeight(700).TextColor(p.text)
		for y := range rows {
			n := len(remaining)
			count := (n + rows - y - 1) / (rows - y)
			row := remaining[:count]
			ui.Grid(c.Key(y)).FillWidth().Columns(count).Gap(9).Children(func() {
				for _, i := range row {
					a.broadcastItem(c.Key(items[i].ID()), &items[i], 60, 0)
				}
			})
			remaining = remaining[count:]
		}
	})
}

func (a *app) broadcastItem(c *ui.Context, it *spotify.HomeItem, height float32, order int) {
	p := a.pal
	name := itemName(it)
	b := ui.ButtonBase(c).Row().AlignItems(ui.Center).FillWidth().Height(height).MinWidth(0).
		Padding(5, 7).Gap(7).Radius(8).FocusRing(true).Label(name).Tooltip(name).
		Background(p.identity.raised)
	if b.Hovered() || b.FocusVisible() {
		b.Background(p.identity.raised.Mix(p.accent, .10))
	}
	if c.Preferences().HighContrast {
		b.Border(1, p.text)
	}
	clicked, handled := b.Clicked(), false
	b.Children(func() {
		if order > 0 {
			n := fmt.Sprintf("%02d", order)
			carbonDisplay(c, ui.Text(c.Key("index"), n).Width(18).Shrink(0).FontSize(11).
				Direction(ui.LeftToRight).TextColor(p.muted).AccessHidden(true), n, 11)
		}
		art := min(48, height-12)
		cover := ui.Box(c.Key("tile")).Size(art, art).Shrink(0).Radius(5).Clip().Background(p.sidebar).
			Center().AccessHidden(true)
		handled = a.collectionOpenFromArtwork(c, it.List, cover, 5, clicked, nil, false, false, 20)
		cover.Children(func() {
			if cover := itemCover(it); cover != "" || it.List != nil && it.List.Liked() {
				a.itemArt(c.Key("cover"), it, 120, 5)
			} else {
				identityIconAt(c.Key("collection-mark"), iconNote, 16).TextColor(p.muted)
			}
		})
		metadataText(c.Key("title"), name).Grow(1).MinWidth(0).SingleLine().FontSize(13).
			FontWeight(650).TextColor(p.text).AccessHidden(true)
		_, next := navChevrons(c)
		identityIconAt(c.Key("next"), next, 11).Shrink(0).TextColor(p.muted).AccessHidden(true)
	})
	if clicked && !handled {
		a.openItem(it)
	}
}
