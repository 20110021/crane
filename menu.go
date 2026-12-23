package main

import (
	"runtime"

	"github.com/egoist/mygo"
)

// setMenu sets the app's menu: the usual one, with the Format menu and what
// Crane adds to the View menu. The app is ready.
func setMenu() {
	items := []*mygo.MenuItem{
		{Role: mygo.RoleFileMenu},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleFormatMenu, Submenu: []*mygo.MenuItem{indentMenu()}},
		{Role: mygo.RoleViewMenu, Submenu: []*mygo.MenuItem{
			widthMenu(),
			mygo.Separator(),
			{Role: mygo.RoleToggleDevTools},
			mygo.Separator(),
			{Role: mygo.RoleResetZoom},
			{Role: mygo.RoleZoomIn},
			{Role: mygo.RoleZoomOut},
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
	}
	if runtime.GOOS == "darwin" {
		items = append([]*mygo.MenuItem{{Role: mygo.RoleAppMenu}}, append(items, &mygo.MenuItem{Role: mygo.RoleWindowMenu})...)
	}
	mygo.App.SetMenu(mygo.NewMenu(items))
	updateIndentMenu()
}
