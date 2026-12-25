package main

import (
	"runtime"

	"github.com/egoist/mygo"
)

const (
	boldID   = "bold"
	italicID = "italic"
)

// setMenu sets the app's menu: the usual one, with the Format menu and what
// Crane adds to the Edit and View menus. The app is ready.
func setMenu() {
	view := []*mygo.MenuItem{widthMenu(), countMenu(), sourceItem(), mygo.Separator(), {Role: mygo.RoleToggleDevTools}, mygo.Separator()}
	view = append(view, zoomMenu()...)
	view = append(view, mygo.Separator(), &mygo.MenuItem{Role: mygo.RoleToggleFullScreen})
	items := []*mygo.MenuItem{
		{Role: mygo.RoleFileMenu},
		editMenu(),
		{Role: mygo.RoleFormatMenu, Submenu: []*mygo.MenuItem{{ID: boldID, Role: mygo.RoleBold}, {ID: italicID, Role: mygo.RoleItalic}, mygo.Separator(), indentMenu(), mygo.Separator(), insertPictureItem()}},
		{Role: mygo.RoleViewMenu, Submenu: view},
	}
	if runtime.GOOS == "darwin" {
		items = append([]*mygo.MenuItem{{Role: mygo.RoleAppMenu}}, append(items, &mygo.MenuItem{Role: mygo.RoleWindowMenu})...)
	}
	mygo.App.SetMenu(mygo.NewMenu(items))
	updateIndentMenu()
	updateSizeMenu()
	updateCountMenu()
	// The Dock icon's, which reach the app from any other.
	mygo.App.Dock.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Role: mygo.RoleNew}, {Role: mygo.RoleOpen}}))
}
