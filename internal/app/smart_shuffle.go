package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const (
	smartLocalTip   = "Vynero Smart Shuffle adds similar songs from collections already loaded."
	smartConnectTip = "Spotify controls this queue. Enable Smart Shuffle in Spotify; Vynero cannot switch that mode."
	smartRadioTip   = "Leave radio to use Vynero Smart Shuffle."
	smartNoTrackTip = "Choose a song to use Vynero Smart Shuffle."
	smartNoMatches  = "No matching songs are loaded. Open a related album or playlist, then try Smart Shuffle again."
	smartAdded      = "Vynero Smart Shuffle added matching songs from loaded collections."
	smartStopped    = "Vynero Smart Shuffle is off."
	smartStopTip    = "Turn off Vynero Smart Shuffle and restore the previous shuffle setting."
)

// The local queue is editable only while Vynero owns Up Next. A Connect
// reference owns the queue even when the audio is playing on this PC:
// another Connect snapshot can replace its local display at any time.
func (a *app) smartShuffleReason() string {
	tr := a.pl.Current()
	if tr == nil || tr.ID == "" || tr.Episode || a.profile == nil {
		return smartNoTrackTip
	}
	if a.isRemote() || a.spotifyOwnsUpNext() {
		return smartConnectTip
	}
	if a.pl.Radio() != "" {
		return smartRadioTip
	}
	order, at := a.pl.PlayOrder()
	if at < 0 || at >= len(order) {
		return smartNoTrackTip
	}
	return ""
}

func (a *app) smartShuffleAvailable() bool { return a.smartShuffleReason() == "" }

func (a *app) smartShuffleTip() string {
	if reason := a.smartShuffleReason(); reason != "" {
		return l10n.T(reason)
	}
	if a.pl.SmartShuffleActive() {
		return l10n.T(smartStopTip)
	}
	return l10n.T(smartLocalTip)
}

// This is Vynero's own local mode, not a remote Spotify Smart Shuffle switch.
// No background provider call, account token, or undocumented recommendation
// request is needed. A click works immediately with already loaded metadata.
func (a *app) smartShuffle() {
	if reason := a.smartShuffleReason(); reason != "" {
		a.toast = l10n.T(reason)
		a.redraw()
		return
	}
	pl := a.pl
	if pl.StopSmartShuffle() {
		a.toast = l10n.T(smartStopped)
	} else if pl.SmartShuffle(a.localSmartShuffleCandidates()) {
		a.toast = l10n.T(smartAdded)
	} else {
		a.toast = l10n.T(smartNoMatches)
	}
	a.redraw()
}

func (a *app) shuffleMenu(m *ui.Menu) {
	// Keep the item actionable even in Spotify-owned mode: selecting it
	// explains why the provider's feature cannot be switched here.
	item := m.Item(l10n.T("Smart Shuffle")).Checked(a.smartShuffleAvailable() && a.pl.SmartShuffleActive())
	item.Icon(a.menuIcon(iconSmartShuffle)).Tooltip(a.smartShuffleTip())
	if item.Chosen() {
		a.smartShuffle()
	}
}

type smartShuffleControls struct{ dock, queue ui.Handle }

func (a *app) smartShuffleOwnsSpace(c *ui.Context) bool {
	return c.Focused(a.smartShuffleUI.dock) || c.Focused(a.smartShuffleUI.queue)
}

func (a *app) smartShuffleButton(c *ui.Context, ink, accent ui.Color, side float32, showLabel ...bool) {
	tr := a.pl.Current()
	if tr == nil || tr.Episode {
		return
	}
	label := l10n.T("Smart Shuffle")
	tip := a.smartShuffleTip()
	active := a.smartShuffleAvailable() && a.pl.SmartShuffleActive()
	if active {
		ink = accent
	}
	withText := len(showLabel) > 0 && showLabel[0]
	handle := &a.smartShuffleUI.dock
	if withText {
		handle = &a.smartShuffleUI.queue
	}
	button := ui.ButtonBase(c).Bind(handle).MinHeight(side).MinWidth(side).Shrink(0).Center().Gap(5).Radius(7).TextColor(ink).
		FocusRing(true).Label(label).Tooltip(tip).Description(tip).Role(ui.RoleToggleButton).Checked(active)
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
