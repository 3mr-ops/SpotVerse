package app

// The painted Frosted Glass panel leaves an optical margin inside the
// sidebar's layout bounds. Keep its header clearance and paint in sync.
const (
	frostedSidebarInsetX float32 = 7
	frostedSidebarInsetY float32 = 6
)

// Search and disclosure are sibling 32-DIP controls: shape them from the
// same radius and keep their outlines inside the real sidebar corner.
// Pixel Deck and Nothing retain their intentional squared sidebar edge.
type sidebarCorners struct {
	panel, control float32
	insetX, insetY float32
	clearance      float32
}

func sidebarHeaderCorners(p palette, theme string) sidebarCorners {
	r := sidebarCorners{panel: 12, control: 9}
	if m := p.identity; m != nil {
		r.panel = m.panelRadius
		r.control = min(16, m.controlRadius)
		switch theme {
		case carbonThemeID:
			r.panel = 0
		case y2kThemeID:
			// Match the actual workstation bevel's 5-DIP geometry.
			r.control = m.panelRadius
		}
		if m.liquidGlass {
			r.insetX, r.insetY = frostedSidebarInsetX, frostedSidebarInsetY
		}
	}
	// The focused field adds a 3-DIP halo. Its clearance also accounts
	// for the difference between the panel and control radii.
	r.clearance = max(7, r.panel-r.control+3)
	return r
}
