package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Publicly known deterministic fixture key, deliberately not a real release
// signing key. Never reuse it outside tests.
func signedPortableFixture(t *testing.T, data []byte) (string, portableUpdateAsset) {
	t.Helper()
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize))
	pub := base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey))
	digest := sha256.Sum256(data)
	asset := portableUpdateAsset{name: "Vynero-1.3.6-windows-x64.zip", url: officialWindowsBase + "v1.3.6/Vynero-1.3.6-windows-x64.zip", size: int64(len(data)), sha256: hex.EncodeToString(digest[:])}
	msg, err := portableSignatureMessage("1.3.6", asset)
	if err != nil {
		t.Fatal(err)
	}
	asset.signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, msg))
	return pub, asset
}
func signedPortableZip(t *testing.T, extra string, symlink bool, omitEXE bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	files := []string{"Vynero.exe", "RELEASE.txt", "SOURCE-PROVENANCE.md", "LICENSE", "licenses/NOTICE.txt"}
	for _, name := range files {
		if omitEXE && name == "Vynero.exe" {
			continue
		}
		w, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("inert synthetic fixture " + name))
	}
	if extra != "" {
		h := &zip.FileHeader{Name: extra}
		if symlink {
			h.SetMode(os.ModeSymlink | 0777)
		}
		w, err := writer.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("inert extra"))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
func TestPortableSignedMetadata(t *testing.T) {
	data := []byte("inert signed payload")
	pub, asset := signedPortableFixture(t, data)
	if err := verifyPortableSignature(pub, "1.3.6", asset); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		change  func(*portableUpdateAsset)
		version string
		public  string
	}{
		{"no key", func(a *portableUpdateAsset) {}, "1.3.6", ""},
		{"wrong key", func(a *portableUpdateAsset) {}, "1.3.6", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{6}, 32))},
		{"missing signature", func(a *portableUpdateAsset) { a.signature = "" }, "1.3.6", pub},
		{"tampered digest", func(a *portableUpdateAsset) { a.sha256 = strings.Repeat("b", 64) }, "1.3.6", pub},
		{"tampered size", func(a *portableUpdateAsset) { a.size++ }, "1.3.6", pub},
		{"tag replay", func(a *portableUpdateAsset) {
			a.name = "Vynero-1.3.7-windows-x64.zip"
			a.url = officialWindowsBase + "v1.3.7/" + a.name
		}, "1.3.7", pub},
		{"wrong origin", func(a *portableUpdateAsset) { a.url = "https://evil.example/asset.zip" }, "1.3.6", pub},
	} {
		t.Run(c.name, func(t *testing.T) {
			copy := asset
			c.change(&copy)
			if verifyPortableSignature(c.public, c.version, copy) == nil {
				t.Fatal("untrusted signature accepted")
			}
		})
	}
	old := portableUpdatePublicKey
	portableUpdatePublicKey = pub
	t.Cleanup(func() { portableUpdatePublicKey = old })
	meta := portableFixture(t, data)
	meta.Body += "\n**Windows ZIP Ed25519 signature:** `" + asset.signature + "`"
	var requests []string
	r, err := checkPortableUpdate(context.Background(), portableFixtureClient(t, meta, data, &requests), "1.3.5")
	if err != nil || r == nil || r.portable.signature != asset.signature {
		t.Fatalf("signed metadata not surfaced: %v %v", r, err)
	}
	meta.Body = "**Windows ZIP SHA-256:** `" + asset.sha256 + "`"
	if _, err := checkPortableUpdate(context.Background(), portableFixtureClient(t, meta, data, &requests), "1.3.5"); err == nil {
		t.Fatal("pinned key accepted unsigned metadata")
	}
}

func TestPortableSignedStaging(t *testing.T) {
	for _, c := range []struct {
		name, extra                    string
		symlink, omitEXE, tamper, good bool
	}{
		{"complete", "", false, false, false, true},
		{"traversal", "../outside.txt", false, false, false, false},
		{"case collision", "licenses/notice.TXT", false, false, false, false},
		{"symlink", "licenses/link", true, false, false, false},
		{"device alias", "licenses/CON.txt", false, false, false, false},
		{"ADS", "licenses/a:evil.txt", false, false, false, false},
		{"unmanaged file", "other.exe", false, false, false, false},
		{"missing executable", "", false, true, false, false},
		{"tampered bytes", "", false, false, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := signedPortableZip(t, c.extra, c.symlink, c.omitEXE)
			pub, asset := signedPortableFixture(t, data)
			if c.tamper {
				data = append([]byte(nil), data...)
				data[len(data)/2] ^= 1
			}
			parent := t.TempDir()
			archive := filepath.Join(parent, "download.zip")
			if err := os.WriteFile(archive, data, 0600); err != nil {
				t.Fatal(err)
			}
			work := filepath.Join(parent, "staging")
			if err := os.Mkdir(work, 0700); err != nil {
				t.Fatal(err)
			}
			dir, err := stageSignedPortableZip(context.Background(), archive, work, pub, "1.3.6", asset)
			if (err == nil) != c.good {
				t.Fatalf("stage %q err %v", dir, err)
			}
			if c.good {
				b, err := os.ReadFile(filepath.Join(dir, "Vynero.exe"))
				if err != nil || string(b) != "inert synthetic fixture Vynero.exe" {
					t.Fatal("staged executable fixture missing")
				}
			} else {
				entries, _ := os.ReadDir(work)
				if len(entries) != 0 {
					t.Fatal("failed staging left files")
				}
			}
			if _, err := os.Stat(filepath.Join(parent, "outside.txt")); !os.IsNotExist(err) {
				t.Fatal("wrote outside stage")
			}
		})
	}
}
