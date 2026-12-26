package app

import "github.com/egoist/mygo/ui"

// carbonCoverFrost uses the cached entire cover, never the cropped foreground.
func carbonCoverFrost(c *ui.Context, art *artwork, bed ui.Color, split bool) {
	prefs := c.Preferences()
	if backdrop(art) == nil || prefs.HighContrast || prefs.ReduceTransparency {
		return
	}
	angle := float32(90)
	if c.Direction() == ui.RightToLeft {
		angle = 270
	}
	stops := []ui.GradientStop{
		{Color: bed.Alpha(.86), At: 0},
		{Color: bed.Alpha(.80), At: .25},
		{Color: bed.Alpha(.66), At: .44},
		{Color: bed.Alpha(.38), At: .67},
		{Color: bed.Alpha(.15), At: 1},
	}
	fit := ui.FillBox // Whole cover, including the edges, stretched behind the lyrics.
	if !split {
		angle, fit = 180, ui.Cover
		stops = []ui.GradientStop{
			{Color: bed, At: 0},
			{Color: bed.Alpha(.62), At: .23},
			{Color: bed.Alpha(.10), At: .64},
			{Color: bed.Alpha(.92), At: 1},
		}
	}
	ui.Box(c.Key("cover-frost")).Absolute().Start(0).End(0).Top(0).Bottom(0).
		PassThrough().AccessHidden(true).Children(func() {
		ui.Image(c.Key("blur"), backdrop(art)).Absolute().Start(0).End(0).Top(0).Bottom(0).
			Fit(fit).Opacity(.83).PassThrough()
		if split {
			if w, _ := c.Size(); bitmap(art) != nil && w >= 900 {
				w, h := c.Size()
				radius := min(w*.29, h*.49)
				field := ui.Box(c.Key("artwork-echo")).Absolute().End(0).Top(0).Bottom(0).
					Width(w * .55).PassThrough().
					MaskRadialGradient(ui.RadialGradient{Center: ui.Point{X: .50, Y: .48}, Radius: radius,
						Stops: []ui.GradientStop{
							{Color: white.Alpha(.79), At: 0},
							{Color: white.Alpha(.55), At: .46},
							{Color: white.Alpha(.16), At: .75},
							{Color: ui.Transparent, At: 1},
						}})
				field.Children(func() {
					ui.Image(c.Key("soft-echo"), bitmap(art)).Absolute().Start(0).End(0).Top(0).Bottom(0).
						Fit(ui.FillBox).Blur(19).Cache().PassThrough()
				})
			}
			ui.Box(c.Key("backdrop-grain")).Absolute().Start(0).End(0).Top(0).Bottom(0).
				PassThrough().Draw(func(p *ui.Painter, r ui.Rect) { paintFrostedAppGrain(p, r, 0, .85) })
		}
		ui.Box(c.Key("wash")).Absolute().Start(0).End(0).Top(0).Bottom(0).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: angle, Stops: stops})
		if split {
			ui.Box(c.Key("edges")).Absolute().Start(0).End(0).Top(0).Bottom(0).PassThrough().
				LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: bed, At: 0},
					{Color: bed.Alpha(.03), At: .19},
					{Color: bed.Alpha(.06), At: .65},
					{Color: bed, At: 1},
				}})
		}
	})
}
