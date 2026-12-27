package main

import "testing"

// What a file has now is in the editor before the user can type again: an
// edit in between would be lost.
func TestReloadAtOnce(t *testing.T) {
	d, path := open(t, "甲\n")
	onMain(func() {
		doc := d.Content().doc
		write(t, path, "乙，更长\n")
		if err := d.Revert(); err != nil {
			t.Fatal(err)
		}
		if d.Content().doc != doc || doc.Text() != "乙，更长\n" {
			t.Errorf("the editor has %q", doc.Text())
		}
	})
}
