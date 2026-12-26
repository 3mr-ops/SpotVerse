package app

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

const (
	folderFrontFraction = .56
	folderFrontInset    = (1 - folderFrontFraction) / 2
	folderFrontKey      = "#folder-front"
)

// Fit only the front sleeve's true display footprint. A 120px bitmap is
// already enough for an ordinary 1x folder, so don't promote it for polish.
func folderFrontTier(side, scale float32, available int) int {
	physical := int(math.Ceil(float64(side * max(1, scale))))
	if available <= 0 || physical > 320 || physical-available < 20 || available*5 >= physical*4 {
		return 0
	}
	for _, tier := range [...]int{128, 160, 192, 256, 320} {
		if physical <= tier {
			return tier
		}
	}
	return 0
}

func folderFrontBounds(b ui.Rect) ui.Rect {
	side := min(b.W, b.H)
	return ui.Rect{X: b.X + (b.W-side)/2 + side*folderFrontInset,
		Y: b.Y + (b.H-side)/2 + side*folderFrontInset,
		W: side * folderFrontFraction, H: side * folderFrontFraction}
}

// Reuse the bounded public-CDN loader, but leave the ordinary cached sleeve
// untouched (other folders can show it in the back, and frost uses its tint).
func folderFrontLoader(load coverArtworkLoader) coverArtworkLoader {
	return func(dir, tagged, source string) (*ui.Bitmap, image.Image, error) {
		key, ok := strings.CutSuffix(tagged, folderFrontKey)
		if !ok {
			return nil, nil, fmt.Errorf("invalid folder-front cover key")
		}
		bmp, img, err := load(dir, key, source)
		// The upgraded bitmap is still owned by this loader goroutine. Prepare
		// its bounded blurred companion before it reaches the UI thread, so
		// appearing in the Home shelf does not start a synchronous blur.
		if err == nil && bmp != nil {
			bmp.Frosted()
		}
		return bmp, img, err
	}
}

func (a *app) folderFrontInView(c *ui.Context, f playlistFolder) bool {
	v := &a.folders
	if a.art == nil || !v.loaded || v.loadFailed || v.account == "" ||
		v.account != a.playlistFolderAccount() || a.nowPlaying || a.coverPreview.open || c.WindowHidden() {
		return false
	}
	switch a.route.page {
	case pagePlaylistFolders:
		return v.current == 0
	case pageHome:
		return f.ShowOnHome && a.homeFacet == "" && !a.homeLayout.editing
	}
	return false
}

func (a *app) folderFrontArtwork(c *ui.Context, tile ui.Element, f playlistFolder, front folderStackFront, pl *spotify.Playlist) *ui.Bitmap {
	base := bitmap(front.art)
	if a.homeLayout.preview || a.materialCompanion.cacheOnly {
		if base != nil && a.art != nil && pl != nil && pl.ID == front.uri {
			for _, tier := range [...]int{320, 256, 160} {
				if key, ok := spotify.FolderCoverUpgrade(pl.CoverURL, tier); ok {
					if cached := bitmap(a.art.art[key+folderFrontKey]); cached != nil {
						return cached
					}
				}
			}
		}
		return nil // the existing front already paints its cached art and tint
	}
	if base == nil || pl == nil || pl.ID != front.uri || !validFolderPlaylist(front.uri) ||
		len(pl.CoverURL) == 0 || !a.folderFrontInView(c, f) {
		return nil
	}
	bw, bh := base.Size()
	existing := min(bw, bh)
	face := folderFrontBounds(tile.Bounds())
	width, height := c.Size()
	top, bottom := a.insets(c)
	if face.W <= 0 {
		contentW := width - a.sidebarSize() - 2*pagePad
		// Bounds become available on the next layout; this doesn't schedule
		// requests at speculative positions or for a sufficiently sharp tile.
		if contentW >= 84 && height > top+bottom+36 {
			limit := float32(folderGalleryMaximum)
			if a.route.page == pageHome {
				limit = 178
			}
			// A maximum-size 3x tile could be too large, while a
			// narrower measured tile at the same density may fit.
			physical := min(320, min(limit, contentW)*folderFrontFraction*max(1, c.PixelScale()))
			if tier := folderFrontTier(physical, 1, existing); tier != 0 {
				if _, ok := spotify.FolderCoverUpgrade(pl.CoverURL, tier); ok {
					c.AnimationFrame()
				}
			}
		}
		return nil
	}
	if !folderCoverVisible(face, width, height, top, bottom) {
		return nil
	}
	tier := folderFrontTier(face.W, c.PixelScale(), existing)
	key, ok := spotify.FolderCoverUpgrade(pl.CoverURL, tier)
	if !ok {
		return nil
	}
	cache := a.art
	tagged := key + folderFrontKey
	upgrade := cache.art[tagged]
	if upgrade == nil {
		if a.route.page == pageHome && a.folders.homeScrollMoving {
			return nil
		}
		// One low-priority request max, and none while normal cover work is
		// active. Completed art already causes the UI to check again.
		if len(cache.busy) != 0 {
			return nil
		}
		load := cache.folderCoverLoader
		if load == nil {
			load = loadMemberFolderCover
		}
		upgrade = cache.getWithLoader(tagged, false, pl.CoverURL, folderFrontLoader(load), "")
	} else {
		upgrade.used = cache.now()
	}
	if b := bitmap(upgrade); b != nil {
		w, h := b.Size()
		if min(w, h) >= tier {
			return b
		}
	}
	return nil
}
