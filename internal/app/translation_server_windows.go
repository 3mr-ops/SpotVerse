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
	"strings"
	"time"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"

	"vinyl/internal/player"
)

const bundledTranslationSupported = true

func runBundledTranslation(ctx context.Context, assets fs.FS, status func(string, bool)) {
	exe, err := os.Executable()
	if err != nil {
		status("Offline translation could not start.", false)
		return
	}
	data, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		status("Offline translation could not start.", false)
		return
	}
	name := windows.StringToUTF16Ptr("Local\\SpotVerse-Bundled-Translation-" + player.BundledTranslationPort)
	lock, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if lock != 0 {
			windows.CloseHandle(lock)
		}
		status("Offline translation is already starting in another SpotVerse instance.", false)
		return
	}
	if err != nil {
		status("Offline translation could not start.", false)
		return
	}
	defer windows.CloseHandle(lock)
	portInUse := func() bool {
		dialer := net.Dialer{Timeout: 180 * time.Millisecond}
		conn, err := dialer.DialContext(ctx, "tcp", "127.0.0.1:"+player.BundledTranslationPort)
		if err != nil {
			return false
		}
		conn.Close()
		return true
	}
	if portInUse() {
		status("Offline translation port is already in use. No new worker was started.", false)
		return
	}
	if ctx.Err() != nil {
		return
	}
	dir := translationRuntime(exe, data)
	if err := os.MkdirAll(data, 0700); err != nil {
		log.Printf("translation profile: %v", err)
		return
	}
	output, err := os.Create(filepath.Join(data, "translation.log"))
	if err != nil {
		log.Printf("translation server: %v", err)
		return
	}
	defer output.Close()
	if dir == "" {
		status("Setting up offline lyrics translation.", false)
		for attempt := 0; attempt < 3; attempt++ {
			dir, err = installTranslation(ctx, assets, output)
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				return
			}
			log.Printf("translation setup attempt %d: %v", attempt+1, err)
			if attempt == 2 {
				status("Offline translation setup could not finish. Details are in translation.log.", false)
				return
			}
			status("Retrying offline lyrics setup…", false)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(attempt+1) * 5 * time.Second):
			}
		}
	}
	if ctx.Err() != nil {
		return
	}
	if portInUse() {
		status("Offline translation port is already in use. No new worker was started.", false)
		return
	}
	status("Starting offline lyrics translation.", false)
	cmd := exec.Command(filepath.Join(dir, "python", "python.exe"), "-u", filepath.Join(dir, "serve.py"), player.BundledTranslationPort, data)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = output, output
	done, err := startTranslationJob(ctx, cmd)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("translation server: %v", err)
			status("Offline translation could not start. Details are in translation.log.", false)
		}
		return
	}
	client := &http.Client{Timeout: time.Second}
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			if ctx.Err() == nil {
				log.Printf("translation server: %v", err)
				status("Offline translation could not start. Details are in translation.log.", false)
			}
			return
		case <-ctx.Done():
			<-done
			return
		case <-tick.C:
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, player.BundledTranslationURL+"/languages", nil)
			response, err := client.Do(req)
			if err != nil {
				continue
			}
			response.Body.Close()
			if response.StatusCode != http.StatusOK {
				continue
			}
			status("", true)
			err = <-done
			if ctx.Err() == nil {
				log.Printf("translation server: %v", err)
				status("Offline translation could not start. Details are in translation.log.", false)
			}
			return
		}
	}
}

func installTranslation(ctx context.Context, assets fs.FS, output *os.File) (string, error) {
	if assets == nil {
		return "", fmt.Errorf("offline translation assets are unavailable")
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return "", fmt.Errorf("LOCALAPPDATA is unavailable")
	}
	dir := filepath.Join(local, "SpotVerse", "LibreTranslate")
	stage, err := os.MkdirTemp("", "spotverse-setup-")
	if err != nil {
		return "", err
	}
	for _, name := range []string{"install-spotverse-translation.ps1", "serve-translation.py"} {
		body, err := fs.ReadFile(assets, "scripts/"+name)
		if err != nil {
			_ = os.RemoveAll(stage)
			return "", err
		}
		if err = os.WriteFile(filepath.Join(stage, name), body, 0600); err != nil {
			_ = os.RemoveAll(stage)
			return "", err
		}
	}
	defer os.RemoveAll(stage)
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(stage, "install-spotverse-translation.ps1"), "-InstallDirectory", dir)
	cmd.Stdout, cmd.Stderr = output, output
	done, err := startTranslationJob(ctx, cmd)
	if err != nil {
		return "", err
	}
	if err := <-done; err != nil {
		return "", err
	}
	return dir, nil
}
func translationRuntime(exe, profile string) string {
	candidates := []string{filepath.Join(filepath.Dir(exe), "LibreTranslate")}
	if saved, err := os.ReadFile(filepath.Join(profile, "translation-runtime.txt")); err == nil {
		path := strings.TrimSpace(strings.TrimPrefix(string(saved), "\uFEFF"))
		if filepath.IsAbs(path) {
			candidates = append(candidates, path)
		}
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		candidates = append(candidates, filepath.Join(local, "SpotVerse", "LibreTranslate"))
	}
	for _, path := range candidates {
		if _, err := os.Stat(filepath.Join(path, "serve.py")); err == nil {
			if _, err := os.Stat(filepath.Join(path, "python", "python.exe")); err == nil {
				return path
			}
		}
	}
	return ""
}
