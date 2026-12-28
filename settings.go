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
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/livemd"
)

// settings are what the user chose, kept in a file of the app's. Use them on
// the main thread.
type settings struct {
	// Indent is how the paragraphs of a document start, unless the user
	// chose otherwise for its file.
	Indent string `json:"indent,omitempty"`
	// Open are the files that were open when the app last quit, the one in
	// front last, until it starts again.
	Open []string `json:"open,omitempty"`
	// Files are what is remembered of files, the latest last.
	Files []fileNote `json:"files,omitempty"`

	// Width names how wide the text is, one of textWidths.
	Width string `json:"width,omitempty"`
	// FontSize is the text's, one of fontSizes.
	FontSize float32 `json:"fontSize,omitempty"`

	// HideCount hides the count of the text.
	HideCount bool `json:"hideCount,omitempty"`

	// UpdateChecked is when the app last asked for newer versions as it
	// started, and UpdateTold the last one it told of.
	UpdateChecked time.Time `json:"updateChecked,omitzero"`
	UpdateTold    string    `json:"updateTold,omitempty"`

	path string
}

// fileNote is what is remembered of a file: the indent the user chose for it,
// if they did, whether it is not to be changed, and where they left it.
type fileNote struct {
	Path   string `json:"path"`
	Indent string `json:"indent,omitempty"`
	// ReadOnly is of Crane alone: the file is as writable as it was.
	ReadOnly bool `json:"readOnly,omitempty"`
	place
}

// place is where the user is in a document: the rune the caret is at, and
// what the view shows from, as livemd.Viewport has it.
type place struct {
	Caret int     `json:"caret,omitempty"`
	Top   int     `json:"top,omitempty"`
	Above float32 `json:"above,omitempty"`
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

func (s *settings) setUpdateChecked(at time.Time) {
	s.UpdateChecked = at.UTC().Truncate(time.Second)
	s.save()
}

func (s *settings) setUpdateTold(version string) {
	s.UpdateTold = version
	s.save()
}

// setOpen remembers the files open as the app quits.
func (s *settings) setOpen(files []string) {
	if len(files) > 0 || len(s.Open) > 0 {
		s.Open = files
		s.save()
	}
}

// takeOpen returns the files that were open as the app last quit, and
// forgets them: should one of them end the app, the next start is without it.
func (s *settings) takeOpen() []string {
	files := s.Open
	s.setOpen(nil)
	return files
}

// note returns what is remembered of the file at path.
func (s *settings) note(path string) fileNote {
	if i := slices.IndexFunc(s.Files, func(f fileNote) bool { return f.Path == path }); i >= 0 && path != "" {
		return s.Files[i]
	}
	return fileNote{Path: path}
}

// setNote remembers f, unless there is nothing to.
func (s *settings) setNote(f fileNote) {
	if f.Path == "" || f == s.note(f.Path) {
		return
	}
	s.Files = slices.DeleteFunc(s.Files, func(x fileNote) bool { return x.Path == f.Path })
	if f != (fileNote{Path: f.Path}) {
		s.Files = append(s.Files, f)
	}
	s.Files = s.Files[max(len(s.Files)-maxFiles, 0):]
	s.save()
}

// indentOf returns what the user chose for the file at path, or nil.
func (s *settings) indentOf(path string) *livemd.Indent {
	if in, ok := indentNamed(s.note(path).Indent); ok {
		return &in
	}
	return nil
}

// setIndentOf remembers what the user chose for the file at path.
func (s *settings) setIndentOf(path string, in livemd.Indent) {
	f := s.note(path)
	f.Indent = indentNames[in]
	s.setNote(f)
}

// setReadOnlyOf remembers whether the file at path is not to be changed.
func (s *settings) setReadOnlyOf(path string, on bool) {
	f := s.note(path)
	f.ReadOnly = on
	s.setNote(f)
}

// setPlaceOf remembers where the user left the file at path.
func (s *settings) setPlaceOf(path string, at place) {
	f := s.note(path)
	f.place = at
	s.setNote(f)
}
