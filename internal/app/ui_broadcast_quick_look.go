package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

const broadcastQuickLookWide = 420

// Original dot glyphs built once, then drawn as a single vector per widget.
func quickLookGlyph(rows ...string) *ui.SVG {
	var path strings.Builder
	for y, row := range rows {
		for x, d := range row {
			if d == 'x' {
				fmt.Fprintf(&path, "<circle cx='%d' cy='%d' r='0.82'/>", 4+x*2, 4+y*2)
			}
		}
	}
	return fillIcon(path.String())
}

var (
	quickLookSun   = quickLookGlyph("....x....", ".x.....x.", "...xxx...", "..xxxxx..", "x.xxxxx.x", "..xxxxx..", "...xxx...", ".x.....x.", "....x....")
	quickLookCloud = quickLookGlyph(".........", ".........", "...xxx...", "..xxxxx..", ".xxxxxxx.", "xxxxxxxxx", "xxxxxxxxx", ".xxxxxxx.", ".........")
	quickLookFog   = quickLookGlyph(".........", ".........", "..xxxxx..", ".........", "xxxxxxxxx", ".........", ".xxxxxxx.", ".........", ".........")
	quickLookRain  = quickLookGlyph(".........", "...xxx...", "..xxxxx..", ".xxxxxxx.", "xxxxxxxxx", ".xxxxxxx.", "..x.x.x..", ".x.x.x...", ".........")
	quickLookSnow  = quickLookGlyph(".........", "...xxx...", "..xxxxx..", ".xxxxxxx.", "xxxxxxxxx", ".xxxxxxx.", "..x...x..", "....x....", "..x...x..")
	quickLookStorm = quickLookGlyph(".........", "...xxx...", "..xxxxx..", ".xxxxxxx.", "xxxxxxxxx", ".xxxxxxx.", "....xx...", "...xx....", "....x....")
)

func broadcastWeatherLook(code int) (string, *ui.SVG) {
	switch code {
	case 0:
		return "Clear sky", quickLookSun
	case 1, 2:
		return "Partly cloudy", quickLookCloud
	case 3:
		return "Cloudy", quickLookCloud
	case 45, 48:
		return "Fog", quickLookFog
	case 51, 53, 55, 56, 57, 61, 63, 65, 66, 67, 80, 81, 82:
		return "Rain", quickLookRain
	case 71, 73, 75, 77, 85, 86:
		return "Snow", quickLookSnow
	case 95, 96, 99:
		return "Thunderstorm", quickLookStorm
	default:
		return "Weather", quickLookCloud
	}
}

func (a *app) broadcastQuickLook(c *ui.Context, city broadcastWeatherCity, width float32) {
	p := a.pal
	now := c.Now().Local()
	if !a.homeLayout.preview {
		c.After(max(time.Millisecond, time.Minute-now.Sub(now.Truncate(time.Minute))))
	}
	wide := width >= broadcastQuickLookWide
	body := ui.Column(c).FillWidth().Grow(1).MinHeight(0).Gap(12)
	if wide {
		body.Row().AlignItems(ui.Stretch)
	}
	body.Children(func() {
		clock := ui.Column(c.Key("clock")).MinWidth(0).Center().Gap(8).Padding(12).Radius(12).Background(p.identity.raised)
		if wide {
			clock.Width(min(width*.52, width-226)).Shrink(0)
		} else {
			clock.FillWidth().Height(100).Shrink(0)
		}
		clock.Children(func() {
			ui.Box(c.Key("signal")).Size(6, 6).Radius(3).Background(p.accent).AccessHidden(true)
			digits := now.Format("15:04")
			size := float32(47)
			if wide {
				size = min(76, max(42, width*.13))
			}
			carbonDisplay(c, ui.Text(c.Key("digits"), digits).Direction(ui.LeftToRight).TextAlign(ui.Center).FontSize(size).TextColor(p.text), digits, size)
			metadataText(c.Key("date"), now.Format("2006-01-02")).Direction(ui.LeftToRight).FontSize(13).TextColor(p.muted)
		})
		weather := ui.Column(c.Key("weather-pane")).Grow(1).MinWidth(0).MinHeight(0).Padding(10, 9, 4, 9).Gap(4)
		if !wide {
			weather.FillWidth()
		}
		weather.Children(func() {
			metadataText(c.Key("weather-label"), l10n.T("Weather")).FontSize(12).TextColor(p.muted).SingleLine()
			a.broadcastWeatherBody(c.Key("weather"), city, true)
		})
	})
}
