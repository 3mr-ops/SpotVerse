package player

import (
	"reflect"
	"testing"
	"time"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestStripLyricsIntroMetadata(t *testing.T) {
	track := spotify.Track{Name: "Synthetic title", Artists: []spotify.Artist{{Name: "Synthetic Artist"}}}
	lines := lyrics.Build(
		"[00:00.00]Synthetic title\n[00:00.20]作词: Example writer\n[00:00.40]作曲：Example composer\n[00:08.00]Synthetic title\n[00:12.00]I said: go\n[00:20.00]Producer: a line later",
		"[00:08.00]一个翻译\n[00:12.00]我说：走", "",
	)
	before := append([]lyrics.Line(nil), lines...)
	got := stripLyricsIntro(track, lines)
	if !reflect.DeepEqual(got, lines[3:]) {
		t.Fatalf("intro was not stripped, or survivor timing/words/translations changed: %+v", got)
	}
	if !reflect.DeepEqual(lines, before) {
		t.Fatal("filter modified its input")
	}
	if got[0].At != 8*time.Second || got[0].End != 12*time.Second || got[0].Translation != "一个翻译" || len(got[0].Words) == 0 {
		t.Fatalf("first real lyric was damaged: %+v", got[0])
	}
	if lyrics.Index(got, 0) != -1 || lyrics.Index(got, 8*time.Second) != 0 {
		t.Fatal("real lyric timing shifted")
	}
}

func TestStripLyricsIntroPreservesSungLines(t *testing.T) {
	for _, tc := range []struct {
		title, opening, following string
	}{
		{"Synthetic title", "Synthetic title", "And I keep singing"},
		{"我说", "我说", "时间：是一把刀"},
		{"歌声", "歌声", "制作梦想：直到明天"},
		{"雨の音", "雨の音", "きょうも歌う"},
		{"اختبار", "اختبار", "قلت: مرحبا"},
		{"Other title", "我说：你好", "还在唱"},
		{"Other title", "Music makes me happy: always", "Another line"},
	} {
		t.Run(tc.title+"/"+tc.opening, func(t *testing.T) {
			lines := lyrics.Build("[00:00.00]"+tc.opening+"\n[00:04.00]"+tc.following, "", "")
			got := stripLyricsIntro(spotify.Track{Name: tc.title}, lines)
			if !reflect.DeepEqual(got, lines) {
				t.Fatalf("removed genuine lyric: %+v", got)
			}
		})
	}
}

func TestStripLyricsIntroStructuredHeader(t *testing.T) {
	track := spotify.Track{Name: "Synthetic title", Artists: []spotify.Artist{{Name: "Synthetic Artist"}}}
	for _, tc := range []struct {
		name, header string
		at           time.Duration
		unsynced     bool
		drop         bool
	}{
		{"header at zero", "Synthetic title – Synthetic Artist", 0, false, true},
		{"structured but sung later", "Synthetic title – Synthetic Artist", 3 * time.Second, false, false},
		{"unsynced header alone", "Synthetic title - Synthetic Artist", 0, true, false},
		{"wrong artist", "Synthetic title - Someone else", 0, false, false},
		{"explicit title field", "Title: Synthetic title", 0, false, true},
		{"explicit artist field", "歌手：Synthetic Artist", 0, false, true},
		{"different title lyric", "Title: a line of words", 0, false, false},
		{"LRC bracket", "[ti:Synthetic title]", 0, false, true},
		{"arbitrary colon", "作词之后：唱一首歌", 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := []lyrics.Line{
				{At: tc.at, Text: tc.header, Unsynced: tc.unsynced},
				{At: 8 * time.Second, Text: "The real lyric", Unsynced: tc.unsynced},
			}
			want := lines
			if tc.drop {
				want = lines[1:]
			}
			if got := stripLyricsIntro(track, lines); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
	lines := plainLyrics("Synthetic title - Synthetic Artist\n作詞：Example writer\nThe real lyric")
	if got := stripLyricsIntro(track, lines); !reflect.DeepEqual(got, lines[2:]) {
		t.Fatalf("unsynced header with explicit evidence was not stripped: %+v", got)
	}
}

func TestStripLyricsIntroLeavesTranscriptsAndHandlesEmpty(t *testing.T) {
	metadata := []lyrics.Line{{Text: "Producer: Example"}, {Text: "作曲：Example"}}
	if got := stripLyricsIntro(spotify.Track{}, metadata); len(got) != 0 {
		t.Fatalf("metadata-only result should be empty: %+v", got)
	}
	if got := stripLyricsIntro(spotify.Track{}, nil); len(got) != 0 {
		t.Fatalf("nil input changed: %+v", got)
	}
	if got := stripLyricsIntro(spotify.Track{Episode: true}, metadata); !reflect.DeepEqual(got, metadata) {
		t.Fatalf("modified episode transcript: %+v", got)
	}
}

func TestLocalizeStripsIntroBeforeTranslationAndFromReplacement(t *testing.T) {
	track := spotify.Track{Name: "Synthetic title"}
	lrc := "[00:00.00]Synthetic title\n[00:00.20]作词: Example writer\n[00:08.00]First real line\n[00:12.00]Second real line"
	calls := 0
	got := localize(track, lyrics.Build(lrc, "", ""), func(spotify.Track) (string, string, error) {
		calls++
		return lrc, "[00:08.00]First translation\n[00:12.00]Second translation", nil
	})
	if calls != 1 {
		t.Fatal("leading Chinese metadata was mistaken for Chinese lyrics")
	}
	if len(got) != 2 || got[0].Text != "First real line" || got[0].At != 8*time.Second ||
		got[0].Translation != "First translation" || got[1].Translation != "Second translation" {
		t.Fatalf("replacement lyrics still contain intro metadata or lost translations: %+v", got)
	}
}

func TestStripLyricsIntroPreservesWordTimedLyrics(t *testing.T) {
	yrc := "[0,900](0,900,0)作词：Example\n[3000,2000](3000,800,0)First (3800,1200,0)real"
	lines := lyrics.Build("", "[00:03.00]Synthetic translation", yrc)
	if len(lines) != 2 || !lines[1].Timed || lines[1].Translation != "Synthetic translation" {
		t.Fatalf("invalid word-timed fixture: %+v", lines)
	}
	if got := stripLyricsIntro(spotify.Track{}, lines); !reflect.DeepEqual(got, lines[1:]) {
		t.Fatalf("word timestamps were shifted: %+v", got)
	}
}

func TestStripLyricsIntroTitleAfterCredits(t *testing.T) {
	track := spotify.Track{Name: "Synthetic title"}
	lines := lyrics.Build("[00:00.00]作词: Example writer\n[00:12.00]Synthetic title\n[00:17.00]The real lyric", "", "")
	if got := stripLyricsIntro(track, lines); !reflect.DeepEqual(got, lines[1:]) {
		t.Fatalf("actual sung title after credits was not preserved: %+v", got)
	}
}
