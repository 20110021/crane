package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// picturesDir is the folder beside a document that its pictures are copied
// to.
const picturesDir = "images"

// messageTime is how long a message shows.
const messageTime = 4 * time.Second

// errPictureFormat refuses pictures that would not show.
var errPictureFormat = errors.New("不支持的图片格式")

// insertPictures puts pictures the user pasted, dropped or chose into the
// page, once it has a file for them to be beside. Call it on the main
// thread.
func (v *view) insertPictures(in livemd.Images) {
	if v.readOnly.Peek() {
		return
	}
	c := v.context
	go func() {
		v.inserting.Lock() // in the order they came
		defer v.inserting.Unlock()
		if v.file.State().Path == "" {
			if err := v.file.Save(); err != nil && !errors.Is(err, mygo.ErrCanceled) {
				c.Post(func() { v.say("无法插入图片") })
				return
			}
		}
		path := v.file.State().Path
		if path == "" {
			return // the user chose not to save it
		}
		if isPlain(path) {
			c.Post(func() { v.say("无法插入图片") }) // plain text has none
			return
		}
		var addresses []string
		var failed error
		keep := func(a string, err error) {
			if err == nil {
				addresses = append(addresses, a)
			} else if failed == nil {
				failed = err
			}
		}
		for _, f := range in.Files {
			keep(keepPicture(filepath.Dir(path), f))
		}
		if len(in.PNG) > 0 {
			keep(copyPicture(filepath.Dir(path), "图片-"+time.Now().Format("20060102-150405")+".png", bytes.NewReader(in.PNG)))
		}
		c.Post(func() {
			if len(addresses) > 0 && !v.readOnly.Peek() {
				v.doc.InsertImages(in.Place, addresses...)
				v.file.Changed()
			}
			switch {
			case errors.Is(failed, errPictureFormat):
				v.say(errPictureFormat.Error())
			case failed != nil:
				v.say("无法插入图片")
			}
		})
	}()
}

// keepPicture returns the address in a document of the folder dir of the
// picture file, which it copies beside it unless it is in the folder.
func keepPicture(dir, file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return "", errors.Join(err, errPictureFormat)
	}
	if _, _, err := image.DecodeConfig(f); err != nil {
		return "", fmt.Errorf("%w (%w)", errPictureFormat, err)
	}
	if rel, ok := within(dir, file); ok {
		return rel, nil
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return copyPicture(dir, filepath.Base(file), f)
}

// within returns the path of file from the folder dir, if it is in it.
func within(dir, file string) (string, bool) {
	for _, p := range []*string{&dir, &file} {
		if real, err := filepath.EvalSymlinks(*p); err == nil {
			*p = real
		}
	}
	rel, err := filepath.Rel(dir, file)
	return filepath.ToSlash(rel), err == nil && filepath.IsLocal(rel)
}

// copyPicture copies r to the pictures of the folder dir, as name or, if
// another has that, with a number after it, and returns its address. One
// that has it already with the same content is it.
func copyPicture(dir, name string, r io.ReadSeeker) (string, error) {
	folder := filepath.Join(dir, picturesDir)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for n := 1; ; n++ {
		if n > 1 {
			name = fmt.Sprintf("%s %d%s", base, n, ext)
		}
		path := filepath.Join(folder, name)
		if _, err := r.Seek(0, io.SeekStart); err != nil {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			if sameContent(path, r) {
				return picturesDir + "/" + name, nil
			}
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = io.Copy(f, r)
		if err = errors.Join(err, f.Close()); err != nil {
			os.Remove(path) // what there is of the copy
			return "", err
		}
		return picturesDir + "/" + name, nil
	}
}

// sameContent reports whether the file at path holds what r has.
func sameContent(path string, r io.Reader) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return false
	}
	a, b := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		n, err1 := io.ReadFull(f, a)
		m, err2 := io.ReadFull(r, b)
		if !bytes.Equal(a[:n], b[:m]) {
			return false
		}
		if err1 != nil || err2 != nil {
			done := func(err error) bool { return err == io.EOF || err == io.ErrUnexpectedEOF }
			return done(err1) && done(err2)
		}
	}
}

// say shows a message for a while.
func (v *view) say(text string) {
	if v.unsay != nil {
		v.unsay()
	}
	v.message.Set(text)
	v.unsay = v.context.After(messageTime, func() { v.message.Set("") })
}

// messageCard is what say shows, over the notices with choices there are.
func (v *view) messageCard() {
	text := ui.Untrack(v.message.Get)
	ui.Column().Style(notice, raised(), s.Dynamic(func() s.Attr {
		bottom := float32(16)
		if v.state.Get().Conflict {
			bottom += noticeHeight + 8
		}
		if v.update.Get() != (version{}) {
			bottom += noticeHeight + 8
		}
		return s.Bottom(bottom)
	})).Role(ui.RoleAlert).Children(func() {
		ui.Text(func() string {
			if m := v.message.Get(); m != "" {
				text = m // and on as it goes
			}
			return text
		}).Style(s.FontSize(13))
	})
}

const insertPictureID = "insert-picture"

// insertPictureItem is the item of the Format menu that inserts pictures.
func insertPictureItem() *mygo.MenuItem {
	return &mygo.MenuItem{ID: insertPictureID, Label: "插入图片…", Click: func(_ *mygo.MenuItem, win *mygo.Window) {
		if sh := sheets[win]; sh != nil {
			win.Update(sh.view.choosePictures(win))
		}
	}}
}

// choosePictures asks for the pictures to insert at the caret.
func (v *view) choosePictures(win *mygo.Window) func() {
	return func() {
		place := v.doc.CaretPlace()
		go func() {
			opts := mygo.OpenDialogOptions{Parent: win, Multiple: true, Filters: []mygo.FileFilter{{Name: "图片", Extensions: pictureTypes}}}
			files, err := mygo.Dialog.Open(opts)
			if err != nil || len(files) == 0 {
				return
			}
			win.Update(func() { v.insertPictures(livemd.Images{Files: files, Place: place}) })
		}()
	}
}

// pictureTypes are the extensions of the pictures that show.
var pictureTypes = []string{"png", "jpg", "jpeg", "gif", "webp"}
