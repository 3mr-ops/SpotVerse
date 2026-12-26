package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

const settingsPreviewSettle = 240 * time.Millisecond

type settingsPreviewMotion struct {
	started, clickedUntil, settling, resumed time.Time
	released                                 time.Duration
	releaseWeight, resumeWeight              float32
}

type settingsPreviewFrame struct {
	elapsed time.Duration
	weight  float32
	redraw  bool
}

func (m settingsPreviewMotion) activeWeight(now time.Time) float32 {
	if m.resumed.IsZero() {
		return 1
	}
	t := coverPreviewEase(float32(now.Sub(m.resumed)) / float32(settingsPreviewSettle))
	return m.resumeWeight + (1-m.resumeWeight)*t
}

func (m *settingsPreviewMotion) frame(now time.Time, hover, still bool) settingsPreviewFrame {
	if still {
		*m = settingsPreviewMotion{}
		return settingsPreviewFrame{}
	}
	if hover || now.Before(m.clickedUntil) {
		if m.started.IsZero() {
			m.started = now
		} else if !m.settling.IsZero() {
			// Resume the frozen phase and fade from its current weight on a quick re-entry.
			progress := coverPreviewEase(float32(now.Sub(m.settling)) / float32(settingsPreviewSettle))
			m.resumed, m.resumeWeight = now, m.releaseWeight*(1-progress)
			m.started = now.Add(-m.released)
		}
		m.settling = time.Time{}
		return settingsPreviewFrame{elapsed: now.Sub(m.started), weight: m.activeWeight(now), redraw: true}
	}
	if m.started.IsZero() {
		return settingsPreviewFrame{}
	}
	if m.settling.IsZero() {
		m.settling = now
		m.released = max(0, now.Sub(m.started))
		m.releaseWeight = m.activeWeight(now)
	}
	progress := coverPreviewEase(float32(now.Sub(m.settling)) / float32(settingsPreviewSettle))
	if progress >= 1 {
		*m = settingsPreviewMotion{}
		return settingsPreviewFrame{}
	}
	return settingsPreviewFrame{elapsed: m.released, weight: m.releaseWeight * (1 - progress), redraw: true}
}

func (f settingsPreviewFrame) sweep() float32 {
	// Start at the idle sample with zero velocity and reverse gently rather than wrapping.
	phase := 2 * math.Pi * f.elapsed.Seconds() / 4
	return float32(0.5-0.5*math.Cos(phase)) * f.weight
}

// settingsEffectPreview uses the same effects as playback without starting
// a song. Hover plays the sample; an idle panel costs no animation frames.
func (a *app) settingsEffectPreview(c *ui.Context, effect string) {
	now := c.Now()
	p := a.pal
	label := l10n.T("Preview progress bar trail")
	if effect == "fog" {
		label = l10n.T("Preview fog background")
	}
	sample := ui.ButtonBase(c).Label(label).Size(146, 57).Shrink(0).Radius(8).Clip().Background(p.sidebar).
		Tooltip(l10n.T("Click or hover to preview"))
	index := 0
	if effect == "fog" {
		index = 1
	}
	motion := &a.settingsPreviews[index]
	still := c.Preferences().ReduceMotion || (effect == "fog" && a.settings.FogSpeed <= 0)
	if sample.Clicked() && !still {
		motion.clickedUntil = now.Add(5 * time.Second)
		a.settingsPreviews[1-index].clickedUntil = time.Time{}
	}
	hovered := sample.Hovered()
	pal := tintPalette(p.accent)
	pal.c2, pal.c3 = p.accent.Mix(ui.Hex("#B23CB4"), .60), p.accent.Mix(ui.Hex("#558CFC"), .60)
	if art := a.npArt; art != nil && art.pal != nil {
		pal = *art.pal
	}
	switch effect {
	case "trail":
		var wisps, restingWisps [smokeWisps]smokeWisp
		sample.Draw(func(draw *ui.Painter, r ui.Rect) {
			f := motion.frame(draw.Now(), hovered, still)
			at := .63 + .27*f.sweep()
			line := ui.Rect{X: r.X + 10, Y: r.Y + r.H*.67, W: r.W - 20, H: 4}
			draw.Fill(line, p.text.Alpha(.28), 2)
			played := line
			played.W *= at
			draw.FillGradient(played, ui.LinearGradient{Angle: 90, Oklab: true, From: p.accent.Alpha(.30), To: p.accent}, 2)
			head, cy := line.X+played.W, line.Y+2
			// Fixed rest phase ensures changing a setting or repainting elsewhere doesn't move the sample.
			rest := time.Unix(1, 770_000_000)
			if f.weight < 1 {
				drawSmoke(draw, &restingWisps, head, cy, rest, .45, p.accent, 1-f.weight)
			}
			if f.weight > 0 {
				drawSmoke(draw, &wisps, head, cy, rest.Add(f.elapsed), .45, p.accent, f.weight)
			}
			draw.Shadow(ui.Rect{X: head, Y: cy}, 0, 0, 0, 12, 3, p.accent)
			draw.Fill(ui.Rect{X: head - 2.5, Y: cy - 2.5, W: 5, H: 5}, white.Mix(p.accent, .15), 2.5)
			if f.redraw {
				draw.AnimationFrameRate(activePaintFPS)
			}
		})
	case "fog":
		pace := float32(a.settings.FogSpeed)
		sample.Draw(func(draw *ui.Painter, r ui.Rect) {
			f := motion.frame(draw.Now(), hovered, still)
			drawFogWithRadius(draw, r, pal, 1.7+pace*3*f.sweep(), .38, false, 8)
			if f.redraw {
				draw.After(time.Second / 24)
			}
		})
		sample.Children(func() {
			ui.Row(c).Absolute().Left(9).Right(9).Top(10).Bottom(10).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(32, 32).Shrink(0).Radius(5).LinearGradient(ui.LinearGradient{Angle: 145, From: pal.c1, To: pal.c2}).
					Center().Children(func() { identityIcon(c, iconPlay).Size(12, 12).TextColor(white) })
				ui.Column(c).Grow(1).Gap(3).Children(func() {
					ui.Text(c, l10n.T("Now Playing")).FontSize(10).FontWeight(650).TextColor(white).SingleLine()
					ui.Box(c).Width(48).Height(2).Radius(1).Background(white.Alpha(.6))
				})
			})
		})
	}
}

const settingsTwoColumnWidth float32 = 780

var (
	iconSparkleSettings  = strokeIcon(`<path d="M12 2l2.4 6.6L21 11l-6.6 2.4L12 20l-2.4-6.6L3 11l6.6-2.4L12 2zM20 17v4m-2-2h4"/>`)
	iconTuneSettings     = strokeIcon(`<path d="M4 7h16M4 17h16"/><circle cx="9" cy="7" r="2" fill="currentColor"/><circle cx="15" cy="17" r="2" fill="currentColor"/>`)
	iconDatabaseSettings = strokeIcon(`<ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/>`)
	iconInfoSettings     = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 11v5m0-8h.01"/>`)
	iconKeyboardSettings = strokeIcon(`<rect x="3" y="6" width="18" height="12" rx="2"/><path d="M7 10h.01m3 0h.01m4 0h.01m3 0h.01M7 14h.01m3 0h4m3 0h.01"/>`)
)

func (a *app) settingsGlassPreview(c *ui.Context) {
	p := a.pal
	strength := float32(min(1, max(0, a.settings.GlassIntensity)))
	var cover *ui.Bitmap
	if a.art != nil && a.pl != nil {
		if tr := a.pl.Current(); tr != nil && tr.Album.PicURL != "" {
			pixels := artPixels(max(300, min(440, a.settingsContentWidth(c))), c.PixelScale())
			cover = bitmap(a.art.getCover(tr.Album.PicURL, pixels, false))
		}
	}
	ui.Column(c).Padding(3, 14, 11, 14).Gap(5).Children(func() {
		ui.Box(c.Key("glass-sample")).FillWidth().MinWidth(0).Height(88).Radius(11).Clip().
			Label(l10n.T("Glass preview")).Children(func() {
			if cover != nil {
				ui.Image(c, cover).Absolute().Top(0).Bottom(0).Left(0).Right(0).Fit(ui.Cover)
				ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).
					LinearGradient(ui.LinearGradient{Angle: 126, From: ui.Hex("#0C1029").Alpha(.28), To: ui.Hex("#251330").Alpha(.13)})
			} else {
				ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Draw(func(draw *ui.Painter, r ui.Rect) {
					draw.FillGradient(r, ui.LinearGradient{Angle: 128, From: ui.Hex("#11203E"), To: ui.Hex("#35234D"), Oklab: true}, 0)
					glow := func(x, y, radius float32, color ui.Color) {
						draw.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: x, Y: y}, Radius: radius, Oklab: true,
							Stops: []ui.GradientStop{{Color: color, At: 0}, {Color: color.Alpha(0), At: 1}}}, 0)
					}
					cool := ui.Hex("#49CBE5").Mix(p.accent, .20)
					warm := ui.Hex("#EF7A97").Mix(p.accent, .18)
					glow(.17, .18, 112, cool.Alpha(.72))
					glow(.78, .89, 142, warm.Alpha(.74))
					// Offset, soft-edged orbs give refraction a nearby edge
					// to bend even without a current album.
					orb := func(cx, cy, size float32, color ui.Color) {
						disc := ui.Rect{X: r.X + r.W*cx - size/2, Y: r.Y + r.H*cy - size/2, W: size, H: size}
						draw.FillGradient(disc, ui.LinearGradient{Angle: 150, Oklab: true,
							From: color.Mix(white, .40).Alpha(.90), To: color.Mix(ui.Hex("#272049"), .30).Alpha(.92)}, size/2)
					}
					orb(.27, .40, 75, cool)
					orb(.73, .65, 93, warm)
				})
			}
			pane := ui.Box(c).Absolute().Top(7).Bottom(7).Left(15).Right(15).Radius(17).
				Border(1, white.Alpha(.24+.22*strength)).PassThrough()
			if strength > 0 {
				pane.Material(a.liquidGlass(p.bg))
			}
		})
		ui.Text(c, l10n.T("Current intensity")).FontSize(11).FontWeight(550).TextColor(p.text).PaddingX(2)
	})
}
