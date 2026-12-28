// Crane is a light text editor for Markdown files, which it shows as they
// read while they are written, and for plain text, which it shows as it is.
//
//	go run . [file.md…] [file.txt…]
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans" // the menus and dialogs in Chinese
)

func main() {
	mygo.App.SetLanguages("zh-Hans")
	openDocuments()
	keepOpen()
	mygo.App.OnReady(setMenu)
	mygo.App.OnReady(func() { checkUpdates(mygo.App.Version(), time.Now()) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
