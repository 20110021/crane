package main

import "github.com/egoist/mygo"

const sourceID = "source"

// sourceItem is the item of the View menu that shows the source of a window's
// Markdown, or the page as it reads.
func sourceItem() *mygo.MenuItem {
	return &mygo.MenuItem{ID: sourceID, Label: "源文本", Accelerator: "CmdOrCtrl+/", Type: mygo.MenuItemCheckbox, Click: func(_ *mygo.MenuItem, win *mygo.Window) {
		if sh := sheets[win]; sh != nil && !sh.doc.Plain() {
			win.Update(func() {
				sh.view.source.Set(!sh.view.source.Peek())
				updateIndentMenu()
			})
		}
	}}
}
