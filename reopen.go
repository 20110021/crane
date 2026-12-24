package main

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo"
)

// leaving are the files whose windows the quit under way closed, which the
// next start opens again, and focusCount how many times the focus came to a
// window. Use them on the main thread.
var (
	leaving    []leftFile
	focusCount int
)

// leftFile is a file left open, and what focusCount was as the focus last came
// to its window.
type leftFile struct {
	path    string
	focused int
}

// reopened are the files to open as the app starts.
var reopened []string

// keepOpen has the app open the files again that are open as it quits, once
// it is started without another. Call it before the app runs.
func keepOpen() {
	mygo.App.OnReady(func() {
		prefs().pruneHistories()
		reopened = prefs().takeOpen()
	})
	mygo.App.OnQuitCanceled(func() { leaving = nil })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { prefs().setOpen(left()) })
}

// left returns the files the quit closed, the one that was in front last.
func left() []string {
	slices.SortStableFunc(leaving, func(a, b leftFile) int { return cmp.Compare(a.focused, b.focused) })
	var files []string
	for _, f := range leaving {
		files = append(files, f.path)
	}
	return files
}
