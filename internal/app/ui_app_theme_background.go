package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const appThemeBackgroundDuration = 160 * time.Millisecond

// Lives in the main window's view only. The semantic palette changes
// immediately; this state remembers just the solid page color last drawn.
type appThemeBackgroundMotion struct {
	requested, eligible, dark bool
	from, target, shown       ui.Color
	start                     time.Time
}

func appThemeBackgroundMotionAllowed(p ui.Preferences) bool {
	return !p.ReduceMotion && !p.HighContrast && !p.ReduceTransparency
}

func (m *appThemeBackgroundMotion) running() bool { return !m.start.IsZero() }

func (m *appThemeBackgroundMotion) snap(target ui.Color) {
	m.from, m.target, m.shown, m.start = target, target, target, time.Time{}
}

func (m *appThemeBackgroundMotion) sync(now time.Time, p palette, eligible bool) {
	requested, previousSolid, sameTone := m.requested, m.eligible, m.dark == p.dark
	m.requested, m.eligible, m.dark = false, eligible, p.dark
	if !eligible || !previousSolid || !sameTone {
		m.snap(p.bg)
		return
	}
	if m.target == p.bg {
		// Choosing the same color must not start or restart a transition.
		return
	}
	if !requested || m.shown == p.bg || !themeBackgroundPathReadable(m.shown, p) {
		m.snap(p.bg)
		return
	}
	// The paint may have paused or skipped a frame. Reverse from its
	// actual drawn color, never from an unsampled point on the old curve.
	m.from, m.target, m.start = m.shown, p.bg, now
}

func themeBackgroundPathReadable(from ui.Color, p palette) bool {
	if from.A != 255 || p.bg.A != 255 {
		return false
	}
	// sRGB channel interpolation cannot move outside this envelope.
	// Use its least favorable luminance against the incoming text in the
	// same appearance tone so even a rapid reversal stays legible.
	low := ui.RGB(min(from.R, p.bg.R), min(from.G, p.bg.G), min(from.B, p.bg.B))
	high := ui.RGB(max(from.R, p.bg.R), max(from.G, p.bg.G), max(from.B, p.bg.B))
	bed, underInk := high, low
	if !p.dark {
		bed, underInk = low, high
	}
	black := ui.RGB(0, 0, 0)
	for _, ink := range [...]ui.Color{p.text, p.muted, p.accent} {
		// If ink is translucent, also bound the least favorable composed
		// ink independently. Comparing against black orders luminance.
		color := ink.Over(underInk)
		if (paletteContrast(color, black) >= paletteContrast(bed, black)) != p.dark ||
			paletteContrast(color, bed) < 4.5 {
			return false
		}
	}
	return true
}

func (m *appThemeBackgroundMotion) paint(p *ui.Painter, r ui.Rect, radius float32) {
	if !m.running() {
		return
	}
	elapsed := p.Now().Sub(m.start)
	if elapsed >= appThemeBackgroundDuration || !appThemeBackgroundMotionAllowed(p.Preferences()) {
		// The untouched opaque base already has exactly this target. Don't
		// schedule a frame at rest or put another fill over its border.
		m.snap(m.target)
		return
	}
	t := max(0, float32(elapsed)/float32(appThemeBackgroundDuration))
	eased := t * t * (3 - 2*t)
	m.shown = m.from.Mix(m.target, eased)
	p.Fill(r, m.shown, radius)
	p.AnimationFrameRate(activePaintFPS)
}
