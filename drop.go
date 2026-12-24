package main

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Files dropped on the page go where they are of use: pictures into the text,
// which the editor takes, and text files, anywhere on the window, into windows
// of their own.

// errOpen says that a file was not opened, without saying why.
var errOpen = errors.New("无法打开文件")

// isText reports whether the file at path is one the app opens, by its name.
func isText(path string) bool {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	return slices.ContainsFunc(textTypes, func(e string) bool { return strings.EqualFold(e, ext) })
}

// takeFiles has el take the text files dropped on it.
func (v *view) takeFiles(el ui.Element) ui.Element {
	return el.TakesFiles(isText).OnFileDrop(v.openFiles)
}

// openFiles opens files in windows of their own, or shows those they have,
// the last in front. Call it on the main thread.
func (v *view) openFiles(files []string) {
	c := v.context
	go func() {
		var failed error
		for _, f := range files {
			if _, err := documents.Open(f); errors.Is(err, errCharset) {
				failed = errCharset
			} else if err != nil && failed == nil {
				failed = errOpen
			}
		}
		if failed != nil {
			c.Post(func() { v.say(failed.Error()) })
		}
	}()
}
