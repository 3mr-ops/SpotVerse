package spotify

import (
	"strings"
	"testing"
	"time"
)

// Timed results retain millisecond precision, while text-only results remain untimed.
func TestLyricsPlusResult(t *testing.T) {
	synced, plain, err := lyricsPlusResult(strings.NewReader(`{
		"type":"Word","lyrics":[{"time":3421,"text":" one "},{"time":220000,"text":"outside"}]
	}`), 200*time.Second)
	if err != nil || synced != "[00:03.421]one\n" || !strings.HasPrefix(plain, "one\n") {
		t.Fatalf("unexpected result: %q, %q, %v", synced, plain, err)
	}
	synced, plain, err = lyricsPlusResult(strings.NewReader(`{"type":"Plain","lyrics":[{"text":"plain"}]}`), 0)
	if err != nil || synced != "" || plain != "plain\n" {
		t.Fatalf("unexpected untimed result: %q, %q, %v", synced, plain, err)
	}
}
