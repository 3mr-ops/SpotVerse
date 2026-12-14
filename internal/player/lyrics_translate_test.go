package player

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"vinyl/internal/lyrics"
)

// Translation matches returned lines by index and leaves the original timing intact.
func TestLyricsTranslationPreservesLines(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Text   []string `json:"q"`
			Source string   `json:"source"`
			Target string   `json:"target"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			r.Method != http.MethodPost || r.URL.Path != "/translate" ||
			request.Source != "auto" || request.Target != "ar" ||
			!slices.Equal(request.Text, []string{"Hello", "Good morning"}) {
			http.Error(w, "unexpected translation request", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"translatedText":["مرحبًا","صباح الخير"]}`)
	}))
	defer server.Close()
	lines := []lyrics.Line{{Text: "Hello", At: time.Second}, {Text: "Good morning", At: 2 * time.Second}}
	(LyricsOptions{Language: "ar", Endpoint: server.URL}).TranslateLines(lines)
	if lines[0].Translation != "مرحبًا" || lines[1].Translation != "صباح الخير" ||
		lines[0].Text != "Hello" || lines[1].At != 2*time.Second {
		t.Fatalf("unexpected translated lines: %+v", lines)
	}
}

// A response with a missing line leaves every lyric available in its original form.
func TestLyricsTranslationRejectsPartialResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"translatedText":["مرحبًا"]}`)
	}))
	defer server.Close()
	lines := []lyrics.Line{{Text: "Hello"}, {Text: "Good morning"}}
	(LyricsOptions{Language: "ar", Endpoint: server.URL}).TranslateLines(lines)
	if lines[0].Translation != "" || lines[1].Translation != "" {
		t.Fatalf("partial translation was applied: %+v", lines)
	}
}

// Egyptian normalization and clause splitting keep the source line and its timing intact.
func TestEgyptianLyricsInEnglish(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Text   []string `json:"q"`
			Target string   `json:"target"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Target != "en" ||
			!slices.Equal(request.Text, []string{"من الواضح أنني لم أنم", "توجد أنفاق تحت عيني", "لست واحدا منهم، لا أحبهم"}) {
			http.Error(w, "unexpected translation input", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"translatedText":["Obviously I didn't sleep","There are tunnels under my eyes.","I'm not one of them. I don't like them."]}`)
	}))
	defer server.Close()
	original := "باين عليّ إني ما نمتش تحت عيني أنفاق"
	lines := []lyrics.Line{{Text: original, At: 4 * time.Second}, {Text: "مش منهم، مش بحبهم", At: 7 * time.Second}}
	(LyricsOptions{Language: "en", Endpoint: server.URL}).TranslateLines(lines)
	if lines[0].Text != original || lines[0].At != 4*time.Second ||
		lines[0].Translation != "Obviously I didn't sleep. There are tunnels under my eyes." ||
		lines[1].Translation != "I'm not one of them. I don't like them." {
		t.Fatalf("unexpected translations: %+v", lines)
	}
}

// Provider punctuation and line breaks cannot send the capes lyric through the literal model.
func TestArabicCapesBeforeProviderTranslation(t *testing.T) {
	options := LyricsOptions{Language: "ar"}
	full := []lyrics.Line{{Text: "But I don’t wear capes (yeah) — I ain’t savin’ hoes!"}}
	options.TranslateLines(full)
	if full[0].Translation != capeArabic+"، "+savingArabic {
		t.Fatalf("single line: %q", full[0].Translation)
	}
	split := []lyrics.Line{{Text: "But I don't wear capes,"}, {Text: "I ain't saving hoes (yeah)"}}
	options.TranslateLines(split)
	if split[0].Translation != capeArabic || split[1].Translation != savingArabic {
		t.Fatalf("split lines: %+v", split)
	}
}

// Filler vocals stay separate while contextual slang goes through as its intended meaning.
func TestArabicTranslationSeparatesAdlibsAndContextualSlang(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Text []string `json:"q"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
			!slices.Equal(req.Text, []string{"I have diamonds I am wearing!", "We jumped into the crowd dancing wildly near the stage"}) {
			t.Errorf("unexpected translation input: %q, %v", req.Text, err)
			http.Error(w, "unexpected input", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"translatedText":["لابس ألماس!","نطّينا بين الناس اللي عم ترقص قدّام المسرح"]}`)
	}))
	defer server.Close()
	lines := []lyrics.Line{
		{Text: "I have ice on me (yeah, oh)!", At: time.Second},
		{Text: "(yeah)"},
		{Text: "We jumped into the moshpit"},
	}
	(LyricsOptions{Language: "ar", Endpoint: server.URL}).TranslateLines(lines)
	if lines[0].Translation != "لابس ألماس! (إيه، آه)" || lines[0].At != time.Second ||
		lines[1].Translation != "" || lines[2].Translation != "نطّينا بين الناس اللي عم ترقص قدّام المسرح" {
		t.Fatalf("unexpected translations: %+v", lines)
	}
}
