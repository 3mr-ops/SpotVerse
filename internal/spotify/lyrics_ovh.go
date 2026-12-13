package spotify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OVHLyrics is a last-resort plain-text lookup for an exact artist and title.
func OVHLyrics(t Track) (string, string, error) {
	if len(t.Artists) == 0 || t.Artists[0].Name == "" || t.Name == "" {
		return "", "", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	endpoint := "https://api.lyrics.ovh/v1/" + url.PathEscape(t.Artists[0].Name) + "/" + url.PathEscape(t.Name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", nil
	}
	res, err := Client.Do(req)
	if err != nil {
		return "", "", nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", "", nil
	}
	var result struct {
		Lyrics string `json:"lyrics"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 256<<10)).Decode(&result); err != nil {
		return "", "", nil
	}
	plain := strings.TrimSpace(result.Lyrics)
	if header, rest, ok := strings.Cut(plain, "\n"); ok && strings.HasPrefix(header, "Paroles de la chanson ") {
		plain = strings.TrimSpace(rest)
	}
	return "", plain, nil
}
