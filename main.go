package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"vinyl/internal/app"
)

//go:embed scripts/install-spotverse-translation.ps1 scripts/serve-translation.py scripts/install-m2m-translation.ps1 scripts/serve-m2m-translation.py
var translationAssets embed.FS

var previewBuild string // enabled only by the private Windows preview build flags

func main() {
	if previewBuild == "1" && runtime.GOOS == "windows" {
		// Process-only settings isolate even subprocesses and the installer handoff.
		for _, key := range []string{"LOCALAPPDATA", "APPDATA"} {
			original := os.Getenv(key)
			if !filepath.IsAbs(original) {
				log.Fatal("SpotVerse preview requires a Windows app data folder")
			}
			dir := filepath.Join(original, "SpotVersePreview")
			if err := os.MkdirAll(dir, 0700); err != nil {
				log.Fatal(err)
			}
			if err := os.Setenv(key, dir); err != nil {
				log.Fatal(err)
			}
		}
		app.PrivatePreview = true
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
