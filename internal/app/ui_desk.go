package app

import (
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// desk is the desktop lyrics: the line sung, large, floating over every
// app near the foot of the screen, its words taking the cover's color as
// they are sung, and under it its translation or the line coming next.
// Between lines, the song's name. The pointer over it shows the player's
// controls on a pane that moves it; locked, it lets clicks through to what
// is under it, but for the key that unlocks it.
type desk struct {
	a   *app
	win *mygo.Window

	preview             bool // explicitly shown for editing while paused
	dragGuide           deskGuide
	topDock, nativeMove bool
	options             bool // show quick settings in the overlay toolbar

	shown   bool   // the window shows, or would were there one, as in tests
	hover   bool   // the pointer is over the window
	passing bool   // clicks pass through to what is under it
	unwatch func() // stops the pointer's moves polling, nil while they don't
	watched bool   // they poll
	polling bool   // a poll is due
}

const (
	deskW, deskH = 860, 332
	// The controls along the top, and the key that unlocks, in the middle.
	deskTop, deskTool = 8, 32
)

// deskHere says the desktop lyrics can be had here: Linux's windows cannot
// let clicks through, so locked they would be in the way.
var deskHere = runtime.GOOS != "linux"

func newDesk(a *app) *desk {
	d := &desk{a: a}
	wa := mygo.Screen.PrimaryDisplay().WorkArea
	d.win = mygo.NewWindow(mygo.WindowOptions{
		Title:         l10n.T("Desktop lyrics"),
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		DisableShadow: true,
		DisableResize: true,
		// Where the listener left it, at the next launch too.
		StateKey: "desk-lyrics",
		X:        wa.X + (wa.Width-deskW)/2,
		Y:        wa.Y + wa.Height - deskH - 24,
		Width:    deskW,
		Height:   deskH,
		Content:  ui.View(d.view),
	})
	bounds := d.win.Bounds()
	if sized := deskReadableBounds(bounds, mygo.Screen.DisplayMatching(bounds).WorkArea); sized != bounds {
		d.win.SetBounds(sized)
	}
	undecorate(d.win.NativeHandle())
	installDeskDragSnap(d)
	d.syncTopDock()
	d.win.OnMove(func() {
		if !d.nativeMove {
			d.syncTopDock()
		}
	})
	// Escape and the like close a panel: this one hides with its setting.
	d.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
		}
	})
	d.setEnabled(a.deskShown())
	return d
}

// Saved window bounds from older versions may still have the short overlay
// height. Preserve its center as we expand, without moving onto another screen.
func deskReadableBounds(bounds, work mygo.Rectangle) mygo.Rectangle {
	height := deskH
	if work.Height > 0 {
		height = min(height, work.Height)
	}
	if bounds.Height == height {
		return bounds
	}
	bounds.Y += (bounds.Height - height) / 2
	bounds.Height = height
	if work.Height > 0 {
		bounds.Y = max(work.Y, min(work.Y+work.Height-height, bounds.Y))
	}
	return bounds
}

// The toolbar floats at the foot of the overlay. Keep the pointer hit box
// for the locked state exactly in step with the visible unlock button.
func deskToolbarY(height float32) float32 {
	return max(0, height-deskTop-deskTool)
}

func (d *desk) syncTopDock() {
	if d.win == nil {
		return
	}
	bounds := d.win.Bounds()
	work := mygo.Screen.DisplayMatching(bounds).WorkArea
	if work.Height <= 0 {
		return
	}
	d.setTopDock(deskNearTop(int32(bounds.Y-work.Y), 96, d.topDock))
}

func (d *desk) setTopDock(top bool) {
	if d.topDock == top {
		return
	}
	d.topDock = top
	if d.win != nil {
		d.win.Invalidate()
	}
}

// setDesk shows the desktop lyrics or hides them, the next launch too.
func (a *app) setDesk(on bool) {
	a.settings.DeskLyrics = on
	if d := a.desk; d != nil {
		d.preview = on && !a.pl.Playing()
		if d.preview && !a.settings.DeskLocked {
			d.options = true
		}
		if !on {
			d.options = false
		}
	}
	a.settings.save()
	a.syncDesk()
}

// The toggle recovers an enabled overlay that was automatically hidden.
func (a *app) toggleDesk() {
	a.setDesk(!a.deskShown())
}

// deskShown says the desk lyrics show: on, and, hiding them when paused,
// playing.
func (a *app) deskShown() bool {
	return a.settings.DeskLyrics && (!a.settings.DeskHidePaused || a.pl.Playing() || (a.desk != nil && a.desk.preview))
}

// syncDesk shows or hides the desk window as deskShown asks.
func (a *app) syncDesk() {
	if a.desk != nil {
		if a.pl.Playing() {
			a.desk.preview = false
		}
		a.desk.setEnabled(a.deskShown())
	}
	a.syncTranslationDemand()
}

// setDeskLocked locks the desktop lyrics, letting clicks through, or
// unlocks them.
func (a *app) setDeskLocked(locked bool) {
	a.settings.DeskLocked = locked
	a.settings.save()
	if a.desk != nil && a.desk.win != nil {
		a.desk.poll()
	}
}

// setEnabled shows the window or hides it, doing nothing for the state it
// is in already.
func (d *desk) setEnabled(on bool) {
	if d.win == nil {
		d.shown = on // as in tests
		return
	}
	if on == d.shown {
		return
	}
	d.shown = on
	d.hover = false
	if !on {
		d.dragGuide = 0
	}
	if on {
		d.syncTopDock()
		d.win.ShowInactive()
		d.watch(true)
		d.poll()
		return
	}
	d.options = false
	d.win.Hide()
	d.watch(false)
}

// watch follows the pointer's moves while the lyrics show, where the
// system tells of them (macOS): elsewhere the window polls.
func (d *desk) watch(on bool) {
	switch {
	case on && d.unwatch == nil:
		d.unwatch, d.watched = watchPointer(d.poll)
	case !on && d.unwatch != nil:
		d.unwatch()
		d.unwatch, d.watched = nil, false
	}
}

// poll finds whether the pointer is over the window, which, letting clicks
// through, cannot see it: over it, the window shows its controls, or
// locked, takes clicks on the key only.
func (d *desk) poll() {
	if d.win == nil || !d.a.deskShown() {
		return
	}
	pt := mygo.Screen.CursorScreenPoint()
	b := d.win.Bounds()
	x, y := float32(pt.X-b.X), float32(pt.Y-b.Y)
	inside := x >= 0 && y >= 0 && x < float32(b.Width) && y < float32(b.Height)
	if inside != d.hover {
		d.hover = inside
		d.win.Invalidate()
	}
	const half = (deskTool + 16) / 2 // the key's button and a little more
	onKey := inside && abs32(x-float32(b.Width)/2) <= half && abs32(y-deskToolbarY(float32(b.Height))-deskTool/2) <= half
	if pass := d.a.settings.DeskLocked && !onKey; pass != d.passing {
		d.passing = pass
		d.win.SetIgnoreMouseEvents(pass)
	}
	// Over it, poll for the pointer leaving; without the system telling of
	// its moves, poll all along.
	if (inside || !d.watched) && !d.polling {
		wait := 150 * time.Millisecond
		if inside {
			wait = 50 * time.Millisecond
		}
		d.polling = true
		time.AfterFunc(wait, func() {
			mygo.RunOnMain(func() {
				d.polling = false
				d.poll()
			})
		})
	}
}

func abs32(v float32) float32 { return max(v, -v) }

func (d *desk) view(c *ui.Context) {
	a := d.a
	theme := *c.Theme()
	theme.Font = appFont()
	theme.IconPack = effectiveIconPack(&a.settings)
	c.SetTheme(&theme)
	c.Root().Background(ui.Transparent)
	panel := ui.Hex("#121214")
	if chosen := selectedAppTheme(a.settings.AppTheme); chosen != nil {
		panel = ui.Hex(chosen.sidebar).Mix(ui.Hex("#09090b"), 0.65)
	}
	locked := a.settings.DeskLocked
	quick := ui.Animation{Duration: 180 * time.Millisecond}
	stage := ui.Box(c).Fill()
	pane := stage.AnimateTo("pane", b2f((d.hover || d.options) && !locked), quick)
	key := stage.AnimateTo("key", b2f(d.hover && locked), quick)
	if !locked {
		stage.DragWindow()
	}
	stage.Children(func() {
		if pane > 0.01 {
			ui.Box(c.Key("pane")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(18).
				Background(panel.Alpha(0.55 * pane)).PassThrough()
		}
		if d.dragGuide != 0 {
			w, h := c.Size()
			mark := a.pal.accent.Mix(white, .25).Alpha(.75)
			if d.dragGuide&deskGuideX != 0 {
				ui.Box(c.Key("desk-guide-x")).Absolute().Top(0).Bottom(0).Left(w/2 - 0.5).Width(1).Background(mark).PassThrough()
			}
			if d.dragGuide&deskGuideLeft != 0 {
				ui.Box(c.Key("desk-guide-left")).Absolute().Top(0).Bottom(0).Left(1).Width(1).Background(mark).PassThrough()
			}
			if d.dragGuide&deskGuideRight != 0 {
				ui.Box(c.Key("desk-guide-right")).Absolute().Top(0).Bottom(0).Right(1).Width(1).Background(mark).PassThrough()
			}
			if d.dragGuide&deskGuideTop != 0 {
				ui.Box(c.Key("desk-guide-top")).Absolute().Left(0).Right(0).Top(1).Height(1).Background(mark).PassThrough()
			}
			if d.dragGuide&deskGuideY != 0 {
				ui.Box(c.Key("desk-guide-y")).Absolute().Left(0).Right(0).Top(h/2 - 0.5).Height(1).Background(mark).PassThrough()
			}
		}
		d.lyrics(c)
		_, h := c.Size()
		ui.Row(c.Key("tools")).Absolute().Top(deskToolbarY(h)).Left(0).Right(0).Height(deskTool).Justify(ui.Center).AlignItems(ui.Center).Gap(4).Children(func() {
			if pane > 0.01 {
				if d.options && !locked {
					d.optionsBar(c, pane)
				} else {
					d.tools(c, pane)
				}
			}
			if key > 0.01 && pane <= 0.01 {
				// On a dark disc, to be found on a light desktop too. The
				// lock shows how they are: closed, locked.
				if iconButton(c.Key("unlock"), iconLock, 16, white, l10n.T("Unlock desktop lyrics")).Background(ui.RGBA(18, 18, 20, 0.6)).Opacity(key).Clicked() {
					a.setDeskLocked(false)
				}
			}
		})

	})
	a.syncWindows()
}

// tools are the controls the pointer brings up: the player's, the lock,
// and a way to close the lyrics.
func (d *desk) tools(c *ui.Context, shown float32) {
	a := d.a
	pl := a.pl
	ui.Row(c).Direction(ui.LeftToRight).Gap(2).AlignItems(ui.Center).Opacity(shown).Children(func() {
		if iconButton(c.Key("prev"), iconPrev, 16, white, l10n.T("Previous")).Clicked() {
			pl.Prev()
		}
		if playButton(c.Key("play"), pl.Playing(), 16, white).Clicked() {
			pl.TogglePlay()
		}
		if iconButton(c.Key("next"), iconNext, 16, white, l10n.T("Next")).Clicked() {
			pl.Next()
		}
		ui.Box(c).Size(1, 16).Margin(0, 8).Background(white.Alpha(0.25))
		label := l10n.T("Show song and artist")
		title := toggleIconButton(c.Key("desk-track-title"), iconNote, 16, white, label, a.settings.DeskTrackTitle).Tooltip(label)
		if title.Clicked() {
			a.settings.DeskTrackTitle = !a.settings.DeskTrackTitle
			a.settings.save()
			a.redraw()
		}
		if iconButton(c.Key("desk-options"), iconSettings, 16, white, l10n.T("Desktop lyrics settings")).Clicked() {
			d.options = true
		}
		if iconButton(c.Key("lock"), iconUnlock, 16, white, l10n.T("Lock desktop lyrics")).Clicked() {
			a.setDeskLocked(true)
		}
		if iconButton(c.Key("close"), iconX, 16, white, l10n.T("Close desktop lyrics")).Clicked() {
			a.setDesk(false)
		}
	})
}

// lyrics shows the line sung and what goes with it, as the style chosen
// lays them out and moves them (deskStyles), or dimmed, the line coming
// through a break or the last after it; without timed lyrics the song's
// name and artists, or nothing playing, the app's name.
func (d *desk) lyrics(c *ui.Context) {
	a := d.a
	pl := a.pl
	tr := pl.Current()
	lines, _ := pl.Lyrics()
	pos := pl.SongPosition()
	playing := pl.Playing()
	cur, resting := -1, false
	fade := deskFade{pos: pos}
	if tr != nil && timed(lines) {
		cur, resting = deskLine(lines, pos)
		if playing {
			if wait := lyricChange(lines, lyrics.Index(lines, pos), pos); wait > 0 {
				c.After(time.Duration(float64(wait)/pl.Rate()) + 20*time.Millisecond)
				if cur >= 0 && !resting {
					fade.change = deskGoes(lines, cur, pos, wait)
				}
			}
		}
		// A line comes in as it follows another; one shown dimmed through the
		// break before it only brightens.
		if cur >= 0 && !resting {
			fade.at = lines[cur].At
			fade.enters = sungLine(lines, lines[cur].At-time.Millisecond) >= 0
		}
	}
	style := a.settings.deskStyle()
	main, under, layout := deskTitle(appName), "", deskStacked
	switch {
	case cur >= 0:
		l := &lines[cur]
		main = deskRow{line: cur, text: l.Text, words: deskWords(l), color: func(int) ui.Color { return white }, size: 36}
		if len(l.Words) > 0 {
			main.color = d.wordColors(c, l, pos, playing)
		}
		under, layout = deskUnder(lines, cur, a.settings.DeskUnder), style.layout
	case tr != nil:
		main, under = deskTitle(tr.Name), tr.ArtistNames()
	}
	fade.n = len(main.words)
	fade.primary, fade.joined = main.words, lyricContainsStrongRTL(main.text)
	rows := layout(lines, cur, main, under)
	w, h := c.Size()
	showTitle := tr != nil && cur >= 0 && a.settings.DeskTrackTitle
	title := ""
	if showTitle {
		title = tr.Name + " · " + tr.ArtistNames()
	}
	const top, bottom, gap = 14, 23, 5
	scale := a.settings.deskScale()
	deskPaintSizes(c, rows, title, scale, w-64, h-top-bottom, gap)

	col := ui.Column(c.Key("lyrics")).Absolute().Top(top).Left(32).Right(32).Bottom(bottom).AlignItems(ui.Center).Gap(gap)
	if d.topDock {
		col.Justify(ui.Start)
	} else {
		col.Justify(ui.Center)
	}
	lit := col.AnimateTo("lit", 1-0.45*b2f(resting), ui.Animation{Duration: 300 * time.Millisecond})
	col.Opacity(lit).PassThrough().Children(func() {
		if showTitle {
			deskShadow(ui.Text(c, title).FontSize(15 * scale).FontWeight(650).
				TextColor(white.Alpha(0.82)).SingleLine().MaxWidth(w - 64))
		}
		for r, row := range rows {
			// As wide as the window, the words going stay where they were,
			// the line coming over them where its row puts it.
			ui.Row(c.Key(r)).FillWidth().Justify(row.justify).PassThrough().Children(func() {
				d.row(c, row, fade, style.motion, w-64)
			})
		}
	})
	if playing {
		style.motion.frames(fade, c)
	}
}

const deskWrapGap = 2

// Wrap at the selected point size first. Only truly oversized primary text
// is fitted to the available height; the metadata and secondary keep their size.
func deskPaintSizes(c *ui.Context, rows []deskRow, title string, desired, width, budget, gap float32) {
	var fixed float32
	count := len(rows)
	if title != "" {
		_, fixed = c.MeasureText(0, ui.Span{Text: title, Size: 15 * desired, Weight: 650})
		count++
	}
	for i := range rows {
		row := &rows[i]
		row.size *= desired
		if row.words == nil && row.text != "" {
			_, h := c.MeasureText(width, ui.Span{Text: row.text, Size: row.size, Weight: 600})
			// Very long translated lines get a second readable line.
			_, one := c.MeasureText(0, ui.Span{Text: row.text, Size: row.size, Weight: 600})
			if h > one*2.1 {
				for range 6 {
					if h <= one*2.1 {
						break
					}
					row.size *= .9
					_, h = c.MeasureText(width, ui.Span{Text: row.text, Size: row.size, Weight: 600})
					_, one = c.MeasureText(0, ui.Span{Text: row.text, Size: row.size, Weight: 600})
				}
			}
			fixed += h + 2
		}
	}
	available := max(1, budget-fixed-gap*float32(max(0, count-1)))
	for attempt := 0; attempt < 12; attempt++ {
		var height float32
		for i := range rows {
			row := &rows[i]
			if row.words == nil && row.text != "" {
				continue
			}
			h := deskPrimaryLayout(c, row, width)
			height += h
		}
		if height <= available || attempt == 11 {
			break
		}
		for i := range rows {
			if rows[i].words != nil || rows[i].text == "" {
				rows[i].size *= .9
			}
		}
	}
}

func deskPrimaryLayout(c *ui.Context, row *deskRow, width float32) float32 {
	row.breaks = row.breaks[:0]
	row.joined = lyricContainsStrongRTL(row.text)
	aa, _ := c.MeasureText(0, ui.Span{Text: "aa", Size: row.size, Weight: 800})
	asa, _ := c.MeasureText(0, ui.Span{Text: "a a", Size: row.size, Weight: 800})
	row.space = max(0, asa-aa)
	var total, lineWidth, lineHeight float32
	if !row.joined && len(row.words) > 0 {
		for i, word := range row.words {
			text := strings.TrimRight(word.Text, " ")
			w, h := c.MeasureText(0, ui.Span{Text: text, Size: row.size, Weight: 800})
			if w > width-4 {
				// One unspaced token (e.g. CJK) can wrap as a shaped paragraph.
				row.joined = true
				break
			}
			advance := w + row.space*float32(len(word.Text)-len(text)) + 0.55
			if i > 0 && lineWidth+advance > width-4 {
				row.breaks = append(row.breaks, i)
				total += lineHeight + deskWrapGap + 2
				lineWidth, lineHeight = 0, 0
			}
			lineWidth += advance
			lineHeight = max(lineHeight, h)
		}
		if !row.joined {
			row.breaks = append(row.breaks, len(row.words))
			return total + lineHeight + 2
		}
	}
	text := row.text
	if text == "" {
		text = "M"
	}
	_, h := c.MeasureText(width, ui.Span{Text: text, Size: row.size, Weight: 800})
	return h + 2
}

// Animate original word indices across wrapped visual rows. Bidi (or one
// unbroken token) stays a single shaped paragraph, including word colors.
func (d *desk) row(c *ui.Context, row deskRow, fade deskFade, motion deskMotion, width float32) {
	switch {
	case row.joined && row.words != nil:
		e := deskShadow(ui.RichText(c.Key(deskBit{row.line, row.text, -2})).Direction(lyricDirection(row.text)).
			Width(width).TextAlign(deskParagraphAlignment(row.justify, c.Direction(), lyricDirection(row.text))).FontSize(row.size).FontWeight(800).PassThrough())
		e.Children(func() {
			for i, word := range row.words {
				ui.Text(c.Key(i), word.Text).TextColor(row.color(i))
			}
		})
		motion.style(fade, e, fade.n/2, 0)
	case row.words != nil:
		ui.Column(c).FillWidth().Gap(deskWrapGap).PassThrough().Children(func() {
			lo := 0
			for r, hi := range row.breaks {
				ui.Row(c.Key(r)).FillWidth().Direction(ui.LeftToRight).Justify(deskParagraphAlignment(row.justify, c.Direction(), ui.LeftToRight)).Gap(0).PassThrough().Children(func() {
					for i := lo; i < hi; i++ {
						wd := row.words[i]
						word := deskShadow(ui.Text(c.Key(deskBit{row.line, row.text, i}), wd.Text).FontSize(row.size).FontWeight(800).
							TextColor(row.color(i)).SingleLine().Shrink(0).Ellipsis("\u200B").PassThrough())
						if trailing := len(wd.Text) - len(strings.TrimRight(wd.Text, " ")); trailing > 0 {
							word.Margin(0, row.space*float32(trailing), 0, 0)
						}
						motion.style(fade, word, i, wd.End)
					}
				})
				lo = hi
			}
		})
	case row.text != "":
		e := deskShadow(ui.Text(c.Key(deskBit{row.line, row.text, -1}), row.text).Direction(lyricDirection(row.text)).
			Width(width).TextAlign(ui.Center).FontSize(row.size).FontWeight(600).TextColor(white.Alpha(.78)).PassThrough())
		if motion.under != nil {
			motion.under(fade, e)
		} else {
			motion.style(fade, e, fade.n/2, 0)
		}
	default:
		_, h := c.MeasureText(0, ui.Span{Text: "M", Size: row.size, Weight: 800})
		ui.Box(c).Height(h)
	}
}

// deskStyle is a way the desktop lyrics can show the line sung: the rows
// its layout puts it and what goes with it in, and how a line comes and
// goes. under says the second row is what the listener chose (DeskUnder).
type deskStyle struct {
	id, label, note string
	layout          func(lines []lyrics.Line, cur int, main deskRow, under string) []deskRow
	motion          deskMotion
	under           bool
}

// deskStyles are the styles the listener can choose, the first theirs
// until they do: a line sung rising word by word out of a blur and
// dissolving as smoke; fading in and out in place, whole; or two rows
// taking turns, the line sung in one and the next waiting in the other,
// as desktop lyrics have long done, nothing moving but the colors.
var deskStyles = []deskStyle{
	{"", "Dissolve", "Words rise in one by one and drift away once sung", deskStacked, deskMotion{style: deskFade.style, frames: deskFade.frames, under: deskFade.styleUnder}, true},
	{"fade", "Fade", "Each line fades in and out in place, without moving", deskStacked, deskCrossfade, true},
	{"alternate", "Two lines", "Two lines take turns: one is sung while the other shows the next", deskAlternating, deskCrossfade, false},
}

// deskStyle is the style of the desktop lyrics the listener chose.
func (s settings) deskStyle() deskStyle {
	for _, st := range deskStyles {
		if st.id == s.DeskStyle {
			return st
		}
	}
	return deskStyles[0]
}

// deskMotion is how the words of a line come in and go: style sets the
// i-th word, sung by sung, where it is in coming and going, and frames
// asks for the frames that takes.
type deskMotion struct {
	style  func(f deskFade, e ui.Element, i int, sung time.Duration)
	under  func(f deskFade, e ui.Element)
	frames func(f deskFade, c *ui.Context)
}

// deskCrossfade fades a line in and out where it shows, the words all at
// once, and moves nothing; the transitions ask for their own frames.
var deskCrossfade = deskMotion{
	style: func(_ deskFade, e ui.Element, _ int, _ time.Duration) {
		e.Transition(ui.ElementTransition{
			Position:     true, // not the words' colors, which change as they are sung
			Duration:     350 * time.Millisecond,
			Ease:         deskOut,
			Enter:        &ui.Motion{},
			Exit:         &ui.Motion{},
			ExitDuration: 350 * time.Millisecond,
		})
	},
	frames: func(deskFade, *ui.Context) {},
}

// deskRow is a row of the desktop lyrics: the words of line, or with no
// words, text under a line, or with no text either, room for a line.
type deskRow struct {
	line    int // keys its words (deskBit)
	text    string
	words   []lyrics.Word
	color   func(int) ui.Color // the i-th word's
	size    float32
	justify ui.Align
	breaks  []int
	space   float32
	joined  bool
}

// deskTitle is a row of a name, in white, as the lyrics show between songs.
func deskTitle(text string) deskRow {
	return deskRow{line: -1, text: text, words: lyrics.SpreadWords(text, 0, 0), color: func(int) ui.Color { return white }, size: 26}
}

// deskWords are line l's words, timed, or without times, its text spread.
func deskWords(l *lyrics.Line) []lyrics.Word {
	if len(l.Words) > 0 {
		return l.Words
	}
	return lyrics.SpreadWords(l.Text, 0, 0)
}

// deskStacked lays out the main line large, centered, over what shows
// under it, smaller.
func deskStacked(_ []lyrics.Line, _ int, main deskRow, under string) []deskRow {
	main.justify = ui.Center
	rows := []deskRow{main}
	if under != "" {
		rows = append(rows, deskRow{line: main.line, text: under, size: 18, justify: ui.Center})
	}
	return rows
}

// deskAlternating lays out line cur and the next in two rows of a size,
// the first at the left and the second at the right, the lines taking them
// in turn: a line shows waiting, dimmed, in the row it is then sung in, and
// the row of the line before takes the line after it.
func deskAlternating(lines []lyrics.Line, cur int, main deskRow, _ string) []deskRow {
	main.size = 30
	next := deskRow{line: -1, size: 30}
	for j := cur + 1; j < len(lines); j++ {
		if lines[j].Text != "" {
			next = deskRow{line: j, text: lines[j].Text, words: deskWords(&lines[j]), color: func(int) ui.Color { return white.Alpha(0.6) }, size: 30}
			break
		}
	}
	rows := []deskRow{main, next}
	nth := 0 // the lines with words before cur
	for j := range cur {
		if lines[j].Text != "" {
			nth++
		}
	}
	if nth%2 == 1 {
		rows[0], rows[1] = next, main
	}
	rows[0].justify, rows[1].justify = ui.Start, ui.End
	return rows
}

// deskGoes returns when line cur, sung at pos, dissolves, the lyrics
// changing in wait: as another line takes its place. 0 when it stays, as
// the last line does to the end, dimmed: it dissolved, and came back.
func deskGoes(lines []lyrics.Line, cur int, pos, wait time.Duration) time.Duration {
	if next, _ := deskLine(lines, pos+wait+20*time.Millisecond); next == cur {
		return 0
	}
	return pos + wait
}

// deskFade is where the words of the line shown are in coming in and going,
// at pos: a line sung from at, going at change (0 for one that stays), of
// n words.
type deskFade struct {
	pos, at, change time.Duration
	enters          bool
	n               int
	primary         []lyrics.Word
	joined          bool
}

// The words come in one after another over at most deskInSpan, each over
// deskInTime; as the line's time runs out they go one after another over
// deskOutSpan, each over deskOutTime, starting deskOutFrom before the next
// line: the last half gone as it comes in over it, with no empty moment.
const (
	deskInSpan, deskInTime   = 700 * time.Millisecond, 800 * time.Millisecond
	deskOutSpan, deskOutTime = 600 * time.Millisecond, 800 * time.Millisecond
	deskOutFrom              = deskOutSpan + deskOutTime - 400*time.Millisecond
)

// word returns how far the i-th word, sung by sung, has come in and gone,
// each 0 to 1.
func (f deskFade) word(i int, sung time.Duration) (in, out float32) {
	in = 1
	if f.enters {
		step := min(70*time.Millisecond, deskInSpan/time.Duration(max(f.n, 1)))
		in = clamp01(float32((f.pos - f.at - time.Duration(i)*step).Seconds() / deskInTime.Seconds()))
	}
	if f.change > 0 {
		step := deskOutSpan / time.Duration(max(f.n-1, 1))
		// Never before it is sung: the rest go with the line, as it goes.
		from := max(f.change-deskOutFrom+time.Duration(i)*step, sung)
		out = clamp01(float32((f.pos - from).Seconds() / deskOutTime.Seconds()))
	}
	return in, out
}

func (f deskFade) easedWord(i int, sung time.Duration) (in, out float32) {
	in, out = f.word(i, sung)
	return deskIn(in), deskOut(out)
}

// style sets the i-th word, e, sung by sung, where it is in coming and
// going: up into focus out of a blur, and up and apart into one, as smoke.
// What is left of it as the line changes goes with its Exit.
func (f deskFade) style(e ui.Element, i int, sung time.Duration) {
	spread := (float32(i)+0.5)/float32(max(f.n, 1)) - 0.5 // -0.5 at the left, 0.5 at the right
	in, out := f.easedWord(i, sung)
	if in < 1 || out > 0 {
		s := 0.9 + 0.1*in + 0.14*out
		e.Opacity(in*(1-out)).Blur(12*(1-in)+14*out).Translate(spread*30*out, 18*(1-in)-22*out).Scale(s, s)
	}
	var enter *ui.Motion
	if !f.enters { // a title, or a line dimmed before it is sung, fades in
		enter = &ui.Motion{Blur: 8}
	}
	e.Transition(ui.ElementTransition{
		Position:     true, // not the words' colors, which change as they are sung
		Duration:     450 * time.Millisecond,
		Ease:         deskOut,
		Enter:        enter,
		Exit:         &ui.Motion{X: spread * 30, Y: -22, Scale: 1.14, Blur: 14},
		ExitDuration: 450 * time.Millisecond,
	})
}

// frames asks for frames at the display's rate as the line comes in or
// goes, and none in between.
func (f deskFade) frames(c *ui.Context) {
	if f.enters && f.pos < f.at+deskInSpan+deskInTime {
		c.AnimationFrame()
	}
	if f.change > 0 {
		if from := f.change - deskOutFrom; f.pos >= from {
			c.AnimationFrame()
		} else {
			c.After(from - f.pos)
		}
	}
}

// deskBit is what a word of the desktop lyrics is, or with i -1 the line
// under them: one that changes comes in, and the one before goes.
type deskBit struct {
	line int
	text string
	i    int
}

// deskIn comes quickly and settles slowly; deskOut starts gently, as a
// word beginning to blow away, and drifts off. Curves, not springs: a
// spring's tail kept asking for frames past a second, over every app.
var deskIn, deskOut = ui.CubicBezier(0.22, 1, 0.36, 1), ui.CubicBezier(0.45, 0, 0.35, 1)

// deskLine returns the line of timed lines to show at pos: the line sung,
// or resting, the line coming, through a break or before the first, or
// after the last, that line. -1 when no line has words.
func deskLine(lines []lyrics.Line, pos time.Duration) (cur int, resting bool) {
	if cur := sungLine(lines, pos); cur >= 0 {
		return cur, false
	}
	i := lyrics.Index(lines, pos)
	for j := i + 1; j < len(lines); j++ {
		if lines[j].Text != "" {
			return j, true
		}
	}
	for j := min(i, len(lines)-1); j >= 0; j-- {
		if lines[j].Text != "" {
			return j, true
		}
	}
	return -1, false
}

// wordColors returns the colors of line l's words, sung by pos in the
// color chosen.
func (d *desk) wordColors(c *ui.Context, l *lyrics.Line, pos time.Duration, playing bool) func(int) ui.Color {
	tint := d.tint()
	// White words sung stand out from those to come only as these dim.
	ahead := white
	if tint == white {
		ahead = white.Alpha(0.5)
	}
	// Build the actual word colors only while playback changes them; a
	// silent gap waits in wall time for the next word. Keep the existing
	// reduced-motion cadence rather than forcing rapid semantic builds.
	pl := d.a.pl
	if playing {
		if c.Preferences().ReduceMotion {
			if wait, ok := wordsWait(l, pos, pl.Rate()); ok {
				c.After(wait)
			}
		} else if pl.Ready() && !pl.Loading() {
			moving, next := lyricWordMotion(l.Words, pos, 0, false)
			if moving {
				c.PacedAnimationFrame(activePaintFPS)
			} else if next > 0 {
				c.After(max(time.Millisecond, time.Duration(float64(next)/pl.Rate())))
			}
		}
	}
	return func(i int) ui.Color {
		wd := l.Words[i]
		return ahead.Mix(tint, clamp01(float32((pos-wd.Start).Seconds()/max(0.05, (wd.End-wd.Start).Seconds()))))
	}
}

// tint is the color of words sung: the one chosen, or the cover's, light
// enough to read on any desktop, or the app's own.
func (d *desk) tint() ui.Color {
	a := d.a
	for _, k := range deskColors {
		if k.id == a.settings.DeskColor {
			return k.color
		}
	}
	if tr := a.pl.Current(); tr != nil {
		if art := a.art.get(spotify.Sized(tr.Album.PicURL, 96), false); art != nil && !art.failed {
			return art.tint.Mix(white, 0.3)
		}
	}
	return a.pal.accent
}

// deskSettings are the desktop lyrics' part of the settings: showing them,
// their style, size, the color of words sung and what shows under the
// line, the lyrics changing as they are chosen.
func (a *app) deskSettings(c *ui.Context, group func(string, func()), row func(string, string, func())) {
	p := a.pal
	s := &a.settings
	group(l10n.T("Desktop lyrics"), func() {
		row(l10n.T("Hide when paused"), l10n.T("The lyrics fold away while paused, and float back as the music plays"), func() {
			if ui.Switch(c.Key("desk-hide-paused"), &s.DeskHidePaused).Label(l10n.T("Hide when paused")).Changed() {
				s.save()
				a.syncDesk()
			}
		})
		style := s.deskStyle()
		row(l10n.T("Style"), l10n.T(style.note), func() {
			i := slices.IndexFunc(deskStyles, func(st deskStyle) bool { return st.id == style.id })
			labels := make([]string, len(deskStyles))
			for j, st := range deskStyles {
				labels[j] = l10n.T(st.label)
			}
			if segmented(c.Key("desk-style"), &i, labels...) {
				s.DeskStyle = deskStyles[i].id
				s.save()
				a.redraw()
			}
		})
		row(l10n.T("Text size"), "", func() {
			sizes := []string{"small", "", "large"}
			i := slices.Index(sizes, s.DeskSize)
			if i < 0 {
				i = 1
			}
			if segmented(c.Key("desk-size"), &i, l10n.T("Small"), l10n.T("Medium"), l10n.T("Large")) {
				s.DeskSize = sizes[i]
				s.save()
				a.redraw()
			}
		})
		row(l10n.T("Color of words sung"), "", func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				swatch := func(id, label string, dot func()) {
					ring := ui.Transparent
					if s.DeskColor == id {
						ring = p.accent
					}
					b := ui.ButtonBase(c.Key("desk-color-"+id)).Size(28, 28).Radius(999).Center().Border(2, ring).Label(label).Tooltip(label)
					b.Children(dot)
					if b.Clicked() {
						s.DeskColor = id
						s.save()
						a.redraw()
					}
				}
				swatch("", l10n.T("Follow the cover"), func() {
					if tr := a.pl.Current(); tr != nil {
						a.cover(c, tr.Album.PicURL, 96, 20, 10)
						return
					}
					ui.Box(c).Size(20, 20).Radius(999).Background(p.hover).Center().Children(func() {
						identityIcon(c, iconNote).Size(11, 11).TextColor(p.muted)
					})
				})
				for _, k := range deskColors {
					swatch(k.id, l10n.T(k.label), func() {
						ui.Box(c).Size(20, 20).Radius(999).Background(k.color).Border(1, p.hairline)
					})
				}
			})
		})
		if !style.under {
			return
		}
		under := ""
		if s.DeskUnder == "" {
			under = l10n.T("For songs without a translation, the second line shows the next line")
		}
		row(l10n.T("Second line"), under, func() {
			i := max(0, slices.Index(deskUnders, s.DeskUnder))
			if segmented(c.Key("desk-under"), &i, l10n.T("Translation"), l10n.T("Next line"), l10n.T("None")) {
				s.DeskUnder = deskUnders[i]
				s.save()
				a.redraw()
			}
		})
	})
}

// deskColors are the colors words sung can take, rather than the cover's.
var deskColors = []struct {
	id, label string
	color     ui.Color
}{
	{"white", "White", white},
	{"red", "Red", ui.RGB(255, 92, 108)},
	{"pink", "Pink", ui.RGB(255, 143, 184)},
	{"gold", "Gold", ui.RGB(255, 205, 96)},
	{"green", "Green", ui.RGB(110, 226, 158)},
	{"blue", "Blue", ui.RGB(116, 184, 255)},
	{"purple", "Purple", ui.RGB(186, 150, 255)},
}

// deskScale is how much larger than the middle size the lyrics are.
func (s settings) deskScale() float32 {
	switch s.DeskSize {
	case "small":
		return 0.8
	case "large":
		return 1.25
	}
	return 1
}

// deskUnders are what can show under the line: its translation, or the
// next line without one; always the next line; nothing.
var deskUnders = []string{"", "next", "none"}

// deskUnder is what shows under line cur, as mode, one of deskUnders, says.
func deskUnder(lines []lyrics.Line, cur int, mode string) string {
	if mode == "none" {
		return ""
	}
	if t := lines[cur].Translation; t != "" && mode == "" {
		return t
	}
	if cur+1 < len(lines) {
		return lines[cur+1].Text
	}
	return ""
}

// deskShadow sets text off from whatever the desktop is behind it.
func deskShadow(e ui.Element) ui.Element {
	return e.TextShadow(0, 1, 3, black.Alpha(0.85))
}

// optionsBar keeps common Desktop Lyrics controls in its own toolbar.
func (d *desk) optionsBar(c *ui.Context, shown float32) {
	a, s := d.a, &d.a.settings
	changed := func() { s.save(); a.syncDesk(); a.redraw() }
	ui.Row(c).Direction(ui.LeftToRight).Gap(8).AlignItems(ui.Center).Opacity(shown).Children(func() {
		if iconButton(c.Key("desk-options-back"), iconSettings, 16, white, l10n.T("Close desktop lyrics settings")).Clicked() {
			d.options = false
		}
		pause := toggleIconButton(c.Key("overlay-desk-hide-paused"), iconPause, 16, white, l10n.T("Hide when paused"), s.DeskHidePaused).
			Tooltip(l10n.T("Hide when paused"))
		if pause.Clicked() {
			s.DeskHidePaused = !s.DeskHidePaused
			changed()
		}
		option := func(key, label, value string, enabled bool, tint ui.Color, menu func(*ui.Menu)) {
			b := ui.ButtonBase(c.Key(key)).MinHeight(26).PaddingX(9).Radius(7).Gap(4).AlignItems(ui.Center).
				Background(white.Alpha(0.10)).Label(label).Disabled(!enabled)
			b.Children(func() {
				ui.Text(c, label+":").FontSize(11).TextColor(white.Alpha(0.72))
				if tint.A > 0 {
					ui.Box(c).Size(13, 13).Radius(6.5).Background(tint).Border(1, white.Alpha(.48)).Shrink(0)
				}
				ui.Text(c, value).FontSize(12).FontWeight(650).TextColor(white)
			})
			if enabled {
				b.Menu(menu)
			}
		}
		style := s.deskStyle()
		option("overlay-desk-style", l10n.T("Style"), l10n.T(style.label), true, ui.Transparent, func(m *ui.Menu) {
			for _, k := range deskStyles {
				if m.Item(l10n.T(k.label)).Radio(style.id == k.id).Chosen() {
					s.DeskStyle = k.id
					changed()
				}
			}
		})
		colors := make([]string, len(deskColors)+1)
		colors[0] = l10n.T("Follow the cover")
		chosen := 0
		for i, k := range deskColors {
			colors[i+1] = l10n.T(k.label)
			if k.id == s.DeskColor {
				chosen = i + 1
			}
		}
		option("overlay-desk-color", l10n.T("Highlight color"), colors[chosen], true, d.tint(), func(m *ui.Menu) {
			if m.Item(colors[0]).Radio(chosen == 0).Chosen() {
				s.DeskColor = ""
				changed()
			}
			for i, k := range deskColors {
				if m.Item(colors[i+1]).Radio(chosen == i+1).Chosen() {
					s.DeskColor = k.id
					changed()
				}
			}
		})
		under := max(0, slices.Index(deskUnders, s.DeskUnder))
		names := []string{l10n.T("Translation"), l10n.T("Next line"), l10n.T("None")}
		value := names[under]
		if !style.under {
			value = l10n.T("Next line")
		}
		option("overlay-desk-under", l10n.T("Second line"), value, style.under, ui.Transparent, func(m *ui.Menu) {
			for i, name := range names {
				if m.Item(name).Radio(under == i).Chosen() {
					s.DeskUnder = deskUnders[i]
					changed()
				}
			}
		})
	})
}

// underPose uses the actual primary pose. A bidi primary uses the same
// shaped line timing; a word-by-word primary is averaged so the complete
// translation starts and finishes with the first and last moving words.
func (f deskFade) underPose() (opacity, y, blur float32) {
	var in, out float32
	if f.joined || len(f.primary) == 0 {
		in, out = f.easedWord(f.n/2, 0)
		opacity = in * (1 - out)
	} else {
		for i, word := range f.primary {
			wi, wo := f.easedWord(i, word.End)
			in += wi
			out += wo
			opacity += wi * (1 - wo)
		}
		n := float32(len(f.primary))
		in, out, opacity = in/n, out/n, opacity/n
	}
	return opacity, 8*(1-in) - 7*out, 7*(1-in) + 6*out
}
func (f deskFade) styleUnder(e ui.Element) {
	opacity, y, blur := f.underPose()
	e.Opacity(opacity).Translate(0, y).Blur(blur)
	var enter *ui.Motion
	if !f.enters {
		enter = &ui.Motion{}
	}
	e.Transition(ui.ElementTransition{
		Position: true, Duration: 450 * time.Millisecond, Ease: deskOut,
		Enter: enter, Exit: &ui.Motion{Y: -7, Blur: 6}, ExitDuration: 450 * time.Millisecond,
	})
}
