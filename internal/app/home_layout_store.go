package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	homePinnedID      = "pinned-folders"
	homeShortcutsID   = "shortcuts"
	homeSongsID       = "recent-songs"
	homeCollectionsID = "recent-collections"
	homeFeedPrefix    = "feed:"
	homeLayoutLimit   = 160
	homeLayoutBytes   = 128 << 10
)

type homeLayoutPrefs struct {
	Version     int                 `json:"version"`
	Order       []string            `json:"order,omitempty"`
	Visible     map[string]bool     `json:"visible,omitempty"`
	ClearLegacy bool                `json:"clear_legacy,omitempty"`
	Broadcast   *broadcastHomePrefs `json:"broadcast,omitempty"`
}

func defaultHomeLayout() homeLayoutPrefs { return homeLayoutPrefs{Version: 1} }

func homeLayoutPath(settingsPath, account string) string {
	if settingsPath == "" || account == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("SpotVerse/HomeLayout/v1/" + account))
	return filepath.Join(filepath.Dir(settingsPath), fmt.Sprintf("home-layout-%x.json", sum))
}

func validHomeLayoutID(key string) bool {
	switch key {
	case homePinnedID, homeShortcutsID, homeSongsID, homeCollectionsID:
		return true
	}
	uri, ok := strings.CutPrefix(key, homeFeedPrefix)
	return ok && strings.HasPrefix(uri, "spotify:section:") && len(uri) > len("spotify:section:") &&
		len(uri) <= 256 && utf8.ValidString(uri) && !strings.ContainsFunc(uri, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.In(r, unicode.Cf)
	})
}

func (s homeLayoutPrefs) valid() bool {
	if s.Version != 1 || len(s.Order) > homeLayoutLimit || len(s.Visible) > homeLayoutLimit || (s.Broadcast != nil && !s.Broadcast.valid()) {
		return false
	}
	seen := make(map[string]bool, len(s.Order))
	for _, key := range s.Order {
		if !validHomeLayoutID(key) || seen[key] {
			return false
		}
		seen[key] = true
	}
	for key := range s.Visible {
		if !validHomeLayoutID(key) {
			return false
		}
	}
	return true
}

var errHomeLayout = errors.New("invalid or unsupported Home layout")

func readHomeLayout(path string) (homeLayoutPrefs, error) {
	def := defaultHomeLayout()
	if path == "" {
		return def, nil
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return def, nil
	}
	if err != nil {
		return def, err
	}
	if !info.Mode().IsRegular() || info.Size() > homeLayoutBytes {
		return def, errHomeLayout
	}
	f, err := os.Open(path)
	if err != nil {
		return def, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, homeLayoutBytes+1))
	if err != nil {
		return def, err
	}
	if len(data) > homeLayoutBytes || !utf8.Valid(data) {
		return def, errHomeLayout
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var s homeLayoutPrefs
	if err := d.Decode(&s); err != nil {
		return def, err
	}
	if d.Decode(new(any)) != io.EOF || !s.valid() {
		return def, errHomeLayout
	}
	return s, nil
}

func (s homeLayoutPrefs) clone() homeLayoutPrefs {
	s.Order = slices.Clone(s.Order)
	s.Visible = maps.Clone(s.Visible)
	if s.Broadcast != nil {
		v := *s.Broadcast
		s.Broadcast = &v
	}
	return s
}

func (s homeLayoutPrefs) shows(key string, legacyHidden bool) bool {
	if show, ok := s.Visible[key]; key != "" && ok {
		return show
	}
	return s.ClearLegacy || !legacyHidden
}

func (s *homeLayoutPrefs) setShown(key string, show bool) bool {
	if _, exists := s.Visible[key]; !exists && len(s.Visible) >= homeLayoutLimit {
		return false
	}
	if s.Visible == nil {
		s.Visible = make(map[string]bool)
	}
	s.Visible[key] = show
	return true
}

func saveHomeLayout(path string, before, after homeLayoutPrefs) error {
	if !after.valid() {
		return errHomeLayout
	}
	if path == "" {
		return nil
	}
	current, err := readHomeLayout(path)
	if err != nil {
		return err
	}
	if current.ClearLegacy != before.ClearLegacy || !slices.Equal(current.Order, before.Order) || !maps.Equal(current.Visible, before.Visible) || current.broadcast() != before.broadcast() {
		return errHomeLayout
	}
	data, err := json.Marshal(after)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return writeAtomic(path, data)
}
