package main

import "github.com/egoist/mygo"

// fontSize is the size of the text, in points.
const fontSize = 16

// textWidths are the widths the text may take, for every document: so many
// characters to a line, or as many as the window has room for with none.
var textWidths = []struct {
	name  string // in the settings
	label string
	chars int
}{
	{"narrow", "窄", 32},
	{"standard", "标准", 40},
	{"wide", "宽", 50},
	{"window", "适应窗口", 0},
}

const standardWidth = "standard"

// textWidth returns the most the lines take, 0 for all of the window.
func textWidth() float32 {
	name := prefs().width()
	for _, w := range textWidths {
		if w.name == name {
			return float32(w.chars * fontSize)
		}
	}
	return 0
}

func widthItemID(name string) string { return "width-" + name }

// widthMenu is the item of the View menu that chooses a width.
func widthMenu() *mygo.MenuItem {
	var items []*mygo.MenuItem
	for _, w := range textWidths {
		items = append(items, &mygo.MenuItem{
			ID: widthItemID(w.name), Label: w.label, Type: mygo.MenuItemRadio, Checked: w.name == prefs().width(),
			Click: func(*mygo.MenuItem, *mygo.Window) { setTextWidth(w.name) },
		})
	}
	return &mygo.MenuItem{Label: "正文宽度", Submenu: items}
}

// setTextWidth has the text of every window take the width of a name.
func setTextWidth(name string) {
	prefs().setWidth(name)
	for _, sh := range sheets {
		sh.win.Update(func() { sh.width.Set(textWidth()) })
	}
	if menu := mygo.App.Menu(); menu != nil {
		if it := menu.ItemByID(widthItemID(name)); it != nil && !it.IsChecked() {
			it.SetChecked(true)
		}
	}
}
