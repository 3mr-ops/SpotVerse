package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

var (
	smartRelatedTracks      = spotify.RelatedTracks
	smartShuffleMenuIcon, _ = mygo.NewMenuIconSVG(iconSmartShuffle, true)
)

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
	if smartShuffleMenuIcon != nil {
		item.Icon(smartShuffleMenuIcon)
	}
	if item.Chosen() {
		a.smartShuffle()
	}
}
