package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/sfnt"
)

func TestQuoteTypefaceAssetsAndScriptPairing(t *testing.T) {
	if err := registerQuoteTypefaces(); err != nil {
		t.Fatal(err)
	}
	size := 0
	for _, test := range []struct {
		font          []byte
		name, license string
		glyph         rune
	}{
		{quoteSourceSerif, quoteSerifFamily, "SourceSerif4-OFL.txt", 'Q'},
		{quoteNotoNaskh, quoteNaskhFamily, "NotoNaskhArabic-OFL.txt", 'ل'},
		{quotePlexMono, quotePlexMonoFamily, "IBMPlexMono-OFL.txt", 'Q'},
		{quoteNotoKufi, quoteKufiFamily, "NotoKufiArabic-OFL.txt", 'ل'},
	} {
		size += len(test.font)
		f, err := sfnt.Parse(test.font)
		if err != nil {
			t.Fatalf("%s is not a usable binary: %v", test.name, err)
		}
		index, err := f.GlyphIndex(&sfnt.Buffer{}, test.glyph)
		if err != nil || index == 0 {
			t.Fatalf("%s is missing %c: %v", test.name, test.glyph, err)
		}
		doc, err := os.ReadFile(filepath.Join("..", "..", "licenses", test.license))
		if err != nil || !strings.Contains(string(doc), "SIL OPEN FONT LICENSE") {
			t.Fatalf("%s cannot ship without its OFL", test.name)
		}
	}
	if size > 1<<20 {
		t.Fatalf("quote-specific fonts exceed their 1 MiB budget: %d bytes", size)
	}
	for i, treatment := range lyricQuoteFonts {
		lat, _ := treatment.face("A new song · ليلٌ")
		rtl, _ := treatment.face("لَيْلٌ جَدِيدٌ · Side B")
		if !strings.HasPrefix(lat, treatment.latin+", "+treatment.arabic+", ") ||
			!strings.HasPrefix(rtl, treatment.arabic+", "+treatment.latin+", ") {
			t.Fatalf("mixed script pairing missing either priority face in treatment %d: %s / %s", i, lat, rtl)
		}
	}
}

// The same compact choices must create materially different layouts in
// either script; an explicit alignment never gets replaced by the preset.
func TestQuoteTypefaceCompositionPolicies(t *testing.T) {
	book, liner, poster := quoteTypeFor(0), quoteTypeFor(1), quoteTypeFor(2)
	for _, story := range []bool{false, true} {
		if book.size(story)-liner.size(story) < 10 || poster.size(story)-book.size(story) < 5 {
			t.Fatalf("the treatments have converged at story=%v", story)
		}
	}
	for i, kind := range lyricQuoteFonts {
		want := ui.Start
		if i == 2 {
			want = ui.Center
		}
		if got := kind.alignment(0, ui.End); got != want {
			t.Fatalf("%s lost its default composition", kind.name)
		}
		for setting, explicit := range []ui.Align{ui.Start, ui.Center, ui.End} {
			if got := kind.alignment(setting+1, explicit); got != explicit {
				t.Fatalf("%s overrode explicit alignment %d", kind.name, setting)
			}
		}
		for j := 0; j <= quoteAlbumPalette; j++ {
			card := lyricQuoteCard{style: 2, palette: j, albumTint: ui.Hex("#FF66AA")}
			s := card.resolvedStyle()
			if got := paletteContrast(s.ink, kind.backdrop(s)); got < 7 {
				t.Fatalf("%s lost lyric contrast in palette %d: %.2f", kind.name, j, got)
			}
		}
	}
	_, latinWeight := poster.face("Light")
	_, arabicWeight := poster.face("ضَوْءٌ")
	if latinWeight != 800 || arabicWeight != 700 {
		t.Fatal("poster no longer selects the registered Inter and Arabic bold weights")
	}
}
