package app

import (
	"testing"

	"vinyl/internal/l10n"
)

func TestVyneroBrandNamesPreservePrivateIdentity(t *testing.T) {
	for _, tc := range []struct {
		preview          bool
		display, storage string
	}{
		{false, "Vynero", "Vinyl Lyrics"},
		{true, "Vynero Preview", "SpotVerse Preview"},
	} {
		display, storage := runtimeAppNames(tc.preview)
		if display != tc.display || storage != tc.storage {
			t.Fatalf("preview=%t display=%q storage=%q", tc.preview, display, storage)
		}
	}
	for _, tc := range []struct{ lang, brand string }{{"en", "Vynero"}, {"ar", "ڤاينيرو"}, {"it", "Vynero"}, {"ja", "Vynero"}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			if got := l10n.T("Vynero"); got != tc.brand {
				t.Fatalf("brand = %q, want %q", got, tc.brand)
			}
		})
	}
}

// The official build can explicitly reuse the isolated Preview profile in
// place; the default normal storage, title and release label stay distinct.
func TestOfficialReusePreviewProfile(t *testing.T) {
	old, oldReuse := PrivatePreview, ReusePreviewProfile
	t.Cleanup(func() { PrivatePreview, ReusePreviewProfile = old, oldReuse })
	PrivatePreview = false
	ReusePreviewProfile = false
	if display, storage := runtimeAppNames(false); display != "Vynero" || storage != "Vinyl Lyrics" || previewUtilitiesEnabled() {
		t.Fatal("normal profile changed")
	}
	ReusePreviewProfile = true
	if display, storage := runtimeAppNames(false); display != "Vynero" || storage != "SpotVerse Preview" || !previewUtilitiesEnabled() {
		t.Fatal("official existing-preview profile lost identity or utility availability")
	}
	if appVersion() != releaseVersion {
		t.Fatal("official existing-preview profile still labeled preview")
	}
	PrivatePreview = true
	if display, storage := runtimeAppNames(true); display != "Vynero Preview" || storage != "SpotVerse Preview" || appVersion() != "Preview" {
		t.Fatal("original preview identity changed")
	}
}

func TestLocalCandidateVersionPreservesProfile(t *testing.T) {
	old, oldPrivate, oldReuse := LocalCandidate, PrivatePreview, ReusePreviewProfile
	t.Cleanup(func() { LocalCandidate, PrivatePreview, ReusePreviewProfile = old, oldPrivate, oldReuse })
	testLanguage(t, "en")
	LocalCandidate, PrivatePreview, ReusePreviewProfile = "1", false, true
	if got := appVersion(); got != releaseVersion+" · "+l10n.T("Local preview") {
		t.Fatalf("candidate label = %q", got)
	}
	if display, storage := runtimeAppNames(false); display != "Vynero" || storage != "SpotVerse Preview" {
		t.Fatal("candidate changed the existing profile")
	}
	LocalCandidate = "2"
	if got := appVersion(); got != releaseVersion+" · "+l10n.T("Local preview")+" 2" {
		t.Fatalf("second candidate label = %q", got)
	}
	LocalCandidate = "3"
	if got := appVersion(); got != releaseVersion+" · "+l10n.T("Local preview")+" 3" {
		t.Fatalf("third candidate label = %q", got)
	}
	LocalCandidate = "4"
	if got := appVersion(); got != releaseVersion+" · "+l10n.T("Local preview")+" 4" {
		t.Fatalf("fourth candidate label = %q", got)
	}
	LocalCandidate = "5"
	if got := appVersion(); got != releaseVersion+" · "+l10n.T("Local preview")+" 5" {
		t.Fatalf("fifth candidate label = %q", got)
	}
	LocalCandidate = "6"
	if got := appVersion(); got != releaseVersion+" · "+l10n.T("Local preview")+" 6" {
		t.Fatalf("sixth candidate label = %q", got)
	}
	LocalCandidate = "7"
	if got := appVersion(); got != releaseVersion+" · "+l10n.T("Local preview")+" 7" {
		t.Fatalf("seventh candidate label = %q", got)
	}
}
