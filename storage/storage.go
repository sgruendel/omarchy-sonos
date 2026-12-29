// Package storage persists JSON state with private, atomic replacement.
package storage

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// maxStateBytes is far above what the backend saves: a few addresses and
// preferences, or one RP session.
const maxStateBytes = 1 << 20

var errTooLarge = errors.New("state is too large")

// Save atomically replaces private state. Credentials never appear in snapshots.
func Save(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(value, jsontext.WithIndent("  "), json.Deterministic(true))
	if err != nil {
		return err
	}
	// Load would refuse the file, so keep the previous one.
	if len(data) > maxStateBytes {
		return errTooLarge
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Load decodes JSON state. Missing files leave value unchanged. It only reads
// regular files of a limited size, so nothing at path can hold up the caller.
func Load(path string, value any) error {
	return load(path, value, false)
}

// LoadPrivate also rejects files with group or other permissions before decoding.
func LoadPrivate(path string, value any) error {
	return load(path, value, true)
}

func load(path string, value any, private bool) error {
	// Without O_NONBLOCK, opening a named pipe waits for a writer.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("state is not a regular file")
	}
	if private && info.Mode().Perm()&0077 != 0 {
		return errors.New("private state file has group or other permissions")
	}
	// The file can still grow after Stat, so limit what is read.
	data, err := io.ReadAll(io.LimitReader(f, maxStateBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxStateBytes {
		return errTooLarge
	}
	return json.Unmarshal(data, value)
}
