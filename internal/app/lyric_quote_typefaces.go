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

type quoteComposition uint8

const (
	quoteBookPage quoteComposition = iota
	quoteLinerGrid
	quotePoster
)

type quoteTypeTreatment struct {
	name, description         string
	latin, arabic             string
	latinWeight, arabicWeight int
	composition               quoteComposition
	squareSize, storySize     float32
	lineGap, inset            float32
	specimenSize              float32
}

var lyricQuoteFonts = [...]quoteTypeTreatment{
	{"Editorial", "Display serif / Naskh", quoteSerifFamily, quoteNaskhFamily, 400, 400, quoteBookPage, 36, 44, 9, 12, 24},
	{"Liner notes", "Typewriter / geometric Kufi", quotePlexMonoFamily, quoteKufiFamily, 500, 500, quoteLinerGrid, 24, 29, 6, 12, 17},
	{"Clean studio", "Modern sans / Arabic sans", "Inter", "IBM Plex Sans Arabic", 800, 700, quotePoster, 42, 51, 4, 10, 25},
}

func (t quoteTypeTreatment) alignment(selected int, fallback ui.Align) ui.Align {
	if selected != 0 {
		return fallback
	}
	if t.composition == quotePoster {
		return ui.Center
	}
	return ui.Start
}

func (t quoteTypeTreatment) size(story bool) float32 {
	if story {
		return t.storySize
	}
	return t.squareSize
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
