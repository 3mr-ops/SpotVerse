package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// metadataText shapes each paragraph independently, but pins it to the
// physical start edge shared by the interface's title and artist block.
// The taskbar intentionally leaves transport LTR even in an Arabic UI.
func metadataText(c *ui.Context, text string) ui.Element {
	direction := lyricDirection(text)
	edge := c.Direction()
	if l10n.Language() == l10n.LangAR {
		edge = ui.RightToLeft
	}
	align := ui.Start
	if direction != edge {
		align = ui.End
	}
	return ui.Text(c, text).Direction(direction).TextAlign(align).FillWidth()
}
