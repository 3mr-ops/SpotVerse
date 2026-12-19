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
