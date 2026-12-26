package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

func TestRTLReleaseFontsAndDirection(t *testing.T) {
	for _, platform := range []string{"windows", "darwin", "linux"} {
		if got := appFontForPlatform(platform, l10n.LangAR); got != appFontArabic {
			t.Errorf("%s Arabic fallback = %q", platform, got)
		}
	}
	if appFontForPlatform("darwin", l10n.LangEN) != appFontSystem ||
		appFontForPlatform("darwin", l10n.LangJA) != appFontSystem ||
		appFontForPlatform("windows", l10n.LangJA) != appFontJapanese ||
		appFontForPlatform("windows", l10n.LangEN) != appFontDefault {
		t.Fatal("non-Arabic font policy changed")
	}
	for _, tc := range []struct {
		name, text string
		ltr, rtl   bool
	}{
		{"Latin first", "Hello \u0646\u062c\u0645 \u0644\u064a\u0644", true, true},
		{"Arabic first", "\u0646\u062c\u0645 \u0644\u064a\u0644 Hello", true, true},
		{"Arabic and numbers", "(2026) \u0646\u062c\u0645 \u0644\u064a\u0644 \u0661\u0662\u0663!", false, true},
		{"Only Latin and numbers", "Hello 2026!", true, false},
		{"Only numbers and punctuation", "(12:34) \u0661\u0662\u0663!?", false, false},
		{"Hebrew and Latin", "Hi \u05e9\u05dc\u05d5\u05dd", true, true},
		{"Combining marks", "\u0646\u064e\u062c\u0652\u0645", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ltr, rtl := lyricStrongDirections(tc.text)
			if ltr != tc.ltr || rtl != tc.rtl || lyricMixedStrongDirections(tc.text) != (tc.ltr && tc.rtl) || lyricContainsStrongRTL(tc.text) != tc.rtl {
				t.Errorf("wrong strong bidi directions %t/%t, want %t/%t", ltr, rtl, tc.ltr, tc.rtl)
			}
		})
	}
	glyphs := ui.Shape("Hello \u0646\u064e\u062c\u0652\u0645 \u0644\u064a\u0644", ui.Font{Family: appFontArabic, Lang: "ar", Size: 28, Weight: 700})
	var ltr, rtl bool
	var total float32
	for _, g := range glyphs {
		if g.Advance > 0 {
			ltr = ltr || !g.RTL
			rtl = rtl || g.RTL
			total += g.Advance
		}
	}
	if !ltr || !rtl || total < 40 {
		t.Fatalf("mixed visible glyph runs: LTR=%t RTL=%t width=%f", ltr, rtl, total)
	}
}

func TestRTLReleaseStageAndDesktopLyrics(t *testing.T) {
	for _, locale := range []string{"en", "ar"} {
		t.Run(locale, func(t *testing.T) {
			testLanguage(t, locale)
			a := newTestApp()
			d := &desk{a: a}
			for _, tc := range []struct {
				name, text    string
				mixed, joined bool
			}{
				{"latin-first", "Hello \u0646\u062c\u0645 \u0644\u064a\u0644", true, true},
				{"arabic-first", "\u0646\u062c\u0645 \u0644\u064a\u0644 Hello", true, true},
				{"arabic-numeric", "\u0646\u062c\u0645 2026 \u0644\u064a\u0644!", false, true},
				{"latin-numeric", "Hello 2026 world", false, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					line := lyrics.Line{Text: tc.text, End: 4 * time.Second}
					line.Words = lyrics.SpreadWords(line.Text, line.At, line.End)
					stage := ui.NewTester(func(c *ui.Context) {
						ui.Box(c).Fill().Background(ui.Hex("#222222")).Children(func() {
							a.stageLine(c, &line, 1500*time.Millisecond, 36, 850, 360, 1, white)
						})
					}, 850, 360)
					stage.SetLocale(locale)
					if locale == "ar" {
						stage.SetDirection(ui.RightToLeft)
					}
					stage.Frame()
					if stage.HasText(line.Text) != tc.mixed {
						t.Fatalf("stage mixed paragraph = %t, want %t; %q", stage.HasText(line.Text), tc.mixed, stage.Texts())
					}
					if !tc.mixed && !stage.HasText(line.Words[0].Text) {
						// Stage's animated words may trim the final separator from a word.
						if len(stage.Texts()) < 2 {
							t.Fatalf("stage lost individual words: %q", stage.Texts())
						}
					}
					if tc.mixed {
						saveTestFrame(t, stage, "rtl-stage-"+locale+"-"+tc.name+".png")
					}

					row := deskRow{line: 0, text: line.Text, words: line.Words, size: 28, justify: ui.Center, color: func(int) ui.Color { return white }}
					var height float32
					overlay := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Fill().Background(ui.Hex("#222222")).Children(func() {
							height = deskPrimaryLayout(c, &row, 580)
							d.row(c, row, deskFade{n: len(row.words), joined: row.joined}, deskCrossfade, 580)
						})
					}, 580, 160)
					overlay.SetLocale(locale)
					if locale == "ar" {
						overlay.SetDirection(ui.RightToLeft)
					}
					overlay.Frame()
					overlay.Advance(time.Second)
					overlay.Frame()
					if row.joined != tc.joined || height <= 0 {
						t.Fatalf("desktop joined=%t height=%f, want joined=%t", row.joined, height, tc.joined)
					}
					if row.joined && len(row.breaks) > 0 {
						t.Fatalf("joined paragraph received physical word rows: %v", row.breaks)
					}
					if tc.mixed {
						saveTestFrame(t, overlay, "rtl-desktop-"+locale+"-"+tc.name+".png")
					}
				})
			}
		})
	}
}

func TestRTLReleaseDeskParagraphPhysicalEdges(t *testing.T) {
	for _, locale := range []string{"en", "ar"} {
		t.Run(locale, func(t *testing.T) {
			testLanguage(t, locale)
			a := newTestApp()
			d := &desk{a: a}
			for _, text := range []string{"Hi \u0645\u0631\u062d\u0628\u0627", "\u0645\u0631\u062d\u0628\u0627 Hi", "Hello world"} {
				for _, align := range []ui.Align{ui.Start, ui.End, ui.Center} {
					row := deskRow{line: 0, text: text, words: lyrics.SpreadWords(text, 0, 0), size: 24, justify: align, color: func(int) ui.Color { return white }}
					v := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Fill().Background(ui.Hex("#000000")).Children(func() {
							deskPrimaryLayout(c, &row, 320)
							d.row(c, row, deskFade{n: len(row.words), joined: row.joined}, deskCrossfade, 320)
						})
					}, 320, 90)
					v.SetLocale(locale)
					if locale == "ar" {
						v.SetDirection(ui.RightToLeft)
					}
					v.Frame()
					v.Advance(time.Second)
					v.Frame()
					left, right := 320, -1
					im := v.Image()
					for y := 0; y < 90; y++ {
						for x := 0; x < 320; x++ {
							p := im.RGBAAt(x, y)
							if p.R > 210 && p.G > 210 && p.B > 210 && p.A > 180 {
								left = min(left, x)
								right = max(right, x)
							}
						}
					}
					if right <= left {
						t.Fatalf("%s %q %v no visible glyphs", locale, text, align)
					}
					wantsRight := (locale == "ar" && align == ui.Start) || (locale == "en" && align == ui.End)
					if align == ui.Center {
						if left < 40 || right > 280 || abs32(float32(left+right-319)) > 15 {
							t.Errorf("%s %q centered ink %d..%d", locale, text, left, right)
						}
					} else if wantsRight {
						if right < 305 || left < 20 {
							t.Errorf("%s %q %v wants right edge, ink %d..%d", locale, text, align, left, right)
						}
					} else if left > 15 || right > 300 {
						t.Errorf("%s %q %v wants left edge, ink %d..%d", locale, text, align, left, right)
					}
				}
			}
		})
	}
}

// Exercise the native editor menu, not just translated catalog lookups.
// Its selection and paste labels must switch with the app locale.
func TestRTLReleaseNativeTextMenu(t *testing.T) {
	for _, tc := range []struct{ locale, selectAll, copy, paste string }{
		{"en", "Select All", "Copy", "Paste"},
		{"ar", "\u062a\u062d\u062f\u064a\u062f \u0627\u0644\u0643\u0644", "\u0646\u0633\u062e", "\u0644\u0635\u0642"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			testLanguage(t, tc.locale)
			value := "Hello \u0645\u0631\u062d\u0628\u0627"
			v := ui.NewTester(func(c *ui.Context) {
				c.SetMenuPresentation(ui.PopoverMenus)
				ui.Column(c).Fill().Padding(15).Children(func() {
					ui.TextInput(c, &value).Label("Fixture").FillWidth()
				})
			}, 420, 220)
			v.SetLocale(tc.locale)
			if tc.locale == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			b, ok := v.Find("Fixture")
			if !ok {
				t.Fatal("native input not found")
			}
			v.RightClickAt(b.X+b.W/2, b.Y+b.H/2)
			for _, label := range []string{tc.selectAll, tc.copy, tc.paste} {
				if !slices.Contains(v.Menu(), label) {
					t.Fatalf("native menu %q missing %q", v.Menu(), label)
				}
			}
			if tc.locale == "ar" {
				saveTestFrame(t, v, "rtl-native-text-context-menu.png")
			}
			if err := v.ChooseMenuItem(tc.selectAll); err != nil {
				t.Fatal(err)
			}
			replacement := fmt.Sprintf("%s \u0646\u062c\u0645", tc.locale)
			v.Type(replacement)
			if value != replacement {
				t.Fatalf("select-all then typing = %q, want %q", value, replacement)
			}
		})
	}
}
