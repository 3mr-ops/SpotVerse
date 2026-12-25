package app

import (
	"fmt"
	"image"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestDesktopHeapPressure is an opt-in CPU cost comparison, not a native
// display test. The additional 128 MiB of image data models still-resident
// artwork from earlier page visits. All artwork is synthetic; no files or
// services are opened. The test records the actual heap live size and GC
// CPU/cycles rather than asserting unstable timing thresholds.
func TestDesktopHeapPressure(t *testing.T) {
	limitMiB, err := strconv.Atoi(os.Getenv("VYNERO_HEAP_PRESSURE_BENCH"))
	if testing.Short() || err != nil || limitMiB != 64 && limitMiB != 512 {
		t.Skip("run this isolated fixture in fresh test processes with VYNERO_HEAP_PRESSURE_BENCH=64 or 512")
	}
	limit := int64(limitMiB) << 20
	previousLimit := debug.SetMemoryLimit(512 << 20)
	defer debug.SetMemoryLimit(previousLimit)
	debug.SetMemoryLimit(512 << 20)
	a, out := jewelPerfFixture()
	a.npPane = paneQueue
	for j := 0; j < 128; j++ {
		img := image.NewRGBA(image.Rect(0, 0, 512, 512))
		// Fill a small deterministic portion; the entire retained output has
		// real bitmap allocation, even though no synthetic art is drawn.
		img.Pix[0], img.Pix[3] = byte(j), 255
		a.art.art[fmt.Sprintf("synthetic-cached-art-%d", j)] = &artwork{bmp: ui.NewBitmap(img), used: time.Now()}
	}
	a.pl.AttachFixtureOutput(out)
	v := ui.NewTesterWith(a.view, 1920, 1080, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(700, 0)})
	v.Move(960, 10)
	v.Advance(600 * time.Millisecond)
	v.Frame()
	runtime.GC()
	debug.SetMemoryLimit(limit)
	// Align test start after any collection caused by changing the limit.
	runtime.GC()
	samples := []metrics.Sample{{Name: "/cpu/classes/gc/total:cpu-seconds"}, {Name: "/gc/cycles/total:gc-cycles"}, {Name: "/gc/heap/live:bytes"}, {Name: "/gc/heap/allocs:bytes"}}
	metrics.Read(samples)
	gcBefore, cycleBefore, liveBefore, allocBefore := samples[0].Value.Float64(), samples[1].Value.Uint64(), samples[2].Value.Uint64(), samples[3].Value.Uint64()
	start := time.Now()
	for f := 0; f < 45; f++ {
		out.position += time.Second / 90
		v.Advance(time.Second / 90)
	}
	elapsed := time.Since(start)
	metrics.Read(samples)
	t.Logf("limit=%dMiB live-before=%.2fMiB live-after=%.2fMiB wall=%s gcCPU=%.6fs cycles=%d alloc=%.2fMiB", limit>>20, float64(liveBefore)/(1<<20), float64(samples[2].Value.Uint64())/(1<<20), elapsed, samples[0].Value.Float64()-gcBefore, samples[1].Value.Uint64()-cycleBefore, float64(samples[3].Value.Uint64()-allocBefore)/(1<<20))
	runtime.KeepAlive(a)
	runtime.KeepAlive(v)
}
