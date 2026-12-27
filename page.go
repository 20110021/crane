package main

import (
	"io"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// page is the content of a file: the source as it was read, until a window
// shows it, and then the document its editor changes.
type page struct {
	text string
	doc  *livemd.Document
	// indent is how the user chose its paragraphs to start, or nil, and
	// plain says it is plain text, not Markdown. A copy of the document
	// takes them along.
	indent *livemd.Indent
	plain  bool
	// charset is what its file is in. converted says that it was written in
	// UTF-8 instead, as it came to have characters the charset has not, and
	// told that the user knows.
	charset   charset
	converted atomic.Bool
	told      bool
	// of is the page this is a snapshot of, until a window shows it.
	of *page
}

// markdownTypes are the extensions of Markdown files. Any other file is plain
// text, which shows as it is written.
var markdownTypes = []string{"md", "markdown"}

func isPlain(path string) bool {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	return !slices.ContainsFunc(markdownTypes, func(e string) bool { return strings.EqualFold(e, ext) })
}

// named has p be what the name of its file says, Markdown or plain text. One
// without a file stays as it is.
func (p *page) named(path string) {
	if path != "" {
		p.plain = isPlain(path)
	}
	if p.doc != nil {
		p.doc.SetPlain(p.plain)
	}
}

func readPage(r io.Reader) (*page, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	text, c, err := decode(b)
	if err != nil {
		return nil, err
	}
	return &page{text: text, charset: c}, nil
}

func writePage(w io.Writer, p *page) error {
	s := p.source()
	b, err := encode(s, p.charset)
	if err != nil {
		b = []byte(s)
		if p.of != nil {
			p.of.converted.Store(true)
		}
	}
	_, err = w.Write(b)
	return err
}

// source is what the file holds.
func (p *page) source() string {
	if p.doc != nil {
		return p.doc.Text()
	}
	return p.text
}

// snapshot is p as it is now, which later edits leave alone.
func (p *page) snapshot() *page {
	c := p.charset
	if p.converted.Load() {
		c = utf8Charset
	}
	return &page{text: p.source(), indent: p.indent, plain: p.plain, charset: c, of: p}
}

// edit returns the document of p, for an editor.
func (p *page) edit() *livemd.Document {
	p.of = nil
	if p.doc == nil {
		p.doc, p.text = livemd.NewDocument(p.text), ""
		p.doc.SetPlain(p.plain)
	}
	return p.doc
}

// reload has doc, which an editor shows, take what p was read as. What the
// user reads, and the caret, stay with their text.
func (p *page) reload(doc *livemd.Document) {
	doc.Reload(p.source())
	p.doc, p.text = doc, ""
}

// openDocuments has the app open, save and recover Markdown and text files,
// each in a window of its own.
func openDocuments() *mygo.Documents[*page] {
	documents = mygo.NewDocuments(mygo.DocumentsOptions[*page]{
		Types: []mygo.DocumentType{
			{Name: "Markdown 文稿", Extensions: markdownTypes},
			{Name: "纯文本", Extensions: []string{"txt"}},
		},
		New:      func() *page { return &page{} },
		Read:     readPage,
		Write:    writePage,
		Snapshot: (*page).snapshot,
		Window:   openWindow,
		Reopen:   func() []string { return reopened },

		ReadRecovery:  readRecovery,
		WriteRecovery: writeRecovery,
	})
	return documents
}

func openWindow(file *mygo.Document[*page]) *mygo.Window {
	file.Content().named(file.State().Path)
	doc := file.Content().edit()
	doc.SetHistory(prefs().history(file.State().Path)) // if it is of this text
	v := newView(file, doc, file.State(), currentSize())
	v.count.setShown(!prefs().HideCount)
	note := prefs().note(file.State().Path)
	v.goTo(note.place)
	v.readOnly.Set(note.ReadOnly)
	win := mygo.NewWindow(mygo.WindowOptions{
		Width: 860, Height: 680, MinWidth: 420, MinHeight: 320,
		// Opens where the user left the last one.
		StateKey: "page",
		// The page goes up to the window's top edge, and draws the title
		// bar itself.
		TitleBarStyle:  mygo.TitleBarHidden,
		TitleBarHeight: titleBarHeight,
		Content:        ui.View(v.build),
	})
	// Reverted, or changed by another app: show what the file has now.
	sh := addSheet(win, file, v)
	file.OnReload(func() {
		file.Content().reload(v.doc) // at once, before the user types again
		win.Update(sh.apply)
	})
	file.OnStateChange(func(s mygo.DocumentState) {
		win.Update(func() {
			v.state.Set(s)
			v.sayConverted(file.Content(), s)
		})
		sh.moved(s.Path)
	})
	return win
}

// sayConverted says that p was saved in UTF-8 rather than in the charset its
// file was in, once it is.
func (v *view) sayConverted(p *page, state mygo.DocumentState) {
	if p.converted.Load() && !p.told && !state.Edited {
		p.told = true
		v.say("已改用 UTF-8 编码保存")
	}
}
