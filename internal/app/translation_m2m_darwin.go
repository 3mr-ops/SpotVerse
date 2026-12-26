//go:build darwin

package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"vinyl/internal/player"
)

func m2mRuntimeDir() string {
	root, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(root) {
		return ""
	}
	name := "SpotVerse"
	if PrivatePreview {
		name = "SpotVerse Preview"
	}
	return filepath.Join(root, name, "Offline Translation", "M2M100-"+runtime.GOARCH)
}

func macM2MPython(dir string) string { return filepath.Join(dir, "python", "bin", "python3.12") }
func m2mReady() bool {
	dir := m2mRuntimeDir()
	if !macM2MRuntimeReady(dir, runtime.GOARCH) {
		return false
	}
	info, err := os.Stat(macM2MPython(dir))
	return err == nil && info.Mode().Perm()&0111 != 0
}

func macM2MLock(parent, name string) (*os.File, error) {
	if err := os.MkdirAll(parent, 0700); err != nil {
		return nil, err
	}
	fd, err := unix.Open(filepath.Join(parent, name), unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), name)
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// Start only the installer or worker that we own; cancel its dedicated process
// group, never enumerate or terminate other Python processes. The long-lived
// worker additionally observes an inherited parent pipe on unexpected exit.
func macTranslationCommand(ctx context.Context, dir string, output io.Writer, program string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, output, output
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		// Ask the Go process handle first so an already-reaped child is
		// never treated as another process with a recycled numeric PID.
		if err := cmd.Process.Signal(syscall.Signal(0)); err != nil {
			return err
		}
		err := unix.Kill(-cmd.Process.Pid, unix.SIGKILL)
		if errors.Is(err, unix.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 2 * time.Second
	// Do not load system/user Python, pip or dynamic-library configuration.
	// Python and its dependencies are installed into this exact private runtime.
	cmd.Env = []string{"PATH=/usr/bin:/bin", "TMPDIR=" + dir, "HOME=" + dir, "LC_CTYPE=UTF-8"}
	return cmd
}

func installM2MTranslation(ctx context.Context, assets fs.FS) (result error) {
	if m2mReady() {
		return nil
	}
	dir := m2mRuntimeDir()
	if dir == "" || assets == nil {
		return errors.New("M2M runtime directory or assets unavailable")
	}
	parent := filepath.Dir(dir)
	lock, err := macM2MLock(parent, "m2m-install.lock")
	if err != nil {
		return err
	}
	defer lock.Close()
	if m2mReady() {
		return nil
	}
	if _, err := os.Lstat(dir); err == nil {
		return errors.New("unexpected partial translation runtime; no files were overwritten")
	} else if !os.IsNotExist(err) {
		return err
	}
	// Avoid starting a half-gigabyte download if extraction cannot fit.
	var disk unix.Statfs_t
	if err := unix.Statfs(parent, &disk); err == nil && uint64(disk.Bavail)*uint64(disk.Bsize) < 1100*m2mMiB {
		return errors.New("less than 1100 MiB of free disk space for offline translation")
	}
	logFile, err := os.OpenFile(filepath.Join(parent, "m2m-install.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if result != nil {
			fmt.Fprintln(logFile, "M2M100 setup failed:", result)
		}
		logFile.Close()
	}()
	fmt.Fprintln(logFile, "M2M100 macOS setup started:", time.Now().Format(time.RFC3339))
	stage, err := os.MkdirTemp(parent, ".m2m-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage) // only the private staging directory just created
	downloads := filepath.Join(stage, "downloads")
	model := filepath.Join(stage, "model")
	for _, p := range []string{downloads, model} {
		if err := os.Mkdir(p, 0700); err != nil {
			return err
		}
	}
	py, wheels, models, err := macM2MAssets(runtime.GOARCH)
	if err != nil {
		return err
	}
	// Download packages from their published HTTPS locations, no Spotify
	// credentials, account state, or lyrics. The user explicitly initiated
	// this installation. The entire payload must match its pinned SHA-256.
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 15 * time.Second, ResponseHeaderTimeout: 30 * time.Second}
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 42 * time.Minute, Transport: transport, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 8 || req.URL.Scheme != "https" || req.URL.User != nil {
			return errors.New("untrusted translation download redirect")
		}
		return nil
	}}
	download := func(root string, a m2mDownloadAsset) (string, error) {
		fmt.Fprintln(logFile, "Download verified asset:", a.name)
		return fetchM2MAsset(ctx, client, root, a)
	}
	archive, err := download(downloads, py)
	if err != nil {
		return err
	}
	if err := macTranslationCommand(ctx, stage, logFile, "/usr/bin/tar", "-xzf", archive, "-C", stage).Run(); err != nil {
		return err
	}
	if err := os.Remove(archive); err != nil {
		return err
	}
	python := macM2MPython(stage)
	resolved, err := filepath.EvalSymlinks(python)
	if err != nil || !strings.HasPrefix(resolved, stage+string(os.PathSeparator)) {
		return errors.New("unexpected standalone Python layout")
	}
	if err := macTranslationCommand(ctx, stage, logFile, python, "-I", "-B", "-m", "ensurepip", "--upgrade").Run(); err != nil {
		return err
	}
	pip := []string{"-I", "-B", "-m", "pip", "--isolated", "--disable-pip-version-check", "install", "--no-deps", "--no-index", "--no-cache-dir", "--only-binary=:all:"}
	for _, wheel := range wheels {
		path, err := download(downloads, wheel)
		if err != nil {
			return err
		}
		pip = append(pip, path)
	}
	if err := macTranslationCommand(ctx, stage, logFile, python, pip...).Run(); err != nil {
		return err
	}
	for _, asset := range models {
		if _, err := download(model, asset); err != nil {
			return err
		}
	}
	body, err := fs.ReadFile(assets, "scripts/serve-m2m-translation.py")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "serve.py"), body, 0600); err != nil {
		return err
	}
	// The existing check verifies a synthetic English-to-Arabic translation
	// against the downloaded CPU model before any ready marker is written.
	if err := macTranslationCommand(ctx, stage, logFile, python, "-I", "-B", "-u", filepath.Join(stage, "serve.py"), "--check").Run(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.RemoveAll(downloads); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "ready-v1"), []byte(macM2MMarker(runtime.GOARCH)), 0600); err != nil {
		return err
	}
	if !macM2MRuntimeReady(stage, runtime.GOARCH) {
		return errors.New("M2M100 setup did not produce a ready runtime")
	}
	// One atomic promotion. Never launch an incomplete staging directory.
	if err := os.Rename(stage, dir); err != nil {
		return err
	}
	return nil
}

func runM2MTranslation(ctx context.Context, status func(string, bool)) {
	fail := func() { status("M2M100 translation could not start.", false) }
	if ctx.Err() != nil {
		return
	}
	if !m2mReady() {
		fail()
		return
	}
	dir := m2mRuntimeDir()
	lock, err := macM2MLock(filepath.Dir(dir), "m2m-worker.lock")
	if err != nil {
		fail()
		return
	}
	defer lock.Close()
	port := player.M2MTranslationPort
	// Never select a listener that was already present on the model's port.
	dial := net.Dialer{Timeout: 180 * time.Millisecond}
	if conn, err := dial.DialContext(ctx, "tcp", "127.0.0.1:"+port); err == nil {
		conn.Close()
		fail()
		return
	}
	output, err := os.OpenFile(filepath.Join(filepath.Dir(dir), "m2m-worker.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		fail()
		return
	}
	defer output.Close()
	read, write, err := os.Pipe()
	if err != nil {
		fail()
		return
	}
	defer read.Close()
	defer write.Close()
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		fail()
		return
	}
	token := hex.EncodeToString(nonce[:])
	workerCtx, cancelWorker := context.WithCancel(ctx)
	defer cancelWorker()
	cmd := macTranslationCommand(workerCtx, dir, output, macM2MPython(dir), "-I", "-B", "-u", filepath.Join(dir, "serve.py"), port)
	cmd.ExtraFiles = []*os.File{read}
	cmd.Env = append(cmd.Env, "SPOTVERSE_PARENT_FD=3", "SPOTVERSE_WORKER_NONCE="+token)
	if err := cmd.Start(); err != nil {
		if ctx.Err() == nil {
			fail()
		}
		return
	}
	read.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	startup := time.NewTimer(3 * time.Minute)
	defer startup.Stop()
	for {
		select {
		case <-ctx.Done():
			write.Close()
			<-done
			return
		case err := <-done:
			if ctx.Err() == nil {
				log.Printf("M2M macOS worker: %v", err)
				fail()
			}
			return
		case <-startup.C:
			// No forever-polling if a model hangs or an unexpected service
			// occupies the port after preflight. Reap only our own worker.
			cancelWorker()
			write.Close()
			<-done
			if ctx.Err() == nil {
				fail()
			}
			return
		case <-tick.C:
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, player.M2MTranslationURL+"/languages", nil)
			response, err := client.Do(req)
			if err != nil {
				continue
			}
			response.Body.Close()
			// Readiness must come from the process we just started, rather
			// than a different service answering on the same address.
			if response.StatusCode != http.StatusOK || response.Header.Get("X-SpotVerse-Worker") != token {
				continue
			}
			startup.Stop()
			status("", true)
			err = <-done
			if ctx.Err() == nil {
				log.Printf("M2M macOS worker: %v", err)
				fail()
			}
			return
		}
	}
}
