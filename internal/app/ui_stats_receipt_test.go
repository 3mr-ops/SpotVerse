package app

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestListeningReceiptSelectedDatePreview(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.route = route{page: pageStats}
			a.profile.UserID = "do-not-export-fixture-account"
			v := &a.statsView
			start := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
			end := start.AddDate(0, 0, 7)
			v.period, v.customStart, v.customEnd = statsCustom, start, end
			dates, _ := statsPeriod(v.period, start, start, end)
			track := spotify.Track{ID: "private-fixture-uri", Name: "Private fixture song", Artists: []spotify.Artist{{ID: "artist-id", Name: "Private fixture artist"}}}
			v.history = &listeningHistory{plays: []playNote{
				{At: start.Add(-time.Second), Heard: time.Hour, Track: track},
				{At: start, Heard: 2 * time.Minute, Track: track},
				{At: dates.until.Add(-time.Second), Heard: 4*time.Minute + 38*time.Second, Track: track},
				{At: dates.until, Heard: time.Hour, Track: track},
			}}
			w := 1250
			if lang == "ar" {
				w = 720
			}
			tt := ui.NewTester(a.view, w, 850)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			if v.receipt.open || v.receipt.preview != nil || v.receiptSaving {
				t.Fatal("no opt-in action should prepare a card")
			}
			click(t, tt, l10n.T("Listening receipt"))
			if !v.receipt.open || v.receipt.preview == nil || !tt.HasText(l10n.T("Listening receipt preview")) || v.receiptSaving {
				t.Fatal("explicit action did not preview safely")
			}
			r := v.receipt.card
			wantDate, wantHeard, wantPlays := statsDateCaption(dates), statsListened(6*time.Minute+38*time.Second), "2"
			if lang == "ar" {
				wantDate, wantHeard, wantPlays = receiptArabicDigits(wantDate), receiptArabicDigits(wantHeard), "٢"
			}
			if r.dates != wantDate || r.heard != wantHeard || r.plays != wantPlays || r.rtl != (lang == "ar") {
				t.Fatalf("receipt did not use only the correct inclusive selected period: %+v", r)
			}
			for _, label := range reflect.VisibleFields(reflect.TypeOf(r)) {
				f := reflect.ValueOf(r).FieldByIndex(label.Index)
				if f.Kind() != reflect.String {
					continue
				}
				if strings.Contains(strings.ToLower(f.String()), "private fixture") || strings.Contains(f.String(), a.profile.UserID) {
					t.Fatalf("unexpected personal detail in receipt %q: %v", label.Name, f)
				}
			}
			saveTestFrame(t, tt, "listening-receipt-dialog-"+lang+".png")
			click(t, tt, l10n.T("Close receipt"))
			tt.Frame()
			if v.receipt.open || v.receipt.preview != nil || v.receiptSaving || v.period != statsCustom || v.customEnd != end {
				t.Fatal("close changed period, saved anything or kept the preview")
			}
		})
	}
}

func TestListeningReceiptPNGGeometryAndContrast(t *testing.T) {
	luma := func(c ui.Color) float64 {
		ch := func(x uint8) float64 {
			v := float64(x) / 255
			if v <= .04045 {
				return v / 12.92
			}
			return math.Pow((v+.055)/1.055, 2.4)
		}
		return .2126*ch(c.R) + .7152*ch(c.G) + .0722*ch(c.B)
	}
	for _, fg := range []ui.Color{receiptInk, receiptSoft, receiptAccent} {
		for _, bg := range []ui.Color{receiptPaper, receiptBottom} {
			ratio := (luma(bg) + .05) / (luma(fg) + .05)
			if ratio < 7 {
				t.Fatalf("receipt contrast %.2f below 7:1", ratio)
			}
		}
	}
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			depart := time.Date(2025, 12, 13, 0, 0, 0, 0, time.UTC)
			arrive := time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC)
			r := makeListeningReceipt(statsDateRange{depart, arrive}, 1270*time.Hour+53*time.Minute+12*time.Second, 185246, lang == "ar")
			if lang == "en" && r.plays != "185,246" || lang == "ar" && r.plays != "١٨٥٬٢٤٦" {
				t.Fatalf("localized count missing digit groups: %q", r.plays)
			}
			hero := assertListeningReceiptGeometry(t, r)
			data, err := listeningReceiptPNG(r)
			if err != nil {
				t.Fatal(err)
			}
			im, err := png.Decode(bytes.NewReader(data))
			if err != nil || im.Bounds() != image.Rect(0, 0, 1080, 1296) {
				t.Fatalf("expected a full PNG, got %v", err)
			}
			inkPixels := 0
			for y := int(hero.Y * 3); y < int((hero.Y+hero.H)*3); y++ {
				for x := int(hero.X * 3); x < int((hero.X+hero.W)*3); x++ {
					r, g, b, _ := im.At(x, y).RGBA()
					if r < 140*257 && g < 75*257 && b < 109*257 {
						inkPixels++
					}
				}
			}
			if inkPixels < 400 {
				t.Fatalf("the large time value did not produce visible ink: %d pixels", inkPixels)
			}
			if dir := os.Getenv("NM_FRAMES"); dir != "" {
				if err := os.WriteFile(filepath.Join(dir, "listening-receipt-"+lang+".png"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			exclude := makeListeningReceipt(statsDateRange{}, 0, 0, lang == "ar")
			zero := "0"
			if lang == "ar" {
				zero = "٠"
			}
			if exclude.dates != statsLabel("All time") || exclude.plays != zero {
				t.Fatalf("no false date or number for all-time empty totals: %+v", exclude)
			}
		})
	}
}

func TestWriteNewReceiptPNGDoesNotOverwrite(t *testing.T) {
	testLanguage(t, "en")
	data, err := listeningReceiptPNG(makeListeningReceipt(statsDateRange{}, time.Minute, 1, false))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "opt-in-receipt")
	if err = writeNewPNG(path, data); err != nil {
		t.Fatal(err)
	}
	replacement := []byte("would replace image")
	if err = writeNewPNG(path, replacement); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected no overwrite, got %v", err)
	}
	saved, err := os.ReadFile(path + ".png")
	if err != nil || !bytes.Equal(saved, data) {
		t.Fatal("existing receipt changed")
	}
	if err = writeNewPNG(path+".exe", data); err == nil {
		t.Fatal("accepted a non-PNG extension")
	}
}

func assertListeningReceiptGeometry(t *testing.T, r listeningReceipt) ui.Rect {
	t.Helper()
	v := ui.NewTester(func(c *ui.Context) { drawListeningReceipt(c, r) }, receiptWidth, receiptHeight)
	v.Frame()
	find := func(text string) ui.Rect {
		t.Helper()
		b, found := v.Find(text)
		if !found || b.W <= 0 || b.H <= 0 || b.X < 35 || b.X+b.W > receiptWidth-35 ||
			b.Y < 31 || b.Y+b.H > receiptHeight-30 {
			t.Fatalf("receipt text missing or clipped: %q %+v", text, b)
		}
		return b
	}
	head, timeLabel, timeValue := find(r.title), find(r.timeLabel), find(r.heard)
	dateLabel, dateValue := find(r.datesLabel), find(r.dates)
	countLabel, countValue := find(r.playsLabel), find(r.plays)
	scope, credit := find(r.scope), find("SpotVerse")
	if head.Y+head.H >= timeLabel.Y || timeLabel.Y+timeLabel.H >= timeValue.Y ||
		timeValue.Y+timeValue.H >= min(dateLabel.Y, dateValue.Y) ||
		max(dateLabel.Y+dateLabel.H, dateValue.Y+dateValue.H) >= min(countLabel.Y, countValue.Y) ||
		max(countLabel.Y+countLabel.H, countValue.Y+countValue.H) >= min(scope.Y, credit.Y) ||
		timeValue.H < head.H*1.45 {
		t.Fatalf("the time is not the clear first result or facts overlap: title=%+v time=%+v period=%+v plays=%+v scope=%+v", head, timeValue, dateValue, countValue, scope)
	}
	for _, pair := range [][2]ui.Rect{{dateLabel, dateValue}, {countLabel, countValue}, {scope, credit}} {
		a, b := pair[0], pair[1]
		if (!r.rtl && a.X+a.W > b.X+.5) || (r.rtl && b.X+b.W > a.X+.5) {
			t.Fatalf("unmirrored or overlapping receipt columns (RTL %t): %+v %+v", r.rtl, a, b)
		}
	}
	return timeValue
}

func TestListeningReceiptAtExtremeValues(t *testing.T) {
	for _, lang := range []string{"en", "ar", "it", "ja"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			empty := makeListeningReceipt(statsDateRange{}, 0, 0, lang == "ar")
			assertListeningReceiptGeometry(t, empty)
			// A maximum-duration scope must not strip its minute/second
			// suffix, and loaded numeric fields remain independent.
			totals := makeListeningReceipt(statsDateRange{}, time.Duration(math.MaxInt64), int(^uint(0)>>1), lang == "ar")
			assertListeningReceiptGeometry(t, totals)
			if totals.heard != statsListened(time.Duration(math.MaxInt64)) &&
				(lang != "ar" || totals.heard != receiptArabicDigits(statsListened(time.Duration(math.MaxInt64)))) {
				t.Fatalf("formatting the ticket lost time precision: %q", totals.heard)
			}
		})
	}
}

func TestListeningReceiptCompactPreview(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				if motionButton(c.Key("test-open"), l10n.T("Listening receipt")).Clicked() {
					a.openListeningReceipt(c, statsDateRange{}, 7*time.Hour+14*time.Minute, 126)
				}
				a.listeningReceiptDialog(c)
			}, 390, 612, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			click(t, v, l10n.T("Listening receipt"))
			if !a.statsView.receipt.open || !v.Focused(l10n.T("Close receipt")) {
				t.Fatal("opening the preview did not focus the native dialog")
			}
			for _, label := range []string{"Listening receipt preview", "Only dates, listening time and play count are included.", "Save receipt PNG"} {
				info, ok := v.Access(l10n.T(label))
				b := info.Bounds
				if !ok || info.Offscreen || info.Disabled || b.W <= 0 || b.H <= 0 ||
					b.X < 0 || b.Y < 0 || b.X+b.W > 390 || b.Y+b.H > 612 {
					t.Fatalf("missing compact preview or action: %s %+v", label, info)
				}
			}
			saveTestFrame(t, v, "listening-receipt-compact-"+lang+".png")
			v.Key(0, ui.KeyEscape)
			v.Frame()
			if a.statsView.receipt.open || a.statsView.receiptSaving {
				t.Fatal("closing the preview unexpectedly initiated a save")
			}
		})
	}
}

func TestListeningReceiptKeepsUnitsAndDatesWhole(t *testing.T) {
	for _, tc := range []struct {
		got, want string
	}{
		{receiptDisplayText("1270 hr 53 min 12 s", receiptTiming), "1270\u00a0hr 53\u00a0min 12\u00a0s"},
		{receiptDisplayText("\u0665\u0663 \u062f \u0661\u0662 \u062b", receiptTiming), "\u0665\u0663\u00a0\u062f \u0661\u0662\u00a0\u062b"},
		{receiptDisplayText("Dec 13, 2025 - Oct 26, 2026", receiptDates), "Dec\u00a013,\u00a02025 -\u00a0Oct\u00a026,\u00a02026"},
		{receiptDateText("Dec 13, 2025 - Oct 26, 2026", true), "Dec\u00a013,\u00a02025\n-\u00a0Oct\u00a026,\u00a02026"},
		{receiptDateText("Dec 13, 2025 \u2013 Oct 26, 2026", true), "Dec\u00a013,\u00a02025\n\u2013\u00a0Oct\u00a026,\u00a02026"},
	} {
		if tc.got != tc.want {
			t.Fatalf("unsafe line break: got %q, want %q", tc.got, tc.want)
		}
	}
}
