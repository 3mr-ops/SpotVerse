package app

import "github.com/egoist/mygo/ui"

const prismMode = "prism"

var iconPrismMode = strokeIcon(`<path d="M12 3 2 20h20L12 3Zm-4 9 10 5m-6-5 8 3"/>`)

// nowPlayingPrism stages the original as a luminous slide. The geometry is
// drawn behind the slide with the cached cover tint, not more image buffers,
// blur passes or a playback loop. Normal cover gestures move the whole stage.
func nowPlayingPrism(c *ui.Context, art *artwork, size, in float32) {
	base := ui.Hex("#8e83c9")
	if art != nil && !art.failed {
		base = art.tint
	}
	beam := base.Mix(ui.Hex("#9ca3ff"), .28).Mix(white, .15)
	counter := base.Mix(ui.Hex("#ff9abc"), .46)
	dark := base.Mix(ui.Hex("#0a0a17"), .89)
	pad := size * .136
	rtl := c.Direction() == ui.RightToLeft
	ui.Box(c.Key("prism-stage")).Fill().PassThrough().Radius(max(9, size*.047)).
		Clip().Background(dark).
		Border(.7, beam.Alpha(.51)).
		Shadow(0, 20, 42, -14, dark.Alpha(.85)).Children(func() {
		ui.Box(c.Key("prism-light")).Absolute().Top(0).Left(0).Bottom(0).Right(0).PassThrough().
			Draw(func(p *ui.Painter, r ui.Rect) {
				x := func(v float32) float32 {
					if rtl {
						v = 1 - v
					}
					return r.X + v*r.W
				}
				y := func(v float32) float32 { return r.Y + v*r.H }
				facet := func(color ui.Color, pts ...float32) {
					path := (&ui.Path{}).MoveTo(x(pts[0]), y(pts[1]))
					for i := 2; i < len(pts); i += 2 {
						path.LineTo(x(pts[i]), y(pts[i+1]))
					}
					p.FillPath(path.Close(), color)
				}
				// Wide soft spill first; narrow facets carry the direction of light.
				glowX := float32(.73)
				if rtl {
					glowX = .27
				}
				p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: glowX, Y: .31}, Radius: size * .92,
					Stops: []ui.GradientStop{{Color: counter.Alpha(.51), At: 0}, {Color: beam.Alpha(.17), At: .65}, {Color: ui.Transparent, At: 1}}}, 0)
				facet(counter.Alpha(.28), 0, .80, .40, 0, .87, 0, .25, 1, 0, 1)
				facet(beam.Alpha(.38), 0, 1, .61, 0, .69, 0, .15, 1)
				facet(beam.Alpha(.63), 0, .94, .61, 0, .625, 0, .027, 1, 0, 1)
				facet(counter.Alpha(.54), 1, .04, 1, .47, .55, 1, .29, 1)
				facet(white.Alpha(.32), 1, .31, 1, .324, .53, 1, .513, 1)
				facet(dark.Alpha(.6), 0, 0, .40, 0, 0, .48)
			})

		ui.Box(c.Key("prism-slide")).Absolute().Top(pad).Left(pad).Bottom(pad).Right(pad).
			Radius(max(3, size*.019)).Clip().PassThrough().Border(1, white.Alpha(.47)).
			Background(dark).Shadow(0, 9, 24, 0, dark.Alpha(.92)).Children(func() {
			if img := bitmap(art); img != nil {
				ui.Image(c, img).Fill().Fit(ui.Contain).Opacity(in).PassThrough()
			} else {
				ui.Box(c).Fill().Center().Children(func() {
					ui.Icon(c, iconPrismMode).Size(size*.22, size*.22).TextColor(beam)
				})
			}
		})
	})
}
