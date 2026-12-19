package app

import (
	"bytes"
	"image/png"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

func TestLyricQuoteBounds(t *testing.T) {
	lines := []lyrics.Line{
		{Text: "First"}, {Text: "مَساءٌ مِن وَرَق · Side B"}, {Text: "Third"}, {Text: "Fourth"},
		{Text: "Fifth"}, {Text: strings.Repeat("ع", quoteRuneLimit)}, {Text: strings.Repeat("x", quoteRuneLimit+1)},
	}
	s := lyricQuoteState{total: len(lines)}
	for _, i := range []int{3, 1, 0, 2} {
		if !s.choose(lines, i) {
			t.Fatalf("rejected line %d", i)
		}
	}
	if !slices.Equal(s.selected, []int{0, 1, 2, 3}) || s.choose(lines, 4) {
		t.Fatal("selection reordered content or allowed a fifth line")
	}
	short := lyricQuoteState{total: 2}
	if !short.choose(lines, 0) || short.choose(lines, 1) {
		t.Fatal("can select the whole song")
	}
	cap := lyricQuoteState{total: len(lines)}
	if cap.choose(lines, 6) || !cap.choose(lines, 5) || cap.choose(lines, 0) {
		t.Fatal("did not enforce the character cap on whole lines or combined text")
	}
	if !cap.choose(lines, 5) || len(cap.selected) != 0 {
		t.Fatal("cannot deselect")
	}
}

func TestLyricQuoteNativePNG(t *testing.T) {
	colors := map[ui.Color]bool{}
	for i, style := range lyricQuoteStyles {
		t.Run(style.name, func(t *testing.T) {
			card := lyricQuoteCard{lines: []string{
				"مَساءٌ مِن وَرَقٍ · Side B", "We keep the lamps lit on the empty platform",
				"أُغْنِيَةٌ بَيْنَ نَافِذَتَيْنِ", "Side B stays warm in the sleeve.",
			}, title: "بين نافذتين · Between Two Windows", artist: "ليلى · The Lantern Ensemble",
				style: i, rtl: i != 1, story: i == 2, mark: i == 0}
			scaleFrame := ui.NewTester(func(c *ui.Context) { drawLyricQuote(c, card) }, quoteWidth, card.height())
			scaleFrame.Frame()
			saveTestFrame(t, scaleFrame, "lyric-quote-"+strings.ReplaceAll(strings.ToLower(style.name), " ", "-")+".png")
			prev := float32(0)
			for _, label := range append(slices.Clone(card.lines), card.title, card.artist) {
				r, ok := scaleFrame.Find(label)
				if !ok || r.W <= 0 || r.H <= 0 || r.Y < prev || r.Y+r.H > float32(card.height()-24) {
					t.Fatalf("text is missing, clipped or out of order: %q %+v", label, r)
				}
				prev = r.Y + r.H
			}
			encoded, err := lyricQuotePNG(card)
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(encoded))
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Dx() != 1080 || img.Bounds().Dy() != card.height()*3 {
				t.Fatalf("unexpected PNG size: %v", img.Bounds())
			}
			r, g, b, a := img.At(0, 0).RGBA()
			swatch := ui.Color{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
			if swatch != style.bg || colors[swatch] {
				t.Fatalf("incorrect or repeated card background: %+v", swatch)
			}
			colors[swatch] = true
			luminance := func(c ui.Color) float64 {
				calc := func(value uint8) float64 {
					x := float64(value) / 255
					if x <= .04045 {
						return x / 12.92
					}
					return math.Pow((x+.055)/1.055, 2.4)
				}
				return .2126*calc(c.R) + .7152*calc(c.G) + .0722*calc(c.B)
			}
			bg := luminance(swatch)
			for _, c := range []ui.Color{style.ink, style.credit} {
				l := luminance(c)
				if ratio := (max(bg, l) + .05) / (min(bg, l) + .05); ratio < 7 {
					t.Fatalf("quote or credit contrast %.2f below 7:1", ratio)
				}
			}
			if i == 2 && scaleFrame.HasText("SpotVerse") {
				t.Fatal("disabled watermark still rendered")
			}
		})
	}
	card := lyricQuoteCard{lines: []string{strings.Repeat("x", quoteRuneLimit+1)}}
	if _, err := lyricQuotePNG(card); err == nil {
		t.Fatal("oversized quote exported")
	}
}

func TestLyricQuoteStudioEntry(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.npPane = paneLyrics
			line := "A lamp above the station"
			if lang == "ar" {
				line = "مِصْباحٌ وَرَاءَ المَحَطَّةِ"
			}
			a.pl.SetLyrics([]lyrics.Line{{Text: line}, {Text: "Test lyric two"}, {Text: "Test lyric three"}})
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Row(c).Children(func() { a.lyricQuoteButton(c) })
				a.lyricQuoteStudio(c)
			}, 740, 670, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			click(t, v, l10n.T("Lyric Quote Studio"))
			if !a.lyricQuote.open || a.lyricQuote.preview != nil {
				t.Fatal("opening the editor selected text or exported")
			}
			if option, ok := v.AccessByRole(ui.RoleButton, l10n.T("Save quote PNG")); !ok || !option.Disabled {
				t.Fatalf("save should start disabled, got %+v", option)
			}
			click(t, v, line)
			if a.lyricQuote.preview == nil || !v.HasText(l10n.T("Quote preview")) {
				t.Fatal("choosing a line did not render an image preview")
			}
			if option, ok := v.AccessByRole(ui.RoleButton, l10n.T("Copy quote image")); !ok || option.Disabled {
				t.Fatal("copy image not available for a valid local quote")
			}
			a.nowPlaying = false
			v.Frame()
			if a.lyricQuote.open || a.lyricQuote.preview != nil {
				t.Fatal("closing Now Playing retained quote editor or image")
			}
		})
	}
}
