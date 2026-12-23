//go:build windows

package app

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

var taskbarLyricBackgrounds = []struct{ id, label string }{
	{"", "Contrast wash"}, {"clear", "Clear"}, {"frost", "Frost"}, {"album", "Album wash"}, {"nothing", "Nothing dots"}, {"velvet", "Velvet Room"},
}
var taskbarLyricPresentations = []struct{ id, label string }{
	{"", "Word highlight"}, {"focus", "Word focus"}, {"signal", "Signal reveal"},
}

func taskbarLyricRepaintWait(playing bool, rate float64, wait time.Duration) time.Duration {
	if !playing || wait <= 0 {
		return 0
	}
	return max(time.Millisecond, time.Duration(float64(wait)/max(.1, rate)))
}

func taskbarWordBoundary(line lyrics.Line, pos time.Duration) time.Duration {
	if !line.Timed {
		return 0
	}
	var wait time.Duration
	for _, word := range line.Words {
		for _, at := range []time.Duration{word.Start, word.End} {
			if at > pos && (wait == 0 || at-pos < wait) {
				wait = at - pos
			}
		}
	}
	return wait
}

type taskbarWordPiece struct {
	text  string
	state int
} // 0 upcoming, 1 sung, 2 current

// Preserve original text, whitespace, punctuation and bidi shaping. Only actual
// provider word timings (Timed) produce per-word highlights; never interpolate.
func taskbarWordPieces(line lyrics.Line, pos time.Duration) ([]taskbarWordPiece, int) {
	fallback := []taskbarWordPiece{{line.Text, 2}}
	if !line.Timed || len(line.Words) == 0 {
		return fallback, -1
	}
	pieces := make([]taskbarWordPiece, 0, len(line.Words)*2+1)
	cursor, active := 0, -1
	for _, word := range line.Words {
		token := strings.TrimSpace(word.Text)
		if token == "" {
			continue
		}
		offset := strings.Index(line.Text[cursor:], token)
		if offset < 0 || word.End <= word.Start {
			return fallback, -1
		}
		start := cursor + offset
		end := start + len(token)
		if start > cursor {
			pieces = append(pieces, taskbarWordPiece{line.Text[cursor:start], 0})
		}
		state := 0
		if pos >= word.End {
			state = 1
		} else if pos >= word.Start {
			state = 2
			active = len(pieces)
		}
		pieces = append(pieces, taskbarWordPiece{line.Text[start:end], state})
		cursor = end
	}
	if cursor == 0 {
		return fallback, -1
	}
	if cursor < len(line.Text) {
		pieces = append(pieces, taskbarWordPiece{line.Text[cursor:], 0})
	}
	return pieces, active
}

func taskbarLyricColors(pieces []taskbarWordPiece, active int, presentation string, alpha float32) []ui.Span {
	spans := make([]ui.Span, 0, len(pieces))
	for _, piece := range pieces {
		color := ui.Hex("#B1B3BE")
		switch piece.state {
		case 1:
			color = ui.Hex("#C3C4CC")
		case 2:
			color = ui.Hex("#FFFFFF")
		}
		if presentation == "focus" && piece.state != 2 {
			color = ui.Hex("#9D9FAA")
		}
		span := ui.Span{Text: piece.text, Color: color.Alpha(alpha)}
		if presentation == "signal" && piece.state == 2 && active >= 0 {
			span.DottedUnderline = true
			span.DecorationColor = ui.Hex("#FFFFFF").Alpha(alpha)
			span.DecorationThickness = 1
			span.UnderlineOffset = 2
		}
		spans = append(spans, span)
	}
	return spans
}

// Keep the active word visible even at minimum strip width. Measure using the
// same rich-text shaper; trim neighbors only if the contiguous phrase cannot
// fit in the available rows, preserving logical order for RTL and CJK.
func taskbarLyricPhrase(c *ui.Context, pieces []taskbarWordPiece, active int, mode string, alpha, width, size float32, rows int, font taskbarLyricTypeface) []ui.Span {
	makeSpans := func(p []taskbarWordPiece) []ui.Span {
		spans := taskbarLyricColors(p, active, mode, alpha)
		for i := range spans {
			spans[i].Font = font.family
			spans[i].Size = size
			spans[i].Weight = 650
			if mode == "focus" && active >= 0 {
				if p[i].state == 2 {
					spans[i].Weight = 800
				} else {
					spans[i].Size = size * .78
					spans[i].Weight = 550
				}
			}
		}
		return spans
	}
	spans := makeSpans(pieces)
	if active < 0 {
		return spans
	}
	left, right := 0, len(pieces)
	if mode == "focus" {
		left = max(0, active-2)
		right = min(len(pieces), active+3)
	}
	// A character bound prevents a long sentence from doing many measurements;
	// actual shaping below takes CJK, Arabic, proportional glyphs into account.
	limit := int(width / size * float32(rows) * 2.8)
	count := 0
	for _, p := range pieces[left:right] {
		count += utf8.RuneCountInString(p.text)
	}
	for count > limit && (left < active || right > active+1) {
		if active-left > right-active-1 {
			count -= utf8.RuneCountInString(pieces[left].text)
			left++
		} else {
			right--
			count -= utf8.RuneCountInString(pieces[right].text)
		}
	}
	for {
		spans = makeSpans(pieces[left:right])
		_, height := c.MeasureText(width, spans...)
		if height <= size*1.35*float32(rows) || (left == active && right == active+1) {
			return spans
		}
		if active-left > right-active-1 {
			left++
		} else {
			right--
		}
	}
}

type taskbarLyricArtwork struct {
	blur *ui.Bitmap
	tint ui.Color
}

func (a *app) taskbarLyricArtwork(background string) taskbarLyricArtwork {
	if background != "album" || a.art == nil || a.pl.Current() == nil {
		return taskbarLyricArtwork{}
	}
	if cover := a.art.getCover(a.pl.Current().Album.PicURL, 120, true); cover != nil && !cover.failed {
		return taskbarLyricArtwork{materialNeutralBackdrop(cover), cover.tint}
	}
	return taskbarLyricArtwork{}
}

func drawTaskbarLyricSurface(p *ui.Painter, r ui.Rect, background string, alpha float32, art taskbarLyricArtwork) {
	if background == "" || background == "clear" {
		return
	}
	radius := min(float32(10), r.H*.25)
	if background == "nothing" {
		radius = 4
	}
	switch background {
	case "frost":
		p.FillGradient(r, ui.LinearGradient{Angle: 145, From: ui.Hex("#354052").Alpha(.83 * alpha), To: ui.Hex("#19232F").Alpha(.93 * alpha)}, radius)
		p.Stroke(r, ui.Hex("#DCE7F8").Alpha(.36*alpha), radius, 1)
	case "album":
		p.Fill(r, ui.Hex("#15151E").Alpha(.94*alpha), radius)
		p.Clip(r, radius, func() {
			if art.blur != nil {
				w, h := art.blur.Size()
				p.ImageRegion(art.blur, ui.Rect{W: float32(w), H: float32(h)}, r, ui.ImageOptions{Tint: ui.Hex("#FFFFFF").Alpha(alpha)})
			} else if art.tint.A != 0 {
				p.Fill(r, art.tint.Alpha(.7*alpha), 0)
			}
			p.Fill(r, ui.Hex("#101016").Alpha(.63*alpha), 0)
		})
	case "nothing":
		p.Fill(r, ui.Hex("#141414").Alpha(.94*alpha), radius)
		p.Clip(r, radius, func() {
			for x := r.W * .69; x < r.W; x += 5 {
				fade := max(0, (x/r.W-.69)/.31)
				for y := float32(4); y < r.H; y += 5 {
					p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: 2, H: 2}, ui.Hex("#D4D4D4").Alpha(.22*fade*alpha), 1)
				}
			}
		})
		p.Stroke(r, ui.Hex("#5F5F5F").Alpha(.7*alpha), radius, 1)
	case "velvet":
		p.FillGradient(r, ui.LinearGradient{Angle: 90, From: ui.Hex("#331D3D").Alpha(.96 * alpha), To: ui.Hex("#191322").Alpha(.96 * alpha)}, radius)
		p.Clip(r, radius, func() {
			for y := float32(2); y < r.H; y += 4 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + y, W: r.W, H: 1}, ui.Hex("#F3CCDD").Alpha(.095*alpha), 0)
			}
		})
		p.Stroke(r, ui.Hex("#BD89A7").Alpha(.45*alpha), radius, 1)
	}
}

func drawTaskbarLyric(c *ui.Context, line lyrics.Line, pos time.Duration, alpha, long, short float32, background, presentation, fontID string, cover taskbarLyricArtwork) {
	rows := 2
	if short < 32 {
		rows = 1
	}
	size := min(16, max(11, short*.34))
	if presentation == "focus" {
		size = min(18, max(11, short*.39))
	}
	font := taskbarLyricsTypeface(c, fontID, line.Text, short)
	size *= font.scale
	pieces, active := taskbarWordPieces(line, pos)
	spans := taskbarLyricPhrase(c, pieces, active, presentation, alpha, max(1, long-26), size, rows, font)
	ui.Box(c).Size(long, short).Center().Clip().Padding(2, 7).Draw(func(p *ui.Painter, r ui.Rect) { drawTaskbarLyricSurface(p, r, background, alpha, cover) }).Children(func() {
		text := ui.RichText(c, spans...).Direction(lyricDirection(line.Text)).TextAlign(ui.Center).MaxWidth(max(1, long-14)).MaxLines(rows).FontSize(size).FontWeight(650).TextShadow(0, 1, 3, ui.Hex("#000000").Alpha(.95*alpha))
		if background == "clear" {
			text.TextStroke(.7, ui.Hex("#000000").Alpha(alpha))
		}
		if background == "" {
			text.Background(ui.Hex("#101014").Alpha(.62*alpha)).Radius(5).Padding(1, 5)
		}
	})
}

func (a *app) taskbarLyricsOptions(c *ui.Context, p palette) {
	a.taskbarLyricsPlacementSettings(c.Key("placement"), p)
	s := &a.settings
	if s.TaskbarLyrics {
		status := a.taskbarLyricsStatus
		if status == "" {
			lines, loaded := a.pl.Lyrics()
			status = taskbarLyricDataStatus(true, a.pl.Current() != nil, loaded, lines)
			if status == "" {
				status = "Waiting for taskbar placement."
			}
		}
		ui.Text(c, l10n.T(status)).FontSize(12).TextColor(p.muted)
		if status == "No lyrics were returned for this song." && motionButton(c.Key("retry-taskbar-lyrics"), l10n.T("Retry lyrics")).Clicked() {
			if a.pl.RetryMissingLyrics() {
				a.setTaskbarLyricsStatus("Loading lyrics.")
				a.redraw()
			}
		}
	}
	choose := func(label string, options []struct{ id, label string }, value *string) {
		ui.Text(c, l10n.T(label)).FontSize(13).FontWeight(700).TextColor(p.text)
		ui.Row(c.Key(label)).Gap(6).Wrap().Children(func() {
			for _, option := range options {
				button := motionButton(c.Key(option.id), l10n.T(option.label)).AccessSelected(*value == option.id)
				if *value == option.id {
					button.TextColor(p.accent)
				}
				if button.Clicked() {
					*value = option.id
					a.changed()
				}
			}
		})
	}
	choose("Lyrics background", taskbarLyricBackgrounds, &s.TaskbarLyricsBackground)
	choose("Lyrics presentation", taskbarLyricPresentations, &s.TaskbarLyricsPresentation)
	choose("Lyrics font", taskbarLyricFonts, &s.TaskbarLyricsFont)
	if s.TaskbarLyricsFont == "doto" {
		ui.Text(c, l10n.T("Dotted letters use a readable fallback for other scripts, high contrast, or very narrow taskbars.")).FontSize(12).TextColor(p.muted)
	}
	ui.Text(c, l10n.T("Word highlighting uses synchronized word timings when available; otherwise the whole line is highlighted.")).FontSize(12).TextColor(p.muted)
	ui.Text(c, l10n.T("Lyrics preview")).FontSize(12).FontWeight(650).TextColor(p.muted)
	line := lyrics.Line{Text: l10n.T("Let the music play"), At: 0, End: 4 * time.Second, Timed: true}
	line.Words = lyrics.SpreadWords(line.Text, line.At, line.End) // static demo fixture only; not used for real lyrics
	ui.Box(c.Key("lyrics-preview")).FillWidth().Height(62).Radius(10).Clip().Background(ui.Hex("#292B34")).Center().Children(func() {
		drawTaskbarLyric(c, line, 1750*time.Millisecond, 1, min(360, float32(taskbarLyricsWidthValue(s.TaskbarLyricsWidth))), 42, s.TaskbarLyricsBackground, s.TaskbarLyricsPresentation, s.TaskbarLyricsFont, a.taskbarLyricArtwork(s.TaskbarLyricsBackground))
	})
}
