//go:build darwin

package app

import (
	"context"
	"io/fs"
)

// The Mac implementation supports the optional M2M100 runtime. It does
// not pretend that the Windows-only LibreTranslate installer is available.
// Keep its fixed localhost port blocked while no worker is ready.
const bundledTranslationSupported = true

func runBundledTranslation(ctx context.Context, _ fs.FS, status func(string, bool)) {
	if ctx.Err() == nil {
		status("macOS offline translation requires M2M100. Download and enable it in Settings.", false)
	}
}
