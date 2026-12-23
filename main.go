// Crane is a light text editor for Markdown files, which it shows as they
// read while they are written.
//
//	go run . [file.md…]
package main

import (
	"log"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans" // the menus and dialogs in Chinese
)

func main() {
	mygo.App.SetLanguages("zh-Hans")
	openDocuments()
	mygo.App.OnReady(addIndentMenu)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
