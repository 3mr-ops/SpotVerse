package app

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const etchedDeckMode = "pixel-deck"

var iconEtchedDeck = strokeIcon(`<rect x="2" y="4" width="20" height="16" rx="2"/><circle cx="10" cy="12" r="5"/><circle cx="10" cy="12" r="1"/><path d="M17 8h2m-2 4h2m-2 4h2"/>`)
var etchedInk = ui.Hex("#ffc26b")
var etchedBed = ui.Hex("#151716")

func (a *app) etchedDeckActive(w, h float32) bool {
	return a.settings.LyricsVisualizer == etchedDeckMode && w >= 860 && h >= 560 && a.npPane != paneStage && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

// The dial runs from lower-left to lower-right via twelve o'clock. It is
// an indicator, not a second seek control: arrows and clicks operate the
// existing playback slider. Missing duration leaves the pointer dark.
func deckFraction(pos, dur time.Duration) (float64, bool) {
	if dur <= 0 {
		return 0, false
	}
	return min(1, max(0, float64(pos)/float64(dur))), true
}
func deckVector(f float64) (float64, float64) {
	a := (135 + 270*f) * math.Pi / 180
	return math.Cos(a), math.Sin(a)
}

// One 224px static plate for every size, track and language. The grain,
// etched grooves and registration marks are original; no frame generation,
// no artwork readback, no waveform or synthetic audio analysis.
var etchedPlate = sync.OnceValue(func() *ui.Bitmap {
	const n = 224
	im := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			dx, dy := (float64(x)+.5-n*.5)/(n*.5), (float64(y)+.5-n*.5)/(n*.5)
			r := math.Hypot(dx, dy)
			grain := []uint8{0, 3, 4, 1}[(x%2)+(y%2)*2]
			v := uint8(26)
			switch {
			case r > .99:
				continue
			case r > .967:
				v = 62
			case r > .86:
				v = 25
			case r > .845:
				v = 64
			case r > .44:
				// A diagonal specular wedge is printed into the grooves, never rotated.
				shine := max(0, 1-math.Abs(dx+dy)*2.8)
				v = uint8(37 + shine*24)
				if int(r*106)%4 == 0 {
					v += 9
				}
			default:
				v = 71
			}
			g := v + grain
			im.SetRGBA(x, y, color.RGBA{g + 3, g + 2, g, 255})
		}
	}
	for i := range 49 {
		dx, dy := deckVector(float64(i) / 48)
		start := .91
		tone := uint8(95)
		if i%4 == 0 {
			start = .878
			tone = 170
		}
		for t := start; t < .955; t += .0045 {
			x, y := int(n*.5*(1+dx*t)), int(n*.5*(1+dy*t))
			im.SetRGBA(x, y, color.RGBA{tone, tone - 9, tone - 26, 255})
		}
	}
	return ui.NewBitmap(im)
})

func deckTool(c *ui.Context, key string, label string) {
	ui.Row(c.Key(key)).Height(24).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(6, 6).Background(etchedInk)
		ui.Text(c, label).SingleLine().MinWidth(0).FontSize(12).FontWeight(700).TextColor(etchedInk)
		ui.Box(c).Grow(1).Height(1).Background(etchedInk.Alpha(.32))
	})
}
func (a *app) etchedDeck(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	inset := min(38, w*.032)
	machineW := min(660, (w-2*inset)*.54)
	plate := min(machineW-62, h-252, 512)
	rail := ui.Hex("#5d5951")
	if c.Preferences().HighContrast {
		rail = white
	}
	ui.Row(c.Key("etched-equipment")).AlignItems(ui.Stretch).Grow(1).MinHeight(0).Gap(7).Padding(6, inset, 7, inset).Children(func() {
		ui.Column(c.Key("etched-bay")).Width(machineW).MinHeight(0).Radius(4).Background(etchedBed).Border(1, rail).
			Padding(10, 14, 9, 14).Clip().Children(func() {
			deckTool(c, "model", l10n.T("Pixel Deck"))
			ui.Column(c.Key("etched-plinth")).Grow(1).MinHeight(0).Center().Children(func() {
				ui.Box(c.Key("etched-spindle")).Size(plate, plate).Center().Children(func() {
					ui.Image(c, etchedPlate()).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Contain).PassThrough().AccessHidden(true)
					if f, ok := deckFraction(a.pl.Position(), a.pl.Duration()); ok {
						dx, dy := deckVector(f)
						ui.Box(c.Key("elapsed-needle")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
							radius := min(r.W, r.H) / 2
							x, y := r.X+r.W*.5, r.Y+r.H*.5
							u, v := float32(dx)*radius, float32(dy)*radius
							// Four real-position pixels: the immediate-mode Line primitive
							// is axis-aligned, so don't use it for an oblique needle.
							dot := max(2, radius*.02)
							for i := range 5 {
								q := float32(.864) + float32(i)*.024
								p.Fill(ui.Rect{X: x + q*u - dot/2, Y: y + q*v - dot/2, W: dot, H: dot}, etchedInk, 0)
							}
						})
					}
					label := plate * .405
					ui.Box(c.Key("record-label")).Label(l10n.T("Album cover")).Absolute().Left((plate-label)/2).Top((plate-label)/2).Size(label, label).Radius(label / 2).Clip().Background(ui.Hex("#40423d")).Children(func() {
						if cover := bitmap(art); cover != nil {
							ui.Image(c, cover).Size(label, label).Fit(ui.Cover).PassThrough().AccessHidden(true)
						} else {
							ui.Box(c.Key("spindle-hole")).Absolute().Left(label*.45).Top(label*.45).Size(label*.1, label*.1).Radius(label * .05).Background(etchedBed).PassThrough()
						}
					})
				})
			})
			// Two tabs at the foot of the hardware: both values come from playback.
			ui.Row(c.Key("etched-time")).Direction(ui.LeftToRight).Height(32).AlignItems(ui.Center).PaddingX(9).
				Background(ui.Hex("#20221e")).Border(1, rail).Children(func() {
				f, ok := deckFraction(a.pl.Position(), a.pl.Duration())
				percent := "—"
				if ok {
					percent = strconv.Itoa(int(math.Round(f*100))) + "%"
				}
				ui.Text(c, clock(a.pl.Position())).FontSize(17).FontWeight(700).FontFeatures("tnum").TextColor(etchedInk)
				ui.Box(c).Grow(1)
				ui.Text(c, percent).FontSize(12).FontFeatures("tnum").TextColor(etchedInk)
			})
		})
		ui.Column(c.Key("etched-display")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Clip().Radius(4).
			Background(ui.Hex("#151916")).Border(1, rail).Padding(10, 16, 0, 16).Children(func() {
			heading := l10n.T("Up next")
			if a.npPane == paneLyrics {
				heading = lyricsName(tr)
			}
			deckTool(c, "readout", heading)
			ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Padding(6, 0, 0, 0).Children(func() {
				if a.npPane == paneLyrics {
					a.lyricsPane(c, tr, h)
				} else {
					a.queuePane(c)
				}
			})
		})
	})
	ui.Column(c.Key("etched-controls")).Shrink(0).Margin(0, inset, 12, inset).Padding(9, 0, 0, 0).Radius(3).
		Background(etchedBed).Border(1, rail).Children(func() { a.playbackDeck(c, tr, art, tint, etchedInk, true) })
}
