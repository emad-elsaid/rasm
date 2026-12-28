// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

type document struct {
	name, path, saved string
	crlf              bool
	input             *textarea.Textarea
	pane              *pane
	history           text.History
}

func (d *document) dirty() bool {
	return d.input.TextValue() != d.saved
}

func (d *document) undo(direction int) {
	if src, caret, ok := d.history.Undo(direction); ok {
		textarea.SetText(d.input, src)
		textarea.SetCaret(d.input, caret)
		textarea.See(d.input, caret)
		d.refresh()
	}
}

func (d *document) refresh() {
	src := d.input.TextValue()
	lang, spans := highlight(filepath.Ext(d.name), src)
	textarea.SetSpans(d.input, spans)

	name, state := d.name, lang
	if utf8.RuneCountInString(name) > 24 {
		r := []rune(name)

		name = string(r[:13]) + "…" + string(r[len(r)-10:])
	}

	d.pane.title.SetTooltip(tooltip.Text(d.path))

	if d.dirty() {
		name = "* " + name

		state += "  ·  Modified"
	}

	d.pane.title.Caption.SetText(name)
	d.pane.status.SetText(state)

	end := "LF"
	if d.crlf {
		end = "CRLF"
	}

	d.pane.info.SetText(fmt.Sprintf("%d lines   UTF-8   %s", strings.Count(src, "\n")+1, end))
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
