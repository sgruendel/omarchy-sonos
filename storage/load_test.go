package storage

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLoadRejectsUnsuitableFiles(t *testing.T) {
	valid := `{"value":"saved"}`
	for _, tt := range []struct {
		name   string
		create func(path string) error
		ok     bool
	}{
		{"largest", func(path string) error {
			return os.WriteFile(path, []byte(valid+strings.Repeat(" ", maxStateBytes-len(valid))), 0600)
		}, true},
		{"too large", func(path string) error {
			return os.WriteFile(path, []byte(valid+strings.Repeat(" ", maxStateBytes-len(valid)+1)), 0600)
		}, false},
		{"pipe", func(path string) error { return syscall.Mkfifo(path, 0600) }, false},
		{"directory", func(path string) error { return os.Mkdir(path, 0700) }, false},
		{"endless device", func(path string) error { return os.Symlink("/dev/zero", path) }, false},
	} {
		for _, loader := range []struct {
			name string
			load func(string, any) error
		}{{"state", Load}, {"private", LoadPrivate}} {
			t.Run(tt.name+"/"+loader.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "state.json")
				if err := tt.create(path); err != nil {
					t.Fatal(err)
				}
				var got map[string]string
				loaded := make(chan error, 1)
				go func() { loaded <- loader.load(path, &got) }()
				select {
				case err := <-loaded:
					if (err == nil) != tt.ok || (got != nil) != tt.ok {
						t.Fatalf("load = %v, value %v", err, got)
					}
				case <-time.After(5 * time.Second):
					t.Fatal("load is blocked")
				}
			})
		}
	}
}

func TestSaveRejectsStateThatLoadWouldRefuse(t *testing.T) {
	// The JSON string adds two quotes to the text.
	largest := strings.Repeat("x", maxStateBytes-2)
	path := filepath.Join(t.TempDir(), "state.json")
	if err := Save(path, largest); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, largest+"x"); err == nil {
		t.Error("saved state that is too large to load")
	}
	var got string
	if err := Load(path, &got); err != nil || got != largest {
		t.Fatalf("previous state was lost: %v, %d bytes", err, len(got))
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("rejected save left files behind: %v, %v", entries, err)
	}
}
