package main

import (
	"errors"
	"io/fs"
	"path/filepath"

	// The formats of pictures.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/egoist/mygo/ui/livemd"
)

// pictureDir returns the directory the page's pictures are found from, its
// file's, or "" while it has none.
func (v *view) pictureDir() string {
	path := v.state.Get().Path
	if path == "" {
		return ""
	}
	return filepath.Dir(path)
}

// pictureError tells why a picture does not show.
func pictureError(err error) string {
	switch {
	case errors.Is(err, livemd.ErrRemoteImage):
		return "不支持网络图片"
	case errors.Is(err, fs.ErrNotExist):
		return "找不到图片"
	}
	return "无法打开图片"
}
