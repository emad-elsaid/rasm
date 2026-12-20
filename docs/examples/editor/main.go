// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor edits text files in split views with syntax highlighting.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/row"
	areas "github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

func main() {
	if err := rasm.SetTheme("dark"); err != nil {
		log.Fatal(err)
	}
	rasm.SetFont("monospace")
	if err := newEditor().run(); err != nil {
		log.Fatal(err)
	}
}

func (e *editor) run() error {
	defer e.app.Close()

	for i, path := range os.Args[1:] {
		if i == 1 && e.active.doc.path != "" {
			areas.SplitArea(e.active.area, areas.AxisV, .51)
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

	return win.Run()
}

type editor struct {
	app       *app.App
	screen    *areas.Screen
	notice    *row.Row
	message   *label.Label
	discard   *button.Button
	docs      []*document
	panes     map[*area.Area]*pane
	shortcuts map[string]func()
	active    *pane
	serial    int
}

type pane struct {
	area         *area.Area
	info, status *label.Label
	title        *button.Button
	doc          *document
}

func newEditor() *editor {
	e := &editor{panes: make(map[*area.Area]*pane)}
	first := area.New("Text Editor", nil, area.Opt{})
	e.screen = areas.New(areas.Opt{OnArea: func(a *area.Area, _, kind int) {
		if kind == areas.AreaNew {
			e.addPane(a)
		}
	}}, first)
	e.message = label.New("", label.Opt{Color: &rasm.Color{1, .65, .3, 1}, Icon: icons.Error})
	e.discard = button.New("Discard all and quit", button.Opt{
		Fixed: true, OnClick: func() { e.app.Close() },
	})
	e.notice = row.New(row.Opt{Hidden: true, Padding: 4},
		e.message, e.discard, tool(icons.X, "Dismiss", func() { e.notice.SetVisible(false) }))
	e.app = app.NewAppWith(
		"Text Editor",
		[2]int{1120, 720},
		app.AppOpts{Padding: new(0), Spacing: new(0)},
		e.screen,
		e.notice,
	)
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

func (e *editor) warn(msg string, quit bool) {
	e.message.SetText(msg)
	e.discard.SetVisible(quit)
	e.notice.SetVisible(true)
}

func tool(icon *icons.Icon, desc string, click func()) *button.Button {
	return button.New("", button.Opt{
		Icon: icon, Flat: true,
		Fixed: true, Desc: desc, OnClick: click,
	})
}

func (e *editor) addPane(a *area.Area) {
	p := &pane{area: a}
	e.panes[a] = p
	rasm.On(a, rasm.Handlers{Area: func(_ rasm.Widget, _, kind int) {
		if kind == areas.AreaClosed {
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
	p.status = label.New("", label.Opt{Color: &rasm.Color{.5, .76, 1, 1}, Bold: true})
	p.info = label.New("", label.Opt{Color: &rasm.Color{.72, .74, .79, 1}})
	footer := areaheader.New(areaheader.Opt{}, p.status, separator.New(separator.Opt{Factor: new(1.0)}), p.info)

	a.Add(header)
	a.Add(areas.ApplyRegion(footer, areas.RegionOpts{Region: areas.RegionFooter, Overlap: new(false)}))
	e.blank(p)
}

func (e *editor) paneHeader(p *pane) *areaheader.Areaheader {
	a := p.area
	open := func() { e.pick(p, filebrowser.FBModeOpen) }
	save := func() { e.save(p) }
	vertical := func() { areas.SplitArea(a, areas.AxisV, .5) }
	horizontal := func() { areas.SplitArea(a, areas.AxisH, .5) }
	join := func() {
		if !areas.CloseArea(a) {
			e.warn("Split the editor before joining areas.", false)
		}
	}
	file := menubutton.New("File", []menu.MenuItem{
		{Text: "New", Icon: icons.FileNew, Shortcut: "Ctrl N", OnClick: func() { e.blank(p) }},
		{Text: "Open…", Icon: icons.FileFolder, Shortcut: "Ctrl O", OnClick: open},
		menu.MenuSeparator(),
		{Text: "Save", Icon: icons.FileTick, Shortcut: "Ctrl S", OnClick: save},
		{Text: "Save As…", Shortcut: "Ctrl Shift S", OnClick: func() { e.pick(p, filebrowser.FBModeSave) }},
		menu.MenuSeparator(),
		{Text: "Split Side by Side", Icon: icons.SplitVertical, OnClick: vertical},
		{Text: "Split Top and Bottom", Icon: icons.SplitHorizontal, OnClick: horizontal},
		{Text: "Join into Neighbor", Icon: icons.AreaJoin, OnClick: join},
	}, menubutton.Opt{Icon: icons.Text})
	p.title = button.New("", button.Opt{Icon: icons.DownArrowHlt, OnClick: func() { e.showDocuments(p) }})

	return areaheader.New(areaheader.Opt{}, file,
		tool(icons.FileNew, "New  Ctrl N", func() { e.blank(p) }),
		tool(icons.FileFolder, "Open  Ctrl O", open),
		tool(icons.FileTick, "Save  Ctrl S", save),
		p.title, separator.New(separator.Opt{Factor: new(1.0)}),
		tool(icons.SplitVertical, "Split side by side", vertical),
		tool(icons.SplitHorizontal, "Split top and bottom", horizontal),
		tool(icons.AreaJoin, "Join into a neighbor", join),
	)
}

func (e *editor) showDocuments(p *pane) {
	var items []menu.MenuItem

	for _, d := range e.docs {
		name := d.path
		if name == "" {
			name = d.name
		}
		if d.dirty() {
			name = "* " + name
		}
		items = append(items, menu.MenuItem{Text: name, Checked: new(d == p.doc), OnClick: func() { e.show(p, d) }})
	}
	menu.MenuShow(e.app.Ctx, p.title, items, menu.MenuOpts{Title: "Open documents"})
}

func (e *editor) blank(p *pane) {
	e.serial++
	e.add(p, &document{name: fmt.Sprintf("Untitled %d", e.serial)})
}

func (e *editor) add(p *pane, d *document) {
	d.history.Push(d.saved, 0)
	d.input = textarea.New(
		d.saved,
		textarea.Opt{Fill: true, Events: true, OnChange: func(value string) {
			d.history.Push(value, textarea.TextareaCaret(d.input))
			e.notice.SetVisible(false)
			d.refresh()
		}},
	)
	d.input.SetHTML(true)
	rasm.On(d.input, rasm.Handlers{
		Press: func(rasm.Widget, int, int, int, int) { e.active = d.pane },
		Key: func(_ rasm.Widget, _, key string, mods int) {
			for combo, fn := range e.shortcuts {
				if rasm.ComboMatches(combo, mods, key) {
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

func (d *document) undo(direction int) {
	if src, caret, ok := d.history.Undo(direction); ok {
		textarea.TextareaSetText(d.input, src)
		textarea.TextareaSetCaret(d.input, caret)
		textarea.TextareaSee(d.input, caret)
		d.refresh()
	}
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

func (d *document) refresh() {
	src := textarea.TextareaText(d.input)
	lang, spans := highlight(filepath.Ext(d.name), src)
	textarea.TextareaSetSpans(d.input, spans)
	name, state := d.name, lang
	if utf8.RuneCountInString(name) > 24 {
		r := []rune(name)
		name = string(r[:13]) + "…" + string(r[len(r)-10:])
	}
	d.pane.title.SetDescription(d.path)
	if d.dirty() {
		name = "* " + name
		state += "  ·  Modified"
	}
	d.pane.title.SetText(name)
	d.pane.status.SetText(state)
	end := "LF"
	if d.crlf {
		end = "CRLF"
	}
	d.pane.info.SetText(fmt.Sprintf("%d lines   UTF-8   %s", strings.Count(src, "\n")+1, end))
}
