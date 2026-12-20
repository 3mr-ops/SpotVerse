package app

import (
	_ "embed"
	"fmt"
	"log"
	"sync"

	"github.com/egoist/mygo/ui"
)

const (
	quoteSerifFamily    = "Source Serif 4 Display"
	quoteNaskhFamily    = "Noto Naskh Arabic"
	quotePlexMonoFamily = "IBM Plex Mono"
	quoteKufiFamily     = "Noto Kufi Arabic"
)

// These are the unmodified static fonts from the first-party releases
// listed in licenses/README.txt. They are only registered by Quote Studio.
//
//go:embed fonts/SourceSerif4Display-Regular.ttf
var quoteSourceSerif []byte

//go:embed fonts/NotoNaskhArabic-Regular.ttf
var quoteNotoNaskh []byte

//go:embed fonts/IBMPlexMono-Medium.ttf
var quotePlexMono []byte

//go:embed fonts/NotoKufiArabic-Medium.ttf
var quoteNotoKufi []byte

var registerQuoteTypefaces = sync.OnceValue(func() error {
	for _, asset := range []struct {
		name string
		data []byte
	}{
		{quoteSerifFamily, quoteSourceSerif}, {quoteNaskhFamily, quoteNotoNaskh},
		{quotePlexMonoFamily, quotePlexMono}, {quoteKufiFamily, quoteNotoKufi},
	} {
		if err := ui.RegisterFont(asset.data, asset.name); err != nil {
			err = fmt.Errorf("quote font %s: %w", asset.name, err)
			log.Print(err)
			return err
		}
	}
	return nil
})

type quoteTypeTreatment struct {
	name, description         string
	latin, arabic             string
	latinWeight, arabicWeight int
	sizeAdjustment, lineGap   float32
}

var lyricQuoteFonts = [...]quoteTypeTreatment{
	{"Editorial", "Display serif / Naskh", quoteSerifFamily, quoteNaskhFamily, 400, 400, 2, 8},
	{"Liner notes", "Typewriter / geometric Kufi", quotePlexMonoFamily, quoteKufiFamily, 500, 500, -2, 9},
	{"Clean studio", "Modern sans / Arabic sans", "Inter", "IBM Plex Sans Arabic", 600, 600, 0, 7},
}

func quoteTypeFor(index int) quoteTypeTreatment {
	if index < 0 || index >= len(lyricQuoteFonts) {
		return lyricQuoteFonts[0]
	}
	return lyricQuoteFonts[index]
}

// Give the dominant script its own face but retain both families for
// mixed-script lines, and the normal application fallback thereafter.
// The complete paragraph still goes through native bidi shaping.
func (t quoteTypeTreatment) face(text string) (font string, weight int) {
	if lyricDirection(text) == ui.RightToLeft && arabicLyric(text) {
		return t.arabic + ", " + t.latin + ", " + quoteFont, t.arabicWeight
	}
	return t.latin + ", " + t.arabic + ", " + quoteFont, t.latinWeight
}
