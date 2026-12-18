package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

const translationJobFixture = "SPOTVERSE_TRANSLATION_JOB_FIXTURE"

func translationFixtureCommand(mode, path string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^TestTranslationJobFixture$")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.Env = append(os.Environ(), translationJobFixture+"="+mode, "SPOTVERSE_TRANSLATION_FIXTURE_PATH="+path)
	return cmd
}

func TestTranslationJobFixture(t *testing.T) {
	switch os.Getenv(translationJobFixture) {
	case "parent":
		path := os.Getenv("SPOTVERSE_TRANSLATION_FIXTURE_PATH")
		worker := translationFixtureCommand("worker", path)
		if err := worker.Start(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strconv.Itoa(worker.Process.Pid)), 0600); err != nil {
			t.Fatal(err)
		}
		_ = worker.Wait()
	case "worker":
		time.Sleep(45 * time.Second)
	}
}

// A job reaps its child and grandchild, never a separate runtime with the
// same executable name. Fixtures are hidden and use no real translation.
func TestTranslationWindowsJobReapsOnlyOwnedTree(t *testing.T) {
	path := filepath.Join(t.TempDir(), "child.pid")
	unrelated := translationFixtureCommand("worker", "")
	if err := unrelated.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = unrelated.Process.Kill(); _ = unrelated.Wait() }()
	unrelatedHandle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(unrelated.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(unrelatedHandle)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	root := translationFixtureCommand("parent", path)
	done, err := startTranslationJob(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	var childID uint64
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			t.Fatalf("fixture parent quit before starting its child: %v", err)
		default:
		}
		if b, err := os.ReadFile(path); err == nil {
			childID, _ = strconv.ParseUint(strings.TrimSpace(string(b)), 10, 32)
			if childID > 0 {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	if childID == 0 {
		t.Fatal("translation fixture never reported its child")
	}
	child, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(childID))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(child)
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatal(fmt.Errorf("wrong job cancel result: %v", err))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("owned job did not stop")
	}
	if state, err := windows.WaitForSingleObject(child, 3000); err != nil || state != windows.WAIT_OBJECT_0 {
		t.Fatalf("owned child remains: %d %v", state, err)
	}
	if state, _ := windows.WaitForSingleObject(unrelatedHandle, 0); state != uint32(windows.WAIT_TIMEOUT) {
		t.Fatal("unrelated fixture was stopped")
	}
}
