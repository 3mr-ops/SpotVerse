//go:build !js

package mygo

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func portableSwapFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	target := filepath.Join(root, "Vynero")
	staged := filepath.Join(root, ".vynero-install-fixture", ".vynero-signed-update-fixture")
	for _, dir := range []string{target, staged} {
		if err := os.MkdirAll(filepath.Join(dir, "licenses"), 0700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"Vynero.exe", "LICENSE", "RELEASE.txt", "SOURCE-PROVENANCE.md", ".vynero-package.json", "licenses/NOTICE.txt"} {
			if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(filepath.Base(dir)+name), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(target, "personal.txt"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	return target, staged
}
func TestVyneroPortableSwapKeepsUnrelatedFiles(t *testing.T) {
	target, stage := portableSwapFixture(t)
	if err := swapVerifiedVyneroPortableAt(target, stage); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(target, "Vynero.exe"))
	if string(b) != ".vynero-signed-update-fixtureVynero.exe" {
		t.Fatal("same executable pathname not updated")
	}
	b, _ = os.ReadFile(filepath.Join(target, "personal.txt"))
	if string(b) != "keep" {
		t.Fatal("unrelated file modified")
	}
}
func TestVyneroPortableSwapRefusesCollision(t *testing.T) {
	target, stage := portableSwapFixture(t)
	if err := os.Mkdir(filepath.Join(target, fmt.Sprintf(".Vynero.exe.old-%d", os.Getpid())), 0700); err != nil {
		t.Fatal(err)
	}
	if err := swapVerifiedVyneroPortableAt(target, stage); err == nil {
		t.Fatal("backup collision accepted")
	}
	b, _ := os.ReadFile(filepath.Join(target, "Vynero.exe"))
	if string(b) != "VyneroVynero.exe" {
		t.Fatal("old executable changed")
	}
	if err := os.WriteFile(filepath.Join(target, ".mygo-files"), []byte("personal.txt\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := swapVerifiedVyneroPortableAt(target, stage); err == nil {
		t.Fatal("untrusted ownership list accepted")
	}
}

// The helper is the test executable copied into the temporary portable
// directory, with MyGo TestMain's inert stdin-wait helper mode. It never
// starts an app window, accesses the actual Vynero installation, or uses
// the user's profile.
func TestVyneroPortableSwapRunningDummy(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("running Windows exe fixture")
	}
	target, stage := portableSwapFixture(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	dummy := filepath.Join(target, "Vynero.exe")
	out, err := os.Create(dummy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	if err = out.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(dummy)
	cmd.Env = append(os.Environ(), "MYGO_TEST_INSTANCE_CHILD=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdin.Close(); _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || line != "child started\n" && line != "child started\r\n" {
		t.Fatalf("inert dummy did not start: %q %v", line, err)
	}
	if err = swapVerifiedVyneroPortableAt(target, stage); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(dummy)
	if err != nil || string(b) != ".vynero-signed-update-fixtureVynero.exe" {
		t.Fatal("replacement did not retain executable path")
	}
	if err = stdin.Close(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}
func TestVyneroPortableSwapLockedStageRollback(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows sharing violation fixture")
	}
	target, stage := portableSwapFixture(t)
	// Go's ordinary Windows file handle denies rename/delete while held.
	lock, err := os.Open(filepath.Join(stage, "Vynero.exe"))
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err = swapVerifiedVyneroPortableAt(target, stage); err == nil {
		t.Fatal("locked stage unexpectedly installed")
	}
	for _, name := range []string{"Vynero.exe", "RELEASE.txt", "LICENSE", "SOURCE-PROVENANCE.md", ".vynero-package.json", "licenses/NOTICE.txt"} {
		b, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(name)))
		if err != nil || string(b) != "Vynero"+name {
			t.Fatalf("rollback did not restore %s: %q %v", name, b, err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(target, "personal.txt"))
	if string(b) != "keep" {
		t.Fatal("unrelated file modified")
	}
}

// Exercise the real relaunchNow process-start path against a replaced
// test executable. The child records only inert temporary profile marker
// variables and flags, never initializes an app window/account/profile.
func TestVyneroPortableRelaunchMarker(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows relaunch fixture")
	}
	target, stage := portableSwapFixture(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(filepath.Join(stage, "Vynero.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	if err = out.Close(); err != nil {
		t.Fatal(err)
	}
	if err = swapVerifiedVyneroPortableAt(target, stage); err != nil {
		t.Fatal(err)
	}
	dummy := filepath.Join(target, "Vynero.exe")
	marker := filepath.Join(t.TempDir(), "launch.json")
	local := filepath.Join(t.TempDir(), "isolated-local")
	roaming := filepath.Join(t.TempDir(), "isolated-roaming")
	t.Setenv("MYGO_TEST_INSTANCE_CHILD", "1")
	t.Setenv("MYGO_TEST_VYNERO_RELAUNCH_MARKER", marker)
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("APPDATA", roaming)
	args := []string{"--reuse-preview-profile", "--fixture-option", "argument with spaces"}
	onMain(func() {
		oldExe, oldDir, oldArgs, oldRelaunch := startExe, startDir, os.Args, App.relaunchArgs
		defer func() { startExe, startDir, os.Args, App.relaunchArgs = oldExe, oldDir, oldArgs, oldRelaunch }()
		startExe, startDir, os.Args, App.relaunchArgs = dummy, target, append([]string{dummy}, args...), nil
		relaunchNow()
	})
	deadline := time.Now().Add(10 * time.Second)
	var got struct {
		Args           []string
		Local, Roaming string
	}
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(marker)
		if err == nil && json.Unmarshal(b, &got) == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !slices.Equal(got.Args, args) || got.Local != local || got.Roaming != roaming {
		t.Fatalf("relaunched marker did not preserve original arguments and isolated profile context: %+v", got)
	}
	time.Sleep(100 * time.Millisecond)
}
