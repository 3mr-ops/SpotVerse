//go:build !windows

package app

import "io/fs"

func (a *app) startBundledTranslation(assets fs.FS) func() { return func() {} }
