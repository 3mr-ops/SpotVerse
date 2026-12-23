//go:build windows

package app

import (
	"github.com/egoist/mygo/ui"
	"image"
	"image/color"
	"sync"
)

// Independent player appearances. They intentionally do not consult AppTheme.
type taskbarConceptSpec struct {
	id, label                                   string
	surface, body, edge, ink, accent, buttonInk string
	radius, controlRadius                       float32
}

var taskbarConcepts = [...]taskbarConceptSpec{
	{"theme-simple", "Simple", "#F9F8F6", "#EEEBEB", "#B8B2B4", "#242128", "#FF4863", "#FFFFFF", 9, 999},
	{"theme-frosted", "Frosted Glass", "#6E8799", "#344257", "#BFCBD8", "#FFFFFF", "#D9EFFC", "#203448", 13, 999},
	{"theme-pixel", "Pixel Deck", "#101D2B", "#0E1926", "#4C7187", "#CFE9FF", "#92D8EE", "#102338", 2, 1},
	{"theme-nothing", "Nothing", "#171717", "#090909", "#3E3E3E", "#F4F3EF", "#FF475E", "#141414", 11, 999},
	{"theme-chrome", "Metallic Chrome", "#424854", "#1B1E25", "#ABB5C3", "#FFFFFF", "#E4E6EB", "#12151A", 13, 999},
	{"theme-y2k", "Y2K", "#D7E3ED", "#B3C5D5", "#536E93", "#172E4A", "#E4B7D9", "#20374F", 5, 4},
	{"theme-signal", "Signal", "#302333", "#231C2B", "#754B7E", "#FEF1DA", "#FFCE7B", "#302333", 6, 3},
	{"theme-midnight", "Midnight", "#142D37", "#0B202A", "#31545E", "#E8F6F7", "#50CCB5", "#102A2E", 10, 999},
	{"theme-material-light", "Material 3 Light", "#E9EDF8", "#E2E8F4", "#B7C3D9", "#263553", "#5275AD", "#FFFFFF", 18, 999},
	{"theme-blue-hour", "Blue Hour", "#263950", "#142238", "#45627E", "#F2F7FF", "#94B7F4", "#172943", 12, 999},
	{"theme-velvet", "Velvet Room", "#533239", "#251923", "#80525E", "#FAE9E1", "#D3A19B", "#30202A", 12, 999},
	{"theme-material-dark", "Material 3 Dark", "#232A37", "#1B222D", "#5C6E8D", "#F0F3FF", "#AABCE9", "#233552", 18, 999},
}

func taskbarConcept(theme string) (taskbarConceptSpec, bool) {
	for _, spec := range taskbarConcepts {
		if spec.id == theme {
			return spec, true
		}
	}
	return taskbarConceptSpec{}, false
}

func conceptTaskbarColors(theme, paletteID, custom string, resolved ui.Color) (taskbarStyle, bool) {
	spec, ok := taskbarConcept(theme)
	if !ok {
		return taskbarStyle{}, false
	}
	accent, buttonInk := ui.Hex(spec.accent), ui.Hex(spec.buttonInk)
	surface, body, edge := ui.Hex(spec.surface), ui.Hex(spec.body), ui.Hex(spec.edge)
	tinted := paletteID != "" && paletteID != "theme-default" || custom != ""
	if tinted {
		accent = resolved
		// The palette colors the complete appearance, not just its button.
		// Retain the preset's lightness hierarchy and contrast while allowing
		// the chosen hue to dominate even the light or very dark surfaces.
		surface = taskbarTone(surface, accent, .92)
		body = taskbarTone(body, accent, .92)
		edge = taskbarTone(edge, accent, .85)
		if taskbarLuma(accent) > 140 {
			buttonInk = ui.Hex("#151821")
		} else {
			buttonInk = ui.Hex("#FFFFFF")
		}
	}
	return taskbarStyle{surface: surface, body: body, edge: edge, accent: accent, ink: ui.Hex(spec.ink), button: accent, buttonInk: buttonInk, tinted: tinted}, true
}

func taskbarLuma(c ui.Color) float32 {
	return .299*float32(c.R) + .587*float32(c.G) + .114*float32(c.B)
}

// Colorize to approximately the source tone's luminance instead of mixing
// a bright raw accent into a dark theme or a dark accent into a light one.
func taskbarTone(base, accent ui.Color, amount float32) ui.Color {
	target, actual := taskbarLuma(base), taskbarLuma(accent)
	tone := accent
	if actual > target && actual > 0 {
		tone = accent.Mix(ui.Hex("#000000"), 1-target/actual)
	} else if actual < target && actual < 255 {
		tone = accent.Mix(ui.Hex("#FFFFFF"), (target-actual)/(255-actual))
	}
	return base.Mix(tone, amount)
}

func taskbarDetail(s taskbarStyle, hex string, amount float32) ui.Color {
	base := ui.Hex(hex)
	if s.tinted {
		return taskbarTone(base, s.accent, amount)
	}
	return base
}

// Two immutable dot textures, shared by every size and preview. One image
// brush per frame instead of issuing hundreds of individual paint commands.
var nothingTaskbarOverlay struct {
	once                 sync.Once
	horizontal, vertical *ui.Bitmap
}

func nothingDotTexture(vertical bool) *ui.Bitmap {
	nothingTaskbarOverlay.once.Do(func() {
		create := func(vertical bool) *ui.Bitmap {
			w, h := 480, 60
			if vertical {
				w, h = h, w
			}
			im := image.NewNRGBA(image.Rect(0, 0, w, h))
			for y := 2; y < h-2; y += 5 {
				for x := 2; x < w-2; x += 5 {
					f := float32(x) / float32(w-1)
					if vertical {
						f = float32(y) / float32(h-1)
					}
					// Dense on the right, steadily fading toward the left.
					a := uint8(105*f*f + .5)
					if a == 0 {
						continue
					}
					im.SetNRGBA(x, y, color.NRGBA{242, 239, 235, a})
					im.SetNRGBA(x+1, y, color.NRGBA{242, 239, 235, a / 2})
					im.SetNRGBA(x, y+1, color.NRGBA{242, 239, 235, a / 2})
				}
			}
			return ui.NewBitmap(im)
		}
		nothingTaskbarOverlay.horizontal = create(false)
		nothingTaskbarOverlay.vertical = create(true)
	})
	if vertical {
		return nothingTaskbarOverlay.vertical
	}
	return nothingTaskbarOverlay.horizontal
}

func drawConceptTaskbarOverlay(p *ui.Painter, r ui.Rect, theme string, radius float32) {
	if theme != "theme-nothing" || r.W < 3 || r.H < 3 {
		return
	}
	p.Clip(r, min(radius, min(r.W, r.H)/2), func() { p.Image(nothingDotTexture(r.H > r.W), r, ui.FillBox) })
}
func taskbarAppearanceRadius(theme string, value *float64) float32 {
	if spec, ok := taskbarConcept(theme); ok && value == nil {
		return spec.radius
	}
	return taskbarRadius(value)
}

func taskbarButtonRadius(theme string) float32 {
	if spec, ok := taskbarConcept(theme); ok {
		return spec.controlRadius
	}
	return 999
}

func taskbarArtRadius(theme string) float32 {
	switch theme {
	case "theme-pixel", "theme-y2k":
		return 2
	default:
		return 6
	}
}

// A small fixed number of paint operations per widget, no timer or animation
// added. Both orientations share the surface and controls.
func drawConceptTaskbarSurface(p *ui.Painter, r ui.Rect, theme string, s taskbarStyle, radius float32) bool {
	if _, ok := taskbarConcept(theme); !ok {
		return false
	}
	if r.W < 3 || r.H < 3 {
		return true
	}
	radius = min(radius, min(r.W, r.H)/2)
	vertical := r.H > r.W
	angle := float32(145)
	if vertical {
		angle = 180
	}
	from, to := s.surface, s.body
	if theme == "theme-frosted" {
		from, to = from.Alpha(.87), to.Alpha(.86)
	}
	p.FillGradient(r, ui.LinearGradient{Angle: angle, From: from, To: to, Oklab: true}, radius)
	p.Clip(r, radius, func() {
		switch theme {
		case "theme-frosted", "theme-blue-hour":
			sheen := s.ink.Alpha(.12)
			var path ui.Path
			if vertical {
				path.MoveTo(r.X, r.Y).LineTo(r.X+r.W*.45, r.Y).LineTo(r.X+r.W*.25, r.Y+r.H*.68).LineTo(r.X, r.Y+r.H*.83).Close()
			} else {
				path.MoveTo(r.X, r.Y).LineTo(r.X+r.W*.76, r.Y).LineTo(r.X+r.W*.61, r.Y+r.H*.48).LineTo(r.X, r.Y+r.H*.66).Close()
			}
			p.FillPathGradient(&path, ui.LinearGradient{Angle: 180, From: sheen, To: sheen.Alpha(0)})
		case "theme-pixel":
			// A bounded scanline treatment even for a vertical 480 px widget.
			for i := 1; i <= 7; i++ {
				y := r.Y + r.H*float32(i)/8
				p.Line(r.X+2, y, r.X+r.W-2, y, .6, s.ink.Alpha(.075))
			}
			if vertical {
				p.Fill(ui.Rect{X: r.X + 2, Y: r.Y + 4, W: 1.5, H: r.H - 8}, s.accent.Alpha(.65), 0)
			} else {
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 2, W: r.W - 8, H: 1.3}, s.accent.Alpha(.65), 0)
			}
		case "theme-chrome":
			inner := ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}
			p.Stroke(inner, taskbarDetail(s, "#DBE0E7", .70).Alpha(.75), max(0, radius-2), 1)
			p.Stroke(ui.Rect{X: r.X + 3.4, Y: r.Y + 3.4, W: r.W - 6.8, H: r.H - 6.8}, taskbarDetail(s, "#262C36", .82), max(0, radius-3), .75)
		case "theme-y2k":
			p.Line(r.X+4, r.Y+2, r.X+r.W-4, r.Y+2, 1.1, taskbarDetail(s, "#F1F8FF", .70))
			p.Line(r.X+4, r.Y+r.H-2, r.X+r.W-4, r.Y+r.H-2, 1.1, s.edge)
		case "theme-signal":
			if vertical {
				p.Fill(ui.Rect{X: r.X + 3, Y: r.Y + 5, W: 1.4, H: r.H - 10}, s.accent.Alpha(.8), 1)
			} else {
				p.Fill(ui.Rect{X: r.X + 5, Y: r.Y + r.H - 3, W: r.W - 10, H: 1.2}, s.accent.Alpha(.8), 1)
			}
		case "theme-velvet":
			if vertical {
				n := max(8, min(64, int(r.H/7)))
				for i := 0; i <= n; i++ {
					y := r.Y + r.H*float32(i)/float32(n)
					p.Line(r.X, y+r.W*.22, r.X+r.W, y-r.W*.22, .8, s.ink.Alpha(.12))
				}
			} else {
				n := max(8, min(64, int(r.W/7)))
				for i := 0; i <= n; i++ {
					x := r.X + r.W*float32(i)/float32(n)
					p.Line(x-r.H*.22, r.Y+r.H, x+r.H*.22, r.Y, .8, s.ink.Alpha(.12))
				}
			}
		}
	})
	p.Stroke(ui.Rect{X: r.X + .65, Y: r.Y + .65, W: r.W - 1.3, H: r.H - 1.3}, s.edge, max(0, radius-.6), 1.1)
	return true
}

func taskbarConceptTransport(e ui.Element, theme string, s taskbarStyle) ui.Element {
	if _, ok := taskbarConcept(theme); !ok {
		return e
	}
	e = e.Radius(taskbarButtonRadius(theme)).Background(s.ink.Alpha(.10))
	if s.tinted {
		e = e.Background(s.body.Mix(s.accent, .26).Mix(s.ink, .08))
	}
	if theme == "theme-chrome" {
		e = e.Border(1, s.edge.Alpha(.7))
	}
	return e
}

// Chrome rings, retro key outlines, and luminous circular accents. Draw before
// the glyph so the hit target and all playback semantics stay unchanged.
func taskbarConceptKey(e ui.Element, theme string, s taskbarStyle, active bool) ui.Element {
	if _, ok := taskbarConcept(theme); !ok {
		return e
	}
	e = e.Radius(taskbarButtonRadius(theme))
	switch theme {
	case "theme-chrome":
		e = e.Background(ui.Transparent).Draw(func(p *ui.Painter, r ui.Rect) {
			d := max(float32(0), min(r.W, r.H)-2)
			if d < 6 {
				return
			}
			q := ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}
			p.FillGradient(q, ui.LinearGradient{Angle: 140, Stops: []ui.GradientStop{
				{Color: taskbarDetail(s, "#F7FAFF", .80), At: 0}, {Color: taskbarDetail(s, "#727B86", .80), At: .30},
				{Color: taskbarDetail(s, "#DEE4EC", .80), At: .56}, {Color: taskbarDetail(s, "#454D58", .80), At: 1},
			}}, d/2)
			m := float32(2.5)
			p.Fill(ui.Rect{X: q.X + m, Y: q.Y + m, W: d - 2*m, H: d - 2*m}, taskbarDetail(s, "#171B23", .80), d/2-m)
		})
		// Both chrome transport states use light glyphs on the dark hub.
		e = e.TextColor(ui.Hex("#F7FAFF"))
	case "theme-pixel", "theme-y2k", "theme-signal":
		e = e.Border(.8, s.edge)
	case "theme-midnight", "theme-blue-hour", "theme-velvet":
		if active {
			e = e.Border(1, s.ink.Alpha(.65))
		}
	}
	return e
}
