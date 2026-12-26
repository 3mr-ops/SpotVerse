package app

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

const (
	folderCoverMaxBytes  = 6 << 20
	folderCoverMaxSide   = 1024
	folderCoverMaxPixels = 1024 * 1024
)

func folderCoverQualityTier(side, scale float32) (wanted, visible int) {
	visible = min(640, int(math.Ceil(float64(side*max(1, scale)))))
	sample := min(640, int(math.Ceil(float64(side*max(1.35, scale)))))
	for _, tier := range [...]int{256, 320, 480, 640} {
		if sample <= tier {
			return tier, visible
		}
	}
	return 640, visible
}

func folderCoverVisible(r ui.Rect, w, h, top, bottom float32) bool {
	return r.W > 0 && r.H > 0 && r.X < w && r.X+r.W > 0 && r.Y < h-bottom && r.Y+r.H > top
}

// The detail grid has a measured viewport and a small page of members with
// real matching playlist metadata. Its larger tiles use their own tier sizes.
func (a *app) folderMemberArtwork(c *ui.Context, cover ui.Element, id int, owner, uri string, pl *spotify.Playlist) *ui.Bitmap {
	thumbnail := a.folderCoverBitmap(pl)
	if a.art == nil || pl == nil || pl.ID != uri || !validFolderPlaylist(uri) || a.nowPlaying ||
		c.WindowHidden() || !a.folderMemberAvailable(owner, id, uri) {
		return thumbnail
	}
	b := cover.Bounds()
	w, h := c.Size()
	top, bottom := a.insets(c)
	if b.W <= 0 || b.H <= 0 {
		// Bounds are from the prior frame. Ask only a real eligible view
		// for its first measured layout, never a placeholder or hidden page.
		if h > top+bottom && w >= folderMemberMin {
			if _, eligible := spotify.FolderCoverUpgrade(pl.CoverURL, 256); eligible {
				c.AnimationFrame()
			}
		}
		return thumbnail
	}
	if !folderCoverVisible(b, w, h, top, bottom) {
		return thumbnail
	}
	tier, visible := folderCoverQualityTier(min(b.W, b.H), c.PixelScale())
	small := 0
	if thumbnail != nil {
		tw, th := thumbnail.Size()
		small = min(tw, th)
		if small >= visible {
			return thumbnail
		}
	}
	key, eligible := spotify.FolderCoverUpgrade(pl.CoverURL, tier)
	if !eligible {
		return thumbnail
	}
	load := a.art.folderCoverLoader
	if load == nil {
		load = loadMemberFolderCover
	}
	if larger := bitmap(a.art.getWithLoader(key, false, pl.CoverURL, load, "#folder-member")); larger != nil {
		bw, bh := larger.Size()
		if min(bw, bh) > small {
			return larger
		}
	}
	return thumbnail
}

func loadMemberFolderCover(dir, key, source string) (*ui.Bitmap, image.Image, error) {
	request, size, ok := strings.Cut(key, "#")
	tier, err := strconv.Atoi(size)
	approved, eligible := spotify.FolderCoverUpgrade(source, tier)
	if err != nil || !ok || !eligible || approved != key {
		return nil, nil, fmt.Errorf("invalid folder cover rendition")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	data, err := fetchCachedCover(dir, request, folderCoverMaxBytes, func(url string) ([]byte, error) {
		if url != request {
			return nil, fmt.Errorf("folder cover cache changed the approved address")
		}
		return fetchMemberFolderCover(ctx, spotify.Client, source, tier)
	})
	if err != nil {
		return nil, nil, err
	}
	return decodeMemberFolderCover(data, tier)
}

// The address was produced by FolderCoverUpgrade, not taken as an external
// URL. A redirect never gets a second request, even to another CDN image.
func fetchMemberFolderCover(ctx context.Context, parent *http.Client, source string, tier int) ([]byte, error) {
	key, eligible := spotify.FolderCoverUpgrade(source, tier)
	if !eligible {
		return nil, fmt.Errorf("unrecognized folder cover identity")
	}
	approved, _, _ := strings.Cut(key, "#")
	return fetchApprovedFolderCover(ctx, parent, approved)
}

func fetchApprovedFolderCover(ctx context.Context, parent *http.Client, approved string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, approved, nil)
	if err != nil || req.URL.Scheme != "https" {
		return nil, fmt.Errorf("invalid approved folder cover URL")
	}
	req.Header.Set("User-Agent", spotify.UserAgent)
	client := *parent
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Request == nil || resp.Request.URL == nil ||
		resp.Request.URL.String() != approved || resp.ContentLength > folderCoverMaxBytes {
		return nil, fmt.Errorf("folder cover did not return the approved bounded rendition")
	}
	return boundedCoverBytes(resp.Body, folderCoverMaxBytes)
}

func decodeMemberFolderCover(data []byte, tier int) (*ui.Bitmap, image.Image, error) {
	if len(data) == 0 || len(data) > folderCoverMaxBytes {
		return nil, nil, fmt.Errorf("folder cover exceeds its byte buffer limit")
	}
	data = stillCover(data)
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || min(cfg.Width, cfg.Height) < tier ||
		cfg.Width > folderCoverMaxSide || cfg.Height > folderCoverMaxSide ||
		cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > folderCoverMaxPixels/cfg.Height {
		return nil, nil, fmt.Errorf("folder cover has no bounded higher-resolution pixels")
	}
	return decodeArt(data, tier)
}
