package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// A separate sidecar preserves the shared playlist file format even when
// the old executable reads the same account. Only manually entered names
// are written, never play times, remote data or authentication material.
type friendListenLinks struct {
	Version  int               `json:"version"`
	Profiles map[string]string `json:"profiles"`
}

const friendListenLinksLimit = 64 << 10

var (
	errFriendListenLinks  = errors.New("invalid or unsupported public friend link data")
	friendListenLinksPath = func(account string) (string, error) {
		if strings.TrimSpace(account) == "" {
			return "", errFriendListenLinks
		}
		return playedPath("friend-listenbrainz-" + strings.TrimPrefix(friendPicksFilename(account), "friend-picks-"))
	}
)

func (s friendListenLinks) valid() bool {
	if s.Version != 1 || len(s.Profiles) > maxFriendShortcuts {
		return false
	}
	for friend, username := range s.Profiles {
		if !validFriendID(friend) || !validListenBrainzUsername(username) {
			return false
		}
	}
	return true
}

func readFriendListenLinks(path string) (friendListenLinks, error) {
	empty := friendListenLinks{Version: 1, Profiles: make(map[string]string)}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return empty, nil
	}
	if err != nil {
		return empty, err
	}
	if !info.Mode().IsRegular() || info.Size() > friendListenLinksLimit {
		return empty, errFriendListenLinks
	}
	f, err := os.Open(path)
	if err != nil {
		return empty, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, friendListenLinksLimit+1))
	if err != nil || len(raw) > friendListenLinksLimit || !utf8.Valid(raw) {
		return empty, errFriendListenLinks
	}
	var data friendListenLinks
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&data) != nil || d.Decode(new(any)) != io.EOF || !data.valid() {
		return empty, errFriendListenLinks
	}
	if data.Profiles == nil {
		data.Profiles = make(map[string]string)
	}
	return data, nil
}

func changeFriendListenLink(path, friend, username string) error {
	if !validFriendID(friend) || (username != "" && !validListenBrainzUsername(username)) {
		return errFriendListenLinks
	}
	data, err := readFriendListenLinks(path)
	if err != nil || data.Profiles[friend] == username {
		return err
	}
	if username == "" {
		delete(data.Profiles, friend)
	} else {
		data.Profiles[friend] = username
	}
	if !data.valid() {
		return errFriendListenLinks
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if len(raw) > friendListenLinksLimit {
		return errFriendListenLinks
	}
	return writeAtomic(path, raw)
}
