package main

import (
	"embed"
	"log"
	"os"

	"vinyl/internal/app"
)

//go:embed scripts/install-spotverse-translation.ps1 scripts/serve-translation.py scripts/install-m2m-translation.ps1 scripts/serve-m2m-translation.py
var translationAssets embed.FS

func main() {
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
