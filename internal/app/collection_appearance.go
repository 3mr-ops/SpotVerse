package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

const appearancePrefix = "vynero-picture:"
const appearanceWordmarkPrefix = "vynero-title:"
const appearanceInputLimit int64 = 12 << 20
const appearanceStoreLimit = 1024

var errAppearance = errors.New("invalid local collection appearance")

// Only app-owned filenames and normalized images are kept; the source path never leaves the picker.
type collectionAppearance struct {
	Title       string          `json:"title,omitempty"`
	Picture     string          `json:"picture,omitempty"`
	Wordmark    string          `json:"wordmark,omitempty"`
	PhotoLayout artistPlacement `json:"photo_layout,omitzero"`
	TitleLayout artistPlacement `json:"title_layout,omitzero"`
}
type appearanceIndex map[string]collectionAppearance

func validAppearanceURI(uri string) bool {
	rest, ok := strings.CutPrefix(uri, "spotify:")
	kind, id, ok2 := strings.Cut(rest, ":")
	if !ok || !ok2 || (kind != "artist" && kind != "album") || len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
func appearanceKey(account, uri string) string {
	if account == "" || !validAppearanceURI(uri) {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte("Vynero/appearance/v1\x00"+account+"\x00"+uri)))
}
func validAppearanceTitle(s string) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= 120 && !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' || r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069'
	})
}
func appearanceDir(settingsPath string) string {
	if settingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(settingsPath), "collection-appearance")
}
func validHex64(s string) bool {
	if len(s) != 64 || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
func validPictureID(s string) bool {
	k, h, ok := strings.Cut(s, "-")
	return ok && validHex64(k) && validHex64(h)
}
func readAppearanceIndex(dir string) (appearanceIndex, error) {
	var index appearanceIndex
	if dir == "" {
		return nil, nil
	}
	raw, err := appearanceRead(dir, "index.json", 1<<20)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &index); err != nil || len(index) > appearanceStoreLimit {
		return nil, errAppearance
	}
	for k, o := range index {
		if !validHex64(k) || !validAppearanceTitle(o.Title) || !validAppearanceImage(k, o.Picture) || !validAppearanceImage(k, o.Wordmark) || !validArtistPlacement(o.PhotoLayout) || !validArtistPlacement(o.TitleLayout) {
			return nil, errAppearance
		}
	}
	return index, nil
}
func appearanceRead(dir, name string, limit int64) ([]byte, error) {
	if dir == "" {
		return nil, errAppearance
	}
	st, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, errAppearance
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	st, err = root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, errAppearance
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	now, err := f.Stat()
	if err != nil || !os.SameFile(st, now) {
		return nil, errAppearance
	}
	return boundedCoverBytes(f, limit)
}
func normalizeChosenPicture(path string) ([]byte, error) {
	return normalizeChosenAppearance(path, false)
}
func normalizeChosenWordmark(path string) ([]byte, error) {
	return normalizeChosenAppearance(path, true)
}
func normalizeChosenAppearance(path string, wordmark bool) ([]byte, error) {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return nil, errAppearance
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > appearanceInputLimit {
		return nil, errAppearance
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	now, err := f.Stat()
	if err != nil || !os.SameFile(st, now) {
		return nil, errAppearance
	}
	return normalizeAppearanceImage(f, wordmark)
}
func normalizeAppearancePicture(r io.Reader) ([]byte, error) {
	return normalizeAppearanceImage(r, false)
}
func normalizeAppearanceImage(r io.Reader, wordmark bool) ([]byte, error) {
	raw, err := boundedCoverBytes(r, appearanceInputLimit)
	if err != nil {
		return nil, err
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") || (wordmark && format != "png") || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 8192 || cfg.Height > 8192 || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
		return nil, errAppearance
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	original := img
	if small := downscale(img, 1400); small != nil {
		img = small
	}
	if wordmark {
		if _, visible := wordmarkColor(img); !visible {
			// With a very large transparent canvas a tiny but valid mark
			// can disappear while reducing to the bounded source size.
			// Retain every visible source pixel by trimming empty margins
			// only in this exceptional case; a blank original is rejected.
			_, ink, originalVisible := wordmarkDetails(original)
			if !originalVisible {
				return nil, errAppearance
			}
			b := original.Bounds()
			r := image.Rect(b.Min.X+int(math.Floor(float64(ink.X)*float64(b.Dx()))), b.Min.Y+int(math.Floor(float64(ink.Y)*float64(b.Dy()))), b.Min.X+int(math.Ceil(float64(ink.X+ink.W)*float64(b.Dx()))), b.Min.Y+int(math.Ceil(float64(ink.Y+ink.H)*float64(b.Dy())))).Intersect(b)
			if r.Empty() {
				return nil, errAppearance
			}
			clipped := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
			draw.Draw(clipped, clipped.Bounds(), original, r.Min, draw.Src)
			img = clipped
			if small := downscale(img, 1400); small != nil {
				img = small
			}
			if _, visible := wordmarkColor(img); !visible {
				return nil, errAppearance
			}
		}
	}
	var out bytes.Buffer
	if format == "png" {
		err = png.Encode(&out, img)
	} else {
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: 91})
	}
	if int64(out.Len()) > appearanceInputLimit {
		return nil, errAppearance
	}
	return out.Bytes(), err
}
func localAppearanceSource(source string) bool {
	return strings.HasPrefix(source, appearancePrefix) || strings.HasPrefix(source, appearanceWordmarkPrefix)
}
func validAppearanceImage(key, id string) bool {
	return id == "" || validPictureID(id) && strings.HasPrefix(id, key+"-")
}
func appearancePictureBytes(dir, source string) ([]byte, error) {
	prefix, suffix := appearancePrefix, ".img"
	if strings.HasPrefix(source, appearanceWordmarkPrefix) {
		prefix, suffix = appearanceWordmarkPrefix, ".wordmark.png"
	}
	id, ok := strings.CutPrefix(source, prefix)
	if !ok || !validPictureID(id) {
		return nil, errAppearance
	}
	raw, err := appearanceRead(dir, id+suffix, appearanceInputLimit)
	if err != nil {
		return nil, err
	}
	_, hash, _ := strings.Cut(id, "-")
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != hash {
		return nil, errAppearance
	}
	return raw, nil
}
func loadAppearanceArt(dir, sized, _ string) (*ui.Bitmap, image.Image, error) {
	url, _, _ := strings.Cut(sized, "#")
	raw, err := appearancePictureBytes(dir, url)
	if err != nil {
		return nil, nil, err
	}
	// A hand-edited index or local file must never feed an unbounded decoder.
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") || (strings.HasPrefix(url, appearanceWordmarkPrefix) && format != "png") || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 1400 || cfg.Height > 1400 {
		return nil, nil, errAppearance
	}
	if strings.HasPrefix(url, appearanceWordmarkPrefix) {
		img, decodeErr := png.Decode(bytes.NewReader(raw))
		if decodeErr != nil {
			return nil, nil, decodeErr
		}
		return ui.BitmapFromDecoded(img, raw), img, nil
	}
	var size int
	fmt.Sscanf(strings.TrimPrefix(sized, url), "#%d", &size)
	if size <= 0 {
		size = 640
	}
	return decodeArt(raw, min(size, 1400))
}
func (a *app) appearanceFor(uri string) collectionAppearance {
	if len(a.settings.appearances) == 0 {
		return collectionAppearance{}
	}
	account := a.playlistFolderAccount()
	if account == "" {
		return collectionAppearance{}
	}
	if a.appearanceScope != account {
		a.appearanceScope = account
		a.appearanceLookup = nil
	}
	if k, ok := a.appearanceLookup[uri]; ok {
		return a.settings.appearances[k]
	}
	k := appearanceKey(account, uri)
	if len(a.appearanceLookup) >= 512 || a.appearanceLookup == nil {
		a.appearanceLookup = make(map[string]string)
	}
	a.appearanceLookup[uri] = k
	return a.settings.appearances[k]
}
func (a *app) appearanceTitle(uri, original string) string {
	if o := a.appearanceFor(uri); o.Title != "" {
		return o.Title
	}
	return original
}
func (a *app) appearanceArt(uri, original string) string {
	if o := a.appearanceFor(uri); o.Picture != "" {
		source := appearancePrefix + o.Picture
		if a.art != nil {
			if a.art.appearanceDir == "" {
				a.art.appearanceDir = appearanceDir(a.settings.path)
			}
			if a.art.badAppearances[source] {
				return original
			}
		}
		return source
	}
	return original
}

// Returns a view copy on demand, never a provider/cache/playback model.
func (a *app) collectionAppearanceView(pl *spotify.Playlist) *spotify.Playlist {
	if pl == nil || len(a.settings.appearances) == 0 {
		return pl
	}
	title, pic := a.appearanceTitle(pl.ID, pl.Name), a.appearanceArt(pl.ID, pl.CoverURL)
	if title == pl.Name && pic == pl.CoverURL {
		return pl
	}
	d := *pl
	d.Name, d.CoverURL = title, pic
	return &d
}
func (a *app) saveAppearance(key string, o collectionAppearance, picture []byte) error {
	return a.saveAppearanceImages(key, o, picture, nil)
}
func (a *app) saveAppearanceImages(key string, o collectionAppearance, picture, wordmark []byte) error {
	dir := appearanceDir(a.settings.path)
	if !validHex64(key) || dir == "" || a.settings.appearanceProblem || !validAppearanceTitle(o.Title) || !validArtistPlacement(o.PhotoLayout) || !validArtistPlacement(o.TitleLayout) {
		return errAppearance
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() {
		return errAppearance
	}
	old := a.settings.appearances[key]
	next := maps.Clone(a.settings.appearances)
	if next == nil {
		next = appearanceIndex{}
	}
	if len(picture) > 0 {
		o.Picture = fmt.Sprintf("%s-%x", key, sha256.Sum256(picture))
	}
	if len(wordmark) > 0 {
		o.Wordmark = fmt.Sprintf("%s-%x", key, sha256.Sum256(wordmark))
	}
	if !validAppearanceImage(key, o.Picture) || !validAppearanceImage(key, o.Wordmark) ||
		(len(picture) == 0 && o.Picture != "" && o.Picture != old.Picture) || (len(wordmark) == 0 && o.Wordmark != "" && o.Wordmark != old.Wordmark) {
		return errAppearance
	}
	if o.Picture == "" {
		o.PhotoLayout = artistPlacement{}
	}
	if o.Wordmark == "" {
		o.TitleLayout = artistPlacement{}
	}
	if o.Title == "" && o.Picture == "" && o.Wordmark == "" {
		delete(next, key)
	} else {
		next[key] = o
	}
	if len(next) > appearanceStoreLimit {
		return errAppearance
	}
	b, err := json.Marshal(next)
	if err != nil || len(b) > 1<<20 {
		return errAppearance
	}
	// Stage independent files and commit the index last. A failed second write
	// must not lose an existing picture/title or leave a new unreferenced file.
	files := []struct {
		id, old, suffix string
		data            []byte
	}{
		{o.Picture, old.Picture, ".img", picture}, {o.Wordmark, old.Wordmark, ".wordmark.png", wordmark}}
	var created []string
	clean := func() {
		for _, path := range created {
			_ = os.Remove(path)
		}
	}
	for _, f := range files {
		if len(f.data) == 0 {
			continue
		}
		path := filepath.Join(dir, f.id+f.suffix)
		if err = writeAtomic(path, f.data); err != nil {
			clean()
			return err
		}
		if f.id != f.old {
			created = append(created, path)
		}
	}
	if err = writeAtomic(filepath.Join(dir, "index.json"), b); err != nil {
		clean()
		return err
	}
	a.settings.appearances = next
	for _, f := range files {
		if f.old != "" && f.old != f.id {
			_ = os.Remove(filepath.Join(dir, f.old+f.suffix))
		}
	}
	if a.art != nil {
		a.art.clearAppearanceFailures(appearancePrefix, o.Picture, old.Picture)
		a.art.clearAppearanceFailures(appearanceWordmarkPrefix, o.Wordmark, old.Wordmark)
	}
	return nil
}

func (c *artCache) clearAppearanceFailures(prefix, id, old string) {
	if id != "" && c.badAppearances[prefix+id] {
		for k, v := range c.art {
			if v.failed && strings.HasPrefix(k, prefix+id+"#") {
				c.drop(k)
			}
		}
	}
	delete(c.badAppearances, prefix+id)
	delete(c.badAppearances, prefix+old)
}
