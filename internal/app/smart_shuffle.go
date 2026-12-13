package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) smartShuffle() {
	tr := a.pl.Current()
	if tr == nil || tr.Episode || a.isRemote() || a.smartShuffling {
		return
	}
	a.smartShuffling = true
	id, uri := tr.ID, tr.URI()
	go func() {
		tracks, err := spotify.RelatedTracks(uri)
		a.post(func() {
			a.smartShuffling = false
			current := a.pl.Current()
			if current == nil || current.ID != id || a.isRemote() {
				return
			}
			if err != nil || !a.pl.SmartShuffle(tracks) {
				a.lyricsToast = l10n.T("No recommendations to add")
			}
		})
	}()
}

func (a *app) shuffleMenu(m *ui.Menu) {
	tr := a.pl.Current()
	if m.Item(l10n.T("Smart Shuffle")).Disabled(a.smartShuffling || a.isRemote() || tr == nil || tr.Episode).Chosen() {
		a.smartShuffle()
	}
}
