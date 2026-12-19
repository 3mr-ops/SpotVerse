package app

import (
	"github.com/egoist/mygo/ui"
	"time"
)

// Color roles are static. Material surfaces do not require a shader, texture or continuous redraw.
type materialIdentity struct {
	raised, selected, onSelected, variant, outline ui.Color
	enter                                          ui.Animation
}

var materialEnter = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, 0, 1)}
var lightMaterialIdentity = materialIdentity{
	ui.Hex("#E7EAF5"), ui.Hex("#D5E3FF"), ui.Hex("#102C52"), ui.Hex("#424752"), ui.Hex("#C3C6D0"), materialEnter,
}
var darkMaterialIdentity = materialIdentity{
	ui.Hex("#252B36"), ui.Hex("#2D4773"), ui.Hex("#D5E3FF"), ui.Hex("#C4C6D0"), ui.Hex("#434853"), materialEnter,
}
