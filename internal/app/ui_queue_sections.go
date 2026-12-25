package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
)

func (a *app) spotifyOwnsUpNext() bool {
	return a.pl.IsRemote() || (a.connect != nil && a.connect.ref != nil)
}

// Add labels where provenance changes without sorting entries or changing the
// List indices used for playback, keyboard focus, and reordering.
func upNextSection(source func(int) player.QueueSource, order []int, at, row int) string {
	if row <= at || row < 0 || row >= len(order) {
		return ""
	}
	here := source(order[row])
	before := player.QueueSourceUnknown
	if row > at+1 && row > 0 {
		before = source(order[row-1])
	}
	if here == before {
		return ""
	}
	switch here {
	case player.QueueSourceManual:
		return l10n.T("Queued by you")
	case player.QueueSourceSmartShuffle:
		return l10n.T("Smart Shuffle suggestions")
	case player.QueueSourceCollection:
		return l10n.T("From the collection")
	default:
		return l10n.T("Up next")
	}
}

func drawUpNextSection(c *ui.Context, label string, color ui.Color) {
	ui.Text(c, label).FontSize(11).FontWeight(700).TextColor(color).SingleLine().MinWidth(0).Padding(3, 10)
}

func upNextRow(c *ui.Context, label string, color ui.Color, draw func()) {
	ui.Column(c.Key("queue-section")).Gap(2).Children(func() {
		if label != "" {
			drawUpNextSection(c, label, color)
		}
		draw()
	})
}
