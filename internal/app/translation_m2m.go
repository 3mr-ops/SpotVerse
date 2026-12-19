package app

import (
	"context"
	"io/fs"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"vinyl/internal/player"
)

const m2mCodes = "af am ar ast az ba be bg bn br bs ca ceb cs cy da de el en es et fa ff fi fr fy ga gd gl gu ha he hi hr ht hu hy id ig ilo is it ja jv ka kk km kn ko lb lg ln lo lt lv mg mk ml mn mr ms my ne nl no ns oc or pa pl ps pt ro ru sd si sk sl so sq sr ss su sv sw ta th tl tn tr uk ur uz vi wo xh yi yo zh zu"

func m2mLanguageOptions(headCode, headLabel string) ([]string, []string) {
	codes, labels := []string{headCode}, []string{headLabel}
	for _, code := range strings.Fields(m2mCodes) {
		tag, err := language.Parse(code)
		label := code
		if err == nil {
			if name := display.Self.Name(tag); name != "" {
				label = name
			}
		}
		codes, labels = append(codes, code), append(labels, label)
	}
	return codes, labels
}

func (s settings) usesM2M() bool {
	return bundledTranslationSupported && s.m2mInstalled && s.LyricsEngine != "argos"
}

func (a *app) installM2M() {
	tr := a.translationLifecycle
	if tr == nil || tr.installing {
		return
	}
	tr.installing = true
	tr.installNote = "Downloading offline model (about 545 MB)."
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	tr.installCancel = cancel
	go func() {
		defer cancel()
		err := installM2MTranslation(ctx, tr.assets)
		mygo.RunOnMain(func() {
			if a.translationLifecycle != tr {
				return
			}
			tr.installing = false
			tr.installCancel = nil
			if err != nil {
				tr.installNote = "M2M100 setup could not finish. Details are in m2m-install.log."
			} else {
				a.settings.m2mInstalled = true
				a.settings.LyricsEngine = "m2m"
				_ = a.settings.save()
				a.pl.SetLyricsOptions(a.settings.lyricsOptions())
				tr.installNote = ""
			}
			a.redraw()
		})
	}()
}

func InstallM2MTranslation(assets fs.FS) error {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()
	return installM2MTranslation(ctx, assets)
}

func managedTranslationEndpoint(endpoint string) bool {
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	return endpoint == player.BundledTranslationURL || endpoint == player.M2MTranslationURL
}
