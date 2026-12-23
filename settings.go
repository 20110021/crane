package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/livemd"
)

// settings are what the user chose, kept in a file of the app's. Use them on
// the main thread.
type settings struct {
	// Indent is how the paragraphs of a document start, unless the user
	// chose otherwise for its file: one of Files, the latest last.
	Indent string       `json:"indent,omitempty"`
	Files  []fileChoice `json:"files,omitempty"`

	// Width names how wide the text is, one of textWidths.
	Width string `json:"width,omitempty"`
	// FontSize is the text's, one of fontSizes.
	FontSize float32 `json:"fontSize,omitempty"`

	// HideCount hides the count of the text.
	HideCount bool `json:"hideCount,omitempty"`

	path string
}

// fileChoice is what the user chose for a file.
type fileChoice struct {
	Path   string `json:"path"`
	Indent string `json:"indent"`
}

// maxFiles is how many files the settings remember.
const maxFiles = 500

// indentNames are the indents as the settings file has them.
var indentNames = map[livemd.Indent]string{
	livemd.IndentNone: "none", livemd.IndentAuto: "auto", livemd.IndentTyped: "tab",
}

func indentNamed(name string) (livemd.Indent, bool) {
	for in, n := range indentNames {
		if n == name {
			return in, true
		}
	}
	return livemd.IndentTyped, false
}

// prefs returns the app's settings, read as they are first asked for.
var prefs = sync.OnceValue(func() *settings {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Printf("crane: settings: %v", err)
		return &settings{}
	}
	return readSettings(filepath.Join(dir, "settings.json"))
})

// readSettings reads the settings at path; without any, or with a file that
// is none, they are the defaults.
func readSettings(path string) *settings {
	s := &settings{}
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, s)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("crane: settings: %v", err)
		s = &settings{}
	}
	s.path = path
	return s
}

// save writes the settings, all of them or none.
func (s *settings) save() {
	if s.path == "" {
		return
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err == nil {
		tmp := s.path + ".tmp"
		if err = os.WriteFile(tmp, b, 0o600); err == nil {
			err = os.Rename(tmp, s.path)
		}
	}
	if err != nil {
		log.Printf("crane: settings: %v", err)
	}
}

// indent returns how paragraphs start in documents the user chose nothing
// for.
func (s *settings) indent() livemd.Indent {
	in, _ := indentNamed(s.Indent)
	return in
}

func (s *settings) setIndent(in livemd.Indent) {
	s.Indent = indentNames[in]
	s.save()
}

// width returns the name of how wide the text is.
func (s *settings) width() string {
	for _, w := range textWidths {
		if w.name == s.Width {
			return s.Width
		}
	}
	return standardWidth
}

func (s *settings) setWidth(name string) {
	s.Width = name
	s.save()
}

// fontSize returns how large the text is.
func (s *settings) fontSize() float32 {
	if slices.Contains(fontSizes, s.FontSize) {
		return s.FontSize
	}
	return defaultFontSize
}

func (s *settings) setFontSize(size float32) {
	s.FontSize = size
	s.save()
}

// setCount shows the count of the text, or hides it.
func (s *settings) setCount(on bool) {
	s.HideCount = !on
	s.save()
}

// indentOf returns what the user chose for the file at path, or nil.
func (s *settings) indentOf(path string) *livemd.Indent {
	for _, f := range s.Files {
		if f.Path == path && path != "" {
			if in, ok := indentNamed(f.Indent); ok {
				return &in
			}
		}
	}
	return nil
}

// setIndentOf remembers what the user chose for the file at path.
func (s *settings) setIndentOf(path string, in livemd.Indent) {
	if path == "" {
		return
	}
	s.Files = slices.DeleteFunc(s.Files, func(f fileChoice) bool { return f.Path == path })
	s.Files = append(s.Files, fileChoice{path, indentNames[in]})
	s.Files = s.Files[max(len(s.Files)-maxFiles, 0):]
	s.save()
}
