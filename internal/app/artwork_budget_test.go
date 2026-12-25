package app

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestArtworkBudgetKeepsRecentVisibleAndBoundsBytes(t *testing.T) {
	now := time.Unix(1e9, 0)
	c := newArtCache(func(func()) {})
	c.now = func() time.Time { return now }
	sample := func() *artwork {
		return &artwork{bmp: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 320, 320))), used: now}
	}
	c.budgetBytes = 3 * artworkCharge(sample())
	c.store("current", sample())
	now = now.Add(time.Second)
	c.store("previous", sample())
	now = now.Add(time.Second)
	c.store("stale", sample())
	for i := range 16 {
		now = now.Add(time.Millisecond)
		c.cached("current")
		c.cached("previous")
		now = now.Add(time.Millisecond)
		c.store(fmt.Sprint(i), sample())
		if c.chargedBytes > c.budgetBytes || len(c.art) != 3 {
			t.Fatalf("unbounded cache: %d bytes %d entries", c.chargedBytes, len(c.art))
		}
		if c.art["current"] == nil || c.art["previous"] == nil {
			t.Fatal("recent/pinned-by-rendering artwork lost")
		}
	}
	if c.art["stale"] != nil {
		t.Fatal("stale artwork survived budget pressure")
	}
	c.drop("current")
	if c.chargedBytes != 2*artworkCharge(sample()) {
		t.Fatal("incorrect accounting after eviction")
	}
}

func TestArtworkBudgetCapsFailuresAndReplacement(t *testing.T) {
	now := time.Unix(1e9, 0)
	c := newArtCache(func(func()) {})
	c.now = func() time.Time { return now }
	c.swept = now
	c.budgetEntries = 8
	for i := range 30 {
		now = now.Add(time.Second)
		c.store(fmt.Sprint(i), &artwork{failed: true, used: now})
	}
	if len(c.art) != 8 || len(c.charges) != 8 || c.chargedBytes != 8*256 {
		t.Fatalf("unbounded negative cache %d/%d/%d", len(c.art), len(c.charges), c.chargedBytes)
	}
	old := c.chargedBytes
	c.store("29", &artwork{bmp: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 48, 48))), used: now})
	if c.chargedBytes != old+48*48*8 {
		t.Fatal("replacement double counted")
	}
	c.sweep(now.Add(6 * time.Minute))
	if c.chargedBytes != 0 || len(c.art) != 0 || len(c.charges) != 0 {
		t.Fatal("TTL sweep left charged bytes")
	}
}

func TestArtworkActiveMasterRetainedBound(t *testing.T) {
	if nowPlayingArtEdge != 2304 {
		t.Fatal("active bitmap exceeds retained pixel budget")
	}
	// RGBA base footprint: a 4096-square original occupied 64MiB;
	// the retained 2304-square master occupies at most ~20.25MiB.
	if int64(nowPlayingArtEdge)*int64(nowPlayingArtEdge)*4 > 21<<20 {
		t.Fatal("active master exceeds 21MiB base pixels")
	}
}

func TestArtworkBudgetReusesBackdropForPlainRequest(t *testing.T) {
	c := newArtCache(func(func()) { t.Fatal("unexpected async load") })
	cover := &artwork{bmp: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 320, 320))), used: c.now()}
	c.store("source#backdrop", cover)
	if got := c.get("source", false); got != cover {
		t.Fatal("plain request failed to reuse existing base bitmap")
	}
	if len(c.art) != 1 || c.chargedBytes != artworkCharge(cover) {
		t.Fatal("shared rendition must not consume duplicate memory")
	}
}
