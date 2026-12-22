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
