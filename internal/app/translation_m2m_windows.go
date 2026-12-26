package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"

	"vinyl/internal/player"
)

func m2mRuntimeDir() string {
	if root := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(root) {
		return filepath.Join(root, "SpotVerse", "M2M100")
	}
	return ""
}

func m2mReady() bool {
	dir := m2mRuntimeDir()
	if dir == "" {
		return false
	}
	for _, name := range []string{"ready-v1", "serve.py", filepath.Join("python", "python.exe"), filepath.Join("model", "model.bin")} {
		f, e := os.Stat(filepath.Join(dir, name))
		if e != nil || !f.Mode().IsRegular() || f.Size() == 0 {
			return false
		}
	}
	return true
}

func installM2MTranslation(ctx context.Context, assets fs.FS) error {
	if m2mReady() {
		return nil
	}
	dir := m2mRuntimeDir()
	if dir == "" || assets == nil {
		return errors.New("M2M runtime directory or assets unavailable")
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	disk := filepath.Join(parent, "m2m-install.log")
	output, err := os.OpenFile(disk, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer output.Close()
	fmt.Fprintln(output, "M2M100 setup started:", time.Now().Format(time.RFC3339))
	stage, err := os.MkdirTemp(parent, "m2m-install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, file := range []string{"install-m2m-translation.ps1", "serve-m2m-translation.py"} {
		body, err := fs.ReadFile(assets, "scripts/"+file)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(stage, file), body, 0600); err != nil {
			return err
		}
	}
	root := os.Getenv("SystemRoot")
	if !filepath.IsAbs(root) {
		return errors.New("Windows runtime directory unavailable")
	}
	powershell := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(stage, "install-m2m-translation.ps1"), "-InstallDirectory", dir, "-CacheDirectory", filepath.Join(parent, "m2m-downloads"))
	cmd.Stdout, cmd.Stderr = output, output
	done, err := startTranslationJob(ctx, cmd)
	if err != nil {
		return err
	}
	if err = <-done; err != nil {
		return err
	}
	if !m2mReady() {
		return errors.New("M2M100 setup did not produce a ready runtime")
	}
	return nil
}

func runM2MTranslation(ctx context.Context, status func(string, bool)) {
	fail := func() { status("M2M100 translation could not start.", false) }
	if !m2mReady() {
		fail()
		return
	}
	port := player.M2MTranslationPort
	lock, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr("Local\\SpotVerse-M2M100-Translation"))
	if err != nil {
		if lock != 0 {
			windows.CloseHandle(lock)
		}
		fail()
		return
	}
	defer windows.CloseHandle(lock)
	dial := net.Dialer{Timeout: 180 * time.Millisecond}
	if conn, err := dial.DialContext(ctx, "tcp", "127.0.0.1:"+port); err == nil {
		conn.Close()
		fail()
		return
	}
	dir := m2mRuntimeDir()
	output, err := os.Create(filepath.Join(filepath.Dir(dir), "m2m-worker.log"))
	if err != nil {
		fail()
		return
	}
	defer output.Close()
	cmd := exec.Command(filepath.Join(dir, "python", "python.exe"), "-B", "-X", "utf8", "-u", filepath.Join(dir, "serve.py"), port)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, output, output
	done, err := startTranslationJob(ctx, cmd)
	if err != nil {
		if ctx.Err() == nil {
			fail()
		}
		return
	}
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{Proxy: nil}}
	for {
		select {
		case <-ctx.Done():
			<-done
			return
		case e := <-done:
			if ctx.Err() == nil {
				log.Printf("M2M worker: %v", e)
				fail()
			}
			return
		case <-tick.C:
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, player.M2MTranslationURL+"/languages", nil)
			res, err := client.Do(req)
			if err != nil {
				continue
			}
			res.Body.Close()
			if res.StatusCode != http.StatusOK {
				continue
			}
			status("", true)
			e := <-done
			if ctx.Err() == nil {
				log.Printf("M2M worker: %v", e)
				fail()
			}
			return
		}
	}
}
