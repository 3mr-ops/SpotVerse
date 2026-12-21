package app

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const (
	carbonSignalScan     = "signal-scan"
	carbonBlackoutGrille = "blackout-grille"
	carbonWidgetDeck     = "widget-deck"
)

var carbonScreenLayouts = []struct{ id, name string }{
	{"", "Frost"},
	{carbonSignalScan, "Signal Scan"},
	{carbonBlackoutGrille, "Blackout Grille"},
	{carbonWidgetDeck, "Widget Deck"},
}

func carbonScreenLayout(id string) string {
	switch id {
	case carbonSignalScan, carbonBlackoutGrille, carbonWidgetDeck:
		return id
	}
	return ""
}

func (a *app) carbonScreenPicker(c *ui.Context) {
	ui.Row(c.Key("fullscreen-looks")).ZIndex(2).FillWidth().Wrap().Gap(4).Children(func() {
		for _, opt := range carbonScreenLayouts {
			active := carbonScreenLayout(a.settings.CarbonFullscreen) == opt.id
			if a.carbonChoice(c.Key(opt.id), opt.name, active, ui.Color{}) && !active {
				a.settings.CarbonFullscreen = opt.id
				a.settings.save()
				a.redraw()
			}
		}
	})
}

type carbonScreenArt struct {
	cover  *artwork
	mode   string
	bitmap *ui.Bitmap
}

func (a *app) carbonScreenTexture(art *artwork, mode string) *ui.Bitmap {
	if art == nil || art.matrixSource == nil {
		return nil
	}
	slot := &a.carbonScreenArtwork
	if slot.cover == art && slot.mode == mode {
		return slot.bitmap
	}
	// One static texture per active album and selected layout; never regenerated
	// on lyric ticks, paused frames or resizes.
	*slot = carbonScreenArt{art, mode, ui.NewBitmap(carbonScreenRaster(art.matrixSource, mode))}
	return slot.bitmap
}

func carbonScreenRaster(src image.Image, mode string) *image.RGBA {
	const step = 5
	const cells = 112
	const size = step * cells
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	bounds := src.Bounds()
	for row := range cells {
		for col := range cells {
			r, g, b, _ := src.At(bounds.Min.X+col*bounds.Dx()/cells, bounds.Min.Y+row*bounds.Dy()/cells).RGBA()
			luma := (.2126*float64(r) + .7152*float64(g) + .0722*float64(b)) / 65535
			v := math.Pow(max(0, (luma-.075)/.925), .88)
			for y := range step {
				for x := range step {
					dx, dy := float64(x)-2, float64(y)-2
					var area float64
					switch mode {
					case carbonSignalScan:
						area = .94
						if y == 4 {
							area = .16
						} else if y == 3 {
							area = .57
						}
						if x == 4 {
							area *= .60
						}
					case carbonWidgetDeck:
						area = min(1, max(0, .55+v*2.35-max(math.Abs(dx), math.Abs(dy))))
					default:
						area = min(1, max(0, .49+v*2.52-math.Sqrt(dx*dx+dy*dy)))
					}
					ink := uint8(13 + 210*area*v)
					out.SetRGBA(col*step+x, row*step+y, color.RGBA{ink, ink, ink, 255})
				}
			}
		}
	}
	return out
}

func (a *app) carbonScreenStage(c *ui.Context, tr *spotify.Track, art *artwork, mode string, w, h, padding float32, reader func(*ui.Context, float32)) {
	p := a.pal
	inner := max(1, w-2*padding)
	texture := (*ui.Bitmap)(nil)
	if !c.Preferences().HighContrast && !c.Preferences().ReduceTransparency {
		texture = a.carbonScreenTexture(art, mode)
	} else {
		a.carbonScreenArtwork = carbonScreenArt{}
	}
	paint := func(c *ui.Context, horizontal bool) {
		if texture == nil {
			return
		}
		ui.Image(c.Key("album-matrix"), texture).Absolute().Top(0).Bottom(0).Start(0).End(0).Fit(ui.Cover).PassThrough()
		g := ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: p.identity.nowPlaying.Alpha(.05), At: 0}, {Color: p.identity.nowPlaying.Alpha(.24), At: .54}, {Color: p.identity.nowPlaying, At: 1},
		}}
		if horizontal {
			g.Angle = 90
			if c.Direction() == ui.RightToLeft {
				g.Angle = 270
			}
			g.Stops = []ui.GradientStop{{Color: p.identity.nowPlaying, At: 0}, {Color: p.identity.nowPlaying.Alpha(.37), At: .26}, {Color: p.identity.nowPlaying.Alpha(.10), At: 1}}
		}
		ui.Box(c.Key("art-fade")).Absolute().Start(0).End(0).Top(0).Bottom(0).LinearGradient(g).PassThrough()
	}
	switch mode {
	case carbonSignalScan:
		bannerHeight := float32(104)
		if texture != nil {
			bannerHeight = min(h*.43, max(110, h-402))
		}
		ui.Box(c.Key("scan-banner")).FillWidth().Height(bannerHeight).Clip().Children(func() {
			paint(c.Key("scan"), false)
			if texture != nil {
				ui.Box(c.Key("signal-title-shade")).Absolute().Start(0).End(0).Top(0).Height(min(200, bannerHeight)).
					LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
						{Color: p.identity.nowPlaying.Alpha(.84), At: 0},
						{Color: p.identity.nowPlaying.Alpha(.76), At: .46},
						{Color: p.identity.nowPlaying.Alpha(0), At: 1},
					}}).PassThrough().AccessHidden(true)
			}
			ui.Column(c.Key("signal-title")).ZIndex(2).FillWidth().Padding(15, 21).Gap(4).Children(func() {
				carbonTitle(c.Key("track"), tr.Name, min(53, max(24, w*.059)), p.text).SingleLine().Role(ui.RoleHeading).Level(2)
				if album := strings.TrimSpace(tr.Album.Name); album != "" {
					metadataText(c.Key("album"), album).FontSize(15).TextColor(p.muted).SingleLine()
				}
			})
		})
		ui.Column(c.Key("scan-reader")).FillWidth().Grow(1).MinHeight(0).Children(func() { reader(c.Key("reader"), inner) })
	case carbonBlackoutGrille:
		ui.Box(c.Key("grille-stage")).FillWidth().Grow(1).MinHeight(0).Children(func() {
			split := texture != nil && w >= 820
			readW := inner
			if split {
				readW *= .57
				ui.Box(c.Key("grille-art")).Absolute().Top(0).Bottom(0).End(0).Width(inner * .50).Clip().PassThrough().Children(func() { paint(c.Key("grille"), true) })
			}
			ui.Column(c.Key("grille-reader")).ZIndex(2).Width(readW).FillHeight().MinHeight(0).Gap(5).Children(func() {
				carbonTitle(c, tr.Name, min(40, max(19, w*.045)), p.text).SingleLine().Role(ui.RoleHeading).Level(2)
				if artist := tr.ArtistNames(); artist != "" {
					metadataText(c.Key("grille-artist"), artist).FontSize(13).TextColor(p.muted).SingleLine()
				}
				reader(c.Key("reader"), readW)
			})
		})
	case carbonWidgetDeck:
		ui.Column(c.Key("widget-deck")).FillWidth().Grow(1).MinHeight(0).Radius(19).
			Padding(12, 16, 10, 16).Background(p.identity.raised).Gap(8).Children(func() {
			ui.Row(c.Key("widget-caption")).FillWidth().MinHeight(60).AlignItems(ui.Center).Gap(12).Children(func() {
				if texture != nil {
					ui.Image(c.Key("widget-matrix"), texture).Size(56, 56).Shrink(0).Radius(5).Fit(ui.Contain).PassThrough().AccessHidden(true)
				}
				ui.Column(c.Key("widget-track")).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, l10n.T("Now Playing")).FontSize(11).TextColor(p.muted).SingleLine()
					carbonTitle(c, tr.Name, 19, p.text).SingleLine().Role(ui.RoleHeading).Level(2)
					if artist := tr.ArtistNames(); artist != "" {
						metadataText(c, artist).FontSize(13).TextColor(p.muted).SingleLine()
					}
				})
				a.carbonClock(c.Key("widget-time"), clock(a.pl.Position()), ui.End)
			})
			ui.Divider(c).Background(p.hairline)
			reader(c.Key("reader"), max(1, inner-32))
		})
	}
}
