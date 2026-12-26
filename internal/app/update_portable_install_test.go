package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func inventoryFixture(t *testing.T, version string) (map[string][]byte, []byte) {
	t.Helper()
	files := map[string][]byte{}
	inv := portableInventory{Version: version, Files: map[string]string{}}
	for _, name := range []string{"Vynero.exe", "LICENSE", "RELEASE.txt", "SOURCE-PROVENANCE.md", "licenses/NOTICE.txt"} {
		data := []byte("inert " + version + " " + name)
		files[name] = data
		sum := sha256.Sum256(data)
		inv.Files[name] = hex.EncodeToString(sum[:])
	}
	b, err := json.Marshal(inv)
	if err != nil {
		t.Fatal(err)
	}
	files[portableInventoryName] = b
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return files, buf.Bytes()
}
func TestVerifiedPortableInstallPreflightAndMockSwap(t *testing.T) {
	for _, c := range []struct {
		name                  string
		edit, extra, swapFail bool
	}{
		{"success", false, false, false}, {"modified old package", true, false, false}, {"user file under licenses", false, true, false}, {"swap failure", false, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "Vynero")
			if err := os.MkdirAll(target, 0700); err != nil {
				t.Fatal(err)
			}
			files, _ := inventoryFixture(t, "1.3.5")
			for name, data := range files {
				p := filepath.Join(target, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			exe := filepath.Join(target, "Vynero.exe")
			if c.edit {
				if err := os.WriteFile(filepath.Join(target, "LICENSE"), []byte("modified"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if c.extra {
				if err := os.WriteFile(filepath.Join(target, "licenses", "my-custom.txt"), []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			_, data := inventoryFixture(t, "1.3.6")
			pub, asset := signedPortableFixture(t, data)
			downloads, swaps := 0, 0
			asset.download = func(_ context.Context, path string, _ func(int64, int64)) error {
				downloads++
				return os.WriteFile(path, data, 0600)
			}
			found := &release{Version: "1.3.6", portable: &asset}
			err := installVerifiedPortable(context.Background(), exe, "1.3.5", pub, found, func(stage string) error {
				swaps++
				if err := verifyPortableInventory(stage, "1.3.6"); err != nil {
					t.Fatal(err)
				}
				if c.swapFail {
					return errors.New("inert swap failure")
				}
				return nil
			}, nil)
			if c.edit || c.extra {
				if err == nil || downloads != 0 || swaps != 0 {
					t.Fatal("unsafe installed folder reached transfer or replacement")
				}
			} else if (err != nil) != c.swapFail || downloads != 1 || swaps != 1 {
				t.Fatalf("err=%v downloads=%d swaps=%d", err, downloads, swaps)
			}
			actual, _ := os.ReadFile(exe)
			if !bytes.Equal(actual, files["Vynero.exe"]) {
				t.Fatal("test mock must not touch actual executable")
			}
		})
	}
}
func TestSignedPortableUserConfirmationAndFailureFallback(t *testing.T) {
	for _, fail := range []bool{false, true} {
		found := &release{Version: "1.3.6", portable: &portableUpdateAsset{}}
		a, relaunched := updateApp(found, nil)
		calls := 0
		a.upd.installPortable = func(context.Context, *release, func(int64, int64)) error {
			calls++
			if fail {
				return errors.New("mock replacement failed")
			}
			return nil
		}
		a.checkUpdate(false)
		if calls != 0 || *relaunched != 0 {
			t.Fatal("automatic check installed update")
		}
		a.installUpdate()
		if calls != 1 {
			t.Fatal("explicit update did not install")
		}
		if fail {
			if *relaunched != 0 || a.upd.installPortable != nil || a.upd.stage != updateAvailable {
				t.Fatal("failure did not fall back without restart")
			}
		} else if *relaunched != 1 || a.upd.stage != updateReady || !a.upd.portableInstalled {
			t.Fatal("success did not request ordinary relaunch")
		}
	}
}
