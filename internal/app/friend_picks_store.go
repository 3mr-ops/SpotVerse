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
	friendPickNoteLimit  = 120
	friendPicksPerFriend = 24
	friendPickLimit      = 256
	friendPickFileLimit  = 512 << 10
)

var (
	errFriendPickData      = errors.New("invalid or unsupported shared picks data")
	errFriendPickFull      = errors.New("shared picks limit reached")
	errFriendPickDuplicate = errors.New("this Spotify link is already saved")
)

type friendPick struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Note string `json:"note,omitempty"`
}

type friendPicksStore struct {
	Version int                     `json:"version"`
	Friends map[string][]friendPick `json:"friends"`
}

func friendPicksFilename(account string) string {
	sum := sha256.Sum256([]byte("SpotVerse/FriendPicks/v1/" + account))
	return fmt.Sprintf("friend-picks-%x.json", sum)
}

var friendPicksPath = func(account string) (string, error) {
	if strings.TrimSpace(account) == "" {
		return "", errFriendPickData
	}
	return playedPath(friendPicksFilename(account))
}

var writeFriendPicksFile = writeAtomic

func parseFriendPick(raw string) friendPick {
	parts := spotifyShareParts(raw)
	if len(parts) != 2 {
		return friendPick{}
	}
	s := friendPick{Kind: parts[0], ID: parts[1]}
	if !s.valid() {
		return friendPick{}
	}
	return s
}

func (s friendPick) valid() bool {
	switch s.Kind {
	case "track", "album", "playlist":
	default:
		return false
	}
	return s.ID != "" && len(s.ID) <= 64 && utf8.ValidString(s.Note) && s.Note == cleanFriendPickNote(s.Note) &&
		!strings.ContainsFunc(s.ID, func(r rune) bool {
			return !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9')
		})
}

func (s friendPick) url() string {
	if !s.valid() {
		return ""
	}
	return "https://open.spotify.com/" + s.Kind + "/" + s.ID
}

func (s friendPick) uri() string { return "spotify:" + s.Kind + ":" + s.ID }

func cleanFriendPickNote(raw string) string {
	plain := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) ||
			r >= '\u202A' && r <= '\u202E' || r >= '\u2066' && r <= '\u2069' {
			return -1
		}
		return r
	}, raw)
	var out []rune
	for _, r := range strings.Join(strings.Fields(plain), " ") {
		if len(out) >= friendPickNoteLimit {
			break
		}
		out = append(out, r)
	}
	return strings.TrimSpace(string(out))
}

func (data friendPicksStore) valid() bool {
	if data.Version != 1 || len(data.Friends) > friendPickLimit {
		return false
	}
	count := 0
	for friend, rows := range data.Friends {
		count += len(rows)
		if !validFriendID(friend) || len(rows) == 0 || len(rows) > friendPicksPerFriend || count > friendPickLimit {
			return false
		}
		seen := make(map[string]bool, len(rows))
		for _, row := range rows {
			if !row.valid() || seen[row.uri()] {
				return false
			}
			seen[row.uri()] = true
		}
	}
	return true
}

func readFriendPicks(path string) (friendPicksStore, error) {
	var data friendPicksStore
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return friendPicksStore{Version: 1, Friends: make(map[string][]friendPick)}, nil
	}
	if err != nil {
		return data, err
	}
	if !info.Mode().IsRegular() || info.Size() > friendPickFileLimit {
		return data, errFriendPickData
	}
	f, err := os.Open(path)
	if err != nil {
		return data, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, friendPickFileLimit+1))
	if err != nil {
		return data, err
	}
	if len(raw) > friendPickFileLimit || !utf8.Valid(raw) {
		return data, errFriendPickData
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&data); err != nil {
		return friendPicksStore{}, err
	}
	if !data.valid() || d.Decode(new(any)) != io.EOF {
		return friendPicksStore{}, errFriendPickData
	}
	if data.Friends == nil {
		data.Friends = make(map[string][]friendPick)
	}
	return data, nil
}

func changeFriendPicks(path string, mutate func(*friendPicksStore) error) (friendPicksStore, error) {
	data, err := readFriendPicks(path)
	if err != nil {
		return data, err
	}
	if err := mutate(&data); err != nil {
		return friendPicksStore{}, err
	}
	if !data.valid() {
		return friendPicksStore{}, errFriendPickData
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return friendPicksStore{}, err
	}
	if len(raw) > friendPickFileLimit {
		return friendPicksStore{}, errFriendPickFull
	}
	if err := writeFriendPicksFile(path, raw); err != nil {
		return friendPicksStore{}, err
	}
	return data, nil
}

func (data *friendPicksStore) add(friend string, pick friendPick) error {
	if !validFriendID(friend) || !pick.valid() {
		return errFriendPickData
	}
	rows := data.Friends[friend]
	if slices.ContainsFunc(rows, func(row friendPick) bool { return row.uri() == pick.uri() }) {
		return errFriendPickDuplicate
	}
	count := 0
	for _, items := range data.Friends {
		count += len(items)
	}
	if len(rows) >= friendPicksPerFriend || count >= friendPickLimit {
		return errFriendPickFull // Don't evict an existing link or its note.
	}
	data.Friends[friend] = slices.Insert(rows, 0, pick)
	return nil
}

func (data *friendPicksStore) remove(friend string, pick friendPick) error {
	rows := data.Friends[friend]
	i := slices.IndexFunc(rows, func(candidate friendPick) bool { return candidate.uri() == pick.uri() })
	if i < 0 {
		return errFriendPickData
	}
	rows = slices.Delete(rows, i, i+1)
	if len(rows) == 0 {
		delete(data.Friends, friend)
	} else {
		data.Friends[friend] = rows
	}
	return nil
}
