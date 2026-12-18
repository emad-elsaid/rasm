// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

type document struct {
	name, path, saved string
	crlf              bool
	input             *textarea.Textarea
	pane              *pane
	history           kit.TextUndo
}

func (d *document) dirty() bool {
	return textarea.TextareaText(d.input) != d.saved
}

func (e *editor) pick(p *pane, mode filebrowser.FBMode) {
	title, file, dir := "Open Text", "", ""
	if p.doc.path != "" {
		dir = filepath.Dir(p.doc.path)
	}
	if mode == filebrowser.FBModeSave {
		title, file = "Save As", p.doc.name
	}
	paths, count, err := filebrowser.FileDialog(e.app.Ctx.NewWindow, title, mode, dir, file, nil, false)
	if err != nil {
		e.warn(err.Error(), false)

		return
	}
	if count == 0 || len(paths) == 0 {
		return
	}
	if mode == filebrowser.FBModeOpen {
		e.open(p, paths[0])
	} else {
		e.write(p.doc, paths[0])
	}
}

func resolve(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if _, err = os.Lstat(abs); errors.Is(err, os.ErrNotExist) {
		dir, err := filepath.EvalSymlinks(filepath.Dir(abs))

		return filepath.Join(dir, filepath.Base(abs)), err
	}

	return filepath.EvalSymlinks(abs)
}

func (e *editor) find(path string) *document {
	for _, d := range e.docs {
		if d.path == path {
			return d
		}
	}

	return nil
}

func (e *editor) open(p *pane, path string) {
	path, err := resolve(path)
	if err != nil {
		e.warn(err.Error(), false)

		return
	}
	if d := e.find(path); d != nil {
		e.show(p, d)

		return
	}
	info, err := os.Stat(path)
	if err != nil {
		e.warn(err.Error(), false)

		return
	}
	if !info.Mode().IsRegular() {
		e.warn("Choose a regular text file.", false)

		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		e.warn(err.Error(), false)

		return
	}
	src := string(b)
	if !utf8.ValidString(src) || strings.ContainsRune(src, 0) {
		e.warn("Cannot open "+filepath.Base(path)+": expected UTF-8 text.", false)

		return
	}
	crlf := strings.Contains(src, "\r\n") && strings.Count(src, "\r\n") == strings.Count(src, "\n")
	if crlf {
		src = strings.ReplaceAll(src, "\r\n", "\n")
	}
	e.notice.SetVisible(false)
	e.add(p, &document{path: path, name: filepath.Base(path), saved: src, crlf: crlf})
}

func (e *editor) save(p *pane) {
	if p.doc.path == "" {
		e.pick(p, filebrowser.FBModeSave)

		return
	}
	e.write(p.doc, p.doc.path)
}

func (e *editor) write(d *document, path string) {
	path, err := resolve(path)
	if err != nil {
		e.warn(err.Error(), false)

		return
	}
	if other := e.find(path); other != nil && other != d {
		e.warn("That file is already open. Choose another name.", false)

		return
	}
	src := textarea.TextareaText(d.input)
	data := src
	if d.crlf {
		data = strings.ReplaceAll(strings.ReplaceAll(src, "\r\n", "\n"), "\n", "\r\n")
	}
	if err := replaceFile(path, data); err != nil {
		e.warn(err.Error(), false)

		return
	}
	d.path, d.name, d.saved = path, filepath.Base(path), src
	e.notice.SetVisible(false)
	d.refresh()
	e.show(d.pane, d)
}

func replaceFile(path, data string) error {
	info, err := os.Stat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if info != nil && !info.Mode().IsRegular() {
		return errors.New("choose a regular file")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".editor-*")
	if err != nil {
		return err
	}
	if info != nil {
		err = f.Chmod(info.Mode().Perm())
	}
	if err == nil {
		_, err = f.WriteString(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}

	return nil
}
