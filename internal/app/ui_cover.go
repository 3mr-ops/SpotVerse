package app

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The cover of Now Playing is a thing to touch. It tilts toward the
// pointer in depth, a glare following the pointer over it as light over a
// card held up. Dragged or swiped across, it swings as it goes, and flung
// far enough it flies off: to the left for the next song, to the right
// for the one before, and the new cover comes in from the other side. A
// fling too weak springs back. Another song played by the buttons, the
// keys or the queue slides in the same way, the cover before sliding off.
// Asked for less motion, it neither tilts nor swings, and a song coming
// fades in over the one going.

// coverState is the cover as the pointer and the trackpad move it.
type coverState struct {
	off   ui.Point // where Draggable rests it, from its place
	gen   int      // counts the flings, each cover after one a new element
	flung int      // 1 flying off for the next song, -1 for the one before
	enter float32  // where the next cover comes in from, 0 for none
	// A trackpad's swipe: how far it has gone, when it last moved, and
	// whether it was decided, the momentum after it swallowed.
	swipe   float32
	swipeAt time.Time
	decided bool
	// The song the cover shows, where it is in the play order, and where
	// its cover goes as another comes (exit).
	track string
	at    int
	exit  *ui.Motion
}

type coverKey struct {
	id  string
	gen int
}

// glareSource paints the glare as the shadow of a point, grown by Core
// and blurred by Sigma, would be: the blur of a square Core from Center
// each way. It rounds the cover's corners itself, where a clip would be
// rasterized anew each frame the cover tilts in depth.
const glareSource = `package main

var Center vec2
var Core float
var Sigma float
var Alpha float

// erf approximates the error function, within 0.0002.
func erf(x float) float {
	x2 := x * x
	return sign(x) * sqrt(1.0-exp(-x2*(1.2732395+0.147*x2)/(1.0+0.147*x2)))
}

// spread is how much of a line of length 2*Core around 0, blurred, is at d.
func spread(d float) float {
	k := 0.70710678 / Sigma
	return 0.5 * (erf((d+Core)*k) - erf((d-Core)*k))
}

func Fragment(dst vec4, pos vec2) vec4 {
	d := pos - Center
	a := Alpha * spread(d.x) * spread(d.y)
	return vec4(a, a, a, a)
}
`

var glareShader = sync.OnceValue(func() *shader.Shader { return shader.MustCompile(glareSource) })

// coverSwing is how the cover goes to rest, or off.
var coverSwing = ui.Animation{Spring: ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: 0.18}}

// coverSlide is how a cover slides in, or off, as the song changes.
var coverSlide = ui.Animation{Spring: ui.SpringOptions{Duration: 520 * time.Millisecond, Bounce: 0.12}}

// swipeRest is how long a swipe is still before it is let go, for a
// trackpad that sends no momentum after it.
const swipeRest = 140 * time.Millisecond

// npCover shows the cover of tr, size across, which the pointer tilts,
// drags and flings.
func (a *app) npCover(c *ui.Context, tr *spotify.Track, art *artwork, size float32) {
	a.npCoverTreatment(c, tr, art, size, false)
}

// The Pixel standard faceplate frames its complete flat artwork, without
// changing the shared cover gestures or explicit record/deck treatments.
func (a *app) npCoverTreatment(c *ui.Context, tr *spotify.Track, art *artwork, size float32, containFlat bool) {
	cs, pl := &a.npCoverState, a.pl
	far := size * 1.5 // where a cover flies off to
	fling := func(dir int) {
		cs.flung = dir
		cs.off = ui.Point{X: -float32(dir) * far}
	}
	wrap := ui.Box(c.Key(coverKey{tr.ID, cs.gen})).Size(size, size).AlignSelf(ui.Center).Label(l10n.T("Album cover"))
	entering := cs.enter != 0
	if entering {
		// A new cover's first frame: it shows where it comes in from.
		cs.off, cs.enter = ui.Point{X: cs.enter}, 0
	}
	// Another song, not flung to, comes in from the side it is on in the
	// play order, and the cover before goes off the other way.
	var enter *ui.Motion
	if order, at := pl.PlayOrder(); cs.track != tr.ID {
		if cs.exit != nil && !entering {
			dir := float32(stepDir(cs.at, at, len(order)))
			// Its copy leaves from this frame on, which first knows the way.
			cs.exit.X = -dir * size * 0.5
			enter = &ui.Motion{X: dir * size * 0.5, Scale: 0.92}
		}
		cs.track, cs.at, cs.exit = tr.ID, at, &ui.Motion{Scale: 0.92}
	}
	exit := cs.exit
	if cs.flung != 0 {
		// Flown off already.
		exit = nil
	}
	wrap.Transition(ui.ElementTransition{Animation: &coverSlide, Colors: true, Enter: enter, Exit: exit})
	wrap.Draggable(&cs.off, ui.DraggableOptions{
		Axis: ui.Horizontal,
		Snap: func(p ui.Point) ui.Point {
			switch {
			case p.X < -size*0.4:
				fling(1)
			case p.X > size*0.4:
				fling(-1)
			default:
				return ui.Point{}
			}
			return cs.off
		},
		Animation: coverSwing,
	})
	if entering {
		cs.off = ui.Point{}
		c.AnimationFrame()
	}
	// Two fingers swiping across the trackpad move it as a drag does.
	wrap.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll || !ev.Precise || cs.flung != 0 {
			return false
		}
		if ev.Momentum {
			if cs.swipe != 0 {
				a.letSwipeGo(size, fling)
			}
			return cs.decided
		}
		if cs.swipe == 0 && math.Abs(float64(ev.DX)) <= math.Abs(float64(ev.DY)) {
			return false
		}
		cs.decided = false
		cs.swipe -= ev.DX
		cs.swipeAt = ev.Time
		cs.off = ui.Point{X: rubber(cs.swipe, size)}
		return true
	})
	if cs.swipe != 0 {
		if c.Now().Sub(cs.swipeAt) >= swipeRest {
			a.letSwipeGo(size, fling)
		} else {
			c.After(swipeRest)
		}
	}

	at := wrap.DragOffset()

	if cs.flung != 0 && math.Abs(float64(at.X)) >= float64(far)*0.97 {
		// Gone: the next cover comes in from the other side.
		dir := cs.flung
		cs.flung, cs.gen, cs.enter = 0, cs.gen+1, float32(dir)*far
		if dir > 0 {
			pl.Next()
		} else {
			pl.PrevTrack()
		}
	}

	// It tilts toward the pointer, and swings as it is dragged.
	if a.npPane != paneLyrics {
		wrap.ContextMenu(func(m *ui.Menu) {
			for _, option := range []struct{ style, label string }{
				{"", "Album cover"}, {"vinyl", "Vinyl record"}, {"disc", "Compact disc"},
			} {
				label := l10n.T(option.label)
				if option.style == a.settings.CoverStyle {
					label = "✓ " + label
				}
				if m.Item(label).Chosen() {
					a.settings.CoverStyle = option.style
					a.changed()
				}
			}
		})
	}
	style := a.settings.CoverStyle
	if a.npPane == paneLyrics {
		switch mode := a.lyricsVisualizerMode(); mode {
		case "", "album", "bars", "artwork-wash", deepGlassMode, materialDeckMode:
			style = ""
		case "turntable", "spectrum", "cassette", "vinyl", "disc", sleeveMode, prismMode:
			style = mode
		}
	}
	flat := style == ""
	over := wrap.Hovered()
	tx, ty := float32(0), float32(0)
	var ry, rx, shine, gx, gy float32
	if !c.Preferences().ReduceMotion {
		px, py, pointerOver := wrap.PointerPosition()
		if pointerOver && !wrap.Dragging() {
			tx = clamp1(px/size*2 - 1)
			ty = clamp1(py/size*2 - 1)
		}
		tilt := ui.Animation{Spring: ui.SpringOptions{Duration: 500 * time.Millisecond, Bounce: 0.2}}
		swing := clamp1(at.X/size) * 16

		ry = wrap.AnimateTo("ry", tx*7+swing, tilt)
		rx = wrap.AnimateTo("rx", -ty*7, tilt)
		if flat && !containFlat {
			shine = wrap.AnimateTo("shine", b2f(pointerOver), ui.Animation{Duration: 300 * time.Millisecond})
			gx = wrap.AnimateTo("gx", px, tilt)
			gy = wrap.AnimateTo("gy", py, tilt)
		}
	}
	if over || wrap.Dragging() {
		wrap.Cursor(ui.CursorGrab)
	}
	// Flying off, it fades.
	if f := float32(math.Abs(float64(at.X))) / far; f > 0.01 {
		wrap.Opacity(1 - 0.85*min(f, 1))
	}

	wrap.Children(func() {
		// The cover breathes: smaller while paused, a little nearer under
		// the pointer.
		scale := float32(1)
		if !pl.Playing() && !(containFlat && flat) {
			scale = 0.88
		}
		if over && !c.Preferences().ReduceMotion {
			scale *= 1.02
		}
		box := ui.Box(c).Fill()
		if flat && containFlat {
			box.Radius(8).Shadow(0, 8, 18, -6, ui.RGBA(0, 0, 0, 0.4))
		} else if flat {
			box.Radius(16).Shadow(0, 30, 60, -12, ui.RGBA(0, 0, 0, 0.55))
		} else if style == "vinyl" || style == "disc" {
			box.Radius(size/2).Shadow(0, 8, 24, -5, ui.RGBA(0, 0, 0, 0.31))
		}
		if math.Abs(float64(rx))+math.Abs(float64(ry)) > 0.05 {
			// In depth only while tilted: flat, it draws as an image does.
			box.RotateX(rx).RotateY(ry).Perspective(900)
		}
		box.AnimatePose(ui.Pose{Scale: scale}, ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond, Bounce: 0.25}})
		in := artIn(box, bitmap(art))
		if flat && in < 1 {
			box.Background(white.Alpha(0.08))
		}
		box.Children(func() {
			if style == prismMode {
				nowPlayingPrism(c, art, size, in)
			} else if style == sleeveMode {
				nowPlayingSleeve(c, art, size, in, tr.Album.Name)
			} else if flat && containFlat {
				if bmp := bitmap(art); bmp != nil && in > 0 {
					ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).
						Fit(ui.Contain).Radius(8).Opacity(in).PassThrough().AccessHidden(true)
				}
			} else {
				a.styledCover(c, style, bitmap(art), size, in, true)
			}
			if flat && shine > 0.01 {
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
					glareShader().Draw(p, r, shader.Options{Radius: 16, Uniforms: map[string]any{
						"Center": [2]float32{gx, gy}, "Core": r.W * 0.16, "Sigma": r.W * 0.225, "Alpha": 0.26 * shine,
					}})
				})
			}
		})
	})
}

// recordCenterImage assumes a circular clip on its parent. The cover is
// cropped once by that clip; a second rounded mask at a fractional scale
// creates two antialiased edges and a visible pale seam.
func recordCenterImage(c *ui.Context, cover *ui.Bitmap, opacity float32) {
	if cover == nil || opacity <= 0 {
		return
	}
	img := ui.Image(c, cover).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Fit(ui.Cover).PassThrough().AccessHidden(true)
	if opacity < 1 {
		img.Opacity(opacity)
	}
}

const coverSpinFrame = time.Second / 60

func (a *app) scheduleCoverSpin(c *ui.Context) {
	// Playing is the requested state. Until a local or mirrored output
	// supplies a clock, Position is fixed. The playback change that attaches
	// the output already invalidates the view and restarts the motion.
	if a.pl.Playing() && a.pl.Ready() {
		c.After(coverSpinFrame)
	}
}

// styledCover keeps the album art and playback interactions in each presentation.
func (a *app) styledCover(c *ui.Context, style string, art *ui.Bitmap, size, in float32, track bool) {
	switch style {
	case "turntable":
		a.turntableCover(c, art, size, in, track)
	case "spectrum":
		ui.Box(c).Fill().Radius(10).Clip().Children(func() {
			artImage(c, art, 10, in)
			a.spectrumView(c, white, "mosaic", false)
		})
	case "cassette":
		a.vintageCassette(c, art, size, in, track)
	case "vinyl", "disc":
		disc := style == "disc"
		angle := float32(0)
		if track && !c.Preferences().ReduceMotion {
			period := 7400 * time.Millisecond
			if disc {
				period = 5200 * time.Millisecond
			}
			// Pointer events may redraw the cover faster than the rotation
			// timer. Keep the disc angle stable between rotation frames.
			position := a.pl.Position().Truncate(coverSpinFrame)
			angle = 360 * float32(position%period) / float32(period)
			a.scheduleCoverSpin(c)
		}
		// Cache the label, grooves, and reflections together. Spin and hover
		// transform the cached disc without rebuilding those layers each frame.
		record := ui.Box(c.Key(style)).Fill().Center().Clip().Cache().Rotate(angle)
		paintFace := func(record ui.Element) {
			if disc {
				hub := size * .125
				record.MaskRadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.5}, Radius: size / 2, Stops: []ui.GradientStop{
					{Color: ui.Transparent, At: hub/size - 0.002},
					{Color: white, At: hub/size + 0.002},
					{Color: white, At: 1},
				}})
			}
			record.Draw(func(p *ui.Painter, r ui.Rect) {
				outer, groove := ui.Hex("#111117"), ui.Hex("#292932")
				if disc {
					p.FillConicGradient(r, ui.ConicGradient{Center: ui.Point{X: 0.5, Y: 0.5}, Stops: []ui.GradientStop{
						{Color: ui.Hex("#a6afb9"), At: 0}, {Color: ui.Hex("#eef5ff"), At: 0.13},
						{Color: ui.Hex("#b7cfec"), At: 0.23}, {Color: ui.Hex("#c6b8dc"), At: 0.30},
						{Color: ui.Hex("#a5adb5"), At: 0.47}, {Color: ui.Hex("#f9f9ff"), At: 0.60},
						{Color: ui.Hex("#b6dce1"), At: 0.70}, {Color: ui.Hex("#e2d9bf"), At: 0.80},
						{Color: ui.Hex("#a6afb9"), At: 1},
					}}, r.W/2)
					groove = ui.Hex("#d5def3").Alpha(0.65)
				} else {
					p.Fill(r, outer, r.W/2)
				}
				rings := 13
				if disc {
					rings = 3
				}
				for i := 1; i < rings; i++ {
					inset := r.W * float32(i) * 0.017
					p.Stroke(ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset},
						groove, (r.W-2*inset)/2, 1)
				}
			}).Children(func() {
				label := size * 0.48
				if disc {
					label = size * 0.63
				}
				ui.Box(c).Size(label, label).Radius(label / 2).Clip().Background(ui.Hex("#353842")).
					Children(func() {
						if disc {
							artImage(c, art, label/2, in)
						} else {
							recordCenterImage(c, art, in)
						}
					})
				if disc {
					ring := size * 0.23
					ui.Box(c).Absolute().Left((size-ring)/2).Top((size-ring)/2).Size(ring, ring).
						Radius(ring/2).Background(ui.Hex("#cdd8e1").Alpha(0.35)).Border(1, white.Alpha(0.65))
				} else {
					// The dark spindle impression doesn't sample the backdrop.
					// It stays circular and ring-free as the face turns.
					hole := size * .023
					ui.Box(c.Key("vinyl-center")).Absolute().Left((size-hole)/2).Top((size-hole)/2).
						Size(hole, hole).Radius(hole / 2).Background(ui.Hex("#17191d")).PassThrough().AccessHidden(true)
				}
			})
		}
		if disc {
			// Cache the spindle cutout with the CD face. On the rotating
			// element the mask clips the cached image again on every frame.
			record.Children(func() { paintFace(ui.Box(c.Key("disc-face")).Fill().Center()) })
			return
		}
		paintFace(record)
	default:
		artImage(c, art, 16, in)
	}
}

var turntableTint = sync.OnceValue(func() *shader.Shader {
	return shader.MustCompile(`package main
var Tint vec3
func LayerEffect(pos vec2) vec4 {
	pixel := layerSample(pos)
	pink := smoothstep(0.018, 0.13, pixel.r - pixel.g)
	light := dot(pixel.rgb, vec3(0.25, 0.60, 0.15))
	metal := mix(vec3(light), Tint * (0.32 + light * 0.82), 0.62)
	return vec4(mix(pixel.rgb, metal * pixel.a, pink), pixel.a)
}
`)
})

func (a *app) turntableCover(c *ui.Context, art *ui.Bitmap, size, in float32, track bool) {
	ui.Box(c).Fill().Direction(ui.LeftToRight).Children(func() {
		deck := ui.Image(c.Key("deck"), turntableBitmap()).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Contain).Cache()
		if track {
			accent := a.turntableAccent
			if accent == (ui.Color{}) {
				accent = ui.Hex("#D69BAA")
			}
			if art != nil {
				accent = a.trackAccent(a.pl.Current(), accent)
				a.turntableAccent = accent
			}
			accent = deck.AnimateColor("deck-tint", accent, ui.Animation{Duration: 320 * time.Millisecond})
			deck.Effect(a.turntableTintEffect.forColor(turntableTint(), accent))
		}
		if turntableRecordBitmap() != nil {
			const period = 7400 * time.Millisecond
			angle := float32(0)
			if track && !c.Preferences().ReduceMotion {
				angle = float32(a.pl.Position()%period) * 360 / float32(period)
				a.scheduleCoverSpin(c)
			}
			label := size * 0.286
			record := size * 2 * platterRadius
			ui.Box(c.Key("platter-record")).Absolute().Left(size*platterX-record/2).Top(size*platterY-record/2).
				Size(record, record).Cache().Rotate(angle).Children(func() {
				ui.Image(c, turntableRecordBitmap()).Absolute().Top(0).Left(0).Right(0).Bottom(0)
			})
			if art != nil {
				ui.Image(c.Key("platter-label"), art).Absolute().Left(size*platterX-label/2).Top(size*platterY-label/2).
					Size(label, label).Fit(ui.Cover).Radius(label / 2).Rotate(angle).Opacity(in)
			}
			spindle := size * 0.015
			ui.Box(c).Absolute().Left(size*platterX-spindle/2).Top(size*platterY-spindle/2).
				Size(spindle, spindle).Radius(spindle / 2).Background(ui.Hex("#B6B4AE"))
		}
		if asset := turntableArmBitmap(); asset != nil {
			w, h := asset.Size()
			height := size * 0.76
			width := height * float32(w) / float32(h)
			arm := ui.Image(c.Key("tonearm"), asset).Absolute().
				Left(size*0.862-width*0.51).Top(size*0.237-height*0.20).
				Size(width, height).TransformOrigin(0.51, 0.20)
			rotation := float32(-10)
			if track && a.pl.Playing() {
				rotation = 26
			}
			if c.Preferences().ReduceMotion {
				arm.Rotate(rotation)
			} else {
				arm.AnimatePose(ui.Pose{Rotate: rotation}, ui.Animation{Duration: 550 * time.Millisecond})
			}
		}
	})
}

// letSwipeGo ends a trackpad's swipe: flung if it went far enough,
// springing back if not.
func (a *app) letSwipeGo(size float32, fling func(int)) {
	cs := &a.npCoverState
	switch {
	case cs.swipe < -size*0.3:
		fling(1)
	case cs.swipe > size*0.3:
		fling(-1)
	default:
		cs.off = ui.Point{}
	}
	cs.swipe, cs.decided = 0, true
}

// stepDir tells which way the play order went from from to to, of n
// songs: 1 on, -1 back, around its end as Next and Prev go.
func stepDir(from, to, n int) int {
	switch {
	case n > 2 && from == n-1 && to == 0:
		return 1
	case n > 2 && from == 0 && to == n-1:
		return -1
	case to < from:
		return -1
	}
	return 1
}

// rubber holds a swipe's travel back past where it would fling, as a
// drag past an edge.
func rubber(d, size float32) float32 {
	return ui.Rubberband(d, -size*0.5, size*0.5, size)
}

func clamp1(v float32) float32 { return max(-1, min(v, 1)) }
