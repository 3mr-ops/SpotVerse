package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

var smartRelatedTracks = spotify.RelatedTracks

func smartShuffleTracks(uri string, queue []spotify.Track) ([]spotify.Track, error) {
	known := make(map[string]bool, len(queue))
	for _, track := range queue {
		known[track.ID] = true
	}
	tracks, err := smartRelatedTracks(uri)
	if err == nil {
		for _, track := range tracks {
			if track.ID != "" && !known[track.ID] && !track.Episode && track.Playable() {
				return tracks, nil
			}
		}
	}
	return radioTracks(uri)
}

func (a *app) smartShuffle() {
	tr := a.pl.Current()
	if tr == nil || tr.Episode || a.isRemote() || a.smartShuffling {
		return
	}
	a.smartShuffling = true
	id, uri := tr.ID, tr.URI()
	queue := append([]spotify.Track(nil), a.pl.Queue()...)
	a.redraw()
	go func() {
		tracks, err := smartShuffleTracks(uri, queue)
		a.post(func() {
			a.smartShuffling = false
			current := a.pl.Current()
			if current == nil || current.ID != id || a.isRemote() {
				return
			}
			if err != nil || !a.pl.SmartShuffle(tracks) {
				a.toast = l10n.T("No recommendations to add")
				return
			}
			a.toast = l10n.T("Smart Shuffle added recommendations")
		})
	}()
}

func (a *app) shuffleMenu(m *ui.Menu) {
	tr := a.pl.Current()
	item := m.Item(l10n.T("Smart Shuffle")).Disabled(a.smartShuffling || a.isRemote() || tr == nil || tr.Episode)
	item.Icon(a.menuIcon(iconSmartShuffle))
	if item.Chosen() {
		a.smartShuffle()
	}
}

func (a *app) smartShuffleButton(c *ui.Context, ink, accent ui.Color, side float32) {
	tr := a.pl.Current()
	if tr == nil || tr.Episode {
		return
	}
	label := l10n.T("Smart Shuffle")
	active := a.pl.SmartShuffleActive()
	if active {
		ink = accent
	}
	button := ui.ButtonBase(c).Size(side, side).Shrink(0).Center().Radius(6).TextColor(ink).
		FocusRing(true).Label(label).Tooltip(label).Selected(active).Disabled(a.smartShuffling || a.isRemote())
	if button.Hovered() || button.FocusVisible() {
		button.Background(a.pal.hover)
	}
	button.Children(func() { identityIconAt(c.Key("spark"), iconSmartShuffle, 16).PassThrough().AccessHidden(true) })
	if button.Clicked() {
		a.smartShuffle()
	}
}
