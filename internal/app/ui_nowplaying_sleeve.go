package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const sleeveMode = "album-sleeve"

var iconSleeveMode = strokeIcon(`<rect x="3" y="3" width="17" height="18" rx="2"/><path d="M7 7h9v8H7zM7 18h6m7-12h2v13"/>`)

// nowPlayingSleeve frames the existing original artwork like a printed sleeve.
// Its backing and soft light are static; only the normal cover gesture/track
// change and a short entrance move, so a stopped scene never drives a timer.
func nowPlayingSleeve(c *ui.Context, art *artwork, size, in float32, album string) {
	tint := ui.Hex("#8c86b8")
	if art != nil && !art.failed {
		tint = art.tint
	}
	paper := tint.Mix(ui.Hex("#f4ede3"), 0.88)
	light := paper.Mix(white, 0.38)
	ink := ui.Hex("#16151b")
	shadow := tint.Mix(ui.Hex("#101014"), 0.58)
	pad := max(3, size*0.053)
	drop := max(2, size*0.031)
	radius := max(2, size*0.026)
	rtl := c.Direction() == ui.RightToLeft

	ui.Box(c.Key("album-sleeve-art")).Fill().PassThrough().Children(func() {
		// All layers fit the original cover box; no layout shift or hit target.
		ui.Box(c.Key("sleeve-aura")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
			Draw(func(p *ui.Painter, r ui.Rect) {
				x := float32(0.35)
				if rtl {
					x = 1 - x
				}
				p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: x, Y: 0.43}, Radius: size * 0.65,
					Stops: []ui.GradientStop{{Color: tint.Alpha(0.46), At: 0}, {Color: tint.Alpha(0.16), At: 0.62}, {Color: ui.Transparent, At: 1}}}, 0)
			})
		ui.Box(c.Key("sleeve-backing")).Absolute().Top(drop*2).Bottom(0).Start(drop*2).End(0).
			Radius(radius).Background(shadow).Border(0.65, light.Alpha(0.26)).PassThrough()
		card := ui.Column(c.Key("sleeve-card")).Absolute().Top(drop).Bottom(drop).Start(drop).End(drop).
			Padding(pad).Gap(pad*.58).Radius(radius).Clip().PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 145, Stops: []ui.GradientStop{
				{Color: light, At: 0}, {Color: paper, At: .46}, {Color: paper.Mix(tint, .18), At: 1},
			}}).
			Border(0.75, white.Alpha(0.48)).
			Shadow(0, 15, 30, -10, ui.RGBA(0, 0, 0, .48))
		if !c.Preferences().ReduceMotion {
			card.Transition(ui.ElementTransition{Duration: 220 * time.Millisecond, Enter: &ui.Motion{Y: 3, Scale: 0.985}})
		}
		card.Children(func() {
			pocket := ui.Box(c.Key("sleeve-pocket")).Grow(1).FillWidth().MinHeight(0).
				Radius(max(2, radius*.45)).Clip().PassThrough().Background(shadow)
			pocket.Children(func() {
				if bitmap(art) == nil {
					ui.Box(c).Fill().Center().Children(func() {
						ui.Icon(c, iconSleeveMode).Size(size*.22, size*.22).TextColor(light.Alpha(.75))
					})
				}
				if art != nil && in > 0 && bitmap(art) != nil {
					// Letterbox to keep typography and frame edges from the
					// original sleeve intact rather than cropping its edges.
					ui.Image(c, bitmap(art)).Absolute().Top(0).Bottom(0).Left(0).Right(0).Fit(ui.Contain).
						Opacity(in).PassThrough()
				}
			})
			if size >= 145 {
				ui.Row(c.Key("sleeve-imprint")).Height(max(15, size*.075)).Gap(pad * .6).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(13, 3).Radius(1.5).Shrink(0).Background(shadow)
					ui.Text(c, album).Grow(1).MinWidth(0).SingleLine().FontSize(min(13, max(9, size*.043))).
						FontWeight(650).LetterSpacing(.15).TextColor(ink)
					ui.Box(c).Size(20, 1).Background(ink.Alpha(.42)).Shrink(0)
				})
			}
		})
	})
}
