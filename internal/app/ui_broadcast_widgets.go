package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type broadcastWidget uint8

const (
	broadcastWidgetFolders broadcastWidget = iota
	broadcastWidgetQueue
	broadcastWidgetRecent
	broadcastWidgetLiked
	broadcastWidgetClock
	broadcastWidgetWeather
	broadcastWidgetQuickLook
)

type broadcastWidgetSpec struct {
	title, empty, open string
	icon               *ui.SVG
}

func (w broadcastWidget) spec() broadcastWidgetSpec {
	switch w {
	case broadcastWidgetQueue:
		return broadcastWidgetSpec{"Up next", "Nothing queued yet", "Open queue", iconQueue}
	case broadcastWidgetRecent:
		return broadcastWidgetSpec{"Recently played", "No recent tracks yet", "Open listening history", iconRecent}
	case broadcastWidgetQuickLook:
		return broadcastWidgetSpec{title: "Quick Look", icon: broadcastClockIcon}
	case broadcastWidgetClock:
		return broadcastWidgetSpec{title: "Clock", icon: broadcastClockIcon}
	case broadcastWidgetWeather:
		return broadcastWidgetSpec{title: "Weather", icon: broadcastWeatherIcon}
	case broadcastWidgetLiked:
		return broadcastWidgetSpec{"Liked Songs", "Open Liked Songs to see your saved tracks", "Open Liked Songs", iconHeart}
	default:
		return broadcastWidgetSpec{title: "Playlist folders", icon: folderIcon}
	}
}

func (a *app) broadcastWidgetOptions(c *ui.Context, draft *homeLayoutPanel) {
	if !a.broadcastHomeActive() {
		return
	}
	p := a.pal
	ui.Row(c).FillWidth().AlignItems(ui.Center).Wrap().Gap(6).Children(func() {
		ui.Text(c.Key("title"), l10n.T("Choose a widget")).FontSize(13).FontWeight(700).TextColor(p.text).Margin(0, 4)
		for w := broadcastWidgetFolders; w <= broadcastWidgetQuickLook; w++ {
			if (w == broadcastWidgetWeather || w == broadcastWidgetQuickLook) && !previewUtilitiesEnabled() {
				continue
			}
			spec := w.spec()
			picked := draft.draft.broadcast().Widget == w
			title := l10n.T(spec.title)
			b := a.carbonHomeTool(c.Key(w), title, picked).Role(ui.RoleToggleButton).Checked(picked).Disabled(draft.loadFailed)
			if picked {
				b.Border(1, p.accent)
			}
			b.Children(func() {
				identityIconAt(c.Key("widget-mark"), spec.icon, 14).TextColor(p.accent).Shrink(0).AccessHidden(true)
				metadataText(c.Key("widget-option"), title).FontSize(13).SingleLine().TextColor(p.text).AccessHidden(true)
			})
			if b.Clicked() && !picked {
				next := draft.draft.broadcast()
				next.Widget = w
				draft.draft.Broadcast, draft.snap = &next, true
				a.redraw()
			}
		}
	})
}

func (a *app) broadcastWidgetRows(w broadcastWidget) []spotify.Track {
	switch w {
	case broadcastWidgetQueue:
		order, at := a.pl.PlayOrder()
		return consoleUpcoming(a.pl.Queue(), order, at)
	case broadcastWidgetRecent:
		return a.played[:min(len(a.played), 3)]
	case broadcastWidgetLiked:
		if a.profile != nil {
			if list := a.playlists[spotify.LikedURI]; list != nil {
				return list.Tracks[:min(len(list.Tracks), 3)]
			}
		}
	}
	return nil
}

func (a *app) broadcastTrackWidget(c *ui.Context, w broadcastWidget, width, height float32) {
	p := a.pal
	spec := w.spec()
	rows := a.broadcastWidgetRows(w)
	frame := ui.Column(c).Width(width).MinWidth(0).Shrink(1).Height(height).Clip().Padding(12).Gap(8)
	a.broadcastPanel(c, frame, p.sidebar, 15).Children(func() {
		ui.Row(c.Key("head")).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
			identityIconAt(c.Key("mark"), spec.icon, 17).TextColor(p.accent).Shrink(0).AccessHidden(true)
			metadataText(c.Key("title"), l10n.T(spec.title)).Role(ui.RoleHeading).Level(3).TextColor(p.text).FontSize(14).FontWeight(700).SingleLine().MinWidth(0)
		})
		ui.Column(c.Key("body")).FillWidth().Grow(1).MinHeight(0).Justify(ui.Center).Gap(4).Children(func() {
			if len(rows) == 0 {
				metadataText(c.Key("empty"), l10n.T(spec.empty)).FontSize(13).TextColor(p.muted).MaxLines(2)
			}
			for i, tr := range rows {
				ui.Row(c.Key(i)).FillWidth().MinHeight(35).AlignItems(ui.Center).Gap(8).Padding(3, 6).Radius(7).Background(p.identity.raised).Children(func() {
					identityIconAt(c.Key("track"), iconNote, 13).TextColor(p.muted).Shrink(0).AccessHidden(true)
					ui.Column(c.Key("lines")).Grow(1).MinWidth(0).Children(func() {
						metadataText(c.Key("name"), tr.Name).SingleLine().MinWidth(0).FontSize(13).FontWeight(650).TextColor(p.text)
						if artist := tr.ArtistNames(); artist != "" {
							metadataText(c.Key("artist"), artist).SingleLine().MinWidth(0).FontSize(11).TextColor(p.muted)
						}
					})
				})
			}
		})
		b := motionButton(c.Key("open"), l10n.T(spec.open)).FocusRing(true).Disabled(w == broadcastWidgetQueue && a.pl.Current() == nil)
		if b.Clicked() && !a.homeLayout.preview {
			switch w {
			case broadcastWidgetQueue:
				a.nowPlaying, a.npPane = true, paneQueue
			case broadcastWidgetRecent:
				a.goTo(route{page: pageRecent})
			case broadcastWidgetLiked:
				a.goTo(route{page: pagePlaylist, playlist: spotify.LikedURI})
			}
		}
	})
}
