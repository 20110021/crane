package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// sheet is an open window's document, its finder and its count, the indent
// the user chose for it, nil to follow the default, and the size of the
// window's text.
type sheet struct {
	file   *mygo.Document[*page]
	doc    *livemd.Document
	win    *mygo.Window
	view   *view
	path   string
	indent *livemd.Indent
	size   *ui.Signal[textSize]
	find   *finder
	count  *counter
}

// sheets are those of the open windows. Use them on the main thread.
var sheets = map[*mygo.Window]*sheet{}

// addSheet has the document of a new window start its paragraphs as the user
// chose for its file, or for the document it is a copy of.
func addSheet(win *mygo.Window, file *mygo.Document[*page], v *view) *sheet {
	sh := &sheet{view: v, file: file, doc: v.doc, size: v.size, find: v.find, count: v.count, win: win, path: file.State().Path, indent: file.Content().indent}
	if in := prefs().indentOf(sh.path); in != nil {
		sh.indent = in
	}
	sheets[win] = sh
	v.chrome.controls = func(opacity float32) { win.SetWindowButtonsOpacity(float64(opacity)) }
	v.menus.popup = func(x, y int, closed func()) {
		go func() {
			mygo.App.Menu().PopupAt(win, x, y) // returns once they close
			win.Update(closed)
		}()
	}
	sh.apply()
	focused := 0
	win.OnFocus(func() {
		focusCount++
		focused = focusCount
		updateIndentMenu()
	})
	win.OnBlur(updateIndentMenu)
	// Where the user leaves it, while the window still shows it.
	at, quits := v.place(), false
	win.OnClose(func(e *mygo.CloseEvent) { at, quits = v.place(), e.Quitting })
	win.OnClosed(func() {
		path := file.State().Path
		prefs().setPlaceOf(path, at)
		prefs().setHistory(path, sh.doc.History(maxHistory))
		if quits && path != "" {
			leaving = append(leaving, leftFile{path, focused})
		}
		delete(sheets, win)
		updateIndentMenu()
	})
	return sh
}

// current returns how the document's paragraphs start: as chosen for it, or
// by default.
func (sh *sheet) current() livemd.Indent {
	if sh.indent != nil {
		return *sh.indent
	}
	return prefs().indent()
}

// apply has the document start its paragraphs so, and be Markdown or plain
// text as its file is, and its copies too.
func (sh *sheet) apply() {
	p := sh.file.Content()
	p.indent = sh.indent
	p.named(sh.path)
	sh.doc.SetIndent(sh.current())
	if p.plain {
		sh.view.source.Set(false) // it is all there is
	}
}

// choose is the user choosing how the document's paragraphs start.
func (sh *sheet) choose(in livemd.Indent) {
	sh.indent = &in
	prefs().setIndentOf(sh.path, in)
	sh.win.Update(sh.apply)
	updateIndentMenu()
}

// moved takes the document's file, which a save or a new name may change,
// what was chosen with it, and what the file is.
func (sh *sheet) moved(path string) {
	if path == sh.path {
		return
	}
	sh.path = path
	if sh.indent != nil {
		prefs().setIndentOf(path, *sh.indent)
	}
	if sh.view.readOnly.Peek() {
		prefs().setReadOnlyOf(path, true)
	}
	sh.win.Update(func() {
		sh.apply()
		updateIndentMenu() // of what the file is now
	})
}

// setDefaultIndent has the documents the user chose nothing for, open or
// not, start their paragraphs as in.
func setDefaultIndent(in livemd.Indent) {
	prefs().setIndent(in)
	for _, sh := range sheets {
		sh.win.Update(sh.apply)
	}
	updateIndentMenu()
}

// indentItems are the items of the Format menu that choose an indent.
var indentItems = []struct {
	id, label string
	indent    livemd.Indent
}{
	{"indent-none", "不缩进", livemd.IndentNone},
	{"indent-auto", "自动缩进", livemd.IndentAuto},
	{"indent-tab", "Tab 缩进", livemd.IndentTyped},
}

const (
	defaultIndentID = "indent-default"
	tidyIndentsID   = "tidy-indents"
)

// indentMenu is the item of the Format menu that chooses an indent.
func indentMenu() *mygo.MenuItem {
	var items []*mygo.MenuItem
	for _, it := range indentItems {
		items = append(items, &mygo.MenuItem{ID: it.id, Label: it.label, Type: mygo.MenuItemRadio, Click: func(_ *mygo.MenuItem, win *mygo.Window) {
			if sh := sheets[win]; sh != nil {
				sh.choose(it.indent)
			}
		}})
	}
	items = append(items, mygo.Separator(), &mygo.MenuItem{ID: defaultIndentID, Label: "设为默认", Click: func(_ *mygo.MenuItem, win *mygo.Window) {
		if sh := sheets[win]; sh != nil {
			setDefaultIndent(sh.current())
		}
	}}, mygo.Separator(), &mygo.MenuItem{ID: tidyIndentsID, Label: "整理现有缩进", Click: func(_ *mygo.MenuItem, win *mygo.Window) {
		if sh := sheets[win]; sh != nil {
			win.Update(sh.view.tidyIndents)
		}
	}})
	return &mygo.MenuItem{Label: "首行缩进", Submenu: items}
}

// tidyIndents has the paragraphs that spaces or tabs indent start as the
// document's do, and says how many did not.
func (v *view) tidyIndents() {
	if v.readOnly.Peek() {
		return
	}
	n, changed := v.doc.TidyIndents()
	if changed {
		v.file.Changed()
	}
	switch {
	case n > 0:
		v.say("已整理 " + grouped(n) + " 段")
	case !changed:
		v.say("没有需要整理的缩进")
	}
}

// updateIndentMenu checks the indent of the focused window's document, whether
// its source shows and whether it is read-only, and enables what the menus do
// to it.
func updateIndentMenu() {
	menu := mygo.App.Menu()
	if menu == nil || menu.ItemByID(defaultIndentID) == nil {
		return
	}
	updateFindMenu()
	sh := sheets[mygo.FocusedWindow()]
	for _, x := range indentItems {
		it := menu.ItemByID(x.id)
		if it.IsEnabled() != (sh != nil) {
			it.SetEnabled(sh != nil)
		}
		if on := sh != nil && sh.current() == x.indent; on && !it.IsChecked() {
			it.SetChecked(true)
		}
	}
	markdown := sh != nil && !sh.doc.Plain()
	writes := sh != nil && !sh.view.readOnly.Peek()
	for id, on := range map[string]bool{
		tidyIndentsID: writes, boldID: writes && markdown, italicID: writes && markdown, insertPictureID: writes && markdown,
		sourceID: markdown, readOnlyID: sh != nil && sh.path != "", updatesID: sh != nil,
	} {
		if it := menu.ItemByID(id); it.IsEnabled() != on {
			it.SetEnabled(on)
		}
	}
	for id, on := range map[string]bool{sourceID: sh != nil && sh.view.source.Peek(), readOnlyID: sh != nil && !writes} {
		if it := menu.ItemByID(id); it.IsChecked() != on {
			it.SetChecked(on)
		}
	}
	it := menu.ItemByID(defaultIndentID)
	if on := sh != nil && sh.current() != prefs().indent(); it.IsEnabled() != on {
		it.SetEnabled(on)
	}
}
