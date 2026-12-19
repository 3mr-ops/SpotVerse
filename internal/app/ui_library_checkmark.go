package app

import (
	"slices"
	"strings"

	"vinyl/internal/spotify"
)

// knownLibraryCollection uses presence in the signed-in sidebar's cached
// collections. Nothing is assumed from matching tracks, a name, or the absence
// of a saved entry, and discovery rows never fetch to answer this.
func (a *app) knownLibraryCollection(uri string) bool {
	if a.profile == nil || a.profile.UserID == "" || uri == "spotify:album:" || uri == "spotify:playlist:" {
		return false
	}
	hasURI := func(p spotify.Playlist) bool { return p.ID == uri }
	switch {
	case strings.HasPrefix(uri, "spotify:album:"):
		return slices.ContainsFunc(a.saved, hasURI)
	case strings.HasPrefix(uri, "spotify:playlist:"):
		return slices.ContainsFunc(a.saved, hasURI) || slices.ContainsFunc(a.mine, hasURI)
	default:
		return false
	}
}
