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
	"time"
	"unicode"
	"unicode/utf8"

	"vinyl/internal/spotify"
)

const (
	trackMomentLabelLimit   = 48
	trackMomentTrackLimit   = 32
	trackMomentProfileLimit = 2048
	trackMomentFileLimit    = 1024 * 1024
	trackMomentMaximum      = 7 * 24 * time.Hour
)

var (
	errTrackMomentDuplicate = errors.New("track moment already exists near this time")
	errTrackMomentFull      = errors.New("track moments storage is full")
	errTrackMomentInvalid   = errors.New("track moment is invalid")
)

type trackMoment struct {
	AtMS  int64  `json:"at_ms"`
	Label string `json:"label,omitempty"`
}

type trackMomentFile struct {
	Version int                      `json:"version"`
	Tracks  map[string][]trackMoment `json:"tracks"`
}

func trackMomentsName(account string) string {
	sum := sha256.Sum256([]byte("SpotVerse/TrackMoments/v1/" + account))
	return fmt.Sprintf("track-moments-v1-%x.json", sum)
}

// The file belongs to this Spotify profile on this installation, and its
// pathname never uses profile text directly. Tests substitute a fake store.
var trackMomentsPath = func(account string) (string, error) {
	if strings.TrimSpace(account) == "" {
		return "", errTrackMomentInvalid
	}
	return playedPath(trackMomentsName(account))
}

func trackMomentsKey(tr *spotify.Track) string {
	if tr == nil {
		return ""
	}
	if !tr.Episode && tr.LinkedFrom != "" {
		uri := tr.LinkedFrom
		if !strings.HasPrefix(uri, "spotify:") {
			uri = "spotify:track:" + uri
		}
		if strings.HasPrefix(uri, "spotify:track:") && validMomentURI(uri) {
			return uri
		}
	}
	if key := tr.URI(); validMomentURI(key) {
		return key
	}
	return ""
}

func validMomentURI(uri string) bool {
	id, ok := strings.CutPrefix(uri, "spotify:track:")
	if !ok {
		id, ok = strings.CutPrefix(uri, "spotify:episode:")
	}
	return ok && len(id) > 0 && len(id) <= 64 && !strings.ContainsFunc(id, func(r rune) bool {
		return !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9')
	})
}

func validTrackMoment(m trackMoment) bool {
	return m.AtMS >= 0 && m.AtMS < trackMomentMaximum.Milliseconds() &&
		utf8.ValidString(m.Label) && utf8.RuneCountInString(m.Label) <= trackMomentLabelLimit &&
		!strings.ContainsFunc(m.Label, func(r rune) bool {
			return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
				r >= '\u202A' && r <= '\u202E' || r >= '\u2066' && r <= '\u2069'
		})
}

func readTrackMoments(path string) (trackMomentFile, error) {
	var data trackMomentFile
	fi, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return trackMomentFile{Version: 1, Tracks: map[string][]trackMoment{}}, nil
	}
	if err != nil {
		return trackMomentFile{}, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > trackMomentFileLimit {
		return trackMomentFile{}, errTrackMomentInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return trackMomentFile{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, trackMomentFileLimit+1))
	if err != nil {
		return trackMomentFile{}, err
	}
	if len(b) > trackMomentFileLimit || !utf8.Valid(b) {
		return trackMomentFile{}, errTrackMomentInvalid
	}
	// An unknown schema or corrupt file is kept intact; never replace it
	// with a new empty bookmark list after a load error.
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		return trackMomentFile{}, err
	}
	if data.Version != 1 || decoder.Decode(new(any)) != io.EOF {
		return trackMomentFile{}, errTrackMomentInvalid
	}
	for uri, rows := range data.Tracks {
		if !validMomentURI(uri) {
			return trackMomentFile{}, errTrackMomentInvalid
		}
		seen := map[int64]bool{}
		for _, row := range rows {
			if !validTrackMoment(row) || seen[row.AtMS] {
				return trackMomentFile{}, errTrackMomentInvalid
			}
			seen[row.AtMS] = true
		}
	}
	if data.Tracks == nil {
		data.Tracks = map[string][]trackMoment{}
	}
	return data, nil
}

func (f *trackMomentFile) add(key string, item trackMoment) error {
	if !validMomentURI(key) || !validTrackMoment(item) {
		return errTrackMomentInvalid
	}
	rows := f.Tracks[key]
	for _, row := range rows {
		if item.AtMS-row.AtMS > -1000 && item.AtMS-row.AtMS < 1000 {
			return errTrackMomentDuplicate
		}
	}
	count := 0
	for _, items := range f.Tracks {
		count += len(items)
	}
	if len(rows) >= trackMomentTrackLimit || count >= trackMomentProfileLimit {
		return errTrackMomentFull // Do not evict anyone's bookmarks.
	}
	rows = append(rows, item)
	slices.SortFunc(rows, func(a, b trackMoment) int {
		if a.AtMS < b.AtMS {
			return -1
		}
		if a.AtMS > b.AtMS {
			return 1
		}
		return 0
	})
	f.Tracks[key] = rows
	return nil
}

func (f *trackMomentFile) remove(key string, item trackMoment) bool {
	rows := f.Tracks[key]
	at := slices.Index(rows, item)
	if at < 0 {
		return false
	}
	rows = slices.Delete(rows, at, at+1)
	if len(rows) == 0 {
		delete(f.Tracks, key)
	} else {
		f.Tracks[key] = rows
	}
	return true
}

// Read the latest snapshot on each deliberate edit, not on paints. Closing
// the panel or simply listening does not create any file.
func updateTrackMoments(path string, mutate func(*trackMomentFile) error) (trackMomentFile, error) {
	f, err := readTrackMoments(path)
	if err != nil {
		return trackMomentFile{}, err
	}
	if err = mutate(&f); err != nil {
		return f, err
	}
	b, err := json.Marshal(f)
	if err != nil {
		return f, err
	}
	if len(b) > trackMomentFileLimit || !utf8.Valid(b) {
		return f, errTrackMomentFull
	}
	if err = writeAtomic(path, b); err != nil {
		return trackMomentFile{}, err
	}
	return f, nil
}
