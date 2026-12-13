package app

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/egoist/mygo"

	"vinyl/internal/player"
)

func (a *app) startBundledTranslation(assets fs.FS) func() {
	exe, err := os.Executable()
	if err != nil {
		return func() {}
	}
	data, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return func() {}
	}
	dir := translationRuntime(exe, data)
	if dir == "" {
		a.translationSetup = "Setting up offline lyrics translation…"
	}
	ctx, cancel := context.WithCancel(context.Background())
	go a.runTranslation(ctx, assets, data, dir)
	return cancel
}

func (a *app) runTranslation(ctx context.Context, assets fs.FS, data, dir string) {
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
	status := func(message string, ready bool) {
		mygo.RunOnMain(func() {
			if ctx.Err() != nil {
				return
			}
			a.translationSetup = message
			if ready && a.pl != nil {
				a.pl.BundledTranslationReady()
			}
			a.redraw()
		})
	}
	if dir == "" {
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
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "python", "python.exe"), "-u", filepath.Join(dir, "serve.py"), player.BundledTranslationPort, data)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Start(); err != nil {
		log.Printf("translation server: %v", err)
		status("Offline translation could not start. Details are in translation.log.", false)
		return
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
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
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(stage, "install-spotverse-translation.ps1"), "-InstallDirectory", dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(stage)
		return "", err
	}
	done := make(chan error, 1)
	go func() { err := cmd.Wait(); _ = os.RemoveAll(stage); done <- err }()
	select {
	case err := <-done:
		return dir, err
	case <-ctx.Done():
		return "", ctx.Err()
	}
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
