package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// LyricsPlus retrieves timed lyrics for an exact title and artist query.
func LyricsPlus(t Track) (string, string, error) {
	if !lrclibAsks(t) {
		return "", "", nil
	}
	query := url.Values{
		"title": {t.Name}, "artist": {t.Artists[0].Name}, "album": {t.Album.Name},
		"duration": {strconv.FormatFloat(t.Length().Seconds(), 'f', 3, 64)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://lyricsplus.binimum.org/v2/lyrics/get?"+query.Encode(), nil)
	if err != nil {
		return "", "", nil
	}
	req.Header.Set("X-Client-Package", "BetterSpot")
	res, err := Client.Do(req)
	if err != nil {
		return "", "", nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", "", nil
	}
	return lyricsPlusResult(io.LimitReader(res.Body, 512<<10), t.Length())
}

func lyricsPlusResult(body io.Reader, duration time.Duration) (string, string, error) {
	var result struct {
		Type  string `json:"type"`
		Lines []struct {
			At   *int64 `json:"time"`
			Text string `json:"text"`
		} `json:"lyrics"`
	}
	if err := json.NewDecoder(body).Decode(&result); err != nil {
		return "", "", nil
	}
	timed := strings.EqualFold(result.Type, "word") || strings.EqualFold(result.Type, "line")
	var synced, plain strings.Builder
	for _, line := range result.Lines {
		text := strings.Join(strings.Fields(line.Text), " ")
		if text == "" {
			continue
		}
		plain.WriteString(text + "\n")
		if !timed || line.At == nil || *line.At < 0 || (duration > 0 && *line.At > (duration+5*time.Second).Milliseconds()) {
			continue
		}
		ms := *line.At
		fmt.Fprintf(&synced, "[%02d:%02d.%03d]%s\n", ms/60000, ms/1000%60, ms%1000, text)
	}
	return synced.String(), plain.String(), nil
}
