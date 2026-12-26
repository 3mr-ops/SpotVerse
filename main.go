package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"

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
	args := os.Args[:1]
	for _, arg := range os.Args[1:] {
		if arg == "--reuse-preview-profile" && runtime.GOOS == "windows" {
			reusePreviewProfile = true
			continue
		}
		args = append(args, arg)
	}
	os.Args = args
	app.PrivatePreview = previewBuild == "1" && runtime.GOOS == "windows"
	app.ReusePreviewProfile = reusePreviewProfile && !app.PrivatePreview
	if app.PrivatePreview || app.ReusePreviewProfile {
		// Process-only settings isolate even subprocesses and the installer handoff.
		for _, key := range []string{"LOCALAPPDATA", "APPDATA"} {
			original := os.Getenv(key)
			if !filepath.IsAbs(original) {
				log.Fatal("Vynero requires a Windows app data folder for its isolated profile")
			}
			dir := filepath.Join(original, "SpotVersePreview")
			if err := os.MkdirAll(dir, 0700); err != nil {
				log.Fatal(err)
			}
			if err := os.Setenv(key, dir); err != nil {
				log.Fatal(err)
			}
		}
	}
	if len(os.Args) == 2 && os.Args[1] == "--install-m2m-translation" {
		if err := app.InstallM2MTranslation(translationAssets); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := app.Run(translationAssets); err != nil {
		log.Fatal(err)
	}
}
