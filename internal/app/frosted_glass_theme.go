package app

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

// Frosted Glass samples the app render target, never the desktop or a
// bundled backdrop image. It is separate from the Deep Glass visualizer,
// the folder flap, the mini player and Windows taskbar.
type frostedAppRole uint8

const (
	frostedAppSidebar frostedAppRole = iota
	frostedAppChrome
	frostedAppDock
	frostedAppPanel
	frostedAppDialog
	frostedAppSelection
)

type frostedAppSurface struct {
	bed      ui.Color
	role     frostedAppRole
	strength float32
	scene    frostedSidebarScene
	cache    *frostedSidebarCache
}

// The 1Hit sidebar blur reaches about 38 pixels around the pane. Here the
// native renderer uses a Gaussian sigma and a roughly three-sigma reach,
// with downsampled blur buffers. Keep the software render target bounded;
// very large panels still get the same tint and rim without a scene copy.
func frostedAppBlurRadius(role frostedAppRole, r ui.Rect, scale, strength float32, accelerated bool) float32 {
	sigma := float32(9)
	switch role {
	case frostedAppSidebar:
		sigma = 12.5
	case frostedAppChrome, frostedAppDock:
		sigma = 10
	case frostedAppDialog:
		sigma = 11
	case frostedAppSelection:
		// Selection pills sit over already blurred glass. Do not copy
		// the sidebar scene again for each hovered or selected control.
		return 0
	}
	// Without real acceleration, a moving seekbar or a scroll both
	// damage the underlying band. Do not have a strip read back its
	// whole width every time that changes.
	if !accelerated && role != frostedAppSidebar {
		return 0
	}
	const (
		maxSoftwareBlurPixels = 393_216
		maxHardwareBlurPixels = 1_048_576
	)
	if strength <= 0 || !(r.W >= 16 && r.H >= 14 && scale > 0) {
		return 0
	}
	fringe := 2 * (3*sigma + 8)
	budget := float32(maxSoftwareBlurPixels)
	if accelerated {
		budget = maxHardwareBlurPixels
	}
	if (r.W+fringe)*(r.H+fringe)*scale*scale > budget {
		return 0
	}
	return sigma * (.55 + .45*strength)
}

func (m frostedAppSurface) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if !(r.W > 0 && r.H > 0) {
		return
	}
	prefs := p.Preferences()
	if m.role == frostedAppSidebar {
		// Inset the material only, not the sidebar's hit targets or its
		// width. Even the compact rail keeps the existing control space.
		x, y := min(7, r.W*.09), min(6, r.H*.08)
		r = ui.Rect{X: r.X + x, Y: r.Y + y, W: r.W - 2*x, H: r.H - 2*y}
	}
	radius := min(max(radii[0], radii[1], radii[2], radii[3]), min(r.W, r.H)/2)
	radii = [4]float32{radius, radius, radius, radius}
	strength := min(1, max(0, m.strength))
	smoke := m.bed.Mix(ui.Hex("#151821"), .45)
	if prefs.HighContrast || prefs.ReduceTransparency || !(strength > 0) {
		p.FillRadii(r, radii, smoke.Alpha(1))
		if prefs.HighContrast {
			p.Stroke(r, white.Alpha(.92), radius, 1)
		}
		return
	}
	top, middle, bottom := float32(.30), float32(.25), float32(.21)
	grain := strength
	switch m.role {
	case frostedAppSidebar:
		top, middle, bottom = .78, .68, .58
		grain *= .33
		p.Shadow(r, radius, 0, 5, 15, 0, ui.RGB(0, 0, 0).Alpha(.34*strength))
	case frostedAppChrome:
		top, middle, bottom = .12, .10, .08
		grain *= .41
	case frostedAppDock:
		top, middle, bottom = .045, .038, .028
		grain *= .41
	case frostedAppDialog:
		top, middle, bottom = .057, .045, .038
		grain *= .48
	case frostedAppSelection:
		top, middle, bottom = .19, .16, .14
		grain *= .50
	}
	accelerated := p.Accelerated()
	blur := frostedAppBlurRadius(m.role, r, p.Scale(), strength, accelerated)
	if !accelerated && m.cache != nil {
		// The separate 1Hit-style app scene is immutable at rest. On
		// software, sample its cached native canvas, so moving a cursor
		// over a button does not repaint its full-resolution backdrop.
		m.cache.paint(p, r, radius, m.scene)
	} else if blur > 0 {
		// Blur is a native effect over already painted app content. It
		// consumes one bounded backdrop region and reads no clock.
		(glass.Blur{Radius: blur}).PaintMaterial(p, r, radii)
	} else if m.role == frostedAppSidebar {
		// On very large software windows, an undistorted field under
		// smoked tint is safer than an expensive sample or exposed detail.
		top, middle, bottom = .56, .46, .39
	}
	face := smoke.Mix(ui.Hex("#D4D9E0"), .14)
	if m.role == frostedAppSidebar {
		face = smoke.Mix(ui.Hex("#D4D9E0"), .25)
	}
	p.FillGradient(r, ui.LinearGradient{Angle: 155, Stops: []ui.GradientStop{
		{Color: face.Alpha(1 - top*strength), At: 0},
		{Color: smoke.Mix(ui.Hex("#535660"), .22).Alpha(1 - middle*strength), At: .37},
		{Color: smoke.Alpha(1 - bottom*strength), At: 1},
	}}, radius)
	if m.role == frostedAppSidebar {
		p.FillGradient(r, ui.LinearGradient{Angle: 145, End: .48,
			From: white.Alpha(.063 * strength), To: white.Alpha(0),
		}, radius)
	}
	if r.W >= 16 && r.H >= 14 {
		paintFrostedAppGrain(p, r, radius, grain)
	}
	if m.role == frostedAppSidebar {
		paintFrostedSidebarRim(p, r, radius, strength)
	} else {
		p.Stroke(r, ui.Hex("#D6E4EE").Alpha(.19), radius, .8)
	}
}

func paintFrostedSidebarRim(p *ui.Painter, r ui.Rect, radius, strength float32) {
	// Inset half of the 1-DIP stroke; the pane retains its real rounded
	// silhouette and the in-app scene outside remains readable.
	const w, k = float32(1), float32(.55228475)
	x, y := r.X+w/2, r.Y+w/2
	right, bottom := r.X+r.W-w/2, r.Y+r.H-w/2
	q := max(0, radius-w/2)
	a := q * (1 - k)
	path := &ui.Path{}
	path.MoveTo(x+q, y).LineTo(right-q, y).
		CubeTo(right-a, y, right, y+a, right, y+q).
		LineTo(right, bottom-q).CubeTo(right, bottom-a, right-a, bottom, right-q, bottom).
		LineTo(x+q, bottom).CubeTo(x+a, bottom, x, bottom-a, x, bottom-q).
		LineTo(x, y+q).CubeTo(x, y+a, x+a, y, x+q, y).Close()
	p.StrokePathGradient(path, w, ui.LinearGradient{
		Angle: 155, From: white.Alpha(.54 * strength), To: ui.Hex("#EA4775").Alpha(.39 * strength),
		Stops: []ui.GradientStop{
			{Color: white.Alpha(.54 * strength), At: 0},
			{Color: white.Alpha(.17 * strength), At: .36},
			{Color: ui.Hex("#6C7182").Alpha(.19 * strength), At: .68},
			{Color: ui.Hex("#EA4775").Alpha(.39 * strength), At: 1},
		},
	})
}

// One lazy 256² procedural texture shared across all frosted app surfaces.
// It is app-owned noise, not an album image or something captured behind
// the window. No per-panel image, source copy, resize or frame request.
const (
	frostedGrainSize  = 256
	frostedGrainLimit = 8
)

var frostedAppGrain = sync.OnceValue(func() *ui.Bitmap {
	img := image.NewNRGBA(image.Rect(0, 0, frostedGrainSize, frostedGrainSize))
	cell := uint32(0x7d26c59b)
	for y := range frostedGrainSize {
		for x := range frostedGrainSize {
			cell ^= cell << 13
			cell ^= cell >> 17
			cell ^= cell << 5
			switch v := cell & 31; {
			case v < 9:
				value := uint8(226 + (cell>>11)&15)
				img.SetNRGBA(x, y, color.NRGBA{R: value, G: value, B: value, A: uint8(6 + (cell>>19)&15)})
			case v > 24:
				img.SetNRGBA(x, y, color.NRGBA{A: uint8(5 + (cell>>15)&15)})
			}
		}
	}
	return ui.NewBitmap(img).Pixelated()
})

func frostedGrainGrid(w, h, scale float32) (stride float32, cols, rows int) {
	if !(w > 0 && h > 0 && scale > 0) || math.IsInf(float64(max(w, h, scale)), 0) {
		return 0, 0, 0
	}
	// Usually one grain texel per physical pixel. Very large panes get
	// slightly coarser grain instead of adding more tile draw commands.
	stride = max(frostedGrainSize/scale, max(w, h)/frostedGrainLimit)
	cols = min(frostedGrainLimit, int(math.Ceil(float64(w/stride))))
	rows = min(frostedGrainLimit, int(math.Ceil(float64(h/stride))))
	return
}

func paintFrostedAppGrain(p *ui.Painter, r ui.Rect, radius, strength float32) {
	stride, cols, rows := frostedGrainGrid(r.W, r.H, p.Scale())
	if cols == 0 || rows == 0 {
		return
	}
	fleck := frostedAppGrain()
	opts := ui.ImageOptions{Tint: white.Alpha(strength)}
	p.Clip(r, radius, func() {
		for y := range rows {
			for x := range cols {
				p.ImageRegion(fleck, ui.Rect{}, ui.Rect{
					X: r.X + float32(x)*stride, Y: r.Y + float32(y)*stride, W: stride, H: stride,
				}, opts)
			}
		}
	})
}

type frostedWindowField struct {
	bg, sidebar, accent ui.Color
	strength, sidebarW  float32
	rtl                 bool
}

func (m frostedWindowField) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if !(r.W > 0 && r.H > 0) {
		return
	}
	if m.sidebarW > 0 {
		m.paintAppScene(p, r)
		return
	}
	cold := m.sidebar.Mix(m.bg, .50)
	lit := m.sidebar.Mix(m.accent, .33).Mix(ui.Hex("#8493A0"), .19)
	p.FillGradient(r, ui.LinearGradient{
		Angle: 150, Oklab: true, From: cold, To: m.bg,
	}, 0)
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: .25, Y: .31}, Radius: max(r.W*.79, r.H*.88), Oklab: true,
		Stops: []ui.GradientStop{
			{Color: lit.Alpha(m.strength), At: 0},
			{Color: lit.Mix(cold, .42).Alpha(.57 * m.strength), At: .46},
			{Color: cold.Alpha(0), At: 1},
		},
	}, 0)
}

func (m frostedWindowField) paintAppScene(p *ui.Painter, r ui.Rect) {
	// The separate live scene a 1Hit-like glass sidebar samples.
	// All marks are procedural app colors; no art, desktop, image asset
	// or timer drives this background.
	root := m.bg.Mix(ui.Hex("#151319"), .67)
	p.FillGradient(r, ui.LinearGradient{Angle: 149, Stops: []ui.GradientStop{
		{Color: root.Mix(ui.Hex("#212838"), .42), At: 0},
		{Color: root, At: .55},
		{Color: root.Mix(ui.Hex("#07090F"), .65), At: 1},
	}}, 0)

	pane := min(m.sidebarW, r.W)
	sz := min(r.W, r.H)
	light := func(x, y, radius float32, color ui.Color, opacity float32) {
		if m.rtl {
			x = r.W - x
		}
		opacity *= m.strength
		// A radial gradient is defined relative to its paint rect. Restrict
		// its pass to pixels that can receive nonzero light.
		d := ui.Rect{X: r.X + x - radius, Y: r.Y + y - radius, W: 2 * radius, H: 2 * radius}
		p.FillRadialGradient(d, ui.RadialGradient{Center: ui.Point{X: .5, Y: .5}, Radius: radius,
			Stops: []ui.GradientStop{
				{Color: color.Alpha(opacity), At: 0},
				{Color: color.Alpha(.64 * opacity), At: .47},
				{Color: color.Alpha(0), At: 1},
			},
		}, 0)
	}
	rose := ui.Hex("#E73862").Mix(m.accent, .10)
	light(pane*.79, r.H*.27, min(sz*.21, max(96, pane*.76)), rose, .54)
	light(pane*.06, r.H*.77, min(sz*.26, max(114, pane*.86)), ui.Hex("#AE1745").Mix(rose, .21), .58)
	light(pane*.04, r.H*.055, sz*.25, ui.Hex("#A7B2C7"), .19)
	light(r.W*.83, r.H*.20, sz*.58, ui.Hex("#536881").Mix(m.accent, .14), .33)
	light(r.W*.55, r.H*.73, sz*.52, ui.Hex("#981D3C").Mix(rose, .28), .26)
}

type frostedSidebarScene struct {
	field frostedWindowField
	w, h  float32
}

type frostedSidebarCache struct {
	scene  frostedSidebarScene
	canvas *ui.Canvas
}

func (v *frostedSidebarCache) paint(p *ui.Painter, r ui.Rect, radius float32, scene frostedSidebarScene) {
	if !(scene.w > 0 && scene.h > 0) {
		return
	}
	const maxWidth, maxHeight = 480, 320
	down := max(4, scene.w/maxWidth, scene.h/maxHeight)
	w, h := min(maxWidth, max(1, int(math.Ceil(float64(scene.w/down))))), min(maxHeight, max(1, int(math.Ceil(float64(scene.h/down)))))
	sx, sy := float32(w)/scene.w, float32(h)/scene.h
	if v.canvas == nil || scene != v.scene {
		if v.canvas == nil {
			v.canvas = ui.NewCanvas(w, h)
		} else if cw, ch := v.canvas.Size(); cw != w || ch != h {
			v.canvas = ui.NewCanvas(w, h)
		}
		v.scene = scene
		field := scene.field
		field.sidebarW *= sx
		box := ui.Rect{W: float32(w), H: float32(h)}
		v.canvas.Draw(p, func(canvas *ui.Painter) {
			field.paintAppScene(canvas, box)
			(glass.Blur{Radius: 12.5 * min(sx, sy) * (.55 + .45*field.strength)}).
				PaintMaterial(canvas, box, [4]float32{})
		})
	}
	p.Clip(r, radius, func() {
		p.ImageRegion(v.canvas.Bitmap(), ui.Rect{X: r.X * sx, Y: r.Y * sy, W: r.W * sx, H: r.H * sy}, r, ui.ImageOptions{})
	})
}

func (a *app) frostedWindowScene(c *ui.Context, p palette, strength float32) frostedWindowField {
	return frostedWindowField{bg: p.bg, sidebar: p.sidebar, accent: p.accent, strength: strength,
		sidebarW: a.sidebarSize(), rtl: c.Direction() == ui.RightToLeft}
}

func (a *app) frostedAppSidebarPane(c *ui.Context, e ui.Element, p palette) {
	w, h := c.Size()
	strength := float32(min(1, max(0, a.settings.GlassIntensity)))
	cache := ui.Local(e, "frosted-sidebar-canvas", func() frostedSidebarCache { return frostedSidebarCache{} })
	e.Radius(23).Material(frostedAppSurface{bed: p.sidebar, role: frostedAppSidebar, strength: strength,
		scene: frostedSidebarScene{field: a.frostedWindowScene(c, p, strength), w: w, h: h}, cache: cache})
}

func (a *app) frostedAppShell(c *ui.Context, e ui.Element, p palette, covered bool) {
	prefs := c.Preferences()
	strength := float32(min(1, max(0, a.settings.GlassIntensity)))
	if covered || c.WindowHidden() || strength <= 0 || prefs.HighContrast || prefs.ReduceTransparency {
		e.Background(p.bg)
		return
	}
	e.Material(a.frostedWindowScene(c, p, strength))
}

func (a *app) frostedAppPane(e ui.Element, bed ui.Color, radius float32, role frostedAppRole) {
	e.Radius(radius).Material(frostedAppSurface{bed: bed, role: role, strength: float32(a.settings.GlassIntensity)})
}

func (a *app) frostedAppChoice(e ui.Element, p palette, fill ui.Color, selected bool) {
	if !selected {
		e.Background(fill)
		return
	}
	bed := p.sidebar.Mix(p.accent, .23)
	a.frostedAppPane(e, bed, p.identity.navRadius, frostedAppSelection)
}
