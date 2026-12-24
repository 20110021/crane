package main

import "github.com/egoist/mygo"

const readOnlyID = "read-only"

// readOnlyItem is the item of the Edit menu that keeps the page of a file from
// being changed in its window, now and as it is opened again, or not.
func readOnlyItem() *mygo.MenuItem {
	return &mygo.MenuItem{ID: readOnlyID, Label: "只读模式", Type: mygo.MenuItemCheckbox, Click: func(_ *mygo.MenuItem, win *mygo.Window) {
		if sh := sheets[win]; sh != nil && sh.path != "" {
			win.Update(func() {
				on := !sh.view.readOnly.Peek()
				sh.view.readOnly.Set(on)
				prefs().setReadOnlyOf(sh.path, on)
				updateIndentMenu()
			})
		}
	}}
}
