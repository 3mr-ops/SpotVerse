package app

import (
	"cmp"
	"math"
	"runtime"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
)

// scrubState is a progress bar's own: the value dragged, while it is, and
// the levels of the music its smoke follows.
type scrubState struct {
	v float64
	// held is set while the pointer pressed on the bar is down, wherever
	// it has gone since: Pressed is false off the bar, which is thin.
	held   bool
	active bool // dragged since the last frame, to seek once let go
	level  barState
	wisps  [smokeWisps]smokeWisp
}

func secs(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// scrubber shows how far the track is, and seeks where it is dragged or
// clicked: the bar thickens under the pointer, and its knob shows. With a
// smoke color, the bar is a comet while music plays: what has played is a
// streak brightening to the playhead, which glows and trails smoke that
// rises and fades, thicker as the music is louder.
func (a *app) scrubber(c *ui.Context, st *scrubState, track, fill ui.Color, height float32, smoke ui.Color) ui.Element {
	return a.drawScrubber(c, st, track, fill, height, smoke, false)
}

func (a *app) drawScrubber(c *ui.Context, st *scrubState, track, fill ui.Color, height float32, smoke ui.Color, wave bool) ui.Element {
	return a.drawSeek(c, st, track, fill, height, smoke, wave, false)
}

// All visual treatments retain the same keyboard, drag, seek and idle timing.
func (a *app) drawSeek(c *ui.Context, st *scrubState, track, fill ui.Color, height float32, smoke ui.Color, wave, pixel bool) ui.Element {
	pl := a.pl
	dur := pl.Duration().Seconds()
	if !st.active && !st.held {
		st.v = pl.Position().Seconds()
	}
	s := ui.SliderBase(c, &st.v, 0, max(dur, 1)).Direction(ui.LeftToRight).Height(height).FocusRing(wave || pixel).Label(l10n.T("Playback position")).Cursor(ui.CursorPointer)
	// The press and its release come to the bar wherever the pointer is,
	// and go on to the slider, which follows the pointer.
	s.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			st.held = ev.Button == 0
		case ui.InputPointerUp:
			st.held = false
		}
		return false
	})
	pressed := st.held
	switch {
	case pressed:
		st.active = true
	case st.active:
		// Let go: there, but not right at the end, which would end the
		// song as it begins to play.
		st.active = false
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	case s.Changed():
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	}
	hot := s.Hovered() || pressed
	thick := float32(4)
	if hot {
		thick = 6
	}
	thick = s.AnimateTo("thick", thick, ui.Snappy)
	knob := float32(0)
	if hot {
		knob = 1
	}
	knob = s.AnimateTo("knob", knob, ui.Snappy)
	const y2kProgressBlocks = 26
	workstation := a.y2kActive()
	chrome := a.chromeActive() && !c.Preferences().HighContrast
	// The smoke settles when playback pauses or the user drags. With
	// reduced motion, only the ordinary progress fill needs repainting.
	smoking := float32(0)
	if !workstation && smoke.A > 0 && a.settings.Smoke && !c.Preferences().ReduceMotion && pl.Playing() && !pl.Loading() && !st.active {
		smoking = 1
	}
	smoking = s.AnimateTo("smoke", smoking, ui.Animation{Duration: 600 * time.Millisecond})
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		at := st.v
		if !st.active {
			at = pl.Position().Seconds()
		}
		frac := float32(0)
		if dur > 0 {
			frac = float32(min(1, max(0, at/dur)))
		}
		y := r.Y + (r.H-thick)/2
		head, cy := r.X+r.W*frac, r.Y+r.H/2
		pixelMarks := pixel && smoking <= 0.01
		if workstation {
			cell := r.W / y2kProgressBlocks
			end := float32(y2kProgressBlocks) * frac
			for i := 0; i < y2kProgressBlocks; i++ {
				x := r.X + float32(i)*cell
				block := ui.Rect{X: x, Y: y, W: max(0, cell-2), H: thick}
				p.Fill(block, track, 1)
				if portion := clamp01(end - float32(i)); portion > 0 {
					block.W *= portion
					p.Fill(block, fill, 1)
				}
			}
		} else if pixelMarks {
			drawPixelSeek(p, r, frac, track, fill, thick)
		} else if wave {
			drawMaterialSeek(p, r, frac, track, fill, thick)
		} else {
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
		}
		played := ui.Rect{X: r.X, Y: y, W: max(thick, head-r.X), H: thick}
		if smoking > 0.01 {
			// A streak of light, brightest at the head.
			if !wave {
				p.FillGradient(played, ui.LinearGradient{Angle: 90, Oklab: true,
					From: fill.Mix(smoke, smoking).Alpha(0.3), To: fill.Mix(smoke, 0.8*smoking)}, thick/2)
			}
			lv, live := pl.Levels()
			st.level.step(p.Now(), lv, live)
			bass := st.level.group(0, 6)
			drawSmoke(p, &st.wisps, head, cy, p.Now(), bass, smoke, smoking)
			// The glow of the head, swelling with the bass, and its core.
			glow := 9 + 8*bass
			p.Shadow(ui.Rect{X: head, Y: cy}, 0, 0, 0, glow, 2.5+2.5*bass, smoke.Alpha(0.95*smoking))
			core := thick * (1 + 0.25*bass)
			p.Fill(ui.Rect{X: head - core/2, Y: cy - core/2, W: core, H: core}, white.Mix(smoke, 0.15).Alpha(smoking), core/2)
		} else if chrome && !wave {
			p.FillGradient(played, chromePressedMetal, thick/2)
		} else if !wave && !pixelMarks && !workstation {
			p.Fill(played, fill, thick/2)
		}
		if knob > 0.01 {
			k := 12 * knob
			size := ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}
			if pixel {
				p.Fill(size, fill, 0)
			} else {
				p.Shadow(size, k/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.3))
				p.Fill(size, fill, k/2)
			}
		}
		switch {
		case smoking > 0.01 && (pl.Playing() || smoking < 1):
			p.AnimationFrameRate(activePaintFPS)
		case pl.Playing() && !st.active && dur > 0:
			// Again when the fill has moved a pixel of the screen, which
			// takes a good part of a second, rather than every frame.
			perPixel := dur / float64(r.W*p.Scale()) / pl.Rate()
			p.After(max(16*time.Millisecond, secs(perPixel)))
		}
	})
	return s
}

// Smoke from the playhead: wisps shed one after another, each drifting
// back along the bar and rising, growing and fading over its life. Where a
// wisp is follows from the time alone, so nothing is kept between frames.
const (
	smokeLife  = 1.4 // seconds
	smokeWisps = 36  // alive at once, at most
)

// drawSmoke draws the smoke of a playhead at (x, y) at now, thicker as
// loud (0 to 1) is higher, at opacity shown.
type smokeWisp struct {
	index  int64
	ready  bool
	random [5]float32
}

func drawSmoke(p *ui.Painter, wisps *[smokeWisps]smokeWisp, x, y float32, now time.Time, loud float32, color ui.Color, shown float32) {
	t := float64(now.UnixMilli()) / 1000
	interval := smokeLife / smokeWisps
	first := int64(math.Floor(t / interval))
	for j := range smokeWisps {
		k := first - int64(j)
		age := float32(t - float64(k)*interval)
		if age < 0 || age > smokeLife {
			continue
		}
		// A wisp of its own: how fast it drifts and rises, how it curls,
		// how large it grows. Quiet music sheds fewer of them.
		wisp := &wisps[uint64(k)%smokeWisps]
		if !wisp.ready || wisp.index != k {
			wisp.index, wisp.ready = k, true
			for i := range wisp.random {
				wisp.random[i] = lineRandom(float64(k), float64(i+1))
			}
		}
		r := &wisp.random
		if r[4] > 0.6+0.4*loud {
			continue
		}
		f := age / smokeLife
		wx := x - age*(12+22*r[0])
		wy := y - age*(12+18*r[1]) + float32(math.Sin(float64(age)*(2.5+2*float64(r[2]))+float64(r[3])*2*math.Pi))*6*f
		size := 3 + f*(12+10*r[3])
		alpha := 0.5 * float32(math.Pow(float64(1-f), 1.4)) * shown * (0.75 + 0.5*loud)
		p.Shadow(ui.Rect{X: wx, Y: wy}, 0, 0, 0, size, size*0.45, color.Alpha(alpha))
	}
}

// tickTimes redraws the view as the next second of the track begins, for
// the times shown.
func (a *app) tickTimes(c *ui.Context) {
	if a.pl.Playing() && a.pl.Ready() {
		pos := a.pl.Position()
		c.After(time.Duration(float64(time.Second-pos%time.Second)/a.pl.Rate()) + 10*time.Millisecond)
	}
}

// volumeButton is the speaker, which opens the volume in a popover above
// it, as an AppKit popover: a native slider standing up, the volume in
// percent over it. The wheel over the speaker turns it up and down
// without opening it.
func (a *app) volumeButton(c *ui.Context, color ui.Color) {
	b := iconButton(c.Key("volume-button"), volumeIcon(a.volume), 16, color, l10n.T("Volume"))
	if b.Clicked() {
		a.volumeOpen = !a.volumeOpen
	}
	b.HandleInput(func(ev ui.InputEvent) bool { return a.scrollVolume(ev) })
	pop := popoverColors(a.pal.dark)
	ui.PopoverBase(c.Key("volume-popover"), b, &a.volumeOpen, func(panel ui.Element) {
		const arrow = 7
		panel.AttachTo(b, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, arrow+3, 0).Width(52).Padding(11, 0, 12, 0).
			Radius(12).Background(pop.fill).Border(0.5, pop.edge).Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, 0.2)).
			AlignItems(ui.Center).Gap(8).Label(l10n.T("Volume")).
			TransformOrigin(0.5, 1).
			Transition(popoverTransition)
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			drawPopoverArrow(p, r.X+r.W/2, r.Y+r.H, arrow, pop.fill, pop.edge)
		})
		ui.Textf(c, "%d%%", int(a.volume*100+0.5)).FontSize(11).FontWeight(500).FontFeatures("tnum").TextColor(a.pal.muted)
		a.nativeVolumeSlider(c, pop)
	})
}

// drawPopoverArrow draws a downward arrow centered at cx along a popover's
// bottom edge (foot), bridged cleanly over its hairline border.
func drawPopoverArrow(p *ui.Painter, cx, foot, arrow float32, fill, edge ui.Color) {
	tip := (&ui.Path{}).
		MoveTo(cx-arrow-1, foot-1.5).
		LineTo(cx-arrow-1, foot).
		LineTo(cx-1.2, foot+arrow-1.2).
		QuadTo(cx, foot+arrow, cx+1.2, foot+arrow-1.2).
		LineTo(cx+arrow+1, foot).
		LineTo(cx+arrow+1, foot-1.5).
		Close()
	p.FillPath(tip, fill)
	stroke := (&ui.Path{}).
		MoveTo(cx-arrow-1, foot).
		LineTo(cx-1.2, foot+arrow-1.2).
		QuadTo(cx, foot+arrow, cx+1.2, foot+arrow-1.2).
		LineTo(cx+arrow+1, foot)
	p.StrokePath(stroke, 0.5, edge)
}

// popoverTransition is the pop-out entrance and quick shrink exit shared by
// the bar and Now Playing popovers.
var popoverTransition = ui.ElementTransition{
	Duration:     180 * time.Millisecond,
	ExitDuration: 120 * time.Millisecond,
	Position:     true,
	Enter:        &ui.Motion{Scale: 0.96, Y: 4},
	Exit:         &ui.Motion{Scale: 0.98},
}

// popover holds the colors of a popover as AppKit draws them.
type popover struct {
	fill, edge, track, knob ui.Color
}

func popoverColors(dark bool) popover {
	if dark {
		return popover{fill: ui.Hex("#2b2b2e"), edge: ui.RGBA(255, 255, 255, 0.14), track: ui.RGBA(255, 255, 255, 0.16), knob: ui.Hex("#ececec")}
	}
	return popover{fill: ui.Hex("#f6f6f6"), edge: ui.RGBA(0, 0, 0, 0.12), track: ui.RGBA(0, 0, 0, 0.12), knob: ui.Hex("#ffffff")}
}

// nativeVolumeSlider is a vertical slider as AppKit draws one: a thin
// track, filled with the accent from the foot to a round knob.
func (a *app) nativeVolumeSlider(c *ui.Context, pop popover) {
	const knob, track = 20, 4
	s := ui.SliderBase(c.Key("volume"), &a.volume, 0, 1).Vertical().Size(knob+8, 124).PaddingY(knob / 2).
		Step(0.01).AutoFocus().FocusRing(false).Label(l10n.T("Volume"))
	a.volumeSliderInput(s)
	if s.Changed() {
		a.setVolume(a.volume)
	}
	pressed := s.Pressed()
	v := float32(a.volume)
	accent := a.pal.accent
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		top, foot := r.Y+knob/2, r.Y+r.H-knob/2
		x := r.X + (r.W-track)/2
		y := foot - (foot-top)*v
		p.Fill(ui.Rect{X: x, Y: top - track/2, W: track, H: foot - top + track}, pop.track, track/2)
		p.Fill(ui.Rect{X: x, Y: y, W: track, H: foot - y + track/2}, accent, track/2)
		k := ui.Rect{X: r.X + (r.W-knob)/2, Y: y - knob/2, W: knob, H: knob}
		p.Shadow(k, knob/2, 0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.3))
		p.Shadow(k, knob/2, 0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.12))
		fill := pop.knob
		if pressed {
			fill = fill.Mix(ui.RGB(0, 0, 0), 0.06)
		}
		p.Fill(k, fill, knob/2)
		p.Stroke(k, ui.RGBA(0, 0, 0, 0.08), knob/2, 0.5)
	})
}

const volumeStepPoints = 5

// volumeSliderInput keeps arrow and wheel steps consistent without changing
// the slider's fine pointer positioning (or the widget's Home/End/Page keys).
func (a *app) volumeSliderInput(slider ui.Element) ui.Element {
	return ui.SliderArrowStep(slider, volumeStepPoints/100.0).HandleInput(a.scrollVolume)
}

// scrollVolume turns the volume up as the wheel or the fingers scroll up:
// fingers by how far they go, a wheel by five percentage points per notch. A notch is as far
// as the system scrolls a page for it, on Windows 33 a line of its "lines
// to scroll", which at 9 turned the volume 74% a notch (#42).
func (a *app) scrollVolume(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputScroll || ev.DY == 0 {
		return false
	}
	v := a.volume - float64(ev.DY)/400
	if !ev.Precise {
		// To the percent shown, so that turning down comes to 0, silent.
		v = (math.Round(a.volume*100) - float64(volumeStepPoints*cmp.Compare(ev.DY, 0))) / 100
	}
	a.setVolume(min(1, max(0, v)))
	return true
}

// volumeIcon is the speaker for volume v: silent, or with one or two waves.
func volumeIcon(v float64) *ui.SVG {
	switch {
	case v == 0:
		return iconMute
	case v < 0.4:
		return iconVolumeLow
	default:
		return iconVolume
	}
}

// muteButton is the speaker, which mutes and unmutes.
func (a *app) muteButton(c *ui.Context, color ui.Color) {
	icon := iconVolume
	if a.volume == 0 {
		icon = iconMute
	}
	b := iconButton(c.Key("mute"), icon, 16, color, l10n.T("Mute")).
		Tooltip(l10n.T("Scroll the mouse wheel to change volume"))
	b.HandleInput(a.scrollVolume)
	if b.Clicked() {
		v := 0.0
		if a.volume > 0 {
			a.mutedFrom = a.volume
		} else {
			v = max(a.mutedFrom, 0.5)
		}
		a.setVolume(v)
	}
}

// volumeSlider is a slim slider with the speaker before it, which mutes.
func (a *app) volumeSlider(c *ui.Context, color, track ui.Color, width float32) {
	ui.Row(c).Direction(ui.LeftToRight).Gap(6).AlignItems(ui.Center).Children(func() {
		a.muteButton(c, color)
		s := ui.SliderBase(c.Key("volume"), &a.volume, 0, 1).Direction(ui.LeftToRight).Width(width).Height(16).FocusRing(false).Label(l10n.T("Volume")).Cursor(ui.CursorPointer)
		a.volumeSliderInput(s)
		if s.Changed() {
			a.setVolume(a.volume)
		}
		hot := s.Hovered() || s.Pressed()
		thick := float32(4)
		if hot {
			thick = 6
		}
		thick = s.AnimateTo("thick", thick, ui.Snappy)
		knob := float32(0)
		if hot {
			knob = 1
		}
		knob = s.AnimateTo("knob", knob, ui.Snappy)
		v := float32(a.volume)
		chromeTrack := a.chromeActive() && !c.Preferences().HighContrast
		knobColor := color
		knobColor.A = max(knobColor.A, 235)
		s.Draw(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + (r.H-thick)/2
			head := r.X + r.W*v
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
			filled := ui.Rect{X: r.X, Y: y, W: max(thick, head-r.X), H: thick}
			if chromeTrack {
				p.FillGradient(filled, chromePressedMetal, thick/2)
			} else {
				p.Fill(filled, color, thick/2)
			}
			if knob > 0.01 {
				k := 12 * knob
				p.Shadow(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, k/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.3))
				p.Fill(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, knobColor, k/2)
			}
		})
	})
}

// transport is the row of controls: shuffle, previous, play, next, repeat.
// An episode playing here has its speed where shuffle goes, as podcasts
// are listened to in order.
func (a *app) transport(c *ui.Context, color, dim, on ui.Color, size float32) {
	a.transportRow(c, color, dim, on, size, false, false)
}

func (a *app) transportRow(c *ui.Context, color, dim, on ui.Color, size float32, materialDock, pixelDock bool) {
	a.transportRowWithMaterialGaps(c, color, dim, on, size, materialDock, pixelDock, 5, 5)
}

func (a *app) transportRowWithMaterialGaps(c *ui.Context, color, dim, on ui.Color, size float32, materialDock, pixelDock bool, outerGap, coreGap float32, chrome ...bool) {
	pl := a.pl
	spacing := size * .5
	if materialDock {
		spacing = outerGap
	} else if pixelDock {
		spacing = 4
	}
	ui.Row(c).Direction(ui.LeftToRight).Gap(spacing).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		if tr := pl.Current(); tr != nil && tr.Episode && !a.isRemote() {
			if materialDock {
				// Reserve the same width as Repeat even when speed is a label.
				ui.Box(c).Width(materialDockToggleWidth).Shrink(0).Center().Children(func() {
					a.rateButton(c.Key("rate"), dim, on, size)
				})
			} else {
				a.rateButton(c.Key("rate"), dim, on, size)
			}
		} else {
			shuffle := dim
			if pl.Shuffle() {
				shuffle = on
			}
			icon, label := iconShuffle, l10n.T("Shuffle")
			if a.pl.SmartShuffleActive() && a.smartShuffleAvailable() {
				icon, label = iconSmartShuffle, l10n.T("Smart Shuffle")
			}
			var button ui.Element
			if materialDock {
				button = a.materialDockToggle(c.Key("shuffle"), icon, label, pl.Shuffle())
			} else {
				button = toggleIconButton(c.Key("shuffle"), icon, size*0.62, shuffle, label, pl.Shuffle())
			}
			if button.PopoverMenu(a.shuffleMenu, a.frostedContextMenu()).Clicked() {
				a.toggleTransportShuffle()
			}
		}
		if materialDock {
			a.materialPageTransportCore(c, coreGap)
		} else if pixelDock {
			a.pixelTransportCore(c, size)
		} else if len(chrome) > 0 && chrome[0] {
			a.chromeLiquidTransport(c.Key("chrome-dock-core"), 32)
		} else if a.y2kActive() {
			if a.y2kMediaKey(c.Key("y2k-prev"), l10n.T("Previous"), iconPrev, y2kAqua) {
				pl.Prev()
			}
			mark := iconPlay
			if pl.Playing() {
				mark = iconPause
			}
			if a.y2kMediaKey(c.Key("y2k-play"), l10n.T("Play/Pause"), mark, y2kPink) {
				pl.TogglePlay()
			}
			if a.y2kMediaKey(c.Key("y2k-next"), l10n.T("Next"), iconNext, y2kAqua) {
				pl.Next()
			}
		} else {
			if iconButton(c.Key("prev"), iconPrev, size*0.85, color, l10n.T("Previous")).Clicked() {
				pl.Prev()
			}
			play := ui.Element{}
			if a.blackoutShell() {
				play = ui.ButtonBase(c.Key("play")).Size(37, 37).Center().Radius(19).Background(a.pal.accent).TextColor(a.pal.onAccent).FocusRing(true).Label(l10n.T("Play/Pause"))
				play.Children(func() { playPause(c.Key("beat"), play, pl.Playing(), 15) })
			} else {
				play = playButton(c.Key("play"), pl.Playing(), size*1.25, color)
			}
			if play.Clicked() {
				pl.TogglePlay()
			}
			if iconButton(c.Key("next"), iconNext, size*0.85, color, l10n.T("Next")).Clicked() {
				pl.Next()
			}
		}
		repeat, ricon := dim, iconRepeat
		switch pl.Repeat() {
		case player.RepeatAll:
			repeat = on
		case player.RepeatOne:
			repeat, ricon = on, iconRepeat1
		}
		label, active := l10n.T("Repeat"), pl.Repeat() != 0
		var button ui.Element
		if materialDock {
			button = a.materialDockToggle(c.Key("repeat"), ricon, label, active)
		} else {
			button = toggleIconButton(c.Key("repeat"), ricon, size*0.62, repeat, label, active)
		}
		if button.Clicked() {
			pl.CycleRepeat()
		}
	})
}

// speeds are the rates an episode plays at, in the rate button's menu.
var speeds = []float64{0.5, 0.75, 1, 1.25, 1.5, 1.75, 2, 2.5, 3}

func speedLabel(r float64) string { return strconv.FormatFloat(r, 'f', -1, 64) + "×" }

// rateButton shows how fast the episode plays, in the color on unless at
// its own pace, and opens a menu of speeds that sets it.
func (a *app) rateButton(c *ui.Context, dim, on ui.Color, size float32) {
	rate := a.pl.Rate()
	color := dim
	if rate != 1 {
		color = on
	}
	side := size*0.62 + 16 // shuffle's, whose place it takes
	b := ui.ButtonBase(c).Height(side).MinWidth(side).PaddingX(4).Shrink(0).Center().Radius(999).
		Label(l10n.T("Playback speed")).TextColor(color)
	bg := ui.Transparent
	if b.Hovered() {
		bg = ui.RGBA(128, 128, 128, 0.14)
	}
	a.glassHighlight(b, b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	b.Children(func() {
		ui.Text(c, speedLabel(rate)).FontSize(max(10, size*0.5)).FontWeight(600).FontFeatures("tnum").SingleLine()
	})
	b.Menu(func(m *ui.Menu) {
		for _, r := range speeds {
			if m.Item(speedLabel(r)).Radio(r == rate).Chosen() {
				a.setRate(r)
			}
		}
	})
}

// setRate has episodes play at r from now on.
func (a *app) setRate(r float64) {
	a.pl.SetRate(r)
	a.settings.PodcastRate = r
	a.settings.save()
}

// playerBar runs along the foot of the content: what plays, its controls
// and its progress, and the volume.
func (a *app) playerBar(c *ui.Context) {
	p := a.pal
	pl := a.pl
	tr := pl.Current()
	a.tickTimes(c)
	// Over the foot of the page: while content is under it, its edge frosts
	// it, with a hairline along the top.
	edge := ui.Box(c.Key("bottom-edge")).Absolute().Left(0).Right(0).Bottom(0).Height(playerBarHeight).PassThrough()
	materialDock := a.materialTheme() && p.identity != nil
	carbonDock, pixelDock := a.carbonActive(), a.pixelThemeActive()
	blackoutDock := a.blackoutShell()
	if materialDock {
		a.materialPageDock(c, edge)
	} else if carbonDock {
		a.carbonPageDock(c, edge)
	} else if a.chromeActive() {
		a.chromeDock(c, edge)
	} else if a.y2kActive() {
		a.y2kPanelEdge(c, edge, y2kAqua)
	} else if pixelDock {
		a.pixelPageDock(c, edge)
	} else if p.liquidGlassSelected() {
		a.frostedAppPane(edge, p.sidebar, 23, frostedAppDock)
	} else if m := p.identity; m != nil {
		edge.Background(m.raised).BorderWidth(1, 0, 0, 0).BorderColor(p.hairline)
		if m.instrument {
			edge.BorderWidth(2, 0, 0, 0).BorderColor(p.accent)
		}
	} else if a.settings.GlassIntensity > 0 {
		material := a.liquidGlass(p.sidebar)
		// The glass itself softens the artwork behind these small controls.
		// Keep the full-width surface free of an opaque contrast layer.
		material.Style = glass.Glass{}.Style
		material.Tint = p.sidebar.Alpha(0.08)
		edge.Material(material)
	} else {
		edge.Material(glass.ScrollEdge{Hard: true, Bottom: true, Background: p.bg}).
			Opacity(edgeShown(edge, a.underBottom))
	}
	// Reserve room for Now Playing's title before giving extra width to the seek rail.
	controls := float32(4*32 + 3*4) // lyrics, mini player, queue and the speaker
	if runtime.GOOS == "windows" {
		controls += 36
	}
	if deskHere {
		controls += 32 + 4
	}
	if a.connect != nil {
		controls += 32 + 4
	}
	w, _ := c.Size()
	available := w - a.sidebarSize() - 1
	if materialDock {
		// The dock is a sibling of the rail and main page in the Material shell.
		available = w
	}
	smartHere := available >= 740 && tr != nil && !tr.Episode
	if smartHere {
		controls += 36
	}
	compact := available < 1060
	gap := float32(20)
	if compact {
		gap = 12
	}
	const minTransport, preferredTitle = 198, 250
	padding := float32(20)
	// At an unusually narrow width, spend the outer spacing on the
	// transport and tools first. Don't let a zero-width title overflow.
	if space := max(0, available-controls-minTransport); space < 2*(padding+gap) {
		padding = min(padding, space/3)
		gap = min(gap, max(0, space-2*padding)/2)
	}
	usable := available - 2*padding - 2*gap
	room := usable - preferredTitle - minTransport - controls
	mvWidth := float32(42)
	if tr != nil && tr.Episode {
		mvWidth = 66
	}
	mv := tr != nil && pl.HasVideo() && room >= mvWidth
	videoSpace := float32(0)
	if mv {
		videoSpace = mvWidth
	}
	rightWidth := controls + videoSpace
	transportWidth := min(float32(440), max(float32(minTransport), usable-rightWidth-preferredTitle))
	titleRoom := max(0, usable-rightWidth-transportWidth)
	centeredDock := false
	if (materialDock || blackoutDock) && usable >= minTransport+2*rightWidth {
		// Equal wings, independently of long titles or optional utilities.
		prefWing := max(rightWidth, min(225, (usable-minTransport)/2))
		limit := materialMainDockTransportLimit(available)
		if blackoutDock {
			limit = min(570, max(320, available*.37))
		}
		transportWidth = min(limit, max(minTransport, usable-2*prefWing))
		titleRoom = (usable - transportWidth) / 2
		centeredDock = true
	}
	ui.Row(c.Key("player-dock-controls")).Absolute().Left(0).Right(0).Bottom(0).Height(playerBarHeight).PaddingX(padding).Gap(gap).AlignItems(ui.Center).Children(func() {
		// What plays.
		titleArea := ui.Row(c).Grow(1).Basis(0).MinWidth(0)
		if centeredDock {
			titleArea.Grow(0).Basis(titleRoom).Width(titleRoom).Shrink(0).Clip()
		} else if !compact {
			titleArea.MinWidth(preferredTitle)
		}
		titleArea.Children(func() {
			if tr == nil {
				// Skip a caption that has no room even for an ellipsis.
				// Give its one line priority over the decorative thumbnail.
				if compact && titleRoom < 24 {
					return
				}
				ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Clip().Children(func() {
					if !compact || titleRoom >= 104 {
						ui.Box(c).Size(48, 48).Shrink(0).Radius(8).Background(p.hover).Center().Children(func() {
							identityIcon(c, iconNote).Size(18, 18).TextColor(p.faint)
						})
					}
					ui.Text(c, l10n.T("Not playing")).FontSize(13).TextColor(p.muted).SingleLine().MinWidth(0).Shrink(1)
				})
				return
			}
			info := ui.ButtonBase(c.Key("info")).Gap(12).AlignItems(ui.Center).FocusRing(false).Shrink(1).MinWidth(0).Label(l10n.T("Open Now Playing")).Bind(&a.npDockTrack)
			if materialDock || carbonDock {
				info.Radius(12).FocusRing(true)
			} else if pixelDock {
				info.FocusRing(true)
				if titleRoom >= 32 {
					a.pixelFrame(c, info, p.identity.nowPlaying, false)
				}
			}
			if carbonDock || pixelDock {
				info.Grow(1).Basis(0).Clip()
			}
			info.Children(func() {
				// Don't let the decorative thumbnail displace the song
				// name or its separate Like control on a tight Carbon dock.
				if !(carbonDock || pixelDock) || !compact || titleRoom >= 144 {
					radius := float32(8)
					if pixelDock {
						radius = 1
					}
					cover := a.cover(c, tr.Album.PicURL, 120, 48, radius).Shrink(0).Shadow(0, 2, 8, 0, p.cardShade).Bind(&a.npDockCover)
					if titleRoom >= 48 {
						if flight := a.artworkFlightTransition(c, tr, ui.ElementTransition{}); flight.Match != nil {
							cover.Transition(flight)
						}
					}
				}
				ui.Column(c).Shrink(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, tr.Name).FontSize(13.5).FontWeight(600).SingleLine()
					switch {
					case pl.Loading():
						ui.Text(c, l10n.T("Buffering…")).FontSize(12).TextColor(p.muted).SingleLine()
					case pl.Err() != "":
						ui.Text(c, pl.Err()).FontSize(12).TextColor(p.accent).SingleLine()
					default:
						a.artistLinks(c.Key("by"), tr.Artists, 12, p.muted, p.text)
					}
				})
			})
			if info.Hovered() && !a.nowPlaying && a.lyricsVisualizerMode() == jewelCaseMode && !tr.Episode {
				w, h := c.Size()
				if w >= 1040 && h >= 580 {
					a.jewelNowPlayingCover(c, tr, w, h, true)
				}
			}
			if info.Clicked() {
				// The dock artwork opens live lyrics just like the adjacent
				// lyrics shortcut, even in Material's expanded player.
				// The explicit in-player toggle still offers the cover-only pane.
				a.nowPlaying, a.npPane = true, a.lyricsPaneChosen()
				if a.lyricsVisualizerMode() == coverCarouselMode {
					a.npPane = paneCarousel
				}
			}
			a.likeButton(c.Key("like"), tr, 16, p.muted).Margin(0, 0, 0, 4).Shrink(0)
		})

		// Controls over the progress.
		const seekOverlap = 4
		seekTop := float32(-seekOverlap)
		transport := a.tour.anchor(tourTransport, ui.Column(c).Basis(transportWidth).MinWidth(minTransport).Shrink(1).Gap(0).AlignItems(ui.Stretch))
		if blackoutDock || a.chromeActive() {
			seekTop = 7
		} else if materialDock {
			seekTop = 2
		} else if pixelDock && compact {
			seekTop = 0
		}
		if seekTop >= 0 && !blackoutDock && !a.chromeActive() {
			// Framed keys need separation from their rail. Offset the added
			// height so the real transport targets stay centered in place.
			transport.MarginTop(seekOverlap + seekTop)
		}
		transport.Children(func() {
			labelInk, rail := p.faint, p.press
			counterWidth := float32(34)
			if materialDock {
				outerGap, coreGap := materialMainDockTransportGaps(transportWidth)
				a.transportRowWithMaterialGaps(c, p.text, p.muted, p.accent, 18, true, false, outerGap, coreGap)
				labelInk, rail = p.muted, a.materialTone(materialControl).Mix(p.text, .22)
				if pl.Duration() >= 100*time.Minute {
					// Keep long minutes:seconds readouts whole without shifting
					// the rail's horizontal center, including in Arabic.
					counterWidth = 46
				}
			} else {
				a.transportRowWithMaterialGaps(c, p.text, p.muted, p.accent, 18, false, pixelDock, 5, 5, a.chromeActive())
			}
			if pixelDock {
				labelInk, rail = p.muted, p.hairline
			}
			ui.Row(c).Direction(ui.LeftToRight).Gap(10).AlignItems(ui.Center).MarginTop(seekTop).Children(func() {
				elapsed := ui.Text(c, clock(pl.Position())).FontSize(10.5).FontFeatures("tnum").TextColor(labelInk).Width(counterWidth).TextAlign(ui.End)
				if pixelDock {
					pixelCounter(c, elapsed)
				}
				accent := a.trackAccent(tr, p.accent)
				wave := materialDock && tr != nil && !c.Preferences().HighContrast
				a.drawSeek(c.Key("bar-scrub"), &a.barScrub, rail, accent.Mix(p.text, 0.30), 14, accent, wave, pixelDock).Grow(1)
				total := ui.Text(c, clock(pl.Duration())).FontSize(10.5).FontFeatures("tnum").TextColor(labelInk).Width(counterWidth)
				if pixelDock {
					pixelCounter(c, total)
				}
			})
		})

		// Keep enough room for every control actually shown.
		right := a.tour.anchor(tourTools, ui.Row(c).Basis(rightWidth).MinWidth(rightWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Gap(4))
		if centeredDock {
			right.Basis(titleRoom).Width(titleRoom)
		} else if !compact {
			right.Grow(1).Basis(0)
		}
		right.Children(func() {
			if smartHere {
				a.smartShuffleButton(c.Key("dock-smart-shuffle"), p.muted, p.accent, 32)
			}
			if mv {
				a.barMVButton(c)
			}
			lyr := p.muted
			lyricsOpen := a.nowPlaying && a.npPane != paneQueue && a.npPane != paneMaterialCover && a.npPane != paneCarousel
			if lyricsOpen {
				lyr = p.accent
			}
			if toggleIconButton(c.Key("lyrics"), iconLyrics, 16, lyr, lyricsName(tr), lyricsOpen).Clicked() && tr != nil {
				a.nowPlaying, a.npPane = true, a.lyricsPaneChosen()
			}
			if deskHere {
				on := p.muted
				if a.settings.DeskLyrics {
					on = p.accent
				}
				if toggleIconButton(c.Key("desk"), iconDesk, 16, on, l10n.T("Desktop lyrics"), a.settings.DeskLyrics).Clicked() {
					a.toggleDesk()
				}
			}
			miniColor := p.muted
			if a.settings.MiniVisible {
				miniColor = p.accent
			}
			if toggleIconButton(c.Key("mini"), iconMini, 16, miniColor, l10n.T("Mini player"), a.settings.MiniVisible).Clicked() {
				a.settings.MiniVisible = !a.settings.MiniVisible
				a.changed()
			}
			if runtime.GOOS == "windows" {
				color := p.muted
				if a.settings.MiniTaskbar {
					color = p.accent
				}
				if toggleIconButton(c.Key("taskbar-player"), iconTaskbarPlayer, 16, color, l10n.T("Taskbar player"), a.settings.MiniTaskbar).Clicked() {
					a.settings.MiniTaskbar = !a.settings.MiniTaskbar
					a.changed()
				}
			}
			queueOpen := a.nowPlaying && a.npPane == paneQueue
			queueColor := p.muted
			if queueOpen {
				queueColor = p.accent
			}
			if toggleIconButton(c.Key("queue"), iconQueue, 16, queueColor, l10n.T("Queue"), queueOpen).Clicked() && tr != nil {
				a.nowPlaying, a.npPane = true, paneQueue
			}
			a.connectButton(c)
			a.volumeButton(c, p.text.Alpha(0.75))
		})
	})
}
