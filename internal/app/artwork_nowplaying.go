package app

import (
	"bytes"
	"context"
	"errors"
	"image"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

const (
	nowPlayingArtEdge      = 2304
	nowPlayingArtMaxPixels = 32 << 20
	nowPlayingArtMaxBytes  = 16 << 20
	nowPlayingArtRetry     = 20 * time.Second
)

// The active original lives outside the normal browsing cache: only one
// full texture can be retained; quick track skips cancel and discard stale
// work, and changing visualizer reuses the exact same decoded bitmap.
type activeOriginalArt struct {
	source            string
	cover             *artwork
	generation        uint64
	cancel            context.CancelFunc
	retry             *time.Timer
	loading, finished bool
	attempts          int
}

func (c *artCache) nowPlayingOriginal(source string) *artwork {
	current := &c.original
	if current.source != source {
		if current.cancel != nil {
			current.cancel()
		}
		if current.retry != nil {
			current.retry.Stop()
			current.retry = nil
		}
		current.generation++
		current.source, current.cover, current.finished, current.attempts = source, nil, false, 0
	}
	if source != "" && !current.loading && !current.finished {
		c.loadNowPlayingOriginal()
	}
	return current.cover
}

func (c *artCache) loadNowPlayingOriginal() {
	current := &c.original
	source, generation := current.source, current.generation
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	current.loading, current.cancel, current.attempts = true, cancel, current.attempts+1
	go func() {
		cover, transient := loadNowPlayingCover(ctx, c.dir, source)
		cancel()
		c.post(func() {
			current := &c.original
			current.loading, current.cancel = false, nil
			if current.generation != generation {
				if current.source != "" && !current.finished {
					c.loadNowPlayingOriginal()
				}
				return
			}
			current.cover, current.finished = cover, true
			if cover == nil && transient && current.attempts == 1 {
				current.retry = time.AfterFunc(nowPlayingArtRetry, func() {
					c.post(func() {
						current := &c.original
						if current.generation == generation && current.source != "" {
							current.retry = nil
							c.loadNowPlayingOriginal()
						}
					})
				})
			}
		})
	}()
}

func activeCoverURLs(source string) []string {
	url := func(s string) string { u, _, _ := strings.Cut(s, "#"); return u }
	best, supplied := url(spotify.OriginalCover(source, nowPlayingArtEdge)), url(source)
	if best == "" {
		return nil
	}
	if best == supplied {
		return []string{best}
	}
	if best != url(spotify.Sized(source, 640)) {
		// If the supplied link was only one of Spotify's usual small
		// variants, the separate standard fallback already covers it.
		for _, size := range []int{48, 300, 640} {
			if supplied == url(spotify.Sized(source, size)) {
				return []string{best}
			}
		}
	}
	return []string{best, supplied}
}

func loadNowPlayingCover(ctx context.Context, dir, source string) (*artwork, bool) {
	type candidate struct {
		data   []byte
		pixels int
	}
	var files []candidate
	transient := false
	for _, url := range activeCoverURLs(source) {
		if ctx.Err() != nil {
			break
		}
		b, err := fetchActiveCover(ctx, dir, url, nowPlayingArtMaxBytes)
		if err != nil {
			var code coverStatusError
			if !errors.As(err, &code) || code == 429 || code >= 500 {
				transient = true
			}
			continue
		}
		b = stillCover(b)
		cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 ||
			cfg.Width > nowPlayingArtMaxPixels/cfg.Height || max(cfg.Width, cfg.Height) <= 640 {
			continue
		}
		entry := candidate{b, cfg.Width * cfg.Height}
		if len(files) > 0 && entry.pixels > files[0].pixels {
			files = append([]candidate{entry}, files...)
		} else {
			files = append(files, entry)
		}
	}
	for _, entry := range files {
		if ctx.Err() != nil {
			return nil, transient
		}
		img, _, err := image.Decode(bytes.NewReader(entry.data))
		if err != nil {
			continue
		}
		if bounded := downscale(img, nowPlayingArtEdge); bounded != nil {
			img = bounded
		}
		pal := paletteOf(img)
		// NewBitmap converts the decoded source directly; the frame never
		// decodes it again, and the active slot alone owns the full image.
		return &artwork{bmp: ui.NewBitmap(img), backdrop: ui.NewBitmap(blurImage(img)), matrixSource: shrink(img, 112), tint: pal.c1, pal: &pal, highResolution: true}, false
	}
	return nil, transient
}

// All Now Playing artful modes use this one source, independently of
// visualizer selection, view scale and window resizing.
func (a *app) nowPlayingCover(source string) *artwork {
	cache := a.art
	if cache == nil {
		return nil
	}
	if a.nowPlaying && (a.win == nil || a.win.IsVisible() && !a.win.IsMinimized()) {
		if cover := cache.nowPlayingOriginal(source); cover != nil {
			return cover
		}
	} else if cache.original.source == source && cache.original.cover != nil {
		return cache.original.cover // keep the same image during the close transition
	}
	return cache.getCover(source, 640, true)
}

func (a *app) releaseNowPlayingOriginal() {
	if a.art == nil {
		return
	}
	source := a.art.original.source
	a.art.nowPlayingOriginal("")
	if a.npArt != nil && a.npArt.highResolution {
		// If there is a normal rendition already loaded, reuse it for
		// ambient Settings previews. Don't start a download while closed.
		a.npArt = a.art.art[regularCoverRequest(source, 640)+"#backdrop"]
	}
}
