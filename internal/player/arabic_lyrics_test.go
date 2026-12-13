package player

import (
	"strings"
	"testing"
)

func TestArabicApologyKeepsSpeakerGenderUnspecified(t *testing.T) {
	if got := colloquialArabic("Oh, and I'm so sorry", "آه، وأنا آسفة"); got != "آه، وأعتذر بشدّة" {
		t.Errorf("first-person apology: %q", got)
	}
	if got := colloquialArabic("She is sorry", "إنها آسفة"); got != "إنها آسفة" {
		t.Errorf("third-person apology: %q", got)
	}
}

func TestArabicRapSlangPreservesMeaning(t *testing.T) {
	tests := []struct {
		source string
		want   []string
	}{
		{"Yeah, double-D thottie tryna titty fuck me (Yeah-yeah, hey)", []string{"صدرها دبل دي", "بين نهودها", "إيه إيه"}},
		{"Double-D thottie tryna titty fuck me (Walkin' with nothin' but ice on me)", []string{"بين نهودها", "الألماس"}},
		{"Fakin' shit, yes, that boy a phony (Why you snitchin' and lyin'? You really police)", []string{"الولد مزيّف", "توشي وتكذب"}},
	}
	for _, tt := range tests {
		got := colloquialArabic(tt.source, "ترجمة حرفية")
		for _, want := range tt.want {
			if !strings.Contains(got, want) {
				t.Errorf("%q missing %q in %q", tt.source, want, got)
			}
		}
	}
}

// Arabic lyrics preserve the body slang and explicit ad-lib in the report.
func TestColloquialArabicLyric(t *testing.T) {
	got := colloquialArabic("She put her booty on me in the coupe (what the fuck?)", "لقد وضعت غنائمها علي في الكوخ")
	for _, word := range []string{"طيزها", "الكوبيه", "شو هالخرا؟"} {
		if !strings.Contains(got, word) {
			t.Errorf("translation lost %q: %q", word, got)
		}
	}
	if got := colloquialArabic("The pirates hid her booty.", "أخفى القراصنة غنائمها."); got != "أخفى القراصنة غنائمها." {
		t.Errorf("literal booty was replaced: %q", got)
	}
}

func TestArabicCapesAndCashSlang(t *testing.T) {
	if got := colloquialArabic("but i dont wear capes i aint saving hoes", "لكني لا ألبس الأصفاد، أنا لا أشرب"); !strings.Contains(got, "عبايات") && !strings.Contains(got, "عباية") && !strings.Contains(got, "رداء") {
		t.Errorf("capes line: %q", got)
	}
	if got := colloquialArabic("I'm counting racks", "أنا أعد رفوف"); !strings.Contains(got, "رزم مصاري") {
		t.Errorf("cash slang: %q", got)
	}
	if got := colloquialArabic("Put it on the racks", "حطّه على الرفوف"); got != "حطّه على الرفوف" {
		t.Errorf("literal racks: %q", got)
	}
}
