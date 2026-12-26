package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// Lyrics selections made in Settings survive a reload of the saved preferences.
func TestLyricsSettingsSelection(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.open(route{page: pageSettings})
	view := ui.NewTester(a.view, 1180, 1450)
	view.Frame()
	choose := func(control, option string) {
		t.Helper()
		if err := view.Click(control); err != nil {
			t.Fatalf("%v; shows %q", err, view.Texts())
		}
		view.Advance(300 * time.Millisecond)
		view.Frame()
		if err := view.Click(option); err != nil {
			t.Fatalf("%v; shows %q", err, view.Texts())
		}
		view.Frame()
	}

	choose("Simple", "Velvet Room")
	click(t, view, "Lyrics")
	choose("Spotify", "LRCLIB")
	choose("Classic lyrics", "Focused lyrics")
	choose("العربية", "English")
	choose("English", "العربية")
	data, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.AppTheme != "velvet-room" || saved.LyricsProvider != "lrclib" || saved.LyricsLanguage != "ar" || saved.LyricsStyle != "focused" {
		t.Fatalf("wrong saved palette %q or lyrics preferences %+v", saved.AppTheme, saved.lyricsOptions())
	}
}

// Exercise the real bundled server and render the result in BetterSpot.
func TestBetterSpotBundledArabicTranslation(t *testing.T) {
	if os.Getenv("BETTERSPOT_LIVE_TRANSLATION") == "" {
		t.Skip("requires the running bundled LibreTranslate server")
	}
	a, view, _ := playingApp()
	lines := lyrics.Build("[00:00.00]She put her booty on me in the coupe (what the fuck?)\n[00:04.00]The stars are shining over the sea.\n[00:08.00]Oh, and I'm so sorry\n[00:12.00]Yeah, double-D thottie tryna titty fuck me (Yeah-yeah, hey)", "", "")
	a.settings.lyricsOptions().TranslateLines(lines)
	if !strings.Contains(lines[0].Translation, "طيزها") || !strings.Contains(lines[0].Translation, "شو هالخرا؟") {
		t.Fatalf("the reported slang was lost: %q", lines[0].Translation)
	}
	if strings.Contains(lines[2].Translation, "آسفة") || strings.Contains(lines[2].Translation, "آسف") {
		t.Fatalf("the apology assigns the speaker a gender: %q", lines[2].Translation)
	}
	if !strings.Contains(lines[3].Translation, "بين نهودها") {
		t.Fatalf("the lyric slang reported in the screenshot was mistranslated: %q", lines[3].Translation)
	}
	for _, line := range lines {
		if !strings.ContainsFunc(line.Translation, func(r rune) bool { return unicode.Is(unicode.Arabic, r) }) {
			t.Fatalf("no Arabic translation for %q: %q", line.Text, line.Translation)
		}
		t.Logf("%s => %s", line.Text, line.Translation)
	}
	a.nowPlaying = true
	a.pl.SetLyrics(lines)
	a.pl.Seek(400 * time.Millisecond)
	for _, pane := range []struct {
		id   int
		name string
	}{{paneLyrics, "scrolling"}, {paneStage, "stage"}} {
		a.npPane = pane.id
		view.Frame()
		if !slices.Contains(view.Texts(), lines[0].Translation) {
			t.Fatalf("%s pane did not render %q", pane.name, lines[0].Translation)
		}
		saveTestFrame(t, view, "local-arabic-"+pane.name+".png")
	}
	for _, sample := range []struct {
		language, lyrics, keyword string
	}{
		{"German", "[00:00.00]Die Sterne leuchten über dem Meer.\n[00:04.00]Ich warte hier auf dich, bis die Nacht vorbei ist.", "البحر"},
		{"Spanish", "[00:00.00]Las estrellas brillan sobre el mar.\n[00:04.00]Te esperaré aquí hasta que termine la noche.", "البحر"},
		{"Spanish slang", "[00:00.00]Bikini colorido, me siento un ten\n[00:04.00]Las estrellas brillan sobre el mar.", "أنا ببيكيني ملوّن، وبحسّ حالي عشرة من عشرة"},
		{"German with English slang", "[00:00.00]Ohren explodieren langsam, weil diese Bitch-Niggas mir viel zu viel reden\n[00:04.00]Ich warte hier auf dich.\n[00:08.00](Yeah, yeah!)", "زيادة عن اللزوم"},
	} {
		t.Run(sample.language, func(t *testing.T) {
			translated := lyrics.Build(sample.lyrics, "", "")
			a.settings.lyricsOptions().TranslateLines(translated)
			for _, line := range translated {
				if line.Text == "(Yeah, yeah!)" {
					if line.Translation != "" {
						t.Fatalf("standalone ad-lib was duplicated: %q", line.Translation)
					}
					continue
				}
				if !strings.ContainsFunc(line.Translation, func(r rune) bool { return unicode.Is(unicode.Arabic, r) }) {
					t.Fatalf("no Arabic translation for %q: %q", line.Text, line.Translation)
				}
				t.Logf("%s => %s", line.Text, line.Translation)
			}
			if !strings.Contains(translated[0].Translation, sample.keyword) {
				t.Fatalf("meaning changed: %q", translated[0].Translation)
			}
			if sample.language == "German with English slang" && !strings.Contains(translated[0].Translation, "Bitch-Niggas") {
				t.Fatal("translation lost the English code-switch")
			}
			a.npPane = paneLyrics
			a.pl.SetLyrics(translated)
			a.pl.Seek(400 * time.Millisecond)
			view.Frame()
			if !slices.Contains(view.Texts(), translated[0].Translation) {
				t.Fatal("translation did not render in the lyrics view")
			}
		})
	}
}

// Both lyrics views render the original and translation across theme changes.
func TestLyricsThemesKeepLyricsVisible(t *testing.T) {
	a, view, _ := playingApp()
	a.nowPlaying = true
	a.settings.LyricsStyle = "focused"
	a.pl.SetLyrics(lyrics.Build("[00:00.00]مرحبًا بكم\n[00:04.00]هذه تجربة", "[00:00.00]Welcome\n[00:04.00]This is a test", ""))
	a.pl.Seek(400 * time.Millisecond)
	for _, pane := range []struct {
		id   int
		name string
	}{{paneLyrics, "scrolling"}, {paneStage, "stage"}} {
		a.npPane = pane.id
		for _, theme := range []string{"dark", "cover", ""} {
			a.settings.LyricsTheme = theme
			view.Frame()
			originalText := "مرحبًا بكم"
			if pane.id == paneStage {
				originalText = "مرحبًا"
			}
			var original, translated bool
			for _, text := range view.Texts() {
				original = original || strings.TrimSpace(text) == originalText
				translated = translated || text == "Welcome"
			}
			if !original || !translated {
				t.Fatalf("%s / %s: original visible %t, translation visible %t", pane.name, theme, original, translated)
			}
			saveTestFrame(t, view, pane.name+"-"+theme+".png")
		}
	}
}

// Cover-colored Lyrics and Stage keep fog enabled and paint from the album palette.
func TestCoverArtBackgroundKeepsFog(t *testing.T) {
	a, view, _ := playingApp()
	tr := *a.pl.Current()
	tr.Album.PicURL = "https://example.test/cover.png"
	a.pl.Cue([]spotify.Track{tr})
	tint := ui.Hex("#e34c68")
	palette := tintPalette(tint)
	cover := &artwork{tint: tint, pal: &palette}
	a.art.art[regularCoverRequest(tr.Album.PicURL, 640)+"#backdrop"] = cover
	a.nowPlaying = true
	a.settings.AppTheme = "velvet-room"
	a.settings.Fog = true
	for _, theme := range []string{"cover", ""} {
		a.settings.LyricsTheme = theme
		for _, pane := range []int{paneLyrics, paneStage} {
			a.npPane = pane
			view.Frame()
			view.Advance(npSettle)
			if cache := a.backdropCache; !cache.fog || cache.art != cover || cache.tint != tint {
				t.Fatalf("theme %q pane %d lost the cover palette or disabled fog", theme, pane)
			}
		}
	}
}

// Plain lyrics stay visible without an unsynced status in either lyrics pane.
func TestPlainLyricsHaveNoStatusBanner(t *testing.T) {
	testLanguage(t, "en")
	a, view, _ := playingApp()
	a.nowPlaying = true
	a.pl.SetLyrics([]lyrics.Line{{Text: "A plain lyric line", Unsynced: true}})
	for _, pane := range []int{paneLyrics, paneStage} {
		a.npPane = pane
		view.Frame()
		if !view.HasText("A plain lyric line") || view.HasText("Unsynced lyrics") {
			t.Fatalf("pane %d did not present plain lyrics without the status", pane)
		}
	}
}

// A held word reaches its peak later and settles after the singer finishes it.
func TestFocusedLyricWordFollowsDuration(t *testing.T) {
	short := lyrics.Word{Start: time.Second, End: 1200 * time.Millisecond}
	held := lyrics.Word{Start: time.Second, End: 2 * time.Second}
	if sungWordEmphasis(900*time.Millisecond, held, 0) != 0 ||
		sungWordEmphasis(1200*time.Millisecond, short, 0) <= sungWordEmphasis(1200*time.Millisecond, held, 0) ||
		sungWordEmphasis(2*time.Second, held, 0) != 1 ||
		sungWordEmphasis(2010*time.Millisecond, held, 0) < 0.99 ||
		sungWordEmphasis(2250*time.Millisecond, held, 0) != 0.5 ||
		sungWordEmphasis(2500*time.Millisecond, held, 0) != 0 {
		t.Fatal("word emphasis did not follow the sung interval")
	}
}

// The final word settles through a long silence and is at rest before the next line.
func TestFocusedLyricLastWordSettlesBeforeNextLine(t *testing.T) {
	word := lyrics.Word{Start: time.Second, End: 2 * time.Second}
	next := 6 * time.Second
	if sungWordEmphasis(3800*time.Millisecond, word, next) != 0.5 ||
		sungWordEmphasis(5500*time.Millisecond, word, next) <= 0 ||
		sungWordEmphasis(5600*time.Millisecond, word, next) != 0 {
		t.Fatal("last-word release did not span the gap up to 400 ms before the next line")
	}
}

// Plain lyrics get playback bounds for Focused mode without changing the source lyrics.
func TestFocusedLyricTimingForPlainText(t *testing.T) {
	source := []lyrics.Line{{Text: "First two", Translation: "الأول", Unsynced: true}, {Text: "Another line", Unsynced: true}}
	var estimate lyricEstimate
	lines := estimate.forTrack("track", source, 10*time.Second)
	if lines[0].Unsynced || lines[0].Timed || lines[0].Translation != source[0].Translation ||
		len(lines[0].Words) != 2 || lyrics.Index(lines, 6*time.Second) != 1 || lines[1].End != 10*time.Second {
		t.Fatalf("plain lyrics got unexpected display timings: %+v", lines)
	}
	if !source[0].Unsynced || len(source[0].Words) != 0 {
		t.Fatal("Focused mode changed the provider's plain lyrics")
	}
	cached := estimate.forTrack("track", source, 10*time.Second)
	if &cached[0] != &lines[0] {
		t.Fatal("a redraw regenerated the timing")
	}
}

// Regular lyrics grow on wider viewports; Artwork Wash has a smaller, distinct bump.
func TestWideLyricsScaleByView(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.GlassIntensity = 0
	track := spotify.Track{ID: "wide", Name: "Demo", Duration: 120000}
	a.pl.Cue([]spotify.Track{track})
	a.pl.SetLyrics(lyrics.Build("[00:00.00]نص الأغنية\n[00:04.00]موعد جديد", "", ""))
	a.pl.Hold(time.Second)
	a.npPane = paneLyrics
	height := func(width int, visualizer string) float32 {
		t.Helper()
		a.settings.LyricsVisualizer = visualizer
		a.lyricTrack = ""
		view := ui.NewTester(func(c *ui.Context) { a.lyricsPane(c, &track, 620) }, width, 620)
		view.Frame()
		bounds, ok := view.Find("نص الأغنية")
		if !ok {
			t.Fatal("lyrics missing")
		}
		return bounds.H
	}
	compact := height(1100, "")
	if wide := height(1910, ""); wide < compact*1.35 {
		t.Fatalf("wide lyrics height = %v, windowed = %v", wide, compact)
	}
	wash, wide := height(1910, "artwork-wash"), height(1910, "")
	if wash <= compact || wash >= wide || wash > compact*1.23 {
		t.Fatalf("Artwork Wash should be slightly larger than compact regular lyrics, but smaller than regular wide lyrics: %v / %v / %v", wash, compact, wide)
	}
}
