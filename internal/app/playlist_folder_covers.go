package app

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
)

const folderCoverFileLimit = 8 << 10

var errFolderCoverData = errors.New("invalid folder cover choices")

// Cover choices have a separate, bounded companion file. Older Preview
// versions strictly decode the folder store and must still be able to open it.
func folderCoverPath(folderPath string) string { return folderPath + ".covers" }

func readFolderCoverChoices(folderPath string) (map[int]string, error) {
	path := folderCoverPath(folderPath)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > folderCoverFileLimit {
		return nil, errFolderCoverData
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, folderCoverFileLimit+1))
	if err != nil {
		return nil, err
	}
	var choices map[int]string
	if len(raw) > folderCoverFileLimit || json.Unmarshal(raw, &choices) != nil || len(choices) > maxPlaylistFolders {
		return nil, errFolderCoverData
	}
	for id, uri := range choices {
		if id <= 0 || !validFolderPlaylist(uri) {
			return nil, errFolderCoverData
		}
	}
	return choices, nil
}

func writeFolderCoverChoices(folderPath string, choices map[int]string) error {
	raw, err := json.Marshal(choices)
	if err != nil {
		return err
	}
	if len(raw) > folderCoverFileLimit {
		return errFolderCoverData
	}
	return writePlaylistFolderStore(folderCoverPath(folderPath), raw)
}

func folderHasMember(f *playlistFolder, uri string) bool {
	return f != nil && uri != "" && slices.ContainsFunc(f.Playlists, func(entry folderEntry) bool { return entry.URI == uri })
}

func pruneFolderCoverChoices(choices map[int]string, folders *playlistFolderStore) bool {
	changed := false
	for id, uri := range choices {
		if !folderHasMember(folders.folder(id), uri) {
			delete(choices, id)
			changed = true
		}
	}
	return changed
}

// Edit the original folder file, retiring stale choices before the primary
// write. A failure to retire a valid choice leaves membership untouched. If
// the second write fails, the only effect is falling back to automatic art;
// an override can never be resurrected by removing and re-adding a member.
func changeFoldersAndPruneCovers(path string, mutate func(*playlistFolderStore) error) (playlistFolderStore, map[int]string, bool, error) {
	var choices map[int]string
	pruned := false
	store, err := changePlaylistFolderStore(path, func(folders *playlistFolderStore) error {
		var readErr error
		choices, readErr = readFolderCoverChoices(path)
		if readErr != nil && !errors.Is(readErr, errFolderCoverData) {
			return readErr
		}
		// Check the pre-edit store first so a new folder cannot inherit a
		// stale choice if a previously empty store reuses the same ID.
		changedBefore := pruneFolderCoverChoices(choices, folders)
		if err := mutate(folders); err != nil {
			return err
		}
		if changedAfter := pruneFolderCoverChoices(choices, folders); changedBefore || changedAfter {
			if !folders.valid() {
				return errFolderData
			}
			if err := writeFolderCoverChoices(path, choices); err != nil {
				return err
			}
			pruned = true
		}
		return nil
	})
	return store, choices, pruned, err
}

func (a *app) setPlaylistFolderCover(id int, member string) bool {
	v := &a.folders
	if v.account == "" || v.account != a.playlistFolderAccount() || v.path == "" || v.loadFailed {
		return false
	}
	fail := func() bool {
		v.notice = "Could not save your folder cover."
		a.redraw()
		return false
	}
	folders, err := readPlaylistFolderStore(v.path)
	if err != nil || !folderHasMember(folders.folder(id), member) {
		return fail()
	}
	choices, err := readFolderCoverChoices(v.path)
	if err != nil {
		return fail()
	}
	pruneFolderCoverChoices(choices, &folders)
	if choices[id] == member {
		delete(choices, id)
	} else {
		if choices == nil {
			choices = make(map[int]string)
		}
		choices[id] = member
	}
	if err := writeFolderCoverChoices(v.path, choices); err != nil {
		return fail()
	}
	v.covers, v.notice = choices, ""
	a.redraw()
	return true
}
