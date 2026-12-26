package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// A provider may play a region-relinked edition of a catalog entry.
// Only service IDs/explicit aliases count, never similar titles.
func playingTrackIdentity(current, row *spotify.Track) bool {
	if current == nil || row == nil || current.ID == "" || row.ID == "" || current.Episode != row.Episode {
		return false
	}
	return current.ID == row.ID ||
		current.LinkedFrom != "" && (current.LinkedFrom == row.ID || current.LinkedFrom == row.LinkedFrom) ||
		row.LinkedFrom != "" && row.LinkedFrom == current.ID
}

func isCurrentTrackRow(current, row *spotify.Track, activeCollection bool) bool {
	return playingTrackIdentity(current, row) &&
		(!activeCollection || current.UID == "" || row.UID == "" || current.UID == row.UID)
}

// The already-playing provider state can carry a context/queue UID rather
// than the fetched catalog entry UID. Resolve against the complete catalog,
// not just the visible or filtered rows. An exact UID wins; otherwise a
// single matching song is safe. Ambiguous duplicates are never guessed.
// This runs once per semantic list build, not in the animated painter.
func playingTrackRowIndex(current *spotify.Track, tracks []spotify.Track) int {
	if current == nil {
		return -1
	}
	unique, exact := -1, -1
	matches, exactMatches := 0, 0
	for i := range tracks {
		row := &tracks[i]
		if !playingTrackIdentity(current, row) {
			continue
		}
		matches++
		unique = i
		if current.UID != "" && row.UID == current.UID {
			exactMatches++
			exact = i
		}
	}
	if exactMatches == 1 {
		return exact
	}
	if matches == 1 {
		return unique
	}
	return -1
}

// trackPlayingBarHeights describes a compact, instantly recognizable
// equalizer-shaped mark, not a measured frequency spectrum. Motion is
// independent of audio output so it also works during Connect playback.
func trackPlayingBarHeights(now time.Time, moving bool) [4]float32 {
	if !moving {
		return [4]float32{6, 11, 14, 8}
	}
	// Analytic continuous curve: sampling at a different refresh rate
	// produces the same shape at the same time, with no accumulated state.
	phase := float64(now.UnixNano()%int64(1200*time.Millisecond)) / float64(1200*time.Millisecond) * 2 * math.Pi
	var heights [4]float32
	for i := range heights {
		offset := float64(i) * 1.65
		heights[i] = float32(9 + 3.4*math.Sin(phase+offset) + 1.25*math.Sin(2*phase-1.6*offset))
	}
	return heights
}

// nowPlayingBars replaces the number only in the current song's virtual
// row. The same four bars stay legible in every theme and while paused.
// Their paint-only animation never rebuilds the list or reads audio.
func (a *app) nowPlayingBars(c *ui.Context) {
	color := a.pal.accent
	label := l10n.T("Now Playing")
	if !a.pl.Playing() {
		label = l10n.T("Paused")
	}
	ui.Box(c.Key("row-playing")).Size(18, 14).Label(label).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
		moving := a.pl.Playing() && !p.Preferences().ReduceMotion
		heights := trackPlayingBarHeights(p.Now(), moving)
		const width float32 = 3
		const gap float32 = 2
		x := r.X + (r.W-(4*width+3*gap))/2
		for i, h := range heights {
			h = min(h, r.H)
			bar := ui.Rect{X: x + float32(i)*(width+gap), Y: r.Y + r.H - h, W: width, H: h}
			p.Fill(bar, color, 0.75)
		}
		// MyGo never paints a clipped/offscreen virtual row. Only a
		// visible, moving mark requests another paint; no timer at rest.
		if moving {
			p.AnimationFrameRate(activePaintFPS)
		}
	})
}
