package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// What undo takes back in a file is kept as its window closes, for the next
// one to go on from. It is kept with the settings, a file for each, and goes
// once the user has not opened the file for a while.

const (
	// maxHistory is how many bytes are kept for a file, its latest steps,
	// and maxHistories for all of them.
	maxHistory   = 2 << 20
	maxHistories = 20 << 20
	// historyAge is how long it is kept.
	historyAge = 30 * 24 * time.Hour
)

const historyExt = ".undo"

// historyDir returns where the histories are, or "".
func (s *settings) historyDir() string {
	if s.path == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(s.path), "History")
}

// historyFile returns the file that has the history of the one at path, whose
// name does not say which that is, or "".
func (s *settings) historyFile(path string) string {
	dir := s.historyDir()
	if dir == "" || path == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(path))
	return filepath.Join(dir, hex.EncodeToString(sum[:16])+historyExt)
}

// history returns what is kept for the file at path, or nil.
func (s *settings) history(path string) []byte {
	name := s.historyFile(path)
	if name == "" {
		return nil
	}
	info, err := os.Stat(name)
	if err != nil || time.Since(info.ModTime()) > historyAge {
		return nil
	}
	b, err := os.ReadFile(name)
	if err != nil {
		log.Printf("crane: history: %v", err)
	}
	return b
}

// setHistory keeps h for the file at path, or nothing if it is nil.
func (s *settings) setHistory(path string, h []byte) {
	name := s.historyFile(path)
	if name == "" {
		return
	}
	var err error
	if h == nil {
		if err = os.Remove(name); errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
	} else if err = os.MkdirAll(filepath.Dir(name), 0o700); err == nil {
		tmp := name + ".tmp"
		if err = os.WriteFile(tmp, h, 0o600); err == nil {
			err = os.Rename(tmp, name)
		}
	}
	if err != nil {
		log.Printf("crane: history: %v", err)
	}
	s.pruneHistories()
}

// pruneHistories removes the histories that are too old, and then the oldest
// ones while there is too much of them.
func (s *settings) pruneHistories() {
	dir := s.historyDir()
	if dir == "" {
		return
	}
	entries, _ := os.ReadDir(dir) // none, before the first
	var kept []fs.FileInfo
	for _, e := range entries {
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			kept = append(kept, info)
		}
	}
	slices.SortFunc(kept, func(a, b fs.FileInfo) int {
		return cmp.Or(b.ModTime().Compare(a.ModTime()), cmp.Compare(a.Name(), b.Name()))
	})
	all := int64(0)
	for _, info := range kept {
		// Another ending is of a history that was not written to its end.
		if filepath.Ext(info.Name()) == historyExt && time.Since(info.ModTime()) <= historyAge {
			if all += info.Size(); all <= maxHistories {
				continue
			}
		}
		if err := os.Remove(filepath.Join(dir, info.Name())); err != nil {
			log.Printf("crane: history: %v", err)
		}
	}
}
