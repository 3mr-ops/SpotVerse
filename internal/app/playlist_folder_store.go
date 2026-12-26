package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxPlaylistFolders = 48
	maxFolderPlaylists = 100
	folderNameLimit    = 64
	folderStoreLimit   = 5 << 20
)

var (
	errFolderData = errors.New("invalid or unsupported Playlist Folders data")
	errFolderFull = errors.New("Playlist Folders limit reached")
)

type playlistFolder struct {
	ID         int           `json:"id"`
	ShowOnHome bool          `json:"show_on_home,omitempty"`
	Name       string        `json:"name"`
	Playlists  []folderEntry `json:"playlists,omitempty"`
}

type folderEntry struct {
	URI  string `json:"uri"`
	Name string `json:"name,omitempty"`
}

type playlistFolderStore struct {
	Version int              `json:"version"`
	NextID  int              `json:"next_id"`
	Folders []playlistFolder `json:"folders"`
}

func playlistFolderFilename(account string) string {
	sum := sha256.Sum256([]byte("SpotVerse/PlaylistFolders/v1/" + account))
	return fmt.Sprintf("playlist-folders-%x.json", sum)
}

var playlistFoldersPath = func(account string) (string, error) {
	if strings.TrimSpace(account) == "" {
		return "", errFolderData
	}
	return playedPath(playlistFolderFilename(account))
}

var writePlaylistFolderStore = writeAtomic

func validFolderPlaylist(uri string) bool {
	id, ok := strings.CutPrefix(uri, "spotify:playlist:")
	return ok && len(id) > 0 && len(id) <= 64 && !strings.ContainsFunc(id, func(r rune) bool {
		return !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9')
	})
}

func validFolderName(name string) bool {
	return name != "" && name == strings.TrimSpace(name) && utf8.ValidString(name) && utf8.RuneCountInString(name) <= folderNameLimit &&
		!strings.ContainsFunc(name, func(r rune) bool {
			return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
				r >= '\u202A' && r <= '\u202E' || r >= '\u2066' && r <= '\u2069'
		})
}

func folderEntryName(s string) string {
	name := make([]rune, 0, min(len(s), 160))
	for _, r := range strings.TrimSpace(s) {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
			r >= '\u202A' && r <= '\u202E' || r >= '\u2066' && r <= '\u2069' {
			continue
		}
		if len(name) == 160 {
			break
		}
		name = append(name, r)
	}
	return strings.TrimSpace(string(name))
}

func (s playlistFolderStore) valid() bool {
	if s.Version != 1 || s.NextID <= 0 || len(s.Folders) > maxPlaylistFolders {
		return false
	}
	ids := make(map[int]bool, len(s.Folders))
	for _, f := range s.Folders {
		if f.ID <= 0 || f.ID >= s.NextID || ids[f.ID] || !validFolderName(f.Name) || len(f.Playlists) > maxFolderPlaylists {
			return false
		}
		ids[f.ID] = true
		seen := make(map[string]bool, len(f.Playlists))
		for _, entry := range f.Playlists {
			if !validFolderPlaylist(entry.URI) || seen[entry.URI] || entry.Name != folderEntryName(entry.Name) {
				return false
			}
			seen[entry.URI] = true
		}
	}
	return true
}

func readPlaylistFolderStore(path string) (playlistFolderStore, error) {
	var s playlistFolderStore
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return playlistFolderStore{Version: 1, NextID: 1}, nil
	}
	if err != nil {
		return s, err
	}
	if !info.Mode().IsRegular() || info.Size() > folderStoreLimit {
		return s, errFolderData
	}
	f, err := os.Open(path)
	if err != nil {
		return s, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, folderStoreLimit+1))
	if err != nil {
		return s, err
	}
	if len(data) > folderStoreLimit || !utf8.Valid(data) {
		return s, errFolderData
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil {
		return playlistFolderStore{}, err
	}
	if decoder.Decode(new(any)) != io.EOF || !s.valid() {
		return playlistFolderStore{}, errFolderData
	}
	return s, nil
}

// Mutations read the latest disk snapshot and update the displayed one
// only after the new file is complete. A failed or unsupported read is
// never treated as an empty collection that should overwrite the old one.
func changePlaylistFolderStore(path string, mutate func(*playlistFolderStore) error) (playlistFolderStore, error) {
	s, err := readPlaylistFolderStore(path)
	if err != nil {
		return playlistFolderStore{}, err
	}
	if err := mutate(&s); err != nil {
		return playlistFolderStore{}, err
	}
	if !s.valid() {
		return playlistFolderStore{}, errFolderData
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return playlistFolderStore{}, err
	}
	if len(raw) > folderStoreLimit {
		return playlistFolderStore{}, errFolderFull
	}
	if err := writePlaylistFolderStore(path, raw); err != nil {
		return playlistFolderStore{}, err
	}
	return s, nil
}

func (s *playlistFolderStore) makeFolder(name string) error {
	if !validFolderName(name) {
		return errFolderData
	}
	if len(s.Folders) >= maxPlaylistFolders || s.NextID == int(^uint(0)>>1) {
		return errFolderFull
	}
	s.Folders = append(s.Folders, playlistFolder{ID: s.NextID, Name: name})
	s.NextID++
	return nil
}

func (s *playlistFolderStore) folder(id int) *playlistFolder {
	for i := range s.Folders {
		if s.Folders[i].ID == id {
			return &s.Folders[i]
		}
	}
	return nil
}

func (s *playlistFolderStore) deleteFolder(id int) error {
	idx := slices.IndexFunc(s.Folders, func(f playlistFolder) bool { return f.ID == id })
	if idx < 0 {
		return errFolderData
	}
	s.Folders = slices.Delete(s.Folders, idx, idx+1)
	return nil
}
