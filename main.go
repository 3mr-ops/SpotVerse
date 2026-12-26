package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"vinyl/internal/app"
)

//go:embed scripts/install-vynero-translation.ps1 scripts/serve-translation.py scripts/install-m2m-translation.ps1 scripts/serve-m2m-translation.py
var translationAssets embed.FS

var previewBuild string // enabled only by the private Windows preview build flags

func main() {
	// The official release defaults to the established normal profile.
	// Users of the isolated Windows preview can explicitly retain that
	// profile in place, without copying credentials, databases or settings.
	reusePreviewProfile := false
	args := []string{os.Args[0]}
	for _, arg := range os.Args[1:] {
		if arg == "--reuse-preview-profile" && runtime.GOOS == "windows" {
			reusePreviewProfile = true
			continue
		}
		args = append(args, arg)
	}
	app.PrivatePreview = previewBuild == "1" && runtime.GOOS == "windows"
	app.ReusePreviewProfile = reusePreviewProfile && !app.PrivatePreview
	if app.PrivatePreview || app.ReusePreviewProfile {
		// Process-only settings isolate even subprocesses and the installer handoff.
		for _, key := range []string{"LOCALAPPDATA", "APPDATA"} {
			dir, err := previewDataRoot(os.Getenv(key))
			if err != nil {
				log.Fatal(err)
			}
			if err := os.MkdirAll(dir, 0700); err != nil {
				log.Fatal(err)
			}
			if err := os.Setenv(key, dir); err != nil {
				log.Fatal(err)
			}
		}
	}
	if len(args) == 2 && args[1] == "--install-m2m-translation" {
		if err := app.InstallM2MTranslation(translationAssets); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := app.Run(translationAssets); err != nil {
		log.Fatal(err)
	}
}

// A relaunch inherits the process-only redirected environment. Keep the
// established Preview root rather than nesting a new profile on every restart.
func previewDataRoot(original string) (string, error) {
	if !filepath.IsAbs(original) {
		return "", fmt.Errorf("Vynero requires an absolute app data folder for its isolated profile")
	}
	if strings.EqualFold(filepath.Base(filepath.Clean(original)), "SpotVersePreview") {
		return filepath.Clean(original), nil
	}
	return filepath.Join(original, "SpotVersePreview"), nil
}
