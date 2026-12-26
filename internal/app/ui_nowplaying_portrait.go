package app

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const (
	artworkGlowMode     = "artwork-glow"
	mainWindowMinWidth  = 880
	mainWindowMinHeight = 580
	portraitMinWidth    = 350
	portraitEnterWidth  = 675
	portraitExitWidth   = 715
	portraitGlowFPS     = 90
)

func portraitForWidth(w float32, was bool) bool {
	if was {
		return w < portraitExitWidth
	}
	return w <= portraitEnterWidth
}

func (a *app) portraitAvailable() bool {
	tr := a.pl.Current()
	return tr != nil && !tr.Episode && (a.npPane == paneLyrics || a.npPane == paneMaterialCover) && !a.theater() &&
		!(a.pl.ShowsVideo() && a.mvPage() != nil)
}

type verticalPlayerWindow interface {
	IsFullScreen() bool
	SetFullScreen(bool)
	IsMaximized() bool
	Maximize()
	Unmaximize()
	ContentBounds() mygo.Rectangle
	SetContentBounds(mygo.Rectangle)
	SetContentSize(int, int)
}

type verticalPlayerSize struct {
	pending, wasMaximized bool
	before                mygo.Rectangle
}

// A menu selection resizes the native window itself, never a second window
// or a strip with empty sidebars. A manual resize doesn't overwrite the
// size to restore after leaving the mode.
func (v *verticalPlayerSize) sync(win verticalPlayerWindow, selected bool) bool {
	if !selected {
		v.pending = false
		if v.before.Width == 0 {
			return false
		}
		before, wasMaximized := v.before, v.wasMaximized
		v.before, v.wasMaximized = mygo.Rectangle{}, false
		win.SetContentBounds(before)
		if wasMaximized {
			win.Maximize()
		}
		return true
	}
	if !v.pending {
		return false
	}
	if win.IsFullScreen() {
		win.SetFullScreen(false)
		return true
	}
	if win.IsMaximized() {
		v.wasMaximized = true
		win.Unmaximize()
	}
	b := win.ContentBounds()
	if b.Width <= 0 || b.Height <= 0 {
		return false
	}
	v.pending = false
	if v.before.Width == 0 {
		v.before = b
		v.before.Width = max(mainWindowMinWidth, b.Width)
		v.before.Height = max(mainWindowMinHeight, b.Height)
	}
	win.SetContentSize(392, min(780, max(mainWindowMinHeight, b.Height)))
	return true
}

// Only the main Now Playing lyrics view can make the window phone-width.
func (a *app) syncPortraitMinimum(open bool) {
	if a.win == nil {
		return
	}
	allow := open && a.portraitAvailable()
	minChanged := allow != a.portraitMinimum
	if minChanged {
		a.portraitMinimum = allow
		width := mainWindowMinWidth
		if allow {
			width = portraitMinWidth
		}
		a.win.SetMinimumSize(width, mainWindowMinHeight)
	}
	if a.verticalPlayer.sync(a.win, allow && a.settings.LyricsVisualizer == artworkGlowMode) {
		return
	}
	if !allow && minChanged && !a.win.IsFullScreen() {
		if w, h := a.win.ContentSize(); w > 0 && w < mainWindowMinWidth {
			a.win.SetContentSize(mainWindowMinWidth, max(mainWindowMinHeight, h))
		}
	}
}

func (a *app) portraitActive(w float32) bool {
	compact := a.portraitAvailable() && portraitForWidth(w, a.portraitCompact)
	a.portraitCompact = compact
	return a.portraitAvailable() && (compact || a.settings.LyricsVisualizer == artworkGlowMode)
}

// One soft superellipse, not particles or an animated backdrop blur. The
// continuous curvature and moving highlight leave the type in sharp focus.
const portraitGlowSource = `package main
var Phase float
var Ink vec4
var Halo vec4
func Fragment(dst vec4, pos vec2) vec4 {
	uv := pos / rectSize()
	t := Phase
	angle := 0.26 + 0.31*sin(t*0.8)
	p := (uv - vec2(0.49 + 0.19*sin(t*0.69), 0.46 + 0.21*cos(t*0.52))) / vec2(0.38, 0.45)
	q := abs(vec2(p.x*cos(angle)-p.y*sin(angle), p.x*sin(angle)+p.y*cos(angle)))
	q *= q
	d := sqrt(sqrt(q.x*q.x + q.y*q.y))
	body := 1.0 - smoothstep(0.27, 1.24, d)
	rim := (1.0 - smoothstep(0.0, 0.46, abs(d-0.8))) * (0.28 + 0.72*(1.0-uv.y))
	edge := smoothstep(0.0, 0.17, uv.x) * (1.0-smoothstep(0.84, 1.0, uv.x)) * smoothstep(0.0, 0.18, uv.y) * (1.0-smoothstep(0.83, 1.0, uv.y))
	a := (body*0.50 + rim*0.19)*edge
	return vec4(mix(Ink.rgb, Halo.rgb, 0.38 + 0.46*rim)*a, a)
}
`

var portraitGlowShader = sync.OnceValue(func() *shader.Shader { return shader.MustCompile(portraitGlowSource) })
var portraitMove = ui.Animation{Spring: ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.04}}

type portraitGlowCache struct {
	canvas              *ui.Canvas
	c1, c2              ui.Color
	phase, paintedPhase float32
	last                time.Time
	paintedGPU          bool
}

func (g *portraitGlowCache) draw(p *ui.Painter, r ui.Rect, c1, c2 ui.Color, move, reduced, gpu bool) {
	now := p.Now()
	if reduced {
		g.phase = 0
	}
	animating := gpu && move && !reduced
	if animating && !g.last.IsZero() {
		g.phase += float32(math.Min(math.Max(now.Sub(g.last).Seconds(), 0), 0.08)) * 0.8
	}
	g.last = now
	w, h := max(1, int(r.W)/4), max(1, int(r.H)/4)
	if g.canvas != nil {
		if cw, ch := g.canvas.Size(); cw != w || ch != h {
			g.canvas = nil
		}
	}
	// Pace at the window's evenly spaced display rate. An independent elapsed
	// gate would skip every other paint on a 120 Hz display at a 90 fps target.
	repaint := g.canvas == nil || g.c1 != c1 || g.c2 != c2 || g.paintedGPU != gpu ||
		(gpu && (animating || reduced) && g.paintedPhase != g.phase)
	if repaint {
		if g.canvas == nil {
			g.canvas = ui.NewCanvas(w, h)
		}
		g.c1, g.c2, g.paintedGPU, g.paintedPhase = c1, c2, gpu, g.phase
		g.canvas.Draw(p, func(cp *ui.Painter) {
			box := ui.Rect{W: float32(w), H: float32(h)}
			if gpu {
				portraitGlowShader().Draw(cp, box, shader.Options{Uniforms: map[string]any{
					"Phase": g.phase, "Ink": c1, "Halo": c2,
				}})
			} else {
				cp.FillRadialGradient(box, ui.RadialGradient{Center: ui.Point{X: .5, Y: .46}, Radius: float32(max(w, h)) * .57,
					Stops: []ui.GradientStop{{Color: c1.Alpha(.48), At: 0}, {Color: c2.Alpha(0), At: 1}}, Oklab: true}, 0)
			}
		})
	}
	p.Image(g.canvas.Bitmap(), r, ui.FillBox)
	if animating {
		p.AnimationFrameRate(portraitGlowFPS)
	}
}

// The art is painted taller than its layout slot. Lyrics begin inside the
// tail of the fade, so neither the art nor the text sits in a separate card.
func artworkGlowGeometry(side, height float32) (hero, lyricTop float32) {
	hero = min(side, height*.53)
	lyricTop = min(hero*.83+13, height*.425)
	return
}

// An optional visualizer at any size; automatic below the portrait breakpoint.
// Hover controls float over the art rather than reflowing the synced lyrics.
func (a *app) nowPlayingPortrait(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	prefs := c.Preferences()
	visible := !c.WindowHidden()
	contrast := prefs.HighContrast
	side := w
	hero, lyricTop := artworkGlowGeometry(side, h)
	controlsInset := min(18, max(12, side*.04))
	pal := tintPalette(tint)
	if art != nil && art.pal != nil {
		pal = *art.pal
	}
	_, glow := fogColors(pal.c1, pal)
	_, halo := fogColors(pal.c2, pal)
	dark := ui.Hex("#090c12")
	bed := glow.Mix(dark, .57)
	base := halo.Mix(dark, .79)
	if contrast {
		base, bed = ui.Hex("#08090b"), ui.Hex("#08090b")
	}
	ui.Row(c.Key("portrait-align")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Justify(ui.Center).AlignItems(ui.Stretch).
		Background(base.Mix(dark, .35)).Children(func() {
		column := ui.Column(c.Key("artwork-glow-view")).Width(side).FillHeight().Shrink(1).MinWidth(0).Clip().
			LinearGradient(ui.LinearGradient{Angle: 180, Oklab: true, Stops: []ui.GradientStop{
				{Color: bed, At: 0}, {Color: bed, At: .37},
				{Color: bed.Mix(base, .39), At: .69}, {Color: base, At: 1},
			}})

		if !prefs.ReduceMotion {
			column.Transition(ui.ElementTransition{Duration: 320 * time.Millisecond, Enter: &ui.Motion{Y: 10}})
		}
		column.Children(func() {
			// Match reading and keyboard order. The toolbar still paints and
			// receives hits above the album art and its window-drag surface.
			a.portraitTitleBar(c, bed, true)
			if !contrast {
				// The same atmosphere passes behind both the bottom of the
				// cover and the lyrics. No second blur, border, or background.
				ui.Box(c.Key("cover-lit-squircle")).Absolute().Left(0).Right(0).Top(lyricTop * .53).Bottom(0).PassThrough().
					Draw(func(p *ui.Painter, r ui.Rect) {
						a.portraitGlow.draw(p, r, glow, halo, visible && a.pl.Playing(), prefs.ReduceMotion, p.Accelerated())
					})
			}
			if bm := bitmap(art); bm != nil {
				photo := ui.Image(c.Key("album-art"), bm).Absolute().Top(0).Left(0).Right(0).Height(hero).
					Fit(ui.Cover).PassThrough().MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: white, At: 0}, {Color: white, At: .44},
					{Color: white.Alpha(.87), At: .59}, {Color: white.Alpha(.52), At: .75},
					{Color: white.Alpha(.14), At: .90}, {Color: ui.Transparent, At: 1},
				}})
				a.nowPlayingHero(c, tr, photo, ui.ElementTransition{})
			}
			chrome := ui.Column(c.Key("portrait-lyric-scroll")).Absolute().Top(lyricTop).Left(0).Right(0).Bottom(0).
				Padding(0, 7)
			if !contrast {
				chrome.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: ui.Transparent, At: 0}, {Color: white, At: .065},
					{Color: white, At: .92}, {Color: ui.Transparent, At: 1},
				}})
			}
			chrome.Children(func() { a.lyricsPane(c, tr, max(180, h-lyricTop)) })

			top := ui.Box(c.Key("portrait-art-interaction")).Absolute().Top(0).Left(0).Right(0).
				Height(lyricTop).DragWindow()
			over := top.Hovered()
			top.Children(func() {
				p := ui.Column(c.Key("portrait-hover-controls")).Absolute().Left(0).Right(0).Bottom(0).
					Padding(9, controlsInset, 5, controlsInset).Gap(1)
				if contrast || prefs.ReduceTransparency {
					p.Background(base)
				} else {
					// Fade outside the controls so the white title starts
					// over tint even on a near-white cover, without a hard seam
					// above the metadata or at the start of the lyrics.
					ink := bed.Mix(base, .65)
					p.Draw(func(p *ui.Painter, r ui.Rect) {
						r.Y -= 24
						r.H += 42
						p.FillGradient(r, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
							{Color: ink.Alpha(0), At: 0}, {Color: ink.Alpha(.81), At: .21},
							{Color: ink.Alpha(.84), At: .47}, {Color: ink.Alpha(.8), At: .82},
							{Color: ink.Alpha(0), At: 1},
						}}, 0)
					})
				}
				show := over || contrast || p.FocusWithin() || prefs.Pointer == ui.PointerCoarse || a.visualizerOpen || a.npSongMenuOpen
				if !show {
					p.PassThrough()
				}
				p.AnimatePose(ui.Pose{Y: portraitVisibilityOffset(show), Fade: portraitVisibilityFade(show)}, portraitMove).
					Children(func() { a.portraitTransport(c, tr, tint, glow, side) })
			})
		})
	})
}

func portraitVisibilityOffset(show bool) float32 {
	if show {
		return 0
	}
	return 7
}

func portraitVisibilityFade(show bool) float32 {
	if show {
		return 0
	}
	return 1
}

func (a *app) portraitTitleBar(c *ui.Context, tint ui.Color, fullWidth bool) {
	s, e := float32(0), float32(0)
	if fullWidth {
		s, e = c.TitleBar().Left, c.TitleBar().Right
	}
	if c.Direction() == ui.RightToLeft {
		s, e = e, s
	}
	bar := ui.Row(c.Key("portrait-toolbar")).Absolute().Top(0).Start(max(10, s+6)).End(max(10, e+6)).
		Height(max(42, topBar(c))).AlignItems(ui.Center).Gap(6).PassThrough().ZIndex(1)
	bar.Children(func() {
		group := ui.Row(c.Key("portrait-buttons")).Radius(999).PaddingX(3).AlignItems(ui.Center).
			Border(.6, white.Alpha(.22))
		if !c.Preferences().HighContrast && a.settings.GlassIntensity > 0 {
			group.Material((glass.Glass{Style: glass.Regular, Tint: tint.Alpha(.70)}).WithStrength(.35))
		} else {
			group.Background(tint.Mix(ui.Hex("#090c12"), .45).Alpha(.87))
		}
		group.Children(func() {
			back, _ := navChevrons(c)
			if iconButton(c.Key("portrait-back"), back, 17, white, l10n.T("Close Now Playing")).Clicked() {
				a.nowPlaying = false
			}
			a.visualizerSelector(c)
			a.lyricQuoteButton(c)
			a.sleepTimerButton(c)
		})
	})
}

func (a *app) portraitTransport(c *ui.Context, tr *spotify.Track, tint, accent ui.Color, width float32) {
	pl := a.pl
	ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Shrink(1).Gap(2).Children(func() {
			ui.Text(c, tr.Name).Direction(lyricDirection(tr.Name)).FillWidth().FontSize(15).
				FontWeight(750).TextAlign(ui.Start).SingleLine()
			a.artistLinks(c.Key("portrait-artist"), tr.Artists, 11, white.Alpha(.70), white)
		})
		a.likeButton(c.Key("portrait-like"), tr, 15, white.Alpha(.82))
		a.nowPlayingSongMenu(c.Key("portrait-more"), tr, 15, white.Alpha(.82), tint)
	})
	progress := accent.Mix(white, .60)
	ui.Row(c).Direction(ui.LeftToRight).FillWidth().Children(func() {
		a.scrubber(c.Key("portrait-scrub"), &a.npScrub, white.Alpha(.20), progress, 14, progress).Grow(1)
	})
	ui.Row(c).Direction(ui.LeftToRight).Children(func() {
		ui.Text(c, clock(pl.Position())).FontSize(10).FontFeatures("tnum").TextColor(white.Alpha(.63))
		ui.Spacer(c)
		ui.Text(c, "-"+clock(max(0, pl.Duration()-pl.Position()))).FontSize(10).FontFeatures("tnum").TextColor(white.Alpha(.63))
	})
	a.transport(c, white, white.Alpha(.57), progress, 22)
	ui.Row(c.Key("vertical-volume-row")).FillWidth().Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		a.volumeSlider(c.Key("vertical-volume"), white.Alpha(.79), white.Alpha(.21), min(142, max(84, width*.3)))
	})
}
