package player

import (
	"strings"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// stripLyricsIntro removes only the contiguous provider metadata header, not
// sung lines, from the presentation copy. Never use language or a title match
// alone to decide a line is metadata.
func stripLyricsIntro(track spotify.Track, lines []lyrics.Line) []lyrics.Line {
	if track.Episode || len(lines) == 0 {
		return lines
	}
	for i, line := range lines {
		if explicitLyricMetadata(track, line.Text) {
			continue
		}
		nextMetadata := i+1 < len(lines) && explicitLyricMetadata(track, lines[i+1].Text)
		if nextMetadata && introMatch(line.Text, track.Name) {
			continue
		}
		if (nextMetadata || (!line.Unsynced && line.At == 0)) && introTitleArtist(track, line.Text) {
			continue
		}
		// Stop at the first unclassified line. A later credit-looking string
		// may be a lyric, and its time and words must remain untouched.
		return lines[i:]
	}
	return nil
}

func introText(s string) string {
	return strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(s), "\ufeff")), " ")
}

func introMatch(a, b string) bool {
	a, b = introText(a), introText(b)
	return a != "" && b != "" && strings.EqualFold(a, b)
}

func introArtists(track spotify.Track) []string {
	names := []string{track.ArtistNames()}
	for _, artist := range track.Artists {
		names = append(names, artist.Name)
	}
	return names
}

// A title/artist header is recognized only by the actual track and artist
// names and a conventional delimiter; punctuation is not ignored.
func introTitleArtist(track spotify.Track, text string) bool {
	if introText(track.Name) == "" {
		return false
	}
	for _, name := range introArtists(track) {
		if introText(name) == "" {
			continue
		}
		for _, separator := range []string{" - ", " – ", " — "} {
			if introMatch(text, track.Name+separator+name) || introMatch(text, name+separator+track.Name) {
				return true
			}
		}
	}
	return false
}

// Unlike the loose credit detector used for quiet intervals, remove only
// exact, explicitly labeled metadata. Ordinary phrases containing a colon
// are lyrics, even when they begin with a word used in a credit label.
func explicitLyricMetadata(track spotify.Track, text string) bool {
	text = introText(text)
	bracket := strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]")
	if bracket {
		text = text[1 : len(text)-1]
		if strings.ContainsAny(text, "[]") {
			return false
		}
	}
	colon := strings.IndexAny(text, ":：")
	if colon <= 0 {
		return false
	}
	head := strings.ToLower(strings.TrimSpace(text[:colon]))
	value := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(text[colon:], ":"), "："))
	if value == "" {
		return false
	}
	if bracket {
		switch head {
		case "ti", "ar", "al", "au", "by", "offset", "re", "ve", "length":
			return true
		}
	}
	switch head {
	case "title", "song title", "track title", "歌曲名", "歌名", "歌曲名稱", "歌曲名称":
		return introMatch(value, track.Name)
	case "artist", "performed by", "歌手", "艺人", "藝人", "演唱":
		for _, name := range introArtists(track) {
			if introMatch(value, name) {
				return true
			}
		}
	case "作词", "作詞", "作曲", "编曲", "編曲", "词", "詞", "曲",
		"制作", "製作", "制作人", "製作人", "监制", "監製", "混音",
		"录音", "錄音", "母带", "母帶", "和声", "和聲", "吉他", "贝斯", "貝斯",
		"键盘", "鍵盤", "弦乐", "弦樂", "出品", "发行", "發行", "op", "sp",
		"lyrics", "music", "composer", "arranger", "producer", "lyrics by",
		"music by", "written by", "composed by":
		return true
	}
	return false
}
