package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

type onboardingTarget int

const (
	tourSearch onboardingTarget = iota
	tourLibrary
	tourTransport
	tourTools
	tourSettings
	tourTargetCount
)

const (
	tourThemes = int(tourTargetCount) + iota
	tourVisualizers
	tourLyrics
	tourOverlays
)

var onboardingSteps = [...]struct {
	title, summary string
}{
	{"Tour: Search", "Find songs and artists in the search bar. Start here to discover or play music."},
	{"Tour: Your music", "Home brings you back to your music. Use the navigation to explore your library, playlists and folders."},
	{"Tour: Playback", "The playback controls stay in reach. Play, pause, skip tracks or drag the progress bar to seek."},
	{"Tour: More playback tools", "Once a song is playing, use these controls to see lyrics, open the queue or switch to the mini player."},
	{"Tour: Make it yours", "Open Settings to choose a theme, change the language and adjust playback. You can replay this tour in Account & system."},
	{"Tour: Themes", "Explore the actual theme choices. Change the app's primary and secondary colors, icons and appearance in Settings."},
	{"Tour: Visualizers", "Open Now Playing and select the Visualizer icon. Choose a visualizer globally or for an individual album."},
	{"Tour: Lyrics options", "Customize synchronized lyrics, backgrounds, translations and providers in Settings. Preview the two reading styles below."},
	{"Tour: Lyrics outside the app", "Desktop lyrics on supported systems and the separate Windows taskbar lyrics strip offer independent styles and controls."},
}

type onboardingTour struct {
	open, sounds, initialLayout, layoutPending bool
	step                                       int
	anchors                                    [tourTargetCount]ui.Handle
	highlight                                  ui.Rect
	viewportW, viewportH                       float32
	lastStep                                   int
	previewTheme, previewVisualizer            string
	previewLyrics, previewDesk, previewTaskbar int
	previewLyricAt                             time.Time
}

func (s *onboardingTour) begin() {
	// Sound is opt-in for each run. Keep handles stable when replaying.
	s.open, s.sounds, s.initialLayout = true, false, false
	s.step, s.lastStep = 0, -1
	s.highlight = ui.Rect{}
	s.previewTheme, s.previewVisualizer = materialLightAppID, coverCarouselMode
	s.previewLyrics, s.previewDesk, s.previewTaskbar = 1, 0, 0
	s.previewLyricAt = time.Time{}
}

func (s *onboardingTour) anchor(target onboardingTarget, element ui.Element) ui.Element {
	if s.open {
		element.Bind(&s.anchors[target])
	}
	return element
}

func (a *app) finishOnboardingTour() {
	a.tour.open = false
	a.settings.OnboardingTourCompleted = true
	if err := a.settings.save(); err != nil {
		a.toast = l10n.T("Could not save your tour preference.")
	}
}

// A system feedback cue requires explicit opt-in, respects playback/volume
// and reduced motion, and never starts, pauses or changes music.
func tourMaySound(enabled, reduceMotion, musicPlaying bool, volume float64) bool {
	return enabled && !reduceMotion && !musicPlaying && volume > 0
}

var onboardingSound = mygo.Shell.Beep

func (a *app) moveOnboardingTour(c *ui.Context, delta int) {
	s := &a.tour
	step := s.step + delta
	if step < 0 {
		return
	}
	if a.win != nil && a.pl != nil &&
		tourMaySound(s.sounds, c.Preferences().ReduceMotion, a.pl.Playing(), a.pl.Volume()) {
		onboardingSound()
	}
	if step >= len(onboardingSteps) {
		a.finishOnboardingTour()
	} else {
		s.step = step
		s.previewLyricAt = time.Time{}
	}
	c.AnimationFrame()
}

// Clip the real on-screen control's bounds; a missing or offscreen anchor
// never creates a spotlight over an unrelated region. Coordinates are physical
// window DIPs, so the exact same geometry works after RTL layout mirroring.
func onboardingSpotlight(r ui.Rect, w, h float32) ui.Rect {
	if r.W <= 1 || r.H <= 1 {
		return ui.Rect{}
	}
	x0, y0 := max(0, r.X), max(0, r.Y)
	x1, y1 := min(w, r.X+r.W), min(h, r.Y+r.H)
	if x1-x0 < 16 || y1-y0 < 12 {
		return ui.Rect{}
	}
	const gap = 6
	x0, y0 = max(0, x0-gap), max(0, y0-gap)
	x1, y1 = min(w, x1+gap), min(h, y1+gap)
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// Use opaque/solid drawing primitives instead of blur or an animated mask.
// The spotlight is a cutout in the dimming layer, with a round accent ring
// around the control. Only the tour advances frames; no perpetual pulse.
func drawOnboardingSpotlight(p *ui.Painter, r, spot ui.Rect, accent ui.Color, highContrast bool) {
	dim := ui.RGBA(0, 0, 0, .66)
	if highContrast {
		// Darken less in high contrast so underlying context remains legible.
		dim = ui.RGBA(0, 0, 0, .48)
	}
	if spot.W <= 0 || spot.H <= 0 {
		p.Fill(r, dim, 0)
		return
	}
	// The panel is the window-sized backdrop, but the painter's rect can
	// have an origin. Anchor geometry is relative to that same window.
	spot.X += r.X
	spot.Y += r.Y
	right, bottom := r.X+r.W, r.Y+r.H
	rx, by := spot.X+spot.W, spot.Y+spot.H
	for _, part := range [...]ui.Rect{
		{X: r.X, Y: r.Y, W: r.W, H: spot.Y - r.Y},
		{X: r.X, Y: by, W: r.W, H: bottom - by},
		{X: r.X, Y: spot.Y, W: spot.X - r.X, H: spot.H},
		{X: rx, Y: spot.Y, W: right - rx, H: spot.H},
	} {
		if part.W > 0 && part.H > 0 {
			p.Fill(part, dim, 0)
		}
	}
	radius := min(spot.W, spot.H) * .5
	// Light/black separation plus a theme-accent ring keeps the target
	// identifiable even over light artwork or a high-contrast theme.
	p.Stroke(spot, ui.RGBA(0, 0, 0, .92), radius, 5)
	p.Stroke(spot, white, radius, 3)
	if !highContrast {
		p.Stroke(spot, accent, radius, 2)
	}
}

type onboardingCardGeometry struct {
	x, y, width, height float32
}

func placeOnboardingCard(w, h float32, spot ui.Rect, desiredHeight float32) onboardingCardGeometry {
	const inset, gap = float32(14), float32(15)
	width := min(float32(416), max(0, w-2*inset))
	height := min(max(0, h-2*inset), float32(250))
	if desiredHeight > 0 {
		height = min(max(0, h-2*inset), desiredHeight)
	}
	within := func(x, y, maxHeight float32) onboardingCardGeometry {
		return onboardingCardGeometry{
			x:      min(max(inset, x), max(inset, w-width-inset)),
			y:      min(max(inset, y), max(inset, h-height-inset)),
			width:  width,
			height: max(0, min(height, maxHeight)),
		}
	}
	if spot.W > 0 && spot.H > 0 {
		centerX := spot.X + spot.W*.5 - width*.5
		above := spot.Y - gap - inset
		below := h - (spot.Y + spot.H + gap) - inset
		left := spot.X - gap - inset
		right := w - (spot.X + spot.W + gap) - inset
		switch {
		case below >= height:
			return within(centerX, spot.Y+spot.H+gap, below)
		case above >= height:
			return within(centerX, spot.Y-gap-height, above)
		case right >= width:
			return within(spot.X+spot.W+gap, spot.Y+spot.H*.5-height*.5, h-2*inset)
		case left >= width:
			return within(spot.X-gap-width, spot.Y+spot.H*.5-height*.5, h-2*inset)
		case below >= above && below >= 160:
			return within(centerX, spot.Y+spot.H+gap, below)
		case above >= 160:
			return within(centerX, inset, above)
		}
	}
	// No usable anchor or no room beside it: the dialog still remains
	// accessible. It is not pinned to guessed screen coordinates.
	return within((w-width)*.5, (h-height)*.5, h-2*inset)
}

func (a *app) onboardingTourView(c *ui.Context) {
	s := &a.tour
	if !s.open || c.WindowHidden() {
		return
	}
	w, h := c.Size()
	var spot ui.Rect
	showcase := s.step >= tourThemes
	if !showcase {
		if anchor := s.anchors[s.step]; c.Resolve(anchor).Valid() {
			spot = onboardingSpotlight(anchor.Bounds(c), w, h)
		}
	}
	// Bounds are from the committed frame. Request just the follow-up
	// needed when opening or when an anchor has moved/resized.
	s.layoutPending = !s.initialLayout || spot != s.highlight ||
		w != s.viewportW || h != s.viewportH || s.lastStep != s.step
	if s.layoutPending && !showcase {
		c.AnimationFrame()
	}
	s.initialLayout = true
	s.highlight, s.viewportW, s.viewportH, s.lastStep = spot, w, h, s.step

	// A fixed responsive card avoids measurement loops or oscillating
	// repositioning when wrapped text changes the card's intrinsic height.
	desiredHeight := float32(250) * max(1, c.Preferences().TextScale)
	geom := placeOnboardingCard(w, h, spot, desiredHeight)
	if showcase {
		maxHeight := float32(738)
		if s.step >= tourLyrics {
			maxHeight = 640
		}
		width, height := min(float32(840), max(0, w-28)), min(maxHeight, max(0, h-28))
		geom = onboardingCardGeometry{x: (w - width) * .5, y: (h - height) * .5, width: width, height: height}
	}
	step := onboardingSteps[s.step]
	p := a.pal
	high := c.Preferences().HighContrast
	ui.DialogBase(c.Key("vynero-onboarding-tour"), &s.open, func(backdrop, panel ui.Element) {
		if !s.open {
			return
		}
		backdrop.Draw(func(paint *ui.Painter, r ui.Rect) {
			drawOnboardingSpotlight(paint, r, spot, p.accent, high)
		})
		panel.Absolute().Left(geom.x).Top(geom.y).Width(geom.width).Height(geom.height).
			Direction(c.Direction()).Font(appFont()).Padding(17).Radius(19).Gap(10).
			Background(p.bg).Border(1, p.text.Alpha(.52)).
			Label(l10n.T("Vynero quick tour"))
		if high {
			panel.Border(2, p.text)
		}
		ui.Row(c.Key("tour-header")).Gap(8).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Box(c.Key("tour-number")).Size(32, 32).Radius(16).
				Background(p.accent).Center().Shrink(0).AccessHidden(true).Children(func() {
				ui.Text(c, fmt.Sprintf("%d", s.step+1)).Direction(ui.LeftToRight).FontSize(15).
					FontWeight(750).TextColor(p.onAccent)
			})
			brandMark(c.Key("tour-brand"), 25)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, l10n.T("Vynero quick tour")).FontSize(12).FontWeight(650).TextColor(p.text)
				ui.Text(c, fmt.Sprintf("%d / %d", s.step+1, len(onboardingSteps))).Direction(ui.LeftToRight).
					FontSize(12).TextColor(p.text)
			})
			if motionButton(c.Key("tour-skip"), l10n.T("Skip tour")).FocusRing(true).Clicked() {
				a.finishOnboardingTour()
			}
		})
		ui.Row(c.Key("tour-progress")).FillWidth().Gap(4).AccessHidden(true).Children(func() {
			for i := range onboardingSteps {
				color := p.text.Alpha(.2)
				if i <= s.step {
					color = p.accent
				}
				ui.Box(c.Key(i)).Grow(1).Height(3).Radius(2).Background(color)
			}
		})
		ui.Scroll(c.Key(fmt.Sprintf("tour-copy-%d", s.step))).FillWidth().Grow(1).Shrink(1).MinHeight(0).Gap(8).Children(func() {
			ui.Text(c, l10n.T(step.title)).Role(ui.RoleHeading).Level(2).FillWidth().
				FontSize(20).FontWeight(750).TextColor(p.text)
			ui.Text(c, l10n.T(step.summary)).FillWidth().LineHeight(1.38).FontSize(14).TextColor(p.text)
			if showcase {
				a.onboardingShowcase(c, geom.width-34)
			} else if s.step == 0 {
				if motionButton(c.Key("explore-features"), l10n.T("Explore features first")).FocusRing(true).Clicked() {
					a.moveOnboardingTour(c, tourThemes)
				}
			}
		})
		ui.Row(c.Key("tour-actions")).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			if !c.Preferences().ReduceMotion && !showcase {
				label := l10n.T("Tour sounds off")
				if s.sounds {
					label = l10n.T("Tour sounds on")
				}
				if motionButton(c.Key("tour-sounds"), label).
					Role(ui.RoleButton).AccessSelected(s.sounds).FocusRing(true).Clicked() {
					s.sounds = !s.sounds
				}
			}
			ui.Box(c).Grow(1).MinWidth(0)
			if motionButton(c.Key("tour-back"), l10n.T("Tour back")).Disabled(s.step == 0).FocusRing(true).Clicked() {
				a.moveOnboardingTour(c, -1)
			}
			label := l10n.T("Tour next")
			if s.step == len(onboardingSteps)-1 {
				label = l10n.T("Finish tour")
			}
			if motionPrimaryButton(c.Key("tour-next"), label).FocusRing(true).AutoFocus().Clicked() {
				a.moveOnboardingTour(c, 1)
			}
		})
	})
	// DialogBase also handles Escape and clicks on the dimmed backdrop.
	if !s.open && !a.settings.OnboardingTourCompleted {
		a.finishOnboardingTour()
	}
}
