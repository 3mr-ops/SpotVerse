package app

import (
	"strings"

	"vinyl/internal/spotify"
)

// homeResumeEntry points at existing device-local collection history. The
// account ID prevents a previously signed-in listener's mix from being featured.
type homeResumeEntry struct {
	Account string `json:"account"`
	URI     string `json:"uri"`
}

func homeResumeCollection(uri string) bool {
	for _, prefix := range []string{"spotify:playlist:", "spotify:album:"} {
		if id, ok := strings.CutPrefix(uri, prefix); ok {
			return strings.TrimSpace(id) != ""
		}
	}
	return false
}

// Only actual playback with an explicit playlist or album context qualifies.
// Standalone tracks, including songs from the same album, never replace it.
func (a *app) confirmHomeResume() {
	if a.profile == nil || a.profile.UserID == "" || a.pl.Current() == nil || !a.pl.Ready() || !a.pl.Playing() {
		return
	}
	uri := a.activeCollectionURI()
	if !homeResumeCollection(uri) {
		return
	}
	for _, item := range a.playedFrom {
		if item.List == nil || item.ID() != uri || strings.TrimSpace(itemName(&item)) == "" {
			continue
		}
		a.sidebarRecent.remember(a.profile.UserID, item)
		next := homeResumeEntry{Account: a.profile.UserID, URI: uri}
		if a.settings.HomeResume == nil || *a.settings.HomeResume != next {
			a.settings.HomeResume = &next
			_ = a.settings.save()
		}
		return
	}
}

func (a *app) homeResumeItem() (spotify.HomeItem, bool) {
	saved := a.settings.HomeResume
	if saved == nil || saved.Account == "" || a.profile == nil || saved.Account != a.profile.UserID || !homeResumeCollection(saved.URI) {
		return spotify.HomeItem{}, false
	}
	for _, item := range a.playedFrom {
		if item.List != nil && item.ID() == saved.URI && strings.TrimSpace(itemName(&item)) != "" {
			return item, true
		}
	}
	return spotify.HomeItem{}, false
}
