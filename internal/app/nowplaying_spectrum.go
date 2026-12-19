package app

import (
	"context"
	"math"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/shazam"
)

type spectrumMeter struct {
	cancel context.CancelFunc
	sample atomic.Pointer[spectrumSample]
	done   atomic.Bool
	gain   atomic.Uint64
}

type spectrumSample struct {
	bands [4]float32
	at    time.Time
}

func (a *app) syncSpectrum(active bool) {
	if !active || !shazam.CanRecord {
		if a.spectrum != nil {
			a.spectrum.cancel()
			a.spectrum = nil
		}
		return
	}
	if a.spectrum != nil {
		a.spectrum.gain.Store(math.Float64bits(a.pl.Volume()))
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	meter := &spectrumMeter{cancel: cancel}
	meter.gain.Store(math.Float64bits(a.pl.Volume()))
	a.spectrum = meter
	go func() {
		defer meter.done.Store(true)
		var filters [3]float64
		var smooth [4]float32
		var reference float64
		_ = shazam.MonitorSystem(ctx, func(samples []float32, rate, channels int) {
			if rate <= 0 || channels <= 0 || len(samples) < channels {
				return
			}
			var energy [4]float64
			var blend [3]float64
			for i, hz := range [...]float64{160, 800, 3900} {
				blend[i] = 1 - math.Exp(-2*math.Pi*hz/float64(rate))
			}
			for i := 0; i+channels <= len(samples); i += channels {
				x := float64(samples[i])
				for j := range filters {
					filters[j] += blend[j] * (x - filters[j])
				}
				for j, band := range [...]float64{filters[0], filters[1] - filters[0], filters[2] - filters[1], x - filters[2]} {
					energy[j] += band * band
				}
			}
			gain := math.Float64frombits(meter.gain.Load())
			if gain > 0 {
				for i := range energy {
					energy[i] /= gain * gain
				}
			} else {
				energy = [4]float64{}
			}
			levels := normalizedSpectrum(energy, len(samples)/channels, rate, &reference)
			for i, next := range levels {
				smooth[i] += (next - smooth[i]) * 0.32
			}
			meter.sample.Store(&spectrumSample{bands: smooth, at: time.Now()})
		})
	}()
}

// Normalize against the recent signal level so playback gain changes do not
// scale the animation. The envelope retains accents and decays during silence.
func normalizedSpectrum(energy [4]float64, frames, rate int, reference *float64) [4]float32 {
	var bands [4]float32
	var total float64
	for _, e := range energy {
		total += e
	}
	level := math.Sqrt(total / float64(frames))
	if level < 0.00008 {
		return bands
	}
	if *reference == 0 {
		*reference = level
	}
	seconds := float64(frames) / float64(rate)
	// Follow gain in decibels so a large volume drop settles as quickly as a rise.
	*reference *= math.Exp(math.Log(level / *reference) * (1 - math.Exp(-seconds/0.35)))
	for i, e := range energy {
		relative := math.Sqrt(e/float64(frames)) / max(*reference, 0.00008)
		bands[i] = float32(1 - math.Exp(-2.2*relative))
	}
	return bands
}

func (a *app) visualizerSelector(c *ui.Context) {
	options := []string{l10n.T("Album cover"), l10n.T("Turntable"), l10n.T("Cassette"), l10n.T("Vinyl record"), l10n.T("Compact Disc"), l10n.T("Spectrum cover"), l10n.T("Artwork wash"), l10n.T("Spectrum"), l10n.T("Vertical Player"), l10n.T("Album sleeve")}
	modes := []string{"album", "turntable", "cassette", "vinyl", "disc", "spectrum", "artwork-wash", "bars", artworkGlowMode, sleeveMode}
	icons := []*ui.SVG{iconCoverMode, iconTurntableMode, iconCassetteMode, iconRecordMode, iconDiscMode, iconCharts, iconExpand, iconSpectrum, iconSparkleSettings, iconSleeveMode}
	mode := a.settings.LyricsVisualizer
	if mode == "" {
		mode = "album"
	}
	active := mode != "album"
	ink := white.Alpha(0.65)
	if active {
		ink = white
	}
	button := toggleIconButton(c.Key("visualizer-icon"), iconSpectrum, 17, ink, l10n.T("Visualizer"), active)
	if button.Clicked() {
		a.visualizerOpen = !a.visualizerOpen
	}
	pop := popoverColors(true)
	ui.PopoverBase(c.Key("visualizer-options"), button, &a.visualizerOpen, func(panel ui.Element) {
		panel.AttachTo(button, ui.AnchorBottom, ui.AnchorTop).Width(215).Padding(8).Gap(4).
			Radius(16).Background(pop.fill).Border(0.5, pop.edge).
			Shadow(0, 10, 26, -6, ui.RGBA(0, 0, 0, 0.45)).Transition(popoverTransition)
		for i, label := range options {
			selected := mode == modes[i]
			row := ui.ButtonBase(c.Key(modes[i])).FillWidth().Height(35).PaddingX(10).Gap(8).AlignItems(ui.Center).Radius(8).Label(label)
			fill := ui.Transparent
			switch {
			case selected:
				fill = white.Alpha(0.16)
			case row.Hovered():
				fill = white.Alpha(0.08)
			}
			row.Background(row.AnimateColor("fill", fill, ui.Snappy))
			row.Children(func() {
				ui.Icon(c, icons[i]).Size(15, 15).TextColor(white.Alpha(0.76)).Shrink(0)
				ui.Text(c, label).Grow(1).MinWidth(0).TextAlign(ui.Center).FontSize(12).FontWeight(600).TextColor(white).SingleLine()
				ui.Box(c).Size(15, 15).Shrink(0).Center().Children(func() {
					if selected {
						ui.Icon(c, iconCheck).Size(12, 12).TextColor(white)
					}
				})
			})
			if row.Clicked() {
				a.settings.LyricsVisualizer = modes[i]
				if modes[i] == artworkGlowMode {
					a.npPane = paneLyrics
					a.settings.LyricsStage = false
					a.lyricsFull = false
					a.verticalPlayer.pending = true
				}
				a.visualizerOpen = false
				a.changed()
			}
		}
	})
}

var iconSpectrum = strokeIcon(`<path d="M4 10v4m4-8v12m4-15v18m4-15v12m4-8v4"/>`)

func (a *app) spectrumView(c *ui.Context, tint ui.Color, mode string, background bool) {
	ui.Box(c.Key("live-spectrum")).Absolute().Top(0).Left(0).Bottom(0).Right(0).PassThrough().
		Draw(func(p *ui.Painter, r ui.Rect) {
			if a.spectrum == nil || a.spectrum.done.Load() {
				return
			}
			sample := a.spectrum.sample.Load()
			if sample == nil {
				p.AnimationFrame()
				return
			}
			bands := sample.bands
			if mode == "mosaic" {
				drawSpectrumMosaic(p, r, bands)
				p.AnimationFrame()
				return
			}
			const columns = 24
			step := r.W / columns
			gain, opacity := float32(0.82), float32(0.72)
			if background {
				gain, opacity = 0.42, 0.18
			}
			for i := range columns {
				f := float32(i) * 3 / (columns - 1)
				j := min(2, int(f))
				level := bands[j] + (bands[j+1]-bands[j])*(f-float32(j))
				h := max(1, r.H*gain*level)
				y := r.Y + r.H - h
				p.Fill(ui.Rect{X: r.X + float32(i)*step + 1, Y: y, W: max(1, step-2), H: h}, tint.Alpha(opacity), 2)
			}
			p.AnimationFrame()
		})
}

// Draw a dark mask above each column so bright cells expose the actual cover.
func drawSpectrumMosaic(p *ui.Painter, r ui.Rect, bands [4]float32) {
	const columns, rows = 22, 18
	dx, dy := r.W/columns, r.H/rows
	gap := max(1, min(dx, dy)*0.13)
	shade := ui.Hex("#0A0C12")
	for i := range columns {
		f := float32(i) * 3 / (columns - 1)
		j := min(2, int(f))
		level := bands[j] + (bands[j+1]-bands[j])*(f-float32(j))
		level *= 0.72 + 0.28*float32(math.Abs(math.Sin(float64(i)*1.31)))
		darkRows := rows - int(math.Round(float64(level*rows)))
		x := r.X + float32(i)*dx
		p.Fill(ui.Rect{X: x, Y: r.Y, W: dx, H: float32(darkRows) * dy}, shade.Alpha(0.76), 0)
		if i > 0 {
			p.Fill(ui.Rect{X: x, Y: r.Y, W: gap, H: r.H}, shade.Alpha(0.82), 0)
		}
	}
	for i := 1; i < rows; i++ {
		p.Fill(ui.Rect{X: r.X, Y: r.Y + float32(i)*dy, W: r.W, H: gap}, shade.Alpha(0.82), 0)
	}
}
