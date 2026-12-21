//go:build !baremetal && !nintendoswitch && !wasip1 && !wasm_unknown && !wasip2

package os_test

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestChtimes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	atime := time.Unix(1600000000, 123456789)
	mtime := time.Unix(1600000001, 987654321)
	for _, test := range []struct {
		access, modified         time.Time
		wantAccess, wantModified time.Time
	}{
		{atime, mtime, atime, mtime},
		{time.Time{}, atime, atime, atime},
		{mtime, time.Time{}, mtime, atime},
		{time.Time{}, time.Time{}, mtime, atime},
	} {
		if err := os.Chtimes(path, test.access, test.modified); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		gotAccess := time.Unix(fi.Sys().(*syscall.Stat_t).Atim.Unix())
		if !gotAccess.Equal(test.wantAccess) || !fi.ModTime().Equal(test.wantModified) {
			t.Fatalf("Chtimes(%v, %v) set times to (%v, %v), want (%v, %v)",
				test.access, test.modified, gotAccess, fi.ModTime(), test.wantAccess, test.wantModified)
		}
	}
}

func TestChtimesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing")
	err := os.Chtimes(path, time.Time{}, time.Now())
	var pe *os.PathError
	if !errors.As(err, &pe) || pe.Op != "chtimes" || pe.Path != path || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Chtimes(%q) = %v, want a PathError for a missing file", path, err)
	}
}
