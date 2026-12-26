package app

import (
	"context"
	"testing"
	"vinyl/internal/player"
)

// The explicitly installed engine is optional and its language choice is separate.
func TestM2MOnlySelectsReadyModel(t *testing.T) {
	if !bundledTranslationSupported {
		t.Skip("Windows-only engine")
	}
	s := defaultSettings()
	s.LyricsEngine = "m2m"
	s.LyricsSourceLanguage = "ja"
	if got := s.lyricsOptions(); got.Endpoint != player.BundledTranslationURL || got.SourceLanguage != "" {
		t.Fatal(got)
	}
	s.m2mInstalled = true
	s.LyricsEngine = ""
	if got := s.lyricsOptions(); got.Endpoint != player.BundledTranslationURL {
		t.Fatal("downloading should not activate M2M")
	}
	s.LyricsEngine = "m2m"
	if got := s.lyricsOptions(); got.Endpoint != player.M2MTranslationURL || got.SourceLanguage != "ja" {
		t.Fatal(got)
	}
	s.LyricsEngine = "argos"
	if got := s.lyricsOptions(); got.Endpoint != player.BundledTranslationURL || got.SourceLanguage != "" {
		t.Fatal(got)
	}
}

// All 100 built-in model languages are selectable, including previously absent ones.
func TestM2MOffersAllLanguageCodes(t *testing.T) {
	codes, labels := m2mLanguageOptions("", "Auto")
	if len(codes) != 101 || len(labels) != 101 {
		t.Fatalf("expected 100 languages plus Auto, received %d", len(codes)-1)
	}
	seen := map[string]bool{}
	for _, code := range codes {
		if seen[code] {
			t.Fatalf("duplicate language %q", code)
		}
		seen[code] = true
	}
	for _, code := range []string{"ar", "en", "fr", "he", "zh", "it", "ja", "ko", "ru", "id"} {
		if !seen[code] {
			t.Fatalf("missing language %q", code)
		}
	}
}

// Switching engines cancels an already warmed worker rather than reusing it for the other port.
func TestM2MEngineSwitchReapsPreviousWorker(t *testing.T) {
	if !bundledTranslationSupported {
		t.Skip("Windows-only engine")
	}
	a, _, _ := playingApp()
	a.settings.LyricsLanguage = "ar"
	a.settings.m2mInstalled = true
	a.settings.LyricsEngine = "m2m"
	a.desk = &desk{a: a, shown: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.translationLifecycle = &bundledTranslationLifecycle{ready: true, cycle: &translationCycle{cancel: cancel}}
	a.syncTranslationDemand()
	if ctx.Err() != context.Canceled || a.translationLifecycle.ready {
		t.Fatal("the previous translation engine survived the switch")
	}
}
