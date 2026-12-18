package app

type deskGuide uint8

const (
	deskGuideX deskGuide = 1 << iota
	deskGuideY
	deskGuideLeft
	deskGuideRight
	deskGuideTop
)

type deskSnapRect struct{ left, top, right, bottom int32 }

type deskSnapDrag struct {
	monitor uintptr
	guide   deskGuide
}

func (s *deskSnapDrag) reset() { *s = deskSnapDrag{} }

// Use the same signed work-area distance and DPI threshold in the native
// drag and after a saved overlay location is restored.
func deskNearTop(distance int32, dpi uint32, docked bool) bool {
	if dpi == 0 {
		dpi = 96
	}
	threshold := int32(28 * dpi / 96)
	if docked {
		threshold = int32(44 * dpi / 96)
	}
	return distance <= threshold
}

// place takes the native proposed position, never the rectangle previously
// snapped. That lets the cursor travel freely through the release threshold.
func (s *deskSnapDrag) place(proposed, work deskSnapRect, monitor uintptr, dpi uint32) deskSnapRect {
	if s.monitor != monitor {
		s.guide, s.monitor = 0, monitor
	}
	width, height := proposed.right-proposed.left, proposed.bottom-proposed.top
	workW, workH := work.right-work.left, work.bottom-work.top
	if width <= 0 || height <= 0 || workW <= 0 || workH <= 0 {
		s.guide = 0
		return proposed
	}
	if dpi == 0 {
		dpi = 96
	}
	entry := int32(12 * dpi / 96)
	release := int32(24 * dpi / 96)
	type target struct {
		at    int32
		guide deskGuide
	}
	distance := func(a, b int32) int32 {
		if a < b {
			return b - a
		}
		return a - b
	}
	snap := func(start int32, targets []target) (int32, deskGuide) {
		// Once snapped, favor the same anchor until the cursor leaves its
		// release distance. Changing monitors resets this in place above.
		for _, t := range targets {
			if s.guide&t.guide != 0 && distance(start, t.at) <= release {
				return t.at, t.guide
			}
		}
		best, mark, closest := start, deskGuide(0), entry+1
		for _, t := range targets {
			if gap := distance(start, t.at); gap < closest {
				best, mark, closest = t.at, t.guide, gap
			}
		}
		return best, mark
	}
	x, y := proposed.left, proposed.top
	var horizontal, vertical deskGuide
	if width <= workW {
		x, horizontal = snap(proposed.left, []target{
			{work.left + (workW-width)/2, deskGuideX},
			{work.left, deskGuideLeft},
			{work.right - width, deskGuideRight},
		})
	}
	if height <= workH {
		y, vertical = snap(proposed.top, []target{
			{work.top + (workH-height)/2, deskGuideY},
			{work.top, deskGuideTop},
		})
		// If Windows proposes the title area above this monitor, the
		// actual overlay can still reach (but never lose) its top edge.
		if y < work.top {
			y, vertical = work.top, deskGuideTop
		}
	}
	s.guide = horizontal | vertical
	return deskSnapRect{x, y, x + width, y + height}
}

func (d *desk) guideForDrag(guide deskGuide) {
	if d.dragGuide == guide {
		return
	}
	d.dragGuide = guide
	if d.win != nil {
		d.win.Invalidate()
	}
}
