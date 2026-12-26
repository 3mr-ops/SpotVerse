package player

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"vinyl/internal/lyrics"
)

var translationClient = &http.Client{Timeout: 15 * time.Second}
var bundledTranslationClient = offlineTranslationHTTPClient(45 * time.Second)

const BundledTranslationPort = "17866"
const BundledTranslationURL = "http://127.0.0.1:" + BundledTranslationPort
const M2MTranslationPort = "17867"
const M2MTranslationURL = "http://127.0.0.1:" + M2MTranslationPort

var m2mTranslationClient = offlineTranslationHTTPClient(2 * time.Minute)

// Managed offline engines may only send lyrics to the exact local worker.
// Never use a proxy or follow a local server's redirect.
func offlineTranslationHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		Transport:     &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// TranslateLines adds translated text to a track's lyrics without altering timing.
func (o LyricsOptions) TranslateLines(lines []lyrics.Line) {
	o.translateLinesContext(context.Background(), lines)
}

func (o LyricsOptions) translateLinesContext(ctx context.Context, lines []lyrics.Line) {
	if ctx.Err() != nil {
		return
	}
	m2m := strings.TrimRight(strings.TrimSpace(o.Endpoint), "/") == M2MTranslationURL
	fixed := make([]bool, len(lines))
	if o.Language == "ar" {
		for i := range lines {
			if text := capesTranslation(lines[i].Text); text != "" {
				lines[i].Translation, fixed[i] = text, true
			} else if i+1 < len(lines) && capesTranslation(lines[i].Text+" "+lines[i+1].Text) != "" {
				lines[i].Translation, fixed[i] = capeArabic, true
				lines[i+1].Translation, fixed[i+1] = savingArabic, true
			}
		}
	}
	endpoint, err := url.Parse(strings.TrimSpace(o.Endpoint))
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") || len(lines) == 0 {
		return
	}
	text := make([]string, 0, len(lines))
	ends := make([]int, len(lines))
	bodies := make([]string, len(lines))
	adlibs := make([]string, len(lines))
	for i, line := range lines {
		if fixed[i] {
			ends[i] = len(text)
			continue
		}
		if standaloneAdlib.MatchString(line.Text) {
			fixed[i], lines[i].Translation = true, ""
			ends[i] = len(text)
			continue
		}
		body := line.Text
		if o.Language == "ar" {
			body, adlibs[i] = splitArabicVocalAdlib(body)
		}
		bodies[i] = body
		input := body
		if !m2m && o.Language == "ar" {
			input = arabicLyricInput(input)
		}
		if !m2m && o.Language == "en" {
			input = englishLyricInput(input)
		}
		// The offline model can drop one of two clauses in a long lyric.
		// Translate an explicit clause break separately, then rejoin the result.
		if !m2m && o.Language == "en" && strings.Contains(input, "؛") {
			for _, part := range strings.Split(input, "؛") {
				if part = strings.TrimSpace(part); part != "" {
					text = append(text, part)
				}
			}
		} else {
			text = append(text, input)
		}
		ends[i] = len(text)
	}
	if len(text) == 0 {
		return
	}
	source, key := "auto", os.Getenv("MYSPOTIFY_LIBRETRANSLATE_KEY")
	bundled := endpoint.Scheme == "http" && endpoint.Host == "127.0.0.1:"+BundledTranslationPort
	if m2m || bundled {
		key = ""
	}
	if m2m {
		if o.SourceLanguage != "" {
			source = o.SourceLanguage
		}
	}
	body, err := json.Marshal(struct {
		Text   []string `json:"q"`
		Source string   `json:"source"`
		Target string   `json:"target"`
		Format string   `json:"format"`
		APIKey string   `json:"api_key,omitempty"`
	}{text, source, o.Language, "text", key})
	if err != nil {
		return
	}
	endpoint.Path = strings.TrimRight(endpoint.Path, "/")
	if !strings.HasSuffix(endpoint.Path, "/translate") {
		endpoint.Path += "/translate"
	}
	client := translationClient
	if m2m {
		client = m2mTranslationClient
	}
	if bundled {
		// A full song can take longer on the first offline request, especially
		// when the server loads two models for a translation through English.
		client = bundledTranslationClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("lyrics: translation request failed")
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("lyrics: translation server returned HTTP %d", resp.StatusCode)
		return
	}
	var result struct {
		Text []string `json:"translatedText"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&result); err != nil || len(result.Text) != len(text) {
		log.Printf("lyrics: invalid translation response")
		return
	}
	start := 0
	for i, end := range ends {
		if fixed[i] {
			continue
		}
		var translation strings.Builder
		for _, part := range result.Text[start:end] {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if translation.Len() > 0 {
				last := translation.String()[translation.Len()-1]
				if !strings.ContainsRune(".!?,;:", rune(last)) {
					translation.WriteByte('.')
				}
				translation.WriteByte(' ')
			}
			translation.WriteString(part)
		}
		translated := translation.String()
		start = end
		if o.Language == "ar" && strings.TrimSpace(translated) != "" && translated != bodies[i] {
			translated = colloquialArabic(bodies[i], translated) + adlibs[i]
		}
		if translated = strings.TrimSpace(translated); translated != lines[i].Text && translated != bodies[i] {
			lines[i].Translation = translated
		}
	}
}
