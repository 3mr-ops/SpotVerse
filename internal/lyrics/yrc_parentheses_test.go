package lyrics

import (
	"reflect"
	"testing"
	"time"
)

// Regression coverage for MySpotify PR #94, contributed by @vefose:
// https://github.com/margbug01/MySpotify/pull/94
func TestYRCParenthesizedWords(t *testing.T) {
	s := time.Millisecond
	yrc := "[4000,1500](4000,1500,0)(Echo)\r\n" +
		"[1000,3000](1000,500,0)Sing (1500,500,0)(Ooh (ah)) (2000,1000,0)again\r\n"
	lines := Build("", "[00:04.000]Echo translation", yrc)
	want := []Line{
		{At: 1000 * s, End: 4000 * s, Text: "Sing (Ooh (ah)) again", Timed: true, Words: []Word{
			{Text: "Sing ", Start: 1000 * s, End: 1500 * s},
			{Text: "(Ooh (ah)) ", Start: 1500 * s, End: 2000 * s},
			{Text: "again", Start: 2000 * s, End: 3000 * s},
		}},
		{At: 4000 * s, End: 5500 * s, Text: "(Echo)", Translation: "Echo translation", Timed: true, Words: []Word{
			{Text: "(Echo)", Start: 4000 * s, End: 5500 * s},
		}},
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("word-timed lyrics = %#v; want %#v", lines, want)
	}
	if got := Index(lines, 4500*s); got != 1 {
		t.Errorf("standalone harmony index = %d, want 1", got)
	}
}

func TestYRCIncompleteMarkersStayLiteral(t *testing.T) {
	s := time.Millisecond
	yrc := "[100,2000](100,100,0)Lead(12,not-a-cue,0)(200,100,0) (300,200,0)(ad-lib)(30,40) (500,150,0)(unfinished\r\n" +
		"[2000,200](not-a-word-marker)\r\n" +
		"[3000,300](3000,100,0)(3100,100,0) (3200,100,0)\r\n"
	lines := Build("", "", yrc)
	want := []Line{{At: 100 * s, End: 2100 * s, Text: "Lead(12,not-a-cue,0) (ad-lib)(30,40) (unfinished", Timed: true, Words: []Word{
		{Text: "Lead(12,not-a-cue,0) ", Start: 100 * s, End: 200 * s},
		{Text: "(ad-lib)(30,40) ", Start: 300 * s, End: 500 * s},
		{Text: "(unfinished", Start: 500 * s, End: 650 * s},
	}}}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("literal and incomplete marker handling = %#v; want %#v", lines, want)
	}
}

func TestYRCMalformedFallbackToLRC(t *testing.T) {
	lines := Build("[00:00.500](fallback)", "", "[500,300](12,invalid,0)(missing marker)\r\n")
	if len(lines) != 1 || lines[0].Timed || lines[0].Text != "(fallback)" {
		t.Fatalf("malformed YRC fallback = %+v", lines)
	}
}
