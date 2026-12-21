package app

import (
	_ "embed"
	"log"
	"sync"
	"unicode"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/sfnt"
)

const (
	carbonDisplayFamily = "SpotVerse Doto"
	carbonBodyFamily    = "SpotVerse Geist Sans"
)

// Original upstream Doto. See licenses/README.txt for its pinned source and OFL.
//
//go:embed fonts/Doto.ttf
var carbonDisplayFont []byte

// Unmodified Geist Sans from the public Vercel release, not an OEM asset.
// See licenses/README.txt for its pinned source and OFL.
//
//go:embed fonts/GeistSans.ttf
var carbonBodyFont []byte

var registerCarbonBody = sync.OnceValue(func() bool {
	if err := ui.RegisterFont(carbonBodyFont, carbonBodyFamily); err != nil {
		log.Printf("Carbon body font: %v", err)
		return false
	}
	return true
})

// Use Headline when installed, with Geist as the bundled solid fallback. The text engine
// resolves missing Arabic, CJK and mixed runs from the existing stack
// and then the platform. Keep these full stack strings constant per locale.
func (a *app) mainWindowTypeface() string {
	base := appFont()
	if a.y2kActive() && base != appFontJapanese && base != appFontArabic {
		return "Tahoma, " + base
	}
	if !a.carbonActive() || !registerCarbonBody() {
		return base
	}
	switch base {
	case appFontSystem:
		return carbonLocalHeadlineFamilies + ", " + carbonBodyFamily + ", " + appFontSystem
	case appFontJapanese:
		return carbonBodyFamily + ", " + appFontJapanese
	case appFontArabic:
		return carbonBodyFamily + ", " + appFontArabic
	default:
		return carbonLocalHeadlineFamilies + ", " + carbonBodyFamily + ", " + appFontDefault
	}
}

// A selected visualizer or an independent player surface retains the
// existing text theme, even when the Carbon library and dock are behind it.
func (a *app) carbonKeepsNativePlayerFont(w float32) bool {
	if !a.carbonActive() {
		return false
	}
	mode := a.lyricsVisualizerMode()
	return (mode != "" && mode != "album") || a.npPane == paneStage || a.theater() ||
		(a.pl.ShowsVideo() && a.mvPage() != nil) ||
		(a.portraitAvailable() && portraitForWidth(w, a.portraitCompact))
}

func (a *app) nowPlayingTypography(c *ui.Context, w float32) ui.Element {
	if a.carbonKeepsNativePlayerFont(w) {
		theme := *c.Theme()
		theme.Font = appFont()
		return ui.Themed(c, &theme)
	}
	return ui.Box(c)
}

// Match Quote Studio: keep the embedded asset local, register only on the
// first actual use, and never replace the app's text family globally.
var registerCarbonDisplay = sync.OnceValue(func() bool {
	if err := ui.RegisterFont(carbonDisplayFont, carbonDisplayFamily); err != nil {
		log.Printf("Carbon display font: %v", err)
		return false
	}
	return true
})

func carbonDisplaySupported(content string) bool {
	bearing := false
	for _, r := range content {
		switch {
		case unicode.Is(unicode.Latin, r), r >= '0' && r <= '9':
			bearing = true
		case unicode.IsSpace(r), unicode.IsPunct(r), unicode.IsMark(r):
			// Punctuation may use the regular application fallback. Arabic
			// or other non-Latin letters do not enter the dotted face.
		default:
			return false
		}
	}
	return bearing
}

func carbonDisplay(c *ui.Context, text ui.Element, content string, size float32) ui.Element {
	if !c.Preferences().HighContrast && carbonDisplaySupported(content) && registerCarbonDisplay() {
		fallback := c.Theme().Font
		if fallback == "" {
			fallback = appFont()
		}
		return text.Font(carbonDisplayFamily + ", " + fallback).FontSize(size).FontWeight(700).LetterSpacing(0)
	}
	return text
}

func carbonHeadlineTypeface(c *ui.Context, e ui.Element, content string) ui.Element {
	if !c.Preferences().HighContrast && carbonDisplaySupported(content) && registerQuoteTypefaces() == nil {
		return e.Font(carbonLocalHeadlineFamilies + ", " + quotePlexMonoFamily + ", " + appFont()).FontWeight(500)
	}
	return e
}

var carbonLyricMono = sync.OnceValue(func() *sfnt.Font {
	font, _ := sfnt.Parse(quotePlexMono)
	return font
})

// Keep the non-dotted type across both Latin and Cyrillic when the bundled
// font can shape every letter, otherwise preserve the app's script fallbacks.
func carbonLyricTypeface(c *ui.Context, e ui.Element, content string) ui.Element {
	font := carbonLyricMono()
	if font == nil || c.Preferences().HighContrast {
		return e
	}
	var b sfnt.Buffer
	for _, r := range content {
		if unicode.IsLetter(r) || unicode.IsMark(r) {
			if glyph, err := font.GlyphIndex(&b, r); err != nil || glyph == 0 {
				return e
			}
		}
	}
	if registerQuoteTypefaces() != nil {
		return e
	}
	return e.Font(carbonLyricFamily(content, appFont())).FontWeight(500)
}

// This is an optional system face, not an app asset. Preserve the existing
// Plex and native script fallbacks without installing or fetching anything.
const carbonLocalHeadlineFamilies = "NType 82 Headline, NType82 Headline, NType82-Headline"

func carbonLyricFamily(content, fallback string) string {
	stack := quotePlexMonoFamily + ", " + fallback
	latin := false
	for _, r := range content {
		if unicode.IsLetter(r) {
			if !unicode.Is(unicode.Latin, r) {
				return stack
			}
			latin = true
		}
	}
	if latin {
		return carbonLocalHeadlineFamilies + ", " + stack
	}
	return stack
}
