package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Identity surfaces don't require a shader, texture or continuous redraw.
// Layout and motion roles are separate from the icon family.
type surfaceIdentity struct {
	raised, selected, onSelected, variant, outline, nowPlaying                        ui.Color
	controlRadius, panelRadius, navRadius, cardRadius, chipRadius, artRadius, spacing float32
	enter                                                                             ui.Animation
	editorial, poster, instrument                                                     bool
}

var materialEnter = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, 0, 1)}
var lightMaterialIdentity = surfaceIdentity{
	raised: ui.Hex("#E7EAF5"), selected: ui.Hex("#D5E3FF"), onSelected: ui.Hex("#102C52"), variant: ui.Hex("#424752"), outline: ui.Hex("#C3C6D0"), nowPlaying: ui.Hex("#252B36"),
	controlRadius: 16, panelRadius: 22, navRadius: 20, cardRadius: 18, chipRadius: 9, artRadius: 12, spacing: 5, enter: materialEnter,
}
var darkMaterialIdentity = surfaceIdentity{
	raised: ui.Hex("#252B36"), selected: ui.Hex("#2D4773"), onSelected: ui.Hex("#D5E3FF"), variant: ui.Hex("#C4C6D0"), outline: ui.Hex("#434853"), nowPlaying: ui.Hex("#252B36"),
	controlRadius: 16, panelRadius: 22, navRadius: 20, cardRadius: 18, chipRadius: 9, artRadius: 12, spacing: 5, enter: materialEnter,
}
var midnightIdentity = surfaceIdentity{
	raised: ui.Hex("#182031"), selected: ui.Hex("#163B40"), onSelected: ui.Hex("#AAFAE8"), variant: ui.Hex("#C2CCDE"), outline: ui.Hex("#38485E"), nowPlaying: ui.Hex("#0C1726"),
	controlRadius: 8, panelRadius: 12, navRadius: 9, cardRadius: 10, chipRadius: 7, artRadius: 8, spacing: 4,
	enter: ui.Animation{Duration: 165 * time.Millisecond, Ease: ui.CubicBezier(.17, .61, .27, 1)},
}

var paperIdentity = surfaceIdentity{
	raised: ui.Hex("#F1E7D7"), selected: ui.Hex("#E2CFC0"), onSelected: ui.Hex("#492620"), variant: ui.Hex("#534740"), outline: ui.Hex("#A99B88"), nowPlaying: ui.Hex("#29231D"),
	controlRadius: 4, panelRadius: 5, navRadius: 3, cardRadius: 5, chipRadius: 4, artRadius: 2, spacing: 4, editorial: true,
	enter: ui.Animation{Duration: 170 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, .2, 1)},
}

func (p palette) identityHeading(c *ui.Context, text ui.Element, size float32, weight int) ui.Element {
	text.FontSize(size).FontWeight(weight)
	if p.identity == nil {
		return text
	}
	if p.identity.instrument {
		text.FontSize(size + 1).FontWeight(750).LetterSpacing(0)
		if c.Direction() != ui.RightToLeft {
			text.Font("Consolas, Menlo, " + appFont())
		}
		return text
	}
	if p.identity.poster {
		return text.FontSize(size + 2).FontWeight(800).LetterSpacing(0)
	}
	if !p.identity.editorial {
		return text
	}
	text.FontSize(size + 2).LetterSpacing(0)
	// Keep native script fallbacks and shaping. The serif is the Latin display face only.
	if c.Direction() != ui.RightToLeft {
		text.Font("Georgia, Times New Roman, " + appFont())
	}
	return text
}

var signalIdentity = surfaceIdentity{
	raised: ui.Hex("#312240"), selected: ui.Hex("#F8D271"), onSelected: ui.Hex("#251832"), variant: ui.Hex("#DBCCEA"), outline: ui.Hex("#675779"), nowPlaying: ui.Hex("#26172D"),
	controlRadius: 7, panelRadius: 14, navRadius: 5, cardRadius: 15, chipRadius: 3, artRadius: 9, spacing: 4, poster: true,
	enter: ui.Animation{Duration: 155 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, .2, 1)},
}
