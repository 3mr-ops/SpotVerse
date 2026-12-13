package main

import (
	"embed"
	"log"

	"vinyl/internal/app"
)

//go:embed scripts/install-spotverse-translation.ps1 scripts/serve-translation.py
var translationAssets embed.FS

func main() {
	if err := app.Run(translationAssets); err != nil {
		log.Fatal(err)
	}
}
