package main

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// documents are the files the app has open.
var documents *mygo.Documents[*page]

// errLink refuses links that the app opens nothing for.
var errLink = errors.New("无法打开链接")

// webLinks are the schemes the system opens the links of. Others could start
// any app with what a page says.
var webLinks = []string{"http", "https", "mailto"}

// textTypes are the extensions of the files that links and drops open here.
var textTypes = append([]string{"txt"}, markdownTypes...)

// openLink opens the link to address: a page of the web or an address of mail
// in the system's app, a text file in a window. Call it on the main thread.
func (v *view) openLink(address string) {
	c, dir := v.context, v.pictureDir()
	go func() {
		err := errLink
		if u, perr := url.Parse(address); perr == nil && slices.Contains(webLinks, strings.ToLower(u.Scheme)) {
			err = mygo.Shell.OpenExternal(u.String())
		} else if file, ferr := linkedFile(dir, address); ferr == nil {
			_, err = documents.Open(file)
		}
		if err != nil {
			c.Post(func() { v.say(errLink.Error()) })
		}
	}()
}

// linkedFile returns the text file that a link to address opens, in a page of
// the folder dir: as it is written, or with its %20s unescaped.
func linkedFile(dir, address string) (string, error) {
	if u, err := url.Parse(address); err == nil && strings.EqualFold(u.Scheme, "file") && (u.Host == "" || u.Host == "localhost") {
		path := filepath.FromSlash(u.Path)
		if p := path[min(1, len(path)):]; filepath.VolumeName(p) != "" {
			path = p // C:\… of file:///C:/…
		}
		return textFile(path)
	}
	bare, _, _ := strings.Cut(address, "#") // the part of the file it is to
	names := []string{address, bare}
	if p, err := url.PathUnescape(bare); err == nil {
		names = append(names, p)
	}
	for _, name := range names {
		if strings.HasPrefix(name, "//") || strings.HasPrefix(name, `\\`) {
			break // of a server
		}
		name = filepath.FromSlash(name)
		if !filepath.IsAbs(name) {
			if dir == "" {
				break // of a page without a file yet
			}
			name = filepath.Join(dir, name)
		}
		if file, err := textFile(name); err == nil {
			return file, nil
		}
	}
	return "", fs.ErrNotExist
}

// textFile returns path if a text file is there.
func textFile(path string) (string, error) {
	if !isText(path) {
		return "", errLink
	}
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		err = errLink
	}
	return path, err
}

// linkMenu puts what there is to do with the link to address in the menu a
// right-click on it opens.
func (v *view) linkMenu(m *ui.Menu, address string) {
	m.Item("打开链接").OnClick(func() { v.openLink(address) })
	m.Item("复制链接").OnClick(func() {
		v.context.Clipboard().SetText(strings.TrimPrefix(address, "mailto:"))
	})
}
