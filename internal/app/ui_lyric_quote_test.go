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
	"vinyl/internal/spotify"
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
			a.pl.Current().Artists = []spotify.Artist{{Name: "The Lantern Ensemble"}}
			line := "A lamp above the station"
			if lang == "ar" {
				line = "مِصْباحٌ وَرَاءَ المَحَطَّةِ"
			}
			a.pl.SetLyrics([]lyrics.Line{{Text: line}, {Text: "Test lyric two"}, {Text: "Test lyric three"}})
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Row(c).Children(func() { a.lyricQuoteButton(c) })
				a.lyricQuoteStudio(c)
			}, 740, 980, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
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
			click(t, v, l10n.T("Customize card"))
			pick := func(control, choice string) {
				t.Helper()
				click(t, v, l10n.T(control))
				if err := v.Click(l10n.T(choice)); err != nil {
					if err := v.ChooseMenuItem(l10n.T(choice)); err != nil {
						t.Fatalf("%s: %v", choice, err)
					}
				}
				v.Frame()
			}
			pick("Quote palette", "Petrol & Ice")
			pick("Quote alignment", "Centered")
			pick("Quote typography", "Editorial serif")
			if a.lyricQuote.palette != 2 || a.lyricQuote.alignment != 2 || a.lyricQuote.typeface != 2 {
				t.Fatalf("the visual choices were not independent: %+v", a.lyricQuote)
			}
			click(t, v, l10n.T("Custom text"))
			click(t, v, l10n.T("Custom watermark (24 characters)"))
			watermark := "Night Bus"
			if lang == "ar" {
				watermark = "حَافِلَةُ اللَّيْلِ"
			}
			v.Type(watermark)
			v.Frame()
			if a.lyricQuote.customWatermark != watermark || a.lyricQuote.preview == nil {
				t.Fatal("custom mark was not entered or preview became invalid")
			}
			click(t, v, l10n.T("No watermark"))
			if a.lyricQuote.watermarkMode != quoteWatermarkOff || a.lyricQuote.preview == nil {
				t.Fatal("could not disable watermark independently")
			}
			a.nowPlaying = false
			v.Frame()
			if a.lyricQuote.open || a.lyricQuote.preview != nil {
				t.Fatal("closing Now Playing retained quote editor or image")
			}
		})
	}
}

func TestLyricQuotePaletteAndCredit(t *testing.T) {
	contrast := func(fg, bg ui.Color) float64 {
		channel := func(c uint8) float64 {
			x := float64(c) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		y := func(c ui.Color) float64 { return .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B) }
		lo, hi := y(fg), y(bg)
		return (max(lo, hi) + .05) / (min(lo, hi) + .05)
	}
	for i := 1; i < len(lyricQuotePalettes); i++ {
		card := lyricQuoteCard{style: 2, palette: i}
		style := card.resolvedStyle()
		if style.alignment != ui.End || style.bg != lyricQuotePalettes[i].bg || contrast(style.ink, style.bg) < 7 || contrast(style.credit, style.bg) < 7 {
			t.Fatalf("palette %s changed layout or lost contrast", lyricQuotePalettes[i].name)
		}
	}
	for _, tint := range []ui.Color{ui.Hex("#FFFFFF"), ui.Hex("#000000"), ui.Hex("#FFFF00"), ui.Hex("#FF001A"), ui.Hex("#00EDFF")} {
		card := lyricQuoteCard{style: 0, palette: quoteAlbumPalette, albumTint: tint}
		style := card.resolvedStyle()
		if contrast(style.ink, style.bg) < 7 || contrast(style.credit, style.bg) < 7 {
			t.Fatalf("album tint %+v lost contrast", tint)
		}
	}
	a := portraitTestApp(false)
	if a.lyricQuoteAlbumTint(a.pl.Current().Album.PicURL).A == 0 || a.lyricQuoteAlbumTint("other-cover").A != 0 || len(a.art.busy) != 0 {
		t.Fatal("album palette used unrelated art or requested more artwork")
	}

	card := lyricQuoteCard{lines: []string{"مَساءٌ مِن وَرَقٍ · Side B", "We keep the lamps lit"},
		title: "بين نافذتين · Between Two Windows", artist: "ليلى · The Lantern Ensemble",
		style: 2, palette: 4, alignment: 2, typeface: 2, rtl: true, watermark: "حَافِلَةُ اللَّيْلِ"}
	tt := ui.NewTester(func(c *ui.Context) { drawLyricQuote(c, card) }, quoteWidth, card.height())
	tt.Frame()
	saveTestFrame(t, tt, "lyric-quote-custom-rtl.png")
	for _, label := range []string{card.watermark, card.title, card.artist, card.lines[0]} {
		r, ok := tt.Find(label)
		if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > quoteWidth || r.Y+r.H > float32(card.height()) {
			t.Fatalf("custom RTL card lost or clipped %q: %+v", label, r)
		}
	}
	for _, bad := range []string{"a\nb", "evil\u202e", strings.Repeat("س", quoteWatermarkLimit+1)} {
		broken := card
		broken.watermark = bad
		if _, err := broken.render(1); err == nil {
			t.Fatalf("unbounded or unsafe watermark: %q", bad)
		}
	}
	card.artist = ""
	if _, err := card.render(1); err != errQuoteMissingCredit {
		t.Fatal("custom watermark must never substitute for the artist credit")
	}
}
