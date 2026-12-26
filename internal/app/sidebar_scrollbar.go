package app

import "github.com/egoist/mygo/ui"

// Frosted Glass's painted pane is inset from the layout-column edge.
// The negative nav margin deliberately broadens its scroll viewport, not
// its scrollbar: place the indicator and its hit target further inside
// the visible glass, leaving a quiet gap next to the illuminated rim.
func frostedSidebarScrollbar(p palette, padding float32, highContrast bool) (ui.ScrollbarStyle, float32) {
	const trackWidth float32 = 12 // retain the default draggable hit width
	thumbWidth := float32(4)
	thumb := p.accent.Alpha(.36)
	hover := p.accent.Alpha(.54)
	active := p.accent.Alpha(.82)
	if highContrast {
		thumbWidth = 6
		thumb, hover, active = p.text, p.text, p.text
	}
	// Nav's negative 6 DIP margin reaches beyond the column's padding.
	// The thumb lies centered in the track; include that offset when
	// ensuring 8 DIP clearance from the actual painted pane edge.
	const rimClearance float32 = 8
	inset := max(0, frostedSidebarInsetX+rimClearance-(padding-6)-(trackWidth-thumbWidth)/2)
	return ui.ScrollbarStyle{TrackWidth: trackWidth, ThumbWidth: thumbWidth, Radius: thumbWidth / 2, Thumb: thumb, Hover: hover, Active: active}, inset
}

func (a *app) styleSidebarScrollbar(c *ui.Context, nav ui.Element, padding float32) {
	if !a.pal.liquidGlassSelected() {
		return
	}
	style, inset := frostedSidebarScrollbar(a.pal, padding, c.Preferences().HighContrast)
	// Equal physical insets are intentional: MyGo places the vertical
	// scrollbar on the right in LTR and the left in RTL. No content padding
	// or viewport dimensions change, and the same geometry handles drag.
	nav.ScrollbarStyle(style).ScrollbarInsets(4, inset, 4, inset)
}
