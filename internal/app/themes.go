package app

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo/ui"
)

//go:embed fonts/Inter.ttf
var interFont []byte

//go:embed fonts/IBMPlexSansArabic-Regular.ttf
var arabicRegular []byte

//go:embed fonts/IBMPlexSansArabic-SemiBold.ttf
var arabicSemibold []byte

//go:embed fonts/IBMPlexSansArabic-Bold.ttf
var arabicBold []byte

func init() {
	for _, face := range []struct {
		family string
		data   []byte
	}{{"Inter", interFont}, {"IBM Plex Sans Arabic", arabicRegular}, {"IBM Plex Sans Arabic", arabicSemibold}, {"IBM Plex Sans Arabic", arabicBold}} {
		if err := ui.RegisterFont(face.data, face.family); err != nil {
			log.Printf("font %s: %v", face.family, err)
		}
	}
}

type appColorTheme struct {
	id, name                  string
	dark                      bool
	bg, sidebar, text, accent string
	onAccent                  string
}

const studioPaperTheme = "studio-paper"

var appThemes = []appColorTheme{
	liquidGlassTheme,
	pixelAppTheme,
	carbonTheme,
	chromeTheme,
	y2kTheme,
	{dotMatrixTheme, "Dot Matrix", true, "#111315", "#1D2023", "#F6F6F1", "#FF715A", "#171719"},
	{"signal", "Signal", true, "#171221", "#251932", "#FAF3FF", "#F8D271", "#21172A"},
	{studioPaperTheme, "Studio Paper", false, "#FAF4E9", "#EDE2D0", "#27221D", "#833B31", "#FFFFFF"},
	{"midnight", "Midnight", true, "#080B11", "#101622", "#EDF4FF", "#76E2CC", "#062622"},
	{"material-light", "Material 3 Light", false, "#F9F9FF", "#EEF0FA", "#191C23", "#405F90", "#FFFFFF"},
	{"material-dark", "Material 3 Dark", true, "#111318", "#1C2028", "#E2E2E9", "#ABC7FF", "#10305E"},
	{"blue-hour", "Blue Hour", true, "#101929", "#17253B", "#EDF4FF", "#91BFFF", "#102242"},
	{"velvet-room", "Velvet Room", true, "#23131E", "#321D2D", "#FBEAF3", "#F4A8CD", "#40172E"},
	{"fern-glass", "Fern Glass", true, "#11201D", "#1A2F29", "#E4F6EE", "#92DDB6", "#123225"},
	{"record-sleeve", "Record Sleeve", false, "#FFF1DB", "#F0D8B9", "#392616", "#963A23", "#FFFFFF"},
	{"porcelain-radio", "Porcelain Radio", false, "#F1F4F4", "#DDE9E9", "#193438", "#20616D", "#FFFFFF"},
}

// Keep the Mini player's independent selector exactly as it was.
var selectableAppThemes = func() []appColorTheme {
	themes := make([]appColorTheme, 0, len(appThemes)-1)
	for _, theme := range appThemes {
		if theme.id != studioPaperTheme && theme.id != chromeThemeID && theme.id != y2kThemeID {
			themes = append(themes, theme)
		}
	}
	return themes
}()

func hiddenAppPalette(id string) bool {
	switch id {
	case "porcelain-radio", "record-sleeve", "fern-glass":
		return true
	}
	return false
}

// Only the app-level choices and static comparison are simplified. Existing
// renderer IDs, including hidden saved palettes, are still understood.
var appearanceThemeOptions = func() []appColorTheme {
	themes := make([]appColorTheme, 0, len(selectableAppThemes))
	for _, theme := range selectableAppThemes {
		if hiddenAppPalette(theme.id) || theme.id == materialDarkAppID {
			continue
		}
		if theme.id == materialLightAppID {
			theme.name = "Material 3"
		}
		themes = append(themes, theme)
		if theme.id == carbonThemeID {
			themes = append(themes, chromeTheme, y2kTheme)
		}
	}
	return themes
}()

func selectedAppTheme(id string) *appColorTheme {
	for i := range appThemes {
		if appThemes[i].id == id {
			return &appThemes[i]
		}
	}
	return nil
}

func (s *appColorTheme) colors() palette {
	base := ui.LightTheme()
	if s.dark {
		base = ui.DarkTheme()
	}
	p := paletteFor(base)
	p.bg, p.sidebar, p.text = ui.Hex(s.bg), ui.Hex(s.sidebar), ui.Hex(s.text)
	p.accent, p.onAccent = ui.Hex(s.accent), ui.Hex(s.onAccent)
	p.muted, p.faint = p.text.Alpha(0.70), p.text.Alpha(0.46)
	p.hairline, p.hover, p.press = p.text.Alpha(0.11), p.text.Alpha(0.08), p.text.Alpha(0.15)
	switch s.id {
	case liquidGlassThemeID:
		p.identity = &liquidGlassIdentity
	case dotMatrixTheme:
		p.identity = &matrixIdentity
	case carbonThemeID:
		p.identity = &carbonIdentity
	case chromeThemeID:
		p.identity = &chromeIdentity
	case y2kThemeID:
		p.identity = &y2kIdentity
	case pixelAppThemeID:
		p.identity = &pixelAppIdentity
	case "material-light":
		p.identity = &lightMaterialIdentity
	case "material-dark":
		p.identity = &darkMaterialIdentity
	case "midnight":
		p.identity = &midnightIdentity
	case studioPaperTheme:
		p.identity = &paperIdentity
	case "signal":
		p.identity = &signalIdentity
	}
	if m := p.identity; m != nil {
		p.muted, p.hairline = m.variant, m.outline
	}
	return p
}

func (s *appColorTheme) apply(t *ui.Theme) palette {
	p := s.colors()
	applyThemePalette(t, p)
	return p
}

func applyThemePalette(t *ui.Theme, p palette) {
	t.Dark = p.dark
	t.Background, t.Surface, t.Border = p.bg, p.sidebar, p.hairline
	t.SurfaceHover, t.SurfacePressed = p.sidebar.Mix(p.text, 0.08), p.sidebar.Mix(p.text, 0.15)
	t.Text, t.TextMuted = p.text, p.muted
	t.AccentHover, t.AccentPressed = p.accent.Mix(p.text, 0.08), p.accent.Mix(p.text, 0.14)
	t.Focus, t.InactiveAccent, t.Scrollbar = p.accent, p.accent, p.faint
	t.Inverse, t.InverseText = p.text, p.bg
	if m := p.identity; m != nil {
		t.Radius, t.Spacing = m.controlRadius, m.spacing
		t.Surface = m.raised
		t.SurfaceHover, t.SurfacePressed = m.raised.Mix(p.text, .08), m.raised.Mix(p.text, .13)
		t.FocusRingOffset = 2
	}
}
