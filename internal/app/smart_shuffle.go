package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

type smartShuffleLookup func(uri string) ([]spotify.Track, error)

var smartRelatedTracks = spotify.RelatedTracks
var smartShufflePost = (*app).post

func smartShuffleTracks(uri string, queue []spotify.Track) ([]spotify.Track, error) {
	return smartShuffleTracksFrom(uri, queue, smartRelatedTracks, radioTracks)
}

func smartShuffleTracksFrom(uri string, queue []spotify.Track, related, radio smartShuffleLookup) ([]spotify.Track, error) {
	if tracks, err := related(uri); err == nil {
		if tracks = player.SmartShuffleCandidates(queue, tracks); len(tracks) != 0 {
			return tracks, nil
		}
	}
	tracks, err := radio(uri)
	return player.SmartShuffleCandidates(queue, tracks), err
}

func (a *app) smartShuffleAvailable() bool {
	tr := a.pl.Current()
	return tr != nil && tr.ID != "" && !tr.Episode && a.pl.Radio() == "" && !a.isRemote() && !a.spotifyOwnsUpNext()
}

func (a *app) smartShuffle() {
	if !a.smartShuffleAvailable() || a.smartShuffling {
		return
	}
	pl := a.pl
	if pl.StopSmartShuffle() {
		a.redraw()
		return
	}
	a.smartShuffling = true
	tr, owner := pl.Current(), a.connect
	uri, epoch, order := tr.URI(), pl.LocalPlaybackEpoch(), pl.QueueOrderVersion()
	queue := append([]spotify.Track(nil), pl.Queue()...)
	related, radio, post := smartRelatedTracks, radioTracks, smartShufflePost
	a.redraw()
	go func() {
		tracks, err := smartShuffleTracksFrom(uri, queue, related, radio)
		post(a, func() {
			a.smartShuffling = false
			// A paused fetch must not write into a fresh playlist which starts
			// with the same song, a different owner, or a new queue order.
			if a.pl != pl || a.connect != owner || pl.Current() != tr || pl.LocalPlaybackEpoch() != epoch ||
				pl.QueueOrderVersion() != order || !a.smartShuffleAvailable() {
				return
			}
			if err != nil {
				a.toast = l10n.T("Could not load Smart Shuffle recommendations")
				return
			}
			if !pl.SmartShuffle(tracks) {
				a.toast = l10n.T("No recommendations to add")
				return
			}
			a.toast = l10n.T("Smart Shuffle added recommendations")
		})
	}()
}

func (a *app) shuffleMenu(m *ui.Menu) {
	item := m.Item(l10n.T("Smart Shuffle")).Checked(a.pl.SmartShuffleActive()).Disabled(a.smartShuffling || !a.smartShuffleAvailable())
	item.Icon(a.menuIcon(iconSmartShuffle))
	if item.Chosen() {
		a.smartShuffle()
	}
}

func (a *app) smartShuffleButton(c *ui.Context, ink, accent ui.Color, side float32, showLabel ...bool) {
	tr := a.pl.Current()
	if tr == nil || tr.Episode {
		return
	}
	label := l10n.T("Smart Shuffle")
	tip := label
	available := a.smartShuffleAvailable()
	if !available && (a.isRemote() || a.spotifyOwnsUpNext()) {
		tip = l10n.T("Smart Shuffle requires a SpotVerse-managed queue")
	}
	active := available && a.pl.SmartShuffleActive()
	if active {
		ink = accent
	}
	button := ui.ButtonBase(c).MinHeight(side).MinWidth(side).Shrink(0).Center().Gap(5).Radius(7).TextColor(ink).
		FocusRing(true).Label(label).Tooltip(tip).Description(tip).Role(ui.RoleToggleButton).Checked(active).
		Busy(a.smartShuffling).Disabled(a.smartShuffling || !available)
	withText := len(showLabel) > 0 && showLabel[0]
	if withText {
		button.Padding(3, 8).Background(white.Alpha(.065))
	}
	if button.Hovered() || button.FocusVisible() || active {
		button.Background(white.Alpha(.14))
	}
	button.Children(func() {
		identityIconAt(c.Key("spark"), iconSmartShuffle, 16).PassThrough().AccessHidden(true)
		if withText {
			ui.Text(c.Key("caption"), label).FontSize(11).FontWeight(700).SingleLine().MinWidth(0).PassThrough().AccessHidden(true)
		}
	})
	if button.Clicked() {
		a.smartShuffle()
	}
}

// A transport control displaying the Smart icon should turn that mode off,
// not silently discard the listener's prior regular-shuffle setting.
func (a *app) toggleTransportShuffle() {
	if a.pl.SmartShuffleActive() && a.smartShuffleAvailable() {
		a.smartShuffle()
		return
	}
	a.pl.ToggleShuffle()
}
