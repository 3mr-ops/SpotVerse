package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
