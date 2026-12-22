package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type m2mDownloadFixture func(*http.Request) (*http.Response, error)

func (f m2mDownloadFixture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMacM2MAssetsPinnedForBothArchitectures(t *testing.T) {
	for _, arch := range []string{"arm64", "amd64"} {
		py, wheels, models, err := macM2MAssets(arch)
		if err != nil || len(wheels) != 6 || len(models) != 5 || !strings.HasSuffix(py.name, "-apple-darwin-install_only.tar.gz") {
			t.Fatalf("%s bad manifest: %v", arch, err)
		}
		assets := append([]m2mDownloadAsset{py}, wheels...)
		assets = append(assets, models...)
		seen := map[string]bool{}
		for _, asset := range assets {
			hash, err := hex.DecodeString(asset.sha256)
			if err != nil || len(hash) != sha256.Size || asset.maxBytes <= 0 || seen[asset.name] || !strings.HasPrefix(asset.url, "https://") {
				t.Fatalf("%s invalid asset %s", arch, asset.name)
			}
			seen[asset.name] = true
		}
		if !seen["LICENSE"] || !seen["model.bin"] {
			t.Fatal("model license or weights not included")
		}
	}
	if _, _, _, err := macM2MAssets("unsupported"); err == nil {
		t.Fatal("unsupported architecture accepted")
	}
}

func TestM2MDownloadRejectsUnverifiedAndOversizeBytes(t *testing.T) {
	body := "fixture data"
	sum := sha256.Sum256([]byte(body))
	for _, tc := range []struct {
		name, data string
		bound      int64
		code       int
		pass       bool
	}{
		{"valid", body, 64, 200, true}, {"wrong", "wrong data", 64, 200, false}, {"too-large", body, 4, 200, false}, {"HTTP error", body, 64, 403, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			client := &http.Client{Transport: m2mDownloadFixture(func(req *http.Request) (*http.Response, error) {
				if req.Method != "GET" || req.Header.Get("Authorization") != "" {
					t.Fatal("unexpected authenticated request")
				}
				return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(tc.data)), ContentLength: -1, Header: make(http.Header), Request: req}, nil
			})}
			a := m2mDownloadAsset{"fixture.bin", "https://example.invalid/fixture", hex.EncodeToString(sum[:]), tc.bound}
			path, err := fetchM2MAsset(context.Background(), client, dir, a)
			if tc.pass {
				got, e := os.ReadFile(path)
				if err != nil || e != nil || string(got) != body {
					t.Fatalf("verified read: %s %v %v", got, err, e)
				}
			} else {
				if err == nil || path != "" {
					t.Fatal("unverified asset accepted")
				}
				if _, e := os.Stat(filepath.Join(dir, a.name)); !os.IsNotExist(e) {
					t.Fatal("unverified final file exposed")
				}
			}
			files, _ := os.ReadDir(dir)
			want := 0
			if tc.pass {
				want = 1
			}
			if len(files) != want {
				t.Fatal("partial download was retained")
			}
		})
	}
}

func TestMacM2MRuntimeRequiresCompleteArchitectureSpecificMarker(t *testing.T) {
	dir := t.TempDir()
	if macM2MRuntimeReady(dir, "arm64") {
		t.Fatal("empty runtime should not be ready")
	}
	for _, name := range []string{"python/bin/python3.12", "serve.py", "model/model.bin", "model/config.json", "model/sentencepiece.bpe.model", "model/shared_vocabulary.json", "model/LICENSE"} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if macM2MRuntimeReady(dir, "arm64") {
		t.Fatal("uncommitted setup should not be ready")
	}
	if err := os.WriteFile(filepath.Join(dir, "ready-v1"), []byte(macM2MMarker("arm64")), 0600); err != nil {
		t.Fatal(err)
	}
	if !macM2MRuntimeReady(dir, "arm64") || macM2MRuntimeReady(dir, "amd64") {
		t.Fatal("architecture mismatch")
	}
	if err := os.Remove(filepath.Join(dir, "model", "LICENSE")); err != nil {
		t.Fatal(err)
	}
	if macM2MRuntimeReady(dir, "arm64") {
		t.Fatal("incomplete runtime accepted")
	}
}
