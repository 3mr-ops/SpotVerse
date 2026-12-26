package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

// saveLocalPNG is used only after the user picks a Save PNG action.
// Cancellation doesn't render an image or write a file.
func saveLocalPNG(parent *mygo.Window, title, filename string, render func() ([]byte, error)) (bool, error) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent: parent, Title: title, DefaultPath: filename,
		Filters: []mygo.FileFilter{{Name: "PNG", Extensions: []string{"png"}}},
	})
	if err != nil || path == "" {
		return false, err
	}
	data, err := render()
	if err != nil {
		return false, err
	}
	err = writeNewPNG(path, data)
	return err == nil, err
}

func writeNewPNG(path string, data []byte) error {
	if filepath.Ext(path) == "" {
		path += ".png"
	}
	if !strings.EqualFold(filepath.Ext(path), ".png") {
		return errors.New("not a PNG path")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err // Never overwrite, even after adding the extension.
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}
