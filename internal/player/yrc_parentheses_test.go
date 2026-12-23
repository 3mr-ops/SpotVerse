package player

import (
	"reflect"
	"testing"
	"time"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestStripLyricsIntroPreservesParenthesizedHarmony(t *testing.T) {
	yrc := "[0,500](0,500,0)Producer: Synthetic writer\r\n" +
		"[1000,500](1000,500,0)(Echo)\r\n" +
		"[2000,1100](2000,600,0)Lead (2600,500,0)(Ah)\r\n"
	lines := lyrics.Build("", "[00:01.00]Harmony translation", yrc)
	if len(lines) != 3 || lines[1].Text != "(Echo)" || lines[2].Text != "Lead (Ah)" {
		t.Fatalf("parser omitted a lyric before intro filtering: %+v", lines)
	}
	got := stripLyricsIntro(spotify.Track{Name: "Synthetic track"}, lines)
	if !reflect.DeepEqual(got, lines[1:]) || len(got[0].Words) != 1 || got[0].Words[0].End != 1500*time.Millisecond || got[0].Translation != "Harmony translation" {
		t.Fatalf("intro filtering omitted or altered backing vocals: %+v", got)
	}
}
