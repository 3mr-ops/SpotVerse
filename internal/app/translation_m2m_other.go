//go:build !windows && !darwin

package app

import (
	"context"
	"errors"
	"io/fs"
)

func m2mReady() bool { return false }
func installM2MTranslation(context.Context, fs.FS) error {
	return errors.New("M2M100 setup is only available on Windows")
}
func runM2MTranslation(context.Context, func(string, bool)) {}
