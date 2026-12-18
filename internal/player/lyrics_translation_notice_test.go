package player

import (
	"testing"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// Status remains actionable while no translation exists, then disappears
// even if another line is still being translated.
func TestLyricsTranslationNoticeOnlyWhenMissing(t *testing.T) {
	p := Player{track: &spotify.Track{}, lyricsLoaded: true, lyrics: []lyrics.Line{{Text: "Original"}}, lyricsOptions: LyricsOptions{Language: "ar"}}
	if got := p.LyricsTranslationStatus(); got != "No translation returned for this song." {
		t.Fatalf("unavailable status %q", got)
	}
	p.lyricsTranslating = true
	if got := p.LyricsTranslationStatus(); got != "Translating lyrics." {
		t.Fatalf("pending status %q", got)
	}
	p.lyrics[0].Translation = "ترجمة"
	if got := p.LyricsTranslationStatus(); got != "" {
		t.Fatalf("a visible translation left status %q", got)
	}
	p.lyrics[0].Translation = ""
	p.lyricsOptions.Language = "off"
	if got := p.LyricsTranslationStatus(); got != "" {
		t.Fatalf("disabled translation left status %q", got)
	}
}
