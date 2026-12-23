package app

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

const folderStackStartupTier = 128
const folderStackFailure = "#folder-stack"

// Only real public Spotify artwork identities may trigger an automatic cold
// load. For user-uploaded covers use the exact supplied CDN image, never an
// invented rendition. No arbitrary URL, redirect or private account request.
func folderStackStartupKey(source string) (string, bool) {
	if key, ok := spotify.FolderCoverUpgrade(source, folderStackStartupTier); ok {
		return key, true
	}
	if len(source) > 255 {
		return "", false
	}
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" || u.Hostname() != u.Host || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || u.String() != source {
		return "", false
	}
	if u.Host != "i.scdn.co" && !strings.HasSuffix(u.Host, ".spotifycdn.com") {
		return "", false
	}
	id, ok := strings.CutPrefix(u.Path, "/image/")
	if !ok || len(id) != 40 {
		return "", false
	}
	for _, ch := range id {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f') {
			return "", false
		}
	}
	return spotify.Sized(source, folderStackStartupTier), true
}

func loadFolderStackStartup(dir, key, source string) (*ui.Bitmap, image.Image, error) {
	approved, ok := folderStackStartupKey(source)
	if !ok || approved != key {
		return nil, nil, fmt.Errorf("invalid folder stack artwork identity")
	}
	address, _, _ := strings.Cut(key, "#")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	data, err := fetchCachedCover(dir, address, folderCoverMaxBytes, func(address string) ([]byte, error) {
		expected, _, _ := strings.Cut(approved, "#")
		if address != expected {
			return nil, fmt.Errorf("folder cover cache changed approved address")
		}
		return fetchApprovedFolderCover(ctx, spotify.Client, address)
	})
	if err != nil {
		return nil, nil, err
	}
	data = stillCover(data)
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || min(cfg.Width, cfg.Height) <= 0 || max(cfg.Width, cfg.Height) > folderCoverMaxSide || cfg.Width > folderCoverMaxPixels/cfg.Height {
		return nil, nil, fmt.Errorf("invalid bounded folder stack cover")
	}
	bmp, img, err := decodeArt(data, folderStackStartupTier)
	if err == nil && bmp != nil {
		bmp.Frosted()
	}
	return bmp, img, err
}

// Keep the normal card painter cache-only. Fill missing thumbnail entries
// asynchronously for only measured visible folder cards, one at a time after
// ordinary artwork work settles. A cold Home shelf therefore never depends
// on browsing another page, and rapid scroll/editor previews do not queue work.
func (a *app) requestMissingFolderStackCover(c *ui.Context, bed ui.Element, f playlistFolder, known map[string]*spotify.Playlist) {
	if a.art == nil || a.homeLayout.preview || a.materialCompanion.cacheOnly || !a.folderFrontInView(c, f) || len(a.art.busy) != 0 {
		return
	}
	if a.route.page == pageHome && a.folders.homeScrollMoving {
		return
	}
	bounds := bed.Bounds()
	w, h := c.Size()
	top, bottom := a.insets(c)
	if bounds.W > 0 && !folderCoverVisible(bounds, w, h, top, bottom) {
		return
	}
	var uris [7]string
	count := 0
	preferred := a.folders.covers[f.ID]
	if folderHasMember(&f, preferred) {
		uris[count] = preferred
		count++
	}
	for _, entry := range f.Playlists[:min(len(f.Playlists), 6)] {
		if entry.URI != preferred {
			uris[count] = entry.URI
			count++
		}
	}
	var seen [7]string
	unique := 0
	for _, uri := range uris[:count] {
		pl := known[uri]
		if pl == nil || pl.ID != uri || !validFolderPlaylist(uri) {
			continue
		}
		source := pl.CoverURL
		if source == "" {
			continue
		}
		duplicate := false
		for _, old := range seen[:unique] {
			if old == source {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		seen[unique] = source
		unique++
		if a.cachedFolderArtwork(source) != nil {
			if unique >= 3 {
				return
			}
			continue
		}
		key, ok := folderStackStartupKey(source)
		if ok && a.art.art[key+folderStackFailure] == nil {
			if bounds.W <= 0 {
				if w > 0 && h > top+bottom {
					c.AnimationFrame()
				}
				return
			}
			load := a.art.folderStackLoader
			if load == nil {
				load = loadFolderStackStartup
			}
			a.art.getWithLoader(key, false, source, load, folderStackFailure)
			return
		}
		if unique >= 3 {
			return
		}
	}
}
