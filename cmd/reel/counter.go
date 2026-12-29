// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"os"
	"strconv"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/codeeditor"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type counter struct {
	rasm.Base

	value    text.Text
	count    int
	path     string
	previous *string
	editor   *codeeditor.CodeEditor
	status   *text.Text
}

const initialStyle = `{
    "scale": 4,
    "color": "#f6f3ff",
    "bold": true
}`

func counterPage(path string) *frame.Frame {
	page := surface(night)
	c := rasm.Init(&counter{path: path, editor: rasm.Init(&codeeditor.CodeEditor{}), status: label("", 1, muted)})
	c.editor.SetFontScale(1.3)
	c.editor.SetTextValue(initialStyle)
	c.apply()

	place(page, label("Live counter", 1.65, white), 36, 22, 400, 46)
	place(page, label("Edit the style and apply it. The count stays.", 1, muted), 36, 74, 600, 34)
	place(page, c.editor, 36, 154, 505, 240)
	place(page, c.status, 36, 405, 515, 46)
	place(page, action("Apply", c.apply), 36, 478, 128, 46)
	place(page, action("Try coral", func() {
		c.editor.SetTextValue("{\n    \"scale\": 7,\n    \"color\": \"#ff916c\",\n    \"bold\": true\n}")
		c.apply()
	}), 180, 478, 140, 46)

	place(page, surface(panel), 592, 125, 470, 425)
	place(page, c, 604, 154, 446, 240)
	place(page, action("Add", func() { c.set(c.count + 1) }), 684, 425, 135, 46)
	place(page, action("Reset", func() { c.set(0) }), 835, 425, 135, 46)

	return page
}

func (c *counter) Init() {
	c.value.Align, c.value.String = rasm.AlignCenter, "0"
	rasm.InitBase(c)
}

func (*counter) ChildCount() int {
	return 1
}

func (c *counter) Child(i int) rasm.Widget {
	if i == 0 {
		return &c.value
	}

	return nil
}

func (c *counter) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	rd.FillParent(&c.value)

	return limits.Clamp(400, 240)
}

func (c *counter) Frame() {
	if c.path == "" {
		return
	}

	c.RequestFrame(400 * time.Millisecond)

	data, err := os.ReadFile(c.path)
	if err != nil {
		if c.status.String != err.Error() {
			c.status.SetText(err.Error())
		}

		c.previous = nil

		return
	}

	if src := string(data); c.previous == nil || src != *c.previous {
		c.previous = &src
		c.editor.SetTextValue(src)
		c.apply()
	}
}

func (c *counter) set(n int) {
	c.count = n
	c.value.SetText(strconv.Itoa(n))
}

func (c *counter) apply() {
	var style struct {
		Scale float32 `json:"scale"`
		Color string  `json:"color"`
		Bold  bool    `json:"bold"`
	}

	if err := json.Unmarshal([]byte(c.editor.TextValue()), &style); err != nil {
		c.status.SetText(err.Error())

		return
	}

	ink, ok := colors.ParseHex(style.Color, 1)
	if !ok || style.Scale < 1 || style.Scale > 10 {
		c.status.SetText("Use a scale from 1 to 10 and a hex color.")

		return
	}

	c.value.Bold = style.Bold
	c.SetFontScale(style.Scale)
	c.value.SetColor(ink)
	c.status.SetText("Style applied")

	if c.path != "" {
		c.status.SetText("Watching " + c.path)
	}
}
