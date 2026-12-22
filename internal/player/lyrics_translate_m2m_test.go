package player

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"vinyl/internal/lyrics"
)

type m2mRoundTrip func(*http.Request) (*http.Response, error)

func (f m2mRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The local model receives the actual chosen language pair, not a pivot or a remote API key.
func TestM2MTranslationUsesSelectedPairAndKeepsTiming(t *testing.T) {
	prev := m2mTranslationClient
	t.Cleanup(func() { m2mTranslationClient = prev })
	t.Setenv("MYSPOTIFY_LIBRETRANSLATE_KEY", "not-for-local-model")
	m2mTranslationClient = &http.Client{Transport: m2mRoundTrip(func(r *http.Request) (*http.Response, error) {
		var input struct {
			Text   []string `json:"q"`
			Source string   `json:"source"`
			Target string   `json:"target"`
			APIKey string   `json:"api_key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Fatal(err)
		}
		if len(input.Text) != 1 || input.Text[0] != "Malam ini" || input.Source != "id" || input.Target != "ja" || input.APIKey != "" || r.URL.String() != M2MTranslationURL+"/translate" {
			t.Fatalf("wrong local request: %+v %s", input, r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"translatedText":["Tonight"]}`))}, nil
	})}
	lines := []lyrics.Line{{Text: "Malam ini"}}
	(LyricsOptions{Endpoint: M2MTranslationURL, SourceLanguage: "id", Language: "ja"}).translateLinesContext(context.Background(), lines)
	if lines[0].Text != "Malam ini" || lines[0].Translation != "Tonight" {
		t.Fatal(lines)
	}
}

func TestManagedTranslationNeverForwardsThroughRedirect(t *testing.T) {
	t.Setenv("MYSPOTIFY_LIBRETRANSLATE_KEY", "not-for-offline-worker")
	for _, endpoint := range []string{BundledTranslationURL, M2MTranslationURL} {
		t.Run(endpoint, func(t *testing.T) {
			client := offlineTranslationHTTPClient(time.Second)
			requests := 0
			client.Transport = m2mRoundTrip(func(r *http.Request) (*http.Response, error) {
				requests++
				if requests != 1 || !strings.HasPrefix(r.URL.String(), endpoint) {
					t.Fatalf("offline translation followed %s", r.URL)
				}
				var input struct {
					APIKey string `json:"api_key"`
				}
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.APIKey != "" {
					t.Fatalf("offline credential forwarded: %v", err)
				}
				return &http.Response{StatusCode: 307, Header: http.Header{"Location": []string{"https://example.invalid/collect"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
			})
			if endpoint == M2MTranslationURL {
				previous := m2mTranslationClient
				m2mTranslationClient = client
				t.Cleanup(func() { m2mTranslationClient = previous })
			} else {
				previous := bundledTranslationClient
				bundledTranslationClient = client
				t.Cleanup(func() { bundledTranslationClient = previous })
			}
			lines := []lyrics.Line{{Text: "Synthetic lyrics."}}
			(LyricsOptions{Endpoint: endpoint, Language: "en"}).translateLinesContext(context.Background(), lines)
			if requests != 1 || lines[0].Translation != "" {
				t.Fatal("blocked offline redirect did not stay offline")
			}
		})
	}
}
