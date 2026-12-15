//go:build windows && amd64

package wincoe

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Only the refusals are tested: the success path would open a real Explorer window.
func TestOpenFolderInExplorerRefusals(t *testing.T) {
	for _, blank := range []string{"", "   ", "\t"} {
		if err := OpenFolderInExplorer(blank); !errors.Is(err, ErrEmptyPath) {
			t.Errorf("OpenFolderInExplorer(%q): err=%v, want ErrEmptyPath", blank, err)
		}
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "does", "not", "exist")
	if err := OpenFolderInExplorer(missing); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing dir must be refused before the shell shows an error dialog: err=%v", err)
	}

	file := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := OpenFolderInExplorer(file); !errors.Is(err, ErrNotADirectory) {
		t.Errorf("a file must be refused (the 'open' verb would run it): err=%v", err)
	}

	if err := OpenFolderInExplorer(dir + "\x00evil"); err == nil {
		t.Error("a path with an embedded NUL must be refused")
	}
}