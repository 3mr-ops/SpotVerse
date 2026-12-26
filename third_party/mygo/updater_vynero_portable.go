//go:build !js

package mygo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo/internal/update"
)

// SwapVerifiedVyneroPortableWindows is the narrow Windows handoff for the
// Vynero fork's authenticated single-ZIP updater. Its caller must first
// verify the pinned signature, exact managed-file inventories and contents
// of both the existing package and a newly extracted private staging tree.
// It refuses any other executable/layout or arbitrary target directory.
// Existing swapFiles owns the Windows in-use retry and failure rollback.
func (u *UpdaterModule) SwapVerifiedVyneroPortableWindows(staged string) error {
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		return errors.New("portable replacement requires Windows x64")
	}
	if !strings.EqualFold(filepath.Base(startExe), "Vynero.exe") {
		return errors.New("non-standard Windows executable path")
	}
	return swapVerifiedVyneroPortableAt(filepath.Dir(startExe), staged)
}

func swapVerifiedVyneroPortableAt(target, staged string) error {
	if !filepath.IsAbs(target) || !filepath.IsAbs(staged) {
		return errors.New("invalid portable install path")
	}
	work := filepath.Dir(staged)
	if !strings.HasPrefix(filepath.Base(staged), ".vynero-signed-update-") ||
		!strings.HasPrefix(filepath.Base(work), ".vynero-install-") ||
		!strings.EqualFold(filepath.Clean(filepath.Dir(work)), filepath.Clean(filepath.Dir(target))) {
		return errors.New("portable stage must be private and beside the installed package")
	}
	for _, p := range []string{target, work, staged} {
		real, err := filepath.EvalSymlinks(p)
		if err != nil || !strings.EqualFold(filepath.Clean(real), filepath.Clean(p)) {
			return errors.New("linked portable install or staging directory")
		}
	}
	allowed := map[string]bool{"Vynero.exe": true, "LICENSE": true, "SOURCE-PROVENANCE.md": true, "RELEASE.txt": true, "licenses": true, ".vynero-package.json": true}
	entries, err := os.ReadDir(staged)
	if err != nil {
		return err
	}
	if len(entries) != len(allowed) {
		return errors.New("unexpected portable staging membership")
	}
	for _, e := range entries {
		if !allowed[e.Name()] || e.Type()&os.ModeSymlink != 0 || e.IsDir() != (e.Name() == "licenses") {
			return fmt.Errorf("unexpected staged entry %q", e.Name())
		}
		existing, err := os.Lstat(filepath.Join(target, e.Name()))
		if err != nil || existing.Mode()&os.ModeSymlink != 0 || existing.IsDir() != e.IsDir() {
			return errors.New("current package is not a matching portable layout")
		}
	}
	// Do not trust an unrelated existing MyGo ownership list. Even a corrupt
	// file cannot authorize moving another top-level entry or user data.
	ownership := filepath.Join(target, update.FileList)
	if info, err := os.Lstat(ownership); err == nil && !info.Mode().IsRegular() {
		return errors.New("invalid portable ownership list")
	}
	if b, err := os.ReadFile(ownership); err == nil {
		for _, name := range update.ParseFileList(b) {
			if !allowed[name] {
				return errors.New("unexpected existing portable ownership list")
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	// swapFiles would otherwise use these names for its temporary backups;
	// fail before touching anything if they are already occupied.
	for name := range allowed {
		path := filepath.Join(target, fmt.Sprintf(".%s.old-%d", name, os.Getpid()))
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return errors.New("portable update backup collision")
		}
	}
	if _, err := os.Lstat(filepath.Join(target, fmt.Sprintf(".%s.old-%d", update.FileList, os.Getpid()))); !os.IsNotExist(err) {
		return errors.New("portable update ownership backup collision")
	}
	return swapFiles(staged, target)
}
