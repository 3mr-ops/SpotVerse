package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
)

// Only set to "1" in a release build AFTER native running-executable,
// rollback, relaunch and same-profile tests on Windows have passed.
var portableUpdateInstallValidated string

const portableInventoryName = ".vynero-package.json"

type portableInventory struct {
	Version string            `json:"version"`
	Files   map[string]string `json:"files"`
}

func portableInstallCandidate() bool {
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" || portableUpdateInstallValidated != "1" || portableUpdatePublicKey == "" || PrivatePreview {
		return false
	}
	exe, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Base(exe), "Vynero.exe") {
		return false
	}
	info, err := os.Lstat(filepath.Join(filepath.Dir(exe), portableInventoryName))
	return err == nil && info.Mode().IsRegular()
}

// Validate exactly the managed entries including all files in licenses.
// Any user-edited notice, unexpected additional license entry, missing
// file, link, or mismatching version refuses in-place replacement.
func verifyPortableInventory(dir, version string) error {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil || !strings.EqualFold(filepath.Clean(real), filepath.Clean(dir)) {
		return errors.New("linked portable package directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := root.Lstat(portableInventoryName)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return errors.New("portable managed-file inventory is unavailable")
	}
	raw, err := root.ReadFile(portableInventoryName)
	if err != nil {
		return err
	}
	var inv portableInventory
	if err = json.Unmarshal(raw, &inv); err != nil {
		return err
	}
	if inv.Version != version || len(inv.Files) > 1024 {
		return errors.New("portable inventory version or count mismatch")
	}
	required := map[string]bool{"Vynero.exe": false, "LICENSE": false, "SOURCE-PROVENANCE.md": false, "RELEASE.txt": false}
	seen := map[string]bool{}
	for name, digest := range inv.Files {
		if !validPortableMember(name) || !hexDigest.MatchString(digest) || seen[strings.ToLower(name)] {
			return errors.New("invalid or duplicate managed portable member")
		}
		if _, ok := required[name]; ok {
			required[name] = true
		} else if !strings.HasPrefix(name, "licenses/") {
			return errors.New("unexpected managed portable file")
		}
		seen[strings.ToLower(name)] = true
		file := filepath.FromSlash(name)
		info, err := root.Lstat(file)
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("managed portable file is missing or not regular")
		}
		f, err := root.Open(file)
		if err != nil {
			return err
		}
		hash := sha256.New()
		_, err = io.Copy(hash, io.LimitReader(f, maxUnpackedPortableUpdate+1))
		_ = f.Close()
		if err != nil || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), digest) {
			return fmt.Errorf("managed portable file differs: %s", name)
		}
	}
	for name, ok := range required {
		if !ok {
			return fmt.Errorf("missing managed portable file %s", name)
		}
	}
	licenses := 0
	err = filepath.WalkDir(filepath.Join(dir, "licenses"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return errors.New("linked installed license entry")
		}
		if d.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if !seen[strings.ToLower(filepath.ToSlash(relative))] {
			return errors.New("unmanaged file in shared license directory")
		}
		licenses++
		return nil
	})
	if err != nil || licenses == 0 {
		return errors.New("portable license inventory does not match")
	}
	return nil
}

func installVerifiedPortable(ctx context.Context, exe, currentVersion, publicKey string, found *release, swap func(string) error, progress func(int64, int64)) error {
	if !filepath.IsAbs(exe) || !strings.EqualFold(filepath.Base(exe), "Vynero.exe") || found == nil || found.portable == nil || !newerStableVersion(found.Version, currentVersion) {
		return errors.New("unsafe portable update target or version")
	}
	target := filepath.Dir(exe)
	// Refuse existing modified or nonstandard installs before transferring
	// a package; never overwrite arbitrary user paths.
	if err := verifyPortableInventory(target, currentVersion); err != nil {
		return err
	}
	if err := verifyPortableSignature(publicKey, found.Version, *found.portable); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(target), ".vynero-install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	archive := filepath.Join(work, found.portable.name)
	if err := found.portable.download(ctx, archive, progress); err != nil {
		return err
	}
	staged, err := stageSignedPortableZip(ctx, archive, work, publicKey, found.Version, *found.portable)
	if err != nil {
		return err
	}
	if err := verifyPortableInventory(staged, found.Version); err != nil {
		return err
	}
	// Revalidate immediately before mutating, after a potentially lengthy
	// download. A new user file/collision or edited installed file cancels.
	if err := verifyPortableInventory(target, currentVersion); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return swap(staged)
}

func installCurrentVerifiedPortable(ctx context.Context, found *release, progress func(int64, int64)) error {
	if !portableInstallCandidate() {
		return errors.New("native signed replacement not enabled")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return installVerifiedPortable(ctx, exe, releaseVersion, portableUpdatePublicKey, found, mygo.Updater.SwapVerifiedVyneroPortableWindows, progress)
}
