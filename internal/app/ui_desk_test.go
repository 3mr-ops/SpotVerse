package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/lyrics"
)

// The line sung is held through a short pause but not a long break, and is
// none before the first line or once the last has ended, for the desktop
// lyrics and the subtitles of music videos alike.
func TestSungLine(t *testing.T) {
	s := time.Second
	lines := []lyrics.Line{
		{At: 2 * s, End: 5 * s, Text: "一"},
		{At: 6 * s, End: 9 * s, Text: "二"},
		{At: 20 * s, End: 23 * s, Text: "三"},
	}
	for _, c := range []struct {
		at   time.Duration
		want int
	}{{1 * s, -1}, {3 * s, 0}, {5500 * time.Millisecond, 0}, {9500 * time.Millisecond, 1}, {12 * s, -1}, {21 * s, 2}, {25 * s, -1}} {
		if got := sungLine(lines, c.at); got != c.want {
			t.Errorf("at %v: line %d, want %d", c.at, got, c.want)
		}
	}
}

// Through a break, and before the first line, the desktop lyrics show the
// line coming, resting, and after the last line, the last: not the song's
// name, which came and went with each break between lines.
func TestDeskLineThroughBreaks(t *testing.T) {
	s := time.Second
	lines := []lyrics.Line{
		{At: 2 * s, End: 5 * s, Text: "一"},
		{At: 20 * s, End: 23 * s, Text: ""},
		{At: 24 * s, End: 27 * s, Text: "三"},
	}
	for _, c := range []struct {
		at      time.Duration
		want    int
		resting bool
	}{{1 * s, 0, true}, {3 * s, 0, false}, {12 * s, 2, true}, {21 * s, 2, true}, {25 * s, 2, false}, {40 * s, 2, true}} {
		if got, resting := deskLine(lines, c.at); got != c.want || resting != c.resting {
			t.Errorf("at %v: line %d resting %v, want %d %v", c.at, got, resting, c.want, c.resting)
		}
	}
}

// Under the line shows its translation, or the next line without one, as
// the listener chose; or always the next line; or nothing.
func TestDeskUnder(t *testing.T) {
	lines := []lyrics.Line{{Text: "一", Translation: "one"}, {Text: "二"}}
	for _, c := range []struct {
		mode string
		cur  int
		want string
	}{{"", 0, "one"}, {"", 1, ""}, {"next", 0, "二"}, {"none", 0, ""}} {
		if got := deskUnder(lines, c.cur, c.mode); got != c.want {
			t.Errorf("%q under line %d: %q, want %q", c.mode, c.cur, got, c.want)
		}
	}
	lines[0].Translation = ""
	if got := deskUnder(lines, 0, ""); got != "二" {
		t.Errorf("no translation: %q, want the next line", got)
	}
}

// The settings choose the lyrics' size, the color of words sung and what
// shows under the line, and the lyrics take the color at once.
func TestDeskSettings(t *testing.T) {
	if !deskHere {
		t.Skip("no desktop lyrics here")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settingsSection = settingsLyrics
	a.open(route{page: pageSettings})
	tt := ui.NewTester(a.view, 1200, 2000)
	tt.Frame()
	for _, label := range []string{"Large", "Blue", "Next line"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
	}
	s := a.settings
	if s.DeskSize != "large" || s.DeskColor != "blue" || s.DeskUnder != "next" {
		t.Fatalf("size %q, color %q, under %q", s.DeskSize, s.DeskColor, s.DeskUnder)
	}
	if got := (&desk{a: a}).tint(); got != deskColors[5].color {
		t.Errorf("words sung in %v, not the blue chosen", got)
	}
	if err := tt.Click("Follow the cover"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.DeskColor != "" {
		t.Errorf("color %q, not the cover's", a.settings.DeskColor)
	}
}

// deskApp is an app playing a song with lyrics and its desktop lyrics, the
// pointer over them.
func deskApp(t *testing.T) (*app, *desk, *ui.Tester) {
	if !deskHere {
		t.Skip("no desktop lyrics here")
	}
	a, _, _ := playingApp()
	a.settings.DeskLyrics = true
	d := &desk{a: a, hover: true}
	a.desk = d
	tt := ui.NewTester(d.view, deskW, deskH)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	return a, d, tt
}

// The pointer over the lyrics brings up the lock, which leaves only the key
// that unlocks them, and the button that closes them.
func TestDeskLockAndClose(t *testing.T) {
	a, _, tt := deskApp(t)
	if err := tt.Click("Lock desktop lyrics"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.DeskLocked {
		t.Fatal("not locked")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("Close desktop lyrics"); err == nil {
		t.Fatal("locked, the controls still take clicks")
	}
	if err := tt.Click("Unlock desktop lyrics"); err != nil {
		t.Fatal(err)
	}
	if a.settings.DeskLocked {
		t.Fatal("not unlocked")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("Close desktop lyrics"); err != nil {
		t.Fatal(err)
	}
	if a.settings.DeskLyrics {
		t.Fatal("not closed")
	}
}

// The player bar's button shows the desktop lyrics and hides them.
func TestDeskBarButton(t *testing.T) {
	if !deskHere {
		t.Skip("no desktop lyrics here")
	}
	a, tt, _ := playingApp()
	tt.Frame()
	for _, want := range []bool{true, false} {
		if err := tt.Click("Desktop lyrics"); err != nil {
			t.Fatal(err)
		}
		if a.settings.DeskLyrics != want {
			t.Fatalf("shown %v, want %v", a.settings.DeskLyrics, want)
		}
		tt.Frame()
	}
}

// Hide-when-paused on, the desk lyrics hide while the music pauses and
// show again as it plays, with no window drawing; off, a pause keeps them.
// They were synced only as a window drew: with the main window hidden,
// once paused they never came back.
func TestDeskHidePaused(t *testing.T) {
	if !deskHere {
		t.Skip("no desktop lyrics here")
	}
	defer func(after func(time.Duration, func())) { sessionAfter = after }(sessionAfter)
	sessionAfter = func(time.Duration, func()) {}
	defer func(p func() (string, error)) { sessionPath = p }(sessionPath)
	sessionPath = func() (string, error) { return filepath.Join(t.TempDir(), "session.json"), nil }
	a, _, _ := playingApp()
	a.pl.Changed = a.playbackChanged
	// With a silent output attached, pausing pauses: without one,
	// TogglePlay loads the track instead.
	out := audio.NewPlayer(&silence{})
	out.SetVolume(0)
	out.Play()
	a.pl.Attach(out)
	defer out.Close()
	a.settings.DeskLyrics, a.settings.DeskHidePaused = true, true
	d := &desk{a: a}
	a.desk = d
	a.syncDesk()
	if !d.shown {
		t.Fatal("playing, hidden")
	}
	a.pl.TogglePlay()
	if d.shown {
		t.Fatal("paused, shown")
	}
	// Turning the option off shows them again even paused: the switch
	// goes through syncDesk, not a change in what plays.
	a.settings.DeskHidePaused = false
	a.syncDesk()
	if !d.shown {
		t.Fatal("option off while paused, hidden")
	}
	a.settings.DeskHidePaused = true
	a.syncDesk()
	if d.shown {
		t.Fatal("option on again while paused, shown")
	}
	a.pl.TogglePlay()
	if !d.shown {
		t.Fatal("playing again, hidden")
	}
}

// The desktop lyrics ask for frames at the display's rate only as a line
// comes in: not once it has, its words lighting up on timers, nor between
// lines, in any style. They float over every app all day.
func TestDeskFrameBudget(t *testing.T) {
	a, d, _ := deskApp(t)
	d.hover = false
	for _, st := range deskStyles {
		a.settings.DeskStyle = st.id
		tt := ui.NewTester(d.view, deskW, deskH)
		if n := framesAt(a, tt, 12*time.Second); n > 1 {
			t.Errorf("%q, a line sung: %d frames a second", st.id, n)
		}
		if n := framesAt(a, tt, 18*time.Second); n > 1 {
			t.Errorf("%q, between lines: %d frames a second", st.id, n)
		}
	}
}

// The style chosen in the settings is kept for the next launch, and two
// rows taking turns keep a line where it waited as it is sung: the line
// after the one sung waits in the other row, at the left over a line sung
// at the right, and is sung there, the row of the line before taking the
// line after it.
func TestDeskAlternatingStyle(t *testing.T) {
	a, d, _ := deskApp(t)
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.settingsSection = settingsLyrics
	a.open(route{page: pageSettings})
	st := ui.NewTester(a.view, 1200, 2000)
	st.Frame()
	if err := st.Click("Two lines"); err != nil {
		t.Fatal(err)
	}
	st.Frame()
	b, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if err := json.Unmarshal(b, &saved); err != nil || saved.DeskStyle != "alternate" {
		t.Fatalf("saved style %q, %v", saved.DeskStyle, err)
	}

	lines, _ := a.pl.Lyrics()
	for i, text := range []string{1: "甲乙丙", 2: "丁戊己", 3: "庚辛壬"} {
		if text != "" {
			lines[i].Text, lines[i].Words = text, lyrics.SpreadWords(text, lines[i].At, lines[i].End)
		}
	}
	d.hover = false
	at := func(pos time.Duration, word string) ui.Rect {
		a.pl.Seek(pos)
		tt := ui.NewTester(d.view, deskW, deskH)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find(word)
		if !ok {
			t.Fatalf("at %v, no %q in %q", pos, word, tt.Texts())
		}
		return r
	}
	sung, waiting := at(12500*time.Millisecond, "甲"), at(12500*time.Millisecond, "丁")
	if waiting.Y >= sung.Y || waiting.X >= sung.X {
		t.Errorf("the line waiting at %v, not over and left of the line sung at %v", waiting, sung)
	}
	if now := at(22500*time.Millisecond, "丁"); now.X != waiting.X || now.Y != waiting.Y {
		t.Errorf("sung, the line moved from %v to %v", waiting, now)
	}
	if after := at(22500*time.Millisecond, "庚"); after.Y != sung.Y {
		t.Errorf("the line after shows at %v, not in the row of the line before, at %v", after, sung)
	}
}

// With NM_FRAMES set, saves the desktop lyrics over a light and a dark
// desktop: a line half sung, under the pointer, locked under it, and the
// line coming, dimmed, through a break between lines.
func TestDeskFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	a, d, _ := deskApp(t)
	lines, _ := a.pl.Lyrics()
	lines[1].Translation = "A translation under the line"
	save := func(name string, pos time.Duration) {
		a.pl.Seek(pos)
		tt := ui.NewTester(d.view, deskW, deskH)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		img := image.NewRGBA(image.Rect(0, 0, deskW, deskH*2))
		draw.Draw(img, image.Rect(0, 0, deskW, deskH), image.NewUniform(color.RGBA{236, 232, 224, 255}), image.Point{}, draw.Src)
		draw.Draw(img, image.Rect(0, deskH, deskW, deskH*2), image.NewUniform(color.RGBA{28, 34, 48, 255}), image.Point{}, draw.Src)
		for _, top := range []int{0, deskH} {
			draw.Draw(img, image.Rect(0, top, deskW, top+deskH), tt.Image(), image.Point{}, draw.Over)
		}
		f, err := os.Create(filepath.Join(dir, "desk-"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, img)
		f.Close()
	}
	d.hover = false
	save("sung", 12500*time.Millisecond)
	d.hover = true
	save("hover", 12500*time.Millisecond)
	a.settings.DeskLocked = true
	save("locked", 12500*time.Millisecond)
	d.hover = false
	save("break", 18*time.Second)
	a.settings.DeskLocked = false
	a.settings.DeskSize, a.settings.DeskColor = "large", "white"
	lines[1].Translation = "A translation long enough to have to shrink to fit on its one line, rather than end in dots"
	save("large-white-long", 12500*time.Millisecond)
	a.settings.DeskSize, a.settings.DeskColor, a.settings.DeskUnder = "small", "pink", "next"
	save("small-pink-next", 12500*time.Millisecond)
	a.settings.DeskSize, a.settings.DeskColor, a.settings.DeskUnder = "", "", ""
	for _, st := range deskStyles[1:] {
		a.settings.DeskStyle = st.id
		save(st.id+"-sung", 12500*time.Millisecond)
		save(st.id+"-break", 18*time.Second)
	}
	a.settings.DeskStyle = "alternate" // the settings without the second row's

	a.settingsSection = settingsLyrics
	a.open(route{page: pageSettings})
	tt := ui.NewTester(a.view, 1000, 1000)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	f, err := os.Create(filepath.Join(dir, "desk-settings.png"))
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, tt.Image())
	f.Close()
}

// The words of an English line keep the spaces between them: each word its
// own text to come and go, they ran together as Holdmecloser.
func TestDeskWordsKeepTheirSpaces(t *testing.T) {
	a, d, _ := deskApp(t)
	lines, _ := a.pl.Lyrics()
	l := &lines[1]
	l.Text = "Hold me closer"
	l.Words = lyrics.SpreadWords(l.Text, l.At, l.End)
	a.pl.Seek(12500 * time.Millisecond)
	tt := ui.NewTester(d.view, deskW, deskH)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	hold, ok1 := tt.Find("Hold ")
	me, ok2 := tt.Find("me ")
	if !ok1 || !ok2 {
		t.Fatalf("no words in %q", tt.Texts())
	}
	if gap := me.X - (hold.X + hold.W); gap < 5 {
		t.Errorf("%.1f between Hold and me", gap)
	}
}

// A line sung starts to dissolve before the next comes, a word at a time
// from the left and none before it is sung, the last half gone as the next
// comes in a word at a time: it went all at once as the next came, a flash.
func TestDeskFadeGoesWordByWord(t *testing.T) {
	sec := func(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
	f := deskFade{at: sec(10), change: sec(20), enters: true, n: 6}
	f.pos = sec(19.1)
	if _, first := f.word(0, sec(14)); first <= 0 {
		t.Errorf("0.9 s before the next line, the first word not going: %v", first)
	}
	if _, last := f.word(5, sec(14)); last != 0 {
		t.Errorf("the last word going as soon as the first: %v", last)
	}
	if _, unsung := f.word(0, sec(19.8)); unsung != 0 {
		t.Errorf("a word going before it is sung: %v", unsung)
	}
	f.pos = sec(20)
	if _, first := f.word(0, sec(14)); first != 1 {
		t.Errorf("the first word not gone as the next line comes: %v", first)
	}
	if _, last := f.word(5, sec(14)); last <= 0 || last >= 1 {
		t.Errorf("the last word not on its way as the next line comes: %v", last)
	}
	f.pos = sec(10.2)
	first, _ := f.word(0, 0)
	last, _ := f.word(5, 0)
	if first <= 0 || first >= 1 || last >= first {
		t.Errorf("coming in: first word %v, last %v", first, last)
	}
}

// A line dissolves only as another takes its place: the last, sung, stays
// dimmed to the end, where it dissolved and came back through the outro.
func TestDeskLastLineStays(t *testing.T) {
	a, _, _ := playingApp()
	lines, _ := a.pl.Lyrics()
	goes := func(cur int, pos time.Duration) time.Duration {
		return deskGoes(lines, cur, pos, lyricChange(lines, cur, pos))
	}
	if at := goes(1, 12*time.Second); at != 16*time.Second {
		t.Errorf("a line before a break dissolves at %v, not as the break begins", at)
	}
	if at := goes(len(lines)-1, lines[len(lines)-1].At+2*time.Second); at != 0 {
		t.Errorf("the last line dissolves at %v", at)
	}
}

// With NM_FRAMES set, saves a strip of the desktop lyrics in each style, a
// frame every 100 ms, as a line goes and the next comes in: a Chinese line
// after another, and an English one after it.
func TestDeskChangeFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	a, d, _ := deskApp(t)
	d.hover = false
	lines, _ := a.pl.Lyrics()
	for i, text := range map[int]string{2: "车窗外萧瑟的风加速了寂寞", 3: "Hold me closer, tiny dancer"} {
		l := &lines[i]
		l.Text, l.End = text, lines[i+1].At
		l.Words = lyrics.SpreadWords(text, l.At, l.At+5*time.Second)
	}
	lines[1].End = lines[2].At
	for _, st := range deskStyles {
		a.settings.DeskStyle = st.id
		changeFrames(t, a, d, dir, st.id)
	}
}

// changeFrames saves the strips of TestDeskChangeFrames in the style chosen,
// named after it.
func changeFrames(t *testing.T, a *app, d *desk, dir, style string) {
	if style != "" {
		style += "-"
	}
	for _, at := range []time.Duration{20 * time.Second, 30 * time.Second} {
		const n = 27
		img := image.NewRGBA(image.Rect(0, 0, deskW, deskH*n))
		draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{28, 34, 48, 255}), image.Point{}, draw.Src)
		a.pl.Seek(at - 3*time.Second)
		tt := ui.NewTester(d.view, deskW, deskH)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		for f := range n {
			pos := at - 1500*time.Millisecond + time.Duration(f)*100*time.Millisecond
			a.pl.Seek(pos)
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			draw.Draw(img, image.Rect(0, f*deskH, deskW, (f+1)*deskH), tt.Image(), image.Point{}, draw.Over)
		}
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("desk-change-%s%ds.png", style, at/time.Second)))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, img)
		f.Close()
	}
}

// The desktop overlay's hover controls can show and hide song and artist.
func TestDeskTrackTitleHoverToggle(t *testing.T) {
	a, _, view := deskApp(t)
	a.settings.DeskTrackTitle = false
	for _, want := range []bool{true, false} {
		if err := view.Click("Show song and artist"); err != nil {
			t.Fatal(err)
		}
		view.Frame()
		if a.settings.DeskTrackTitle != want {
			t.Fatalf("song and artist header enabled = %v, want %v", a.settings.DeskTrackTitle, want)
		}
	}
}

// The desktop toolbar changes its own preferences without opening the main window.
func TestDeskOverlayQuickSettings(t *testing.T) {
	a, d, tt := deskApp(t)
	click(t, tt, "Desktop lyrics settings")
	if !d.options {
		t.Fatal("Desktop Lyrics settings did not open")
	}
	click(t, tt, "Style")
	if err := tt.ChooseMenuItem("Fade"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.DeskStyle != "fade" {
		t.Fatal("style did not change")
	}
	click(t, tt, "Highlight color")
	if err := tt.ChooseMenuItem("Blue"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.DeskColor != "blue" {
		t.Fatal("sung color did not change")
	}
	click(t, tt, "Second line")
	if err := tt.ChooseMenuItem("None"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.DeskUnder != "none" {
		t.Fatal("second line did not change")
	}
	click(t, tt, "Hide when paused")
	if !a.settings.DeskHidePaused {
		t.Fatal("pause visibility did not change")
	}
	click(t, tt, "Close desktop lyrics settings")
	if d.options {
		t.Fatal("Desktop Lyrics settings did not close")
	}
}

// The translation follows the real main-line word or bidi timing instead
// of finishing its own separate, shorter fade.
func TestDeskTranslationDissolveSharesMainTiming(t *testing.T) {
	at := 10 * time.Second
	ends := []time.Duration{at + time.Second, at + 3*time.Second, at + 4*time.Second}
	words := []lyrics.Word{{End: ends[0]}, {End: ends[1]}, {End: ends[2]}}
	fade := deskFade{at: at, enters: true, n: len(words), primary: words, change: at + 6*time.Second}
	for _, dt := range []time.Duration{-time.Millisecond, 10 * time.Millisecond, 200 * time.Millisecond, 750 * time.Millisecond, 1500 * time.Millisecond, 5 * time.Second, 5500 * time.Millisecond, 6 * time.Second, 7 * time.Second} {
		fade.pos = at + dt
		for _, rtl := range []bool{false, true} {
			fade.joined = rtl
			var want float32
			if rtl {
				i, o := fade.easedWord(len(words)/2, 0)
				want = i * (1 - o)
			} else {
				for i, end := range ends {
					wi, wo := fade.easedWord(i, end)
					want += wi * (1 - wo)
				}
				want /= float32(len(words))
			}
			alpha, y, blur := fade.underPose()
			if abs32(alpha-want) > .001 || y < -7.01 || y > 8.01 || blur < 0 || blur > 13.01 {
				t.Fatalf("RTL=%t at %s: pose %.3f, %.3f, %.3f; opacity want %.3f", rtl, dt, alpha, y, blur, want)
			}
		}
	}
}

// An overlong tagged line is fitted as whole words, not cut by flexing its letters.
func TestDeskLongDissolveKeepsAllWordsInside(t *testing.T) {
	a, d, _ := deskApp(t)
	lines, _ := a.pl.Lyrics()
	line := &lines[1]
	line.Text = "Magnificent imagination embraces spectacular fragmentation with unmistakable determination before morning"
	line.Words = lyrics.SpreadWords(line.Text, line.At, line.End)
	a.pl.Seek(14000 * time.Millisecond)
	tt := ui.NewTester(d.view, deskW, deskH)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	first, ok1 := tt.Find("Magnificent ")
	last, ok2 := tt.Find("morning")
	if !ok1 || !ok2 || first.X < 31 || last.X+last.W > deskW-31 {
		t.Fatalf("first and last words outside safe bounds: %v %v %v %v", first, ok1, last, ok2)
	}
}

// An enabled overlay hidden during a pause can be opened from the toolbar without starting playback.
func TestDeskToggleRecoversPauseForEditing(t *testing.T) {
	a := newTestApp()
	d := &desk{a: a, shown: true}
	a.desk = d
	a.settings.DeskLyrics, a.settings.DeskHidePaused = true, true
	a.syncDesk()
	if a.deskShown() || d.shown {
		t.Fatal("pause did not hide the overlay")
	}
	a.toggleDesk()
	if !a.deskShown() || !d.shown || !d.options || a.pl.Playing() {
		t.Fatal("explicit toggle did not open the paused options preview")
	}
	a.toggleDesk()
	if a.settings.DeskLyrics || d.preview || d.options || d.shown {
		t.Fatal("closing the preview did not restore normal visibility")
	}
}

// Drag snapping uses the secondary monitor work area and signed coordinates;
// the wider release radius prevents subpixel jitter around the snap point.
func TestDeskDragCentersAndReleasesOnNegativeMonitor(t *testing.T) {
	var drag deskSnapDrag
	work := deskSnapRect{-1920, -200, 0, 840}
	w, h := int32(860), int32(156)
	rect := func(x, y int32) deskSnapRect { return deskSnapRect{x, y, x + w, y + h} }
	if got := drag.place(rect(-1077, 247), work, 1, 144); got != rect(-1077, 242) || drag.guide != deskGuideY {
		t.Fatalf("first drag = %+v, guides %v", got, drag.guide)
	}
	if got := drag.place(rect(-1375, 248), work, 1, 144); got != rect(-1390, 242) || drag.guide != deskGuideX|deskGuideY {
		t.Fatalf("snap = %+v, guides %v", got, drag.guide)
	}
	if got := drag.place(rect(-1363, 258), work, 1, 144); got != rect(-1390, 242) {
		t.Fatalf("jitter released the magnet: %+v", got)
	}
	if got := drag.place(rect(-1350, 284), work, 1, 144); got != rect(-1350, 284) || drag.guide != 0 {
		t.Fatalf("drag did not release: %+v %v", got, drag.guide)
	}
	drag.place(rect(-1390, 242), work, 1, 144)
	other := deskSnapRect{0, 0, 1600, 900}
	if got := drag.place(rect(389, 400), other, 2, 96); got != rect(389, 400) || drag.guide != 0 {
		t.Fatalf("guide leaked between monitors: %+v", got)
	}
	drag.reset()
	if drag.monitor != 0 || drag.guide != 0 {
		t.Fatal("drag exit left a visible alignment guide")
	}
}

// An uppercase primary line plus title cannot push the Arabic translation
// into the bottom mask at its incoming or settled position.
func TestDeskUppercaseAboveArabicTranslationPaintBudget(t *testing.T) {
	a, d, _ := deskApp(t)
	a.settings.DeskTrackTitle = true
	a.settings.DeskSize = "large"
	lines, _ := a.pl.Lyrics()
	line := &lines[1]
	line.Text = "THE BRIGHTEST HORIZON BREAKS THROUGH THE SHADOWS TONIGHT"
	line.Words = lyrics.SpreadWords(line.Text, line.At, line.End)
	translated := "سوف تضيء النجوم سماء الليل عندما نعود إلى الديار"
	line.Translation = translated
	track := a.pl.Current()
	title := track.Name + " · " + track.ArtistNames()
	var titleWidth, arabicWidth float32
	for _, at := range []time.Duration{line.At + 130*time.Millisecond, line.At + 1750*time.Millisecond} {
		a.pl.Seek(at)
		tt := ui.NewTester(func(c *ui.Context) {
			d.view(c)
			titleWidth, _ = c.MeasureText(0, ui.Span{Text: title, Size: 15 * a.settings.deskScale(), Weight: 650})
			arabicWidth, _ = c.MeasureText(0, ui.Span{Text: translated, Size: 18 * a.settings.deskScale(), Weight: 600})
		}, deskW, deskH)
		tt.Frame()
		text, ok := tt.Find(translated)
		if !ok || text.X < 30 || text.X+text.W > deskW-30 || text.Y < deskTop+deskTool || text.Y+text.H > deskH-8 {
			t.Fatalf("Arabic translation leaves paint budget at %s: %v, found %t", at, text, ok)
		}
		if meta, ok := tt.Find(title); !ok || meta.W < titleWidth*.94 || text.W < arabicWidth*.94 {
			t.Fatalf("support text shrank: title %.1f/%.1f, translation %.1f/%.1f", meta.W, titleWidth, text.W, arabicWidth)
		}
		if _, ok := tt.Find("HORIZON "); !ok {
			t.Fatalf("uppercase main lyric changed at %s", at)
		}
	}
}

// The old saved overlay height expands on the same display, without
// moving past either its usable bottom edge or its signed top edge.
func TestDeskReadableBoundsMigratesSavedPosition(t *testing.T) {
	work := mygo.Rectangle{X: -1920, Y: -220, Width: 1920, Height: 900}
	bounds := mygo.Rectangle{X: -1300, Y: 496, Width: deskW, Height: 156}
	got := deskReadableBounds(bounds, work)
	if got.X != bounds.X || got.Width != bounds.Width || got.Height != deskH || got.Y+got.Height > work.Y+work.Height {
		t.Fatalf("migrated saved bounds %+v outside %+v", got, work)
	}
	if again := deskReadableBounds(got, work); again != got {
		t.Fatal("already-sized window moved again")
	}
	bounds.Y = work.Y
	if got := deskReadableBounds(bounds, work); got.Y != work.Y {
		t.Fatalf("window left negative display: %+v", got)
	}
}

// Short and dense lines retain the preferred main font. The dense line
// wraps whole words while the title and Arabic text retain their space.
func TestDeskReadableLyricWrapRendersAtChosenSize(t *testing.T) {
	a, d, _ := deskApp(t)
	a.settings.DeskTrackTitle = true
	a.settings.DeskSize = "large"
	lines, _ := a.pl.Lyrics()
	line := &lines[1]
	translation := "سوف تضيء النجوم سماء الليل عندما نعود إلى الديار"
	for _, sample := range []struct {
		text, start, end string
		wrap             bool
	}{
		{"Hold me closer", "Hold ", "closer", false},
		{"HOLD THE LIGHT ABOVE US UNTIL THE MORNING BREAKS INTO A THOUSAND STARS", "HOLD ", "STARS", true},
	} {
		line.Text = sample.text
		line.Words = lyrics.SpreadWords(line.Text, line.At, line.End)
		line.Translation = translation
		a.pl.Seek(line.At + 1600*time.Millisecond)
		var want float32
		tt := ui.NewTester(func(c *ui.Context) {
			d.view(c)
			want, _ = c.MeasureText(0, ui.Span{Text: strings.TrimSpace(sample.start), Size: 36 * a.settings.deskScale(), Weight: 800})
		}, deskW, deskH)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		first, okF := tt.Find(sample.start)
		last, okL := tt.Find(sample.end)
		under, okU := tt.Find(translation)
		if !okF || !okL || !okU || first.W < want*.95 || first.X < 30 || last.X+last.W > deskW-30 || under.Y+under.H > deskH-8 {
			t.Fatalf("cropped or shrunken lyric %q: first=%+v/%t (preferred width %.1f), last=%+v/%t, translation=%+v/%t", sample.text, first, okF, want, last, okL, under, okU)
		}
		if (last.Y > first.Y+8) != sample.wrap {
			t.Fatalf("wrapping mismatch %q: first=%+v last=%+v", sample.text, first, last)
		}
		if sample.wrap && os.Getenv("NM_FRAMES") != "" {
			f, err := os.Create(filepath.Join(os.Getenv("NM_FRAMES"), "desk-readable-dense.png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, tt.Image()); err != nil {
				f.Close()
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// The target monitor's usable top can be negative, and the same guide
// releases without affecting the existing center or horizontal magnets.
func TestDeskSnapTopNegativeMonitor(t *testing.T) {
	var drag deskSnapDrag
	work := deskSnapRect{-1920, -1200, 0, -160}
	width, height := int32(860), int32(332)
	r := func(x, y int32) deskSnapRect { return deskSnapRect{x, y, x + width, y + height} }
	if got := drag.place(r(-1910, -1190), work, 5, 144); got != r(-1920, -1200) || drag.guide != deskGuideLeft|deskGuideTop {
		t.Fatalf("top left snap missed: %+v %v", got, drag.guide)
	}
	if got := drag.place(r(-1910, -1168), work, 5, 144); got.top != work.top || drag.guide&deskGuideTop == 0 {
		t.Fatal("top magnet jittered out")
	}
	if got := drag.place(r(-1910, -1158), work, 5, 144); got.top != -1158 || drag.guide&deskGuideTop != 0 {
		t.Fatal("downward drag did not release top")
	}
	if got := drag.place(r(-1500, -1260), work, 5, 144); got.top != work.top {
		t.Fatal("native title area may leave the usable monitor top")
	}
}

// Near the screen edge it is the lyric that moves up, not just the panel.
// The hover toolbar stays below the text and cannot shift it when shown.
func TestDeskTopDockRaisesLyricsWithoutHoverShift(t *testing.T) {
	a, d, _ := deskApp(t)
	a.settings.DeskTrackTitle = false
	a.settings.DeskSize = "large"
	lines, _ := a.pl.Lyrics()
	line := &lines[1]
	line.Text = "HOLD THE LIGHT ABOVE US UNTIL THE MORNING BREAKS INTO A THOUSAND STARS"
	line.Words = lyrics.SpreadWords(line.Text, line.At, line.End)
	line.Translation = "سوف تضيء النجوم سماء الليل عندما نعود إلى الديار"
	a.pl.Seek(line.At + 1600*time.Millisecond)
	tt := ui.NewTester(d.view, deskW, deskH)
	tt.Frame()
	tt.Advance(time.Second)
	normal, ok := tt.Find("HOLD ")
	if !ok {
		t.Fatal("initial lyric not rendered")
	}
	d.setTopDock(true)
	d.hover = false
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	up, ok := tt.Find("HOLD ")
	trans, okT := tt.Find(line.Translation)
	if !ok || !okT || up.Y >= 30 || up.Y >= normal.Y-30 || trans.Y+trans.H >= deskToolbarY(deskH) {
		t.Fatalf("bad docked layout, initial %+v, top %+v, translation %+v", normal, up, trans)
	}
	d.hover = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	withTools, ok := tt.Find("HOLD ")
	gear, okG := tt.Find("Desktop lyrics settings")
	if !ok || !okG || abs32(up.Y-withTools.Y) > 1 || gear.Y <= trans.Y+trans.H || gear.Y+gear.H > deskH {
		t.Fatalf("hover moved lyrics or left unsafe controls: no hover %+v, hover %+v, gear %+v", up, withTools, gear)
	}
	if path := os.Getenv("NM_FRAMES"); path != "" {
		f, err := os.Create(filepath.Join(path, "desk-readable-top-dock.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
