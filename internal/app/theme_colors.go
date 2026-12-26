package app

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

type themeColorSet struct {
	Primary   string `json:"primary,omitempty"`
	Secondary string `json:"secondary,omitempty"`
}
type paletteMemo struct {
	dark    bool
	edit    themeColorSet
	palette palette
}

var colorLinear = func() [256]float64 {
	var out [256]float64
	for i := range out {
		x := float64(i) / 255
		if x <= .04045 {
			out[i] = x / 12.92
		} else {
			out[i] = math.Pow((x+.055)/1.055, 2.4)
		}
	}
	return out
}()

func paletteContrast(a, b ui.Color) float64 {
	luminance := func(c ui.Color) float64 {
		return .2126*colorLinear[c.R] + .7152*colorLinear[c.G] + .0722*colorLinear[c.B]
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}
func paletteInk(requested, safe ui.Color, ratio float64, surfaces ...ui.Color) ui.Color {
	for i := 0; i <= 16; i++ {
		v := requested.Mix(safe, float32(i)/16)
		ok := true
		for _, s := range surfaces {
			if paletteContrast(v, s) < ratio {
				ok = false
				break
			}
		}
		if ok {
			return v
		}
	}
	return safe
}
func paletteSurface(base, tint, ink ui.Color, amount float32) ui.Color {
	for i := 16; i >= 1; i-- {
		v := base.Mix(tint, amount*float32(i)/16)
		if paletteContrast(v, ink) >= 6 {
			return v
		}
	}
	return base
}
func paletteReadableOn(surface ui.Color) ui.Color {
	light, dark := ui.RGB(255, 255, 255), ui.RGB(0, 0, 0)
	if paletteContrast(light, surface) > paletteContrast(dark, surface) {
		return light
	}
	return dark
}
func paletteHex(c ui.Color) string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

func (a *app) themePalette(id string, dark bool) palette {
	t := selectedAppTheme(id)
	var p palette
	if t != nil {
		dark = t.dark
	}
	edit, exists := a.settings.ThemeColors[id]
	if exists {
		if cached, ok := a.themeColorMemo[id]; ok && cached.dark == dark && cached.edit == edit {
			return cached.palette
		}
	}
	if t != nil {
		p = t.colors()
	} else if dark {
		p = paletteFor(ui.DarkTheme())
	} else {
		p = paletteFor(ui.LightTheme())
	}
	if !exists || edit == (themeColorSet{}) {
		return p
	}
	p = themePaletteWithColors(id, p, edit)
	if a.themeColorMemo == nil {
		a.themeColorMemo = make(map[string]paletteMemo)
	}
	a.themeColorMemo[id] = paletteMemo{dark, edit, p}
	return p
}
func themePaletteWithColors(id string, p palette, edit themeColorSet) palette {
	primary, prime := customThemeColor(edit.Primary)
	secondary, second := customThemeColor(edit.Secondary)
	if prime || second {
		if second {
			p.bg = paletteSurface(p.bg, secondary, p.text, .39)
			p.sidebar = paletteSurface(p.sidebar, secondary, p.text, .58)
		}
		raised := p.sidebar
		if p.identity != nil {
			m := *p.identity
			if second {
				m.raised = paletteSurface(m.raised, secondary, p.text, .56)
				m.nowPlaying = paletteSurface(m.nowPlaying, secondary, white, .49)
			}
			p.identity = &m
			raised = m.raised
		}
		if !prime {
			primary = p.accent
		}
		p.accent = paletteInk(primary, p.text, 4.5, p.bg, p.sidebar, raised)
		p.onAccent = paletteInk(p.onAccent, paletteReadableOn(p.accent), 4.5, p.accent)
		p.muted = paletteInk(p.bg.Mix(p.text, .70), p.text, 4.5, p.bg, p.sidebar, raised)
		p.faint = paletteInk(p.bg.Mix(p.text, .48), p.text, 3, p.bg, p.sidebar, raised)
		if m := p.identity; m != nil {
			m.variant = p.muted
			switch id {
			case "signal":
				m.selected = p.accent
			case carbonThemeID:
				// Ivory panels stay neutral even when the signal accent changes.
			default:
				m.selected = paletteSurface(m.raised, p.accent, p.text, .32)
			}
			m.onSelected = paletteInk(m.onSelected, paletteReadableOn(m.selected), 4.5, m.selected)
		}
	}
	return p
}
func (a *app) themeColorsActive() bool {
	v := a.settings.ThemeColors[a.settings.AppTheme]
	return v.Primary != "" || v.Secondary != ""
}
func (a *app) setThemeColorSet(id string, edit themeColorSet) {
	if a.settings.ThemeColors == nil {
		a.settings.ThemeColors = make(map[string]themeColorSet)
	}
	// An empty entry records a reset to factory colors rather than inheriting the older global tint again.
	a.settings.ThemeColors[id] = edit
	a.changed()
}
