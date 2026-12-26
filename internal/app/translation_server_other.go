//go:build !windows && !darwin

package app

import (
	"context"
	"io/fs"
)

const bundledTranslationSupported = false

func runBundledTranslation(context.Context, fs.FS, func(string, bool)) {}
