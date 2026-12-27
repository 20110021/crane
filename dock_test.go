package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestDockMenu(t *testing.T) {
	onMain(func() {
		var labels []string
		for _, it := range mygo.App.Dock.Menu().Items() {
			labels = append(labels, it.Label)
		}
		if len(labels) != 2 || labels[0] != "新建" || labels[1] != "打开…" {
			t.Errorf("the Dock menu has %q", labels)
		}
	})
}
