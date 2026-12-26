package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// An album already supplies the release name above the track list. The
// extra room is for the songs and credits, not the same album on each row.
// These are labels, not sort buttons: the running order is the record's.
func (a *app) studioPaperTrackHeader(c *ui.Context, covers bool, countWidth, timeWidth float32) {
	p := a.pal
	ui.Row(c.Key("paper-track-columns")).FillWidth().Height(32).PaddingX(12).Gap(14).
		AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(p.hairline).Children(func() {
		label := func(key string) ui.Element {
			return ui.Text(c, l10n.T(key)).FontSize(11).FontWeight(650).TextColor(p.muted).
				SingleLine().Role(ui.RoleColumnHeader)
		}
		label("#").Width(26).TextAlign(ui.Center).Shrink(0)
		if covers {
			ui.Box(c).Width(38).Shrink(0)
		}
		label("Title").Grow(3).Basis(0).MinWidth(0)
		// Stream figures are optional. Keep their row alignment, but do not
		// advertise an empty column when Spotify has not supplied them.
		ui.Box(c).Width(countWidth).Shrink(0)
		ui.Box(c).Width(32).Shrink(0)
		label("Duration").Width(timeWidth).TextAlign(ui.End).Shrink(0)
	})
}
