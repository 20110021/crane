package main

import (
	"slices"

	"github.com/egoist/mygo"
)

// fontSizes are the sizes the text may have, in points, for every document.
var fontSizes = []float32{12, 13, 14, 15, 16, 17, 18, 20, 22, 24, 28, 32}

const defaultFontSize = 16

// textSize is the size of a window's text: its font's, and how many
// characters its lines take, 0 for all the window has room for.
type textSize struct {
	font  float32
	chars int
}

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

// currentSize returns the size the user chose.
func currentSize() textSize {
	size := textSize{font: prefs().fontSize()}
	name := prefs().width()
	for _, w := range textWidths {
		if w.name == name {
			size.chars = w.chars
		}
	}
	return size
}

func widthItemID(name string) string { return "width-" + name }

// widthMenu is the item of the View menu that chooses a width.
func widthMenu() *mygo.MenuItem {
	var items []*mygo.MenuItem
	for _, w := range textWidths {
		items = append(items, &mygo.MenuItem{
			ID: widthItemID(w.name), Label: w.label, Type: mygo.MenuItemRadio,
			Click: func(*mygo.MenuItem, *mygo.Window) { setTextWidth(w.name) },
		})
	}
	return &mygo.MenuItem{Label: "正文宽度", Submenu: items}
}

// setTextWidth has the text of every window take the width of a name.
func setTextWidth(name string) {
	prefs().setWidth(name)
	resize()
}

// zoom has the text of every window take the font size that is by steps
// larger, or the usual one for 0.
func zoom(by int) {
	size := float32(defaultFontSize)
	if by != 0 {
		i := slices.Index(fontSizes, prefs().fontSize())
		size = fontSizes[min(max(i+by, 0), len(fontSizes)-1)]
	}
	prefs().setFontSize(size)
	resize()
}

// zoomMenu are the items of the View menu that change the font size.
func zoomMenu() []*mygo.MenuItem {
	item := func(id string, role mygo.MenuRole, by int) *mygo.MenuItem {
		return &mygo.MenuItem{ID: id, Role: role, Click: func(*mygo.MenuItem, *mygo.Window) { zoom(by) }}
	}
	return []*mygo.MenuItem{
		item(resetZoomID, mygo.RoleResetZoom, 0),
		item(zoomInID, mygo.RoleZoomIn, 1),
		item(zoomOutID, mygo.RoleZoomOut, -1),
	}
}

const resetZoomID, zoomInID, zoomOutID = "zoom-reset", "zoom-in", "zoom-out"

// resize has every window show its text at the size chosen, and the menu
// say which that is.
func resize() {
	for _, sh := range sheets {
		sh.win.Update(func() { sh.size.Set(currentSize()) })
	}
	updateSizeMenu()
}

func updateSizeMenu() {
	menu := mygo.App.Menu()
	if menu == nil || menu.ItemByID(zoomInID) == nil {
		return
	}
	if it := menu.ItemByID(widthItemID(prefs().width())); !it.IsChecked() {
		it.SetChecked(true)
	}
	font := prefs().fontSize()
	for id, on := range map[string]bool{
		resetZoomID: font != defaultFontSize,
		zoomInID:    font < fontSizes[len(fontSizes)-1],
		zoomOutID:   font > fontSizes[0],
	} {
		if it := menu.ItemByID(id); it.IsEnabled() != on {
			it.SetEnabled(on)
		}
	}
}
