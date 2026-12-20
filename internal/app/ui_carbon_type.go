package app

import (
	_ "embed"
	"log"
	"sync"
	"unicode"

	"github.com/egoist/mygo/ui"
)

const carbonDisplayFamily = "SpotVerse Doto"

// Original upstream Doto. See licenses/README.txt for its pinned source and OFL.
//
//go:embed fonts/Doto.ttf
var carbonDisplayFont []byte

// Match Quote Studio: keep the embedded asset local, register only on the
// first actual use, and never replace the app's normal text family.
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
		return text.Font(carbonDisplayFamily + ", " + appFont()).FontSize(size).FontWeight(700).LetterSpacing(0)
	}
	return text
}
