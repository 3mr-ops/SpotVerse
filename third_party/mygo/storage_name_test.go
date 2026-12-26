//go:build !js

package mygo

import "testing"

// A rename must not fork app data, logs, cache, registered app identity or
// single-instance ownership. This tests path computation only; no path is opened.
func TestStorageNamePreservesIdentity(t *testing.T) {
	App.mu.Lock()
	old, oldStorage := App.name, App.storageName
	App.mu.Unlock()
	t.Cleanup(func() { App.SetName(old); App.SetStorageName(oldStorage) })
	App.SetName("Legacy QA")
	App.SetStorageName("")
	if App.StorageName() != "Legacy QA" {
		t.Fatal("default storage should follow the visible name")
	}
	paths := map[PathName]string{}
	for _, n := range []PathName{PathUserData, PathCache, PathLogs} {
		p, _, err := defaultPath(n)
		if err != nil {
			t.Fatal(err)
		}
		paths[n] = p
	}
	oldLock, oldID := singleInstanceKey(App.StorageName()), appID()
	App.SetStorageName("Legacy QA")
	App.SetName("Renamed QA")
	if App.Name() != "Renamed QA" || App.StorageName() != "Legacy QA" || singleInstanceKey(App.StorageName()) != oldLock || appID() != oldID {
		t.Fatal("display rename changed stable runtime identity")
	}
	for n, want := range paths {
		got, _, err := defaultPath(n)
		if err != nil || got != want {
			t.Fatalf("path %s = %q, want %q (%v)", n, got, want, err)
		}
	}
	App.SetStorageName("")
	if App.StorageName() != App.Name() {
		t.Fatal("clear storage should restore default")
	}
}
