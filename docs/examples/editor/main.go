// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor edits text files in split views with syntax highlighting.
package main

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/app/filedialog"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

type editor struct {
	app       *app.Window
	picker    *filedialog.Picker
	screen    *screen.Screen
	notice    *row.Row
	message   *text.Text
	discard   *button.Button
	docs      []*document
	panes     map[*area.Area]*pane
	shortcuts map[string]func()
	active    *pane
	serial    int
}

type pane struct {
	area         *area.Area
	info, status *text.Text
	title        *button.Button
	doc          *document
}

func main() {
	if err := newEditor().run(); err != nil {
		log.Fatal(err)
	}
}

func newEditor() *editor {
	e := &editor{panes: make(map[*area.Area]*pane)}
	first := rasm.Init(&area.Area{EditorName: "Text Editor"})

	e.screen = rasm.Init(&screen.Screen{
		OnArea: func(a *area.Area, _, kind int) {
			if kind == screen.AreaNew {
				e.addPane(a)
			}
		},
		Areas: []*area.Area{first},
	})
	e.message = rasm.Init(&text.Text{Color: &color.NRGBA{255, 166, 77, 255}})
	e.discard = rasm.Init(
		&button.Button{String: "Discard all and quit", OnClick: func() { e.app.Close() }},
	)
	e.notice = rasm.Init(&row.Row{
		Items:   []flex.Item{flex.Portion(1), {}, {}},
		Hidden:  true,
		Padding: 4,
		Content: []rasm.Widget{
			image.IconLabel(icons.Error(), e.message),
			e.discard,
			tool(icons.X(), "Dismiss", func() { e.notice.SetVisible(false) }),
		},
	})

	root := rasm.Init(&column.Column{
		Spacing: flex.NoGap,
		Items:   []flex.Item{{Grow: 1}},
		Content: []rasm.Widget{e.screen, e.notice},
	})

	e.app = app.New().NewWindowWith(
		"Text Editor",
		[2]int{1120, 720},
		app.Opts{}, root,
	)
	e.picker = filedialog.New(e.app)
	e.app.Ctx.SetTheme("dark")
	e.app.Ctx.SetFont("monospace")
	e.addPane(first)

	e.shortcuts = map[string]func(){
		"ctrl+n":       func() { e.blank(e.active) },
		"ctrl+o":       func() { e.pick(e.active, filebrowser.FBModeOpen) },
		"ctrl+s":       func() { e.save(e.active) },
		"ctrl+shift+s": func() { e.pick(e.active, filebrowser.FBModeSave) },
		"ctrl+z":       func() { e.active.doc.undo(-1) },
		"ctrl+shift+z": func() { e.active.doc.undo(1) },
		"ctrl+y":       func() { e.active.doc.undo(1) },
	}
	for combo, fn := range e.shortcuts {
		e.app.Bind(combo, fn)
	}

	return e
}

func (e *editor) run() error {
	defer e.app.App().Close()

	for i, path := range os.Args[1:] {
		if i == 1 && e.active.doc.path != "" {
			screen.SplitArea(e.active.area, screen.AxisV, .51)
		}

		e.open(e.active, path)
	}

	win, err := e.app.Open()
	if err != nil {
		return err
	}

	win.SetCallbacks(rasm.WindowCallbacks{OnClose: func(any, rasm.HostWindow) bool {
		for _, d := range e.docs {
			if d.dirty() {
				e.show(e.active, d)
				e.warn("Unsaved changes. Save each modified file before quitting.", true)

				return false
			}
		}

		return true
	}})

	return e.app.App().Run()
}

func (e *editor) warn(msg string, quit bool) {
	e.message.SetText(msg)
	e.discard.SetVisible(quit)
	e.notice.SetVisible(true)
}

func tool(icon icons.Icon, desc string, click func()) *button.Button {
	return rasm.Init(
		&button.Button{Icon: icon, Flat: true, Tooltip: tooltip.Text(desc), OnClick: click},
	)
}

func (e *editor) addPane(a *area.Area) {
	p := &pane{area: a}

	e.panes[a] = p
	rasm.On(a, rasm.Handlers{Area: func(_ rasm.Widget, _, kind int) {
		if kind == screen.AreaClosed {
			e.detach(p)
			delete(e.panes, a)

			if e.active == p {
				for _, other := range e.panes {
					e.active = other
					e.app.Ctx.FocusNode(other.doc.input)

					break
				}
			}
		}
	}})

	header := e.paneHeader(p)

	p.status = rasm.Init(&text.Text{Color: &color.NRGBA{128, 194, 255, 255}, Bold: true})
	p.info = rasm.Init(&text.Text{Color: &color.NRGBA{184, 189, 201, 255}})

	footer := rasm.Init(
		&areaheader.Areaheader{Content: []rasm.Widget{p.status, rasm.Init(&separator.Separator{Factor: 1.0}), p.info}},
	)

	a.Add(header)
	a.AddRegion(&area.Region{Content: footer, Type: area.RgnFooter, NoOverlap: true})
	e.blank(p)
}

func (e *editor) paneHeader(p *pane) *areaheader.Areaheader {
	a := p.area
	open := func() { e.pick(p, filebrowser.FBModeOpen) }
	save := func() { e.save(p) }
	vertical := func() { screen.SplitArea(a, screen.AxisV, .5) }
	horizontal := func() { screen.SplitArea(a, screen.AxisH, .5) }
	join := func() {
		if !screen.CloseArea(a) {
			e.warn("Split the editor before joining areas.", false)
		}
	}
	file := rasm.Init(&menubutton.Menubutton{
		String: "File", Icon: icons.Text(), Items: []menu.Item{
			{Text: "New", Icon: icons.FileNew(), Shortcut: "Ctrl N", OnClick: func() { e.blank(p) }},
			{Text: "Open…", Icon: icons.FileFolder(), Shortcut: "Ctrl O", OnClick: open},
			menu.Separator(),
			{Text: "Save", Icon: icons.FileTick(), Shortcut: "Ctrl S", OnClick: save},
			{Text: "Save As…", Shortcut: "Ctrl Shift S", OnClick: func() { e.pick(p, filebrowser.FBModeSave) }},
			menu.Separator(),
			{Text: "Split Side by Side", Icon: icons.SplitVertical(), OnClick: vertical},
			{Text: "Split Top and Bottom", Icon: icons.SplitHorizontal(), OnClick: horizontal},
			{Text: "Join into Neighbor", Icon: icons.AreaJoin(), OnClick: join},
		},
	})

	p.title = rasm.Init(
		&button.Button{Icon: icons.DownArrowHlt(), OnClick: func() { e.showDocuments(p) }},
	)

	return rasm.Init(&areaheader.Areaheader{
		Content: []rasm.Widget{
			file,
			tool(icons.FileNew(), "New  Ctrl N", func() { e.blank(p) }),
			tool(icons.FileFolder(), "Open  Ctrl O", open),
			tool(icons.FileTick(), "Save  Ctrl S", save),
			p.title,
			rasm.Init(&separator.Separator{Factor: 1.0}),
			tool(icons.SplitVertical(), "Split side by side", vertical),
			tool(icons.SplitHorizontal(), "Split top and bottom", horizontal),
			tool(icons.AreaJoin(), "Join into a neighbor", join),
		},
	})
}

func (e *editor) showDocuments(p *pane) {
	items := make([]menu.Item, 0, len(e.docs))

	for _, d := range e.docs {
		name := d.path
		if name == "" {
			name = d.name
		}

		if d.dirty() {
			name = "* " + name
		}

		items = append(items, menu.Item{Text: name, Checked: new(d == p.doc), OnClick: func() { e.show(p, d) }})
	}

	popup := menu.Menu{Items: items, Title: "Open documents"}
	popup.Open(e.app.Ctx, p.title)
}

func (e *editor) blank(p *pane) {
	e.serial++
	e.add(p, &document{name: fmt.Sprintf("Untitled %d", e.serial)})
}

func (e *editor) add(p *pane, d *document) {
	d.history.Push(d.saved, 0)

	d.input = rasm.Init(&textarea.Textarea{
		Text:   d.saved,
		Events: true,
		OnChange: func(value string) {
			d.history.Push(value, textarea.Caret(d.input))
			e.notice.SetVisible(false)
			d.refresh()
		},
	})
	d.input.SetHTML(true)
	rasm.On(d.input, rasm.Handlers{
		Press: func(rasm.Widget, int, int, int, int) { e.active = d.pane },
		Key: func(_ rasm.Widget, _, key string, mods int) {
			for combo, fn := range e.shortcuts {
				if input.Matches(combo, mods, key) {
					e.app.Ctx.KeyTaken()
					fn()

					return
				}
			}
		},
	})

	e.docs = append(e.docs, d)
	e.show(p, d)
}

func (e *editor) detach(p *pane) {
	d := p.doc
	p.area.Remove(d.input)

	d.pane = nil
	if d.path == "" && !d.dirty() {
		e.docs = slices.DeleteFunc(e.docs, func(other *document) bool { return d == other })
	}
}

func (e *editor) show(p *pane, d *document) {
	if d.pane == nil {
		if p.doc != nil {
			e.detach(p)
		}

		p.doc, d.pane = d, p
		p.area.Add(d.input)
		d.refresh()
	}

	e.active = d.pane
	e.app.Ctx.FocusNode(d.input)
}

func (e *editor) pick(p *pane, mode filebrowser.FBMode) *app.Window {
	d := p.doc
	title, file, dir := "Open Text", "", ""

	if d.path != "" {
		dir = filepath.Dir(d.path)
	}

	if mode == filebrowser.FBModeSave {
		e.show(p, d)

		title, file = "Save As", d.name
	}

	path := d.path

	return e.picker.Open(title, &filebrowser.Filebrowser{
		Directory: dir, Filename: file, InitialMode: mode,
		OnSubmit: func(paths []string) {
			if e.app.Ctx == nil || len(paths) == 0 {
				return
			}

			if mode == filebrowser.FBModeOpen {
				if e.panes[p.area] == p && p.doc == d {
					e.open(p, paths[0])
				}
			} else if slices.Contains(e.docs, d) && d.path == path {
				e.write(d, paths[0])
			}
		},
	})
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

	e.show(p, p.doc)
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

	src := d.input.TextValue()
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

	if d.pane != nil {
		d.refresh()
	}
}
