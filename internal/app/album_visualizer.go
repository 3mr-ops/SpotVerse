package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const maxAlbumVisualizers = 512
const maxAlbumVisualizerBytes = 64 << 10

var errAlbumVisualizerInvalid = errors.New("invalid album visualizer store")
var errAlbumVisualizerFull = errors.New("album visualizer limit reached")

type albumVisualizerTarget struct{ account, uri string }
type albumVisualizerState struct {
	account, path string
	modes         map[string]string
	// The open selector is bound to the identity/album it first showed, not
	// whichever song might begin while a button is being clicked.
	target  albumVisualizerTarget
	editing bool
	notice  string
}

type albumVisualizerFile struct {
	Version int               `json:"version"`
	Modes   map[string]string `json:"modes"`
}

var albumVisualizerPath = func(account string) (string, error) {
	sum := sha256.Sum256([]byte("SpotVerse/AlbumVisualizer/v1/" + account))
	return playedPath(fmt.Sprintf("album-visualizers-%x.json", sum))
}

func validStoredVisualizer(mode string) bool {
	if mode == "" || len(mode) > 40 {
		return false
	}
	return !strings.ContainsFunc(mode, func(r rune) bool { return r != '-' && !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') })
}

func validVisualizerAlbum(uri string) bool {
	id, ok := strings.CutPrefix(uri, "spotify:album:")
	if !ok || len(id) != 22 {
		return false
	}
	for _, ch := range id {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9') {
			return false
		}
	}
	return true
}

func albumVisualizerModeAllowed(mode string) bool {
	// Vertical Player can resize the native window. A saved album design
	// must never turn that on/off while changing tracks. Legacy Prism is
	// hidden from new choices; keep existing stored choices working.
	return mode == prismMode || mode != artworkGlowMode && slices.Contains(visualizerModes[:], mode)
}

func readAlbumVisualizers(path string) (map[string]string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxAlbumVisualizerBytes {
		return nil, errAlbumVisualizerInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxAlbumVisualizerBytes+1))
	if err != nil {
		return nil, err
	}
	var d albumVisualizerFile
	if len(raw) > maxAlbumVisualizerBytes || json.Unmarshal(raw, &d) != nil || d.Version != 1 || len(d.Modes) > maxAlbumVisualizers {
		return nil, errAlbumVisualizerInvalid
	}
	for k, mode := range d.Modes {
		if !validVisualizerAlbum(k) || !validStoredVisualizer(mode) {
			return nil, errAlbumVisualizerInvalid
		}
		if mode == sleeveMode {
			delete(d.Modes, k)
		}
	}
	return d.Modes, nil
}

func (a *app) currentVisualizerAlbum() (albumVisualizerTarget, bool) {
	if !a.nowPlaying || a.profile == nil || a.pl == nil {
		return albumVisualizerTarget{}, false
	}
	tr := a.pl.Current()
	if tr == nil || tr.Episode || !validVisualizerAlbum(tr.Album.ID) || strings.TrimSpace(a.profile.UserID) == "" {
		return albumVisualizerTarget{}, false
	}
	return albumVisualizerTarget{a.profile.UserID, tr.Album.ID}, true
}

// Only the first usable Now Playing entry for an account opens the local
// store; paint, clock ticks and switching albums are map-only.
func (a *app) refreshAlbumVisualizer() {
	s := &a.albumVisualizer
	if s.account != "" && (a.profile == nil || a.profile.UserID != s.account) {
		*s = albumVisualizerState{}
		a.visualizerOpen = false
	}
	if !a.nowPlaying {
		if s.target != (albumVisualizerTarget{}) {
			a.visualizerOpen = false
			s.target, s.editing, s.notice = albumVisualizerTarget{}, false, ""
		}
		return
	}
	if s.account == "" || a.visualizerOpen {
		target, ok := a.currentVisualizerAlbum()
		if a.visualizerOpen && s.target != target {
			a.visualizerOpen = false
			s.editing, s.notice = false, ""
			s.target = albumVisualizerTarget{}
		}
		if ok && s.account == "" {
			s.account = target.account
			if path, err := albumVisualizerPath(target.account); err == nil {
				if modes, err := readAlbumVisualizers(path); err == nil {
					s.path, s.modes = path, modes
				}
			}
		}
	}
}

func (a *app) lyricsVisualizerMode() string {
	global := a.settings.LyricsVisualizer
	if global == sleeveMode {
		global = ""
	}
	s := &a.albumVisualizer
	if global != artworkGlowMode && len(s.modes) != 0 && a.pl != nil && a.profile != nil && a.profile.UserID == s.account {
		if tr := a.pl.Current(); tr != nil && !tr.Episode {
			if mode := s.modes[tr.Album.ID]; mode != "" && albumVisualizerModeAllowed(mode) {
				return mode
			}
		}
	}
	return global
}

func (a *app) beginAlbumVisualizerMenu() {
	s := &a.albumVisualizer
	s.target, _ = a.currentVisualizerAlbum()
	// An existing album override makes the next selection local. When there
	// is no override, only the explicit album action switches scope.
	s.editing = a.settings.LyricsVisualizer != artworkGlowMode && albumVisualizerModeAllowed(s.modes[s.target.uri])
	s.notice = ""
}

func (a *app) saveAlbumVisualizer(mode string) bool {
	s := &a.albumVisualizer
	target, ok := a.currentVisualizerAlbum()
	if !a.visualizerOpen || !ok || s.target != target || s.account != target.account || s.path == "" {
		return false
	}
	modes, err := updateAlbumVisualizer(s.path, target.uri, mode)
	switch {
	case errors.Is(err, errAlbumVisualizerFull):
		s.notice = "Album visualizer limit reached."
	case err != nil:
		s.notice = "Could not save your visualizer."
	default:
		s.modes, s.notice = modes, ""
		return true
	}
	return false
}

// An unknown, corrupt or inaccessible existing file is never silently
// replaced. Only an explicit menu action asks for a write.
func updateAlbumVisualizer(path, uri, mode string) (map[string]string, error) {
	if !validVisualizerAlbum(uri) || (mode != "" && !albumVisualizerModeAllowed(mode)) {
		return nil, errAlbumVisualizerInvalid
	}
	modes, err := readAlbumVisualizers(path)
	if err != nil {
		return nil, err
	}
	if modes[uri] == mode {
		return modes, nil
	}
	if mode == "" {
		delete(modes, uri)
	} else {
		if modes[uri] == "" && len(modes) >= maxAlbumVisualizers {
			return nil, errAlbumVisualizerFull
		}
		if modes == nil {
			modes = make(map[string]string)
		}
		modes[uri] = mode
	}
	b, err := json.Marshal(albumVisualizerFile{Version: 1, Modes: modes})
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	if err = writeAtomic(path, b); err != nil {
		return nil, err
	}
	return modes, nil
}
