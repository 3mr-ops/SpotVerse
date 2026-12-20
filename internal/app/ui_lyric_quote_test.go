package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"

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
			for _, label := range append([]string{card.title, card.artist}, card.lines...) {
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
			if !a.lyricQuote.open || a.lyricQuote.preview == nil || len(a.lyricQuote.selected) > 0 {
				t.Fatal("opening the editor selected text or exported")
			}
			if !v.HasText(a.pl.Current().Name) || !v.HasText(a.pl.Current().ArtistNames()) || !v.HasText(l10n.T("Album cover")) {
				t.Fatal("track identity and loaded artwork must show before a lyric is selected")
			}
			if option, ok := v.AccessByRole(ui.RoleButton, l10n.T("Save quote PNG")); !ok || !option.Disabled {
				t.Fatalf("save should start disabled, got %+v", option)
			}
			click(t, v, line)
			if a.lyricQuote.preview == nil || !v.HasText(l10n.T("Quote preview")) {
				t.Fatal("choosing a line did not render an image preview")
			}
			saveTestFrame(t, v, "quote-editor-"+lang+".png")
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
			click(t, v, l10n.T("Liner notes"))
			if a.lyricQuote.palette != 2 || a.lyricQuote.alignment != 2 || a.lyricQuote.typeface != 1 {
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
	if current := a.lyricQuoteCachedCover(a.pl.Current().Album.PicURL); current == nil || current.tint.A == 0 || a.lyricQuoteCachedCover("other-cover") != nil || len(a.art.busy) != 0 {
		t.Fatal("album palette used unrelated art or requested more artwork")
	}

	card := lyricQuoteCard{lines: []string{"مَساءٌ مِن وَرَقٍ · Side B", "We keep the lamps lit"},
		title: "بين نافذتين · Between Two Windows", artist: "ليلى · The Lantern Ensemble",
		style: 2, palette: 4, alignment: 2, typeface: 1, rtl: true, watermark: "حَافِلَةُ اللَّيْلِ"}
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

// Optional proof sheet: two languages by three choices, keeping ink and
// card identity fixed within each row. This never writes unless requested.
func quoteGrayTile(src image.Image, width int) image.Image {
	b := src.Bounds()
	target := image.Rect(0, 0, width, max(1, width*b.Dy()/b.Dx()))
	out := image.NewGray(target)
	draw.ApproxBiLinear.Scale(out, target, src, b, draw.Src, nil)
	return out
}

func writeQuoteComparison(t *testing.T, dir, name string, cards [2][3]image.Image) {
	t.Helper()
	if dir == "" || t.Failed() {
		return
	}
	const gap = 12
	b := cards[0][0].Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewGray(image.Rect(0, 0, 3*w+4*gap, 2*h+3*gap))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.Gray{Y: 24}), image.Point{}, draw.Src)
	for y, row := range cards {
		for x, card := range row {
			offset := image.Pt(gap+x*(w+gap), gap+y*(h+gap))
			draw.Draw(out, b.Add(offset), card, b.Min, draw.Src)
		}
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, out)
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestLyricQuoteArtworkAndTypePNG(t *testing.T) {
	art := image.NewRGBA(image.Rect(0, 0, 650, 400))
	// Contrasting edge bands survive an uncropped, aspect-preserving render.
	for y := 0; y < 400; y++ {
		for x := 0; x < 650; x++ {
			col := color.RGBA{R: 12, G: 167, B: 108, A: 255}
			if x < 150 {
				col = color.RGBA{R: 41, G: 66, B: 222, A: 255}
			} else if x >= 500 {
				col = color.RGBA{R: 230, G: 56, B: 58, A: 255}
			}
			art.SetRGBA(x, y, col)
		}
	}
	cache := ui.NewBitmap(art)
	detached := snapshotQuoteCover(cache)
	if w, h := detached.Size(); w != 432 || h != 265 || detached == cache {
		t.Fatalf("export did not privately snapshot only the pixels it could use: %dx%d", w, h)
	}
	proofDir := os.Getenv("SPOTVERSE_QUOTE_COMPARISON_FIXTURE")
	var fullProof [2][3]image.Image
	for language, lang := range []string{"en", "ar"} {
		for _, ratio := range []string{"square", "story"} {
			t.Run(lang+"/"+ratio, func(t *testing.T) {
				testLanguage(t, lang)
				card := lyricQuoteCard{cover: detached, rtl: lang == "ar", story: ratio == "story", mark: true,
					title:  "By the Last Window (After the Last Train Leaves, Expanded Session)",
					artist: "The Lantern Ensemble & Nocturne Orchestra",
					lines: []string{"Keep the lantern close by the window", "The room remembers every color",
						"Where we stop to answer the silence", "The station lights still find their way"}, style: 1}
				if card.rtl {
					card.title = "حين تنام المدينة عند النافذة الأخيرة بعد رحيل القطار • Side B"
					card.artist = "فرقة الفوانيس وأوركسترا المدينة القديمة"
					card.lines[0] = "أَتْرُكُ ضَوْءَ الْمَصْبَاحِ قُرْبَ النَّافِذَةِ"
					card.lines[1] = "في هدوء اللَّيل · Side B"
					card.lines[3] = "والضَّوْءُ فوقَ النَّافِذَةِ"
				}
				var previous [][]byte
				var previousHero [4]ui.Rect
				for mode := range lyricQuoteFonts {
					card.typeface = mode
					reader := ui.NewTester(func(c *ui.Context) {
						if !drawLyricQuote(c, card) {
							t.Fatalf("metadata or valid excerpt was rejected (mode %d)", mode)
						}
					}, quoteWidth, card.height())
					reader.Frame()
					got, err := lyricQuotePNG(card)
					if err != nil {
						t.Fatal(err)
					}
					if slices.ContainsFunc(previous, func(other []byte) bool { return bytes.Equal(got, other) }) {
						t.Fatal("typography choices exported identical pixels")
					}
					previous = append(previous, got)
					im, err := png.Decode(bytes.NewReader(got))
					if err != nil || im.Bounds() != image.Rect(0, 0, 1080, card.height()*3) {
						t.Fatalf("invalid %s PNG: %v", ratio, err)
					}
					if dir := os.Getenv("NM_FRAMES"); dir != "" {
						if err := os.WriteFile(filepath.Join(dir, "quote-art-"+lang+"-"+ratio+"-"+[]string{"editorial", "liner", "clean"}[mode]+".png"), got, 0600); err != nil {
							t.Fatal(err)
						}
					}
					if proofDir != "" && ratio == "story" {
						fullProof[language][mode] = quoteGrayTile(im, 270)
					}
					title, ok := reader.Find(card.title)
					line, lineOK := reader.Find(card.lines[0])
					artist, artOK := reader.Find(card.artist)
					cover, coverOK := reader.Find(l10n.T("Album cover"))
					inside := func(r ui.Rect) bool {
						return r.W > 0 && r.H > 0 && r.X >= 23 && r.X+r.W <= quoteWidth-23 && r.Y >= 23 && r.Y+r.H < float32(card.height())
					}
					if !ok || !artOK || !coverOK || !lineOK || !inside(title) || !inside(artist) || !inside(cover) ||
						title.Y+title.H > artist.Y+.5 || artist.Y+artist.H > line.Y || cover.Y+cover.H > line.Y ||
						(card.story && cover.Y+cover.H > title.Y) || (!card.story && (card.rtl != (cover.X > title.X))) {
						t.Fatalf("lost, misordered or clipped art/credit: title=%+v artist=%+v cover=%+v line=%+v", title, artist, cover, line)
					}
					hero := [4]ui.Rect{cover, title, artist}
					brand, brandOK := reader.Find(card.watermarkText())
					if !brandOK || !inside(brand) {
						t.Fatalf("watermark moved outside %s: %+v", ratio, brand)
					}
					hero[3] = brand
					if mode == 0 {
						previousHero = hero
					} else if hero != previousHero {
						t.Fatalf("changing typography moved cover, title, artist or watermark: %+v != %+v", hero, previousHero)
					}

					last := line
					for i, excerpt := range card.lines[1:] {
						next, found := reader.Find(excerpt)
						if !found || !inside(next) || next.Y < last.Y+last.H-.5 || next.Y+next.H > brand.Y+.5 {
							t.Fatalf("excerpt text clipped or changed in mode %d, line %d: %+v / %+v", mode, i+1, last, next)
						}
						last = next
					}
					at := func(frac float32) color.RGBA {
						r, g, b, a := im.At(int(3*(cover.X+cover.W*frac)), int(3*(cover.Y+cover.H*.5))).RGBA()
						return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
					}
					if l, m, r := at(.1), at(.5), at(.9); l.B < 200 || m.G < 145 || r.R < 200 {
						t.Fatalf("cover missing or cropped in PNG: left=%v center=%v right=%v", l, m, r)
					}
					for _, bounds := range []ui.Rect{title, artist, line} {
						pixels := 0
						for y := int(bounds.Y * 3); y < int((bounds.Y+bounds.H)*3); y++ {
							for x := int(bounds.X * 3); x < int((bounds.X+bounds.W)*3); x++ {
								r, g, b, _ := im.At(x, y).RGBA()
								if r > 165*257 && g > 165*257 && b > 165*257 {
									pixels++
								}
							}
						}
						if pixels < 180 {
							t.Fatalf("text bounds have no legible glyphs in the exported image: %+v (%d pixels)", bounds, pixels)
						}
					}
				}
			})
		}
	}
	writeQuoteComparison(t, proofDir, "quote-comparison-full.png", fullProof)
}

func TestLyricQuoteCacheNeverRequestsArtwork(t *testing.T) {
	a := portraitTestApp(false)
	pic := a.pl.Current().Album.PicURL
	want := a.art.original.cover
	tmb := regularCoverRequest(pic, 240)
	a.art.art[tmb] = want
	a.art.original.cover = nil
	if got := a.lyricQuoteCachedCover(pic); got != want {
		t.Fatal("a cached smaller cover was not used")
	}
	delete(a.art.art, tmb)
	delete(a.art.art, regularCoverRequest(pic, 640)+"#backdrop")
	if a.lyricQuoteCachedCover(pic) != nil || a.lyricQuoteCachedCover("different-source") != nil || len(a.art.busy) != 0 {
		t.Fatal("quote studio fetched a cover or borrowed unrelated art")
	}
	card := lyricQuoteCard{title: "Test title", artist: "Test artist", lines: []string{"Test excerpt"}}
	one, err := lyricQuotePNG(card)
	two, secondErr := lyricQuotePNG(card)
	if err != nil || secondErr != nil || !bytes.Equal(one, two) {
		t.Fatal("missing cover must produce a stable placeholder PNG")
	}
}

func TestLyricQuoteCompactEditor(t *testing.T) {
	proofDir := os.Getenv("SPOTVERSE_QUOTE_COMPARISON_FIXTURE")
	var compactProof [2][3]image.Image
	for language, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.npPane = paneLyrics
			a.pl.Current().Artists = []spotify.Artist{{Name: "The Lantern Ensemble"}}
			excerpt := "A light in the things we leave"
			if lang == "ar" {
				excerpt = "ضَوْءٌ فِي مَا تَرَكْنَا · Side B"
			}
			a.pl.SetLyrics([]lyrics.Line{{Text: excerpt}, {Text: "Another line"}, {Text: "Final line"}})
			view := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Row(c).Children(func() { a.lyricQuoteButton(c) })
				a.lyricQuoteStudio(c)
			}, 475, 660, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			click(t, view, l10n.T("Lyric Quote Studio"))
			title, found := view.Find(a.pl.Current().Name)
			art, coverFound := view.Find(l10n.T("Album cover"))
			save, saveFound := view.Find(l10n.T("Save quote PNG"))
			if !found || !coverFound || !saveFound || art.Y < 0 || title.Y < 0 || art.X < 0 ||
				art.X+art.W > 475 || title.X+title.W > 475 || save.Y+save.H > 660 {
				t.Fatalf("compact editor clipped track identity or Save: title=%+v art=%+v save=%+v", title, art, save)
			}
			if lang == "ar" && art.X < title.X || lang == "en" && art.X > title.X {
				t.Fatal("track identity did not mirror the artwork placement")
			}
			click(t, view, excerpt)
			for _, i := range []int{1, 2, 0} {
				label := l10n.T(lyricQuoteFonts[i].name)
				before := a.lyricQuote.preview
				click(t, view, label)
				if a.lyricQuote.typeface != i || a.lyricQuote.preview == nil || a.lyricQuote.preview == before {
					t.Fatalf("visible specimen %q did not update the card", label)
				}
				b, found := view.Find(label)
				if !found || b.W <= 0 || b.X < 0 || b.X+b.W > 475 {
					t.Fatalf("compact type choice clipped: %s %+v", label, b)
				}
				if !view.HasText(l10n.T(lyricQuoteFonts[i].description)) {
					t.Fatalf("does not describe selected type choice %q", label)
				}
				if proofDir != "" {
					compactProof[language][i] = quoteGrayTile(view.Image(), 330)
				}
				saveTestFrame(t, view, "quote-editor-compact-"+lang+"-"+[]string{"editorial", "liner", "clean"}[i]+".png")
			}
			if option, ok := view.AccessByRole(ui.RoleButton, l10n.T("Save quote PNG")); !ok || option.Disabled {
				t.Fatal("sticky Save not exposed for a usable compact card")
			}
			saveTestFrame(t, view, "quote-editor-compact-"+lang+".png")
		})
	}
	writeQuoteComparison(t, proofDir, "quote-comparison-compact.png", compactProof)
}
