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

	"github.com/emad-elsaid/bui-go/kit"
	areas "github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/menus"
	"github.com/emad-elsaid/bui-go/ui/screen"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if err := kit.SetTheme("dark"); err != nil {
		log.Fatal(err)
	}
	kit.SetFont("monospace")
	if err := newEditor().run(); err != nil {
		log.Fatal(err)
	}
}

func (e *editor) run() error {
	defer e.app.Close()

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
	win.SetCallbacks(kit.WindowCallbacks{OnClose: func(any, kit.HostWindow) bool {
		for _, d := range e.docs {
			if d.dirty() {
				e.show(e.active, d)
				e.warn("Unsaved changes. Save each modified file before quitting.", true)

				return false
			}
		}

		return true
	}})
	win.Run()

	return nil
}

type editor struct {
	app                              *ui.App
	screen, notice, message, discard *kit.Node
	docs                             []*document
	panes                            map[*kit.Node]*pane
	shortcuts                        map[string]func()
	active                           *pane
	serial                           int
}

type pane struct {
	area, title, status, info *kit.Node
	doc                       *document
}

func newEditor() *editor {
	e := &editor{panes: make(map[*kit.Node]*pane)}
	first := screen.Area("Text Editor", nil, screen.AreaOpts{})
	e.screen = screen.Screen(screen.ScreenOpts{OnArea: func(a *kit.Node, _, kind int) {
		if kind == areas.AreaNew {
			e.addPane(a)
		}
	}}, first)
	e.message = widgets.Label("", widgets.LabelOpts{Color: &ui.Color{1, .65, .3, 1}, Icon: "ERROR"})
	e.discard = widgets.Button("Discard all and quit", widgets.ButtonOpts{
		Fixed: true, OnClick: func() { e.app.Close() },
	})
	e.notice = ui.RowWith(ui.StackOpts{Hidden: true, Padding: 4},
		e.message, e.discard, tool("X", "Dismiss", func() { e.notice.SetVisible(false) }))
	e.app = ui.NewAppWith(
		"Text Editor",
		[2]int{1120, 720},
		ui.AppOpts{Padding: new(0), Spacing: new(0)},
		e.screen,
		e.notice,
	)
	e.addPane(first)

	e.shortcuts = map[string]func(){
		"ctrl+n":       func() { e.blank(e.active) },
		"ctrl+o":       func() { e.pick(e.active, kit.FBModeOpen) },
		"ctrl+s":       func() { e.save(e.active) },
		"ctrl+shift+s": func() { e.pick(e.active, kit.FBModeSave) },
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

func tool(icon, desc string, click func()) *kit.Node {
	return widgets.IconButton(icon, widgets.IconButtonOpts{
		Fixed: true, Desc: desc, OnClick: click,
	})
}

func (e *editor) addPane(a *kit.Node) {
	p := &pane{area: a}
	e.panes[a] = p
	ui.On(a, ui.Handlers{Area: func(_ *kit.Node, _, kind int) {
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
	p.status = widgets.Label("", widgets.LabelOpts{Color: &ui.Color{.5, .76, 1, 1}, Bold: true})
	p.info = widgets.Label("", widgets.LabelOpts{Color: &ui.Color{.72, .74, .79, 1}})
	footer := screen.AreaHeader(ui.StackOpts{}, p.status, widgets.Spacer(), p.info)

	a.Add(header)
	a.Add(screen.Region(footer, screen.RegionOpts{Region: screen.RegionFooter, Overlap: new(false)}))
	e.blank(p)
}

func (e *editor) paneHeader(p *pane) *kit.Node {
	a := p.area
	open := func() { e.pick(p, kit.FBModeOpen) }
	save := func() { e.save(p) }
	vertical := func() { screen.SplitArea(a, screen.AxisV, .5) }
	horizontal := func() { screen.SplitArea(a, screen.AxisH, .5) }
	join := func() {
		if !screen.CloseArea(a) {
			e.warn("Split the editor before joining areas.", false)
		}
	}
	file := menus.MenuButton("File", []menus.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: func() { e.blank(p) }},
		{Text: "Open…", Icon: "FILE_FOLDER", Shortcut: "Ctrl O", OnClick: open},
		menus.MenuSeparator(),
		{Text: "Save", Icon: "FILE_TICK", Shortcut: "Ctrl S", OnClick: save},
		{Text: "Save As…", Shortcut: "Ctrl Shift S", OnClick: func() { e.pick(p, kit.FBModeSave) }},
		menus.MenuSeparator(),
		{Text: "Split Side by Side", Icon: "SPLIT_VERTICAL", OnClick: vertical},
		{Text: "Split Top and Bottom", Icon: "SPLIT_HORIZONTAL", OnClick: horizontal},
		{Text: "Join into Neighbor", Icon: "AREA_JOIN", OnClick: join},
	}, menus.MenuButtonOpts{Icon: "TEXT"})
	p.title = widgets.Button("", widgets.ButtonOpts{Icon: "DOWNARROW_HLT", OnClick: func() { e.showDocuments(p) }})

	return screen.AreaHeader(ui.StackOpts{}, file,
		tool("FILE_NEW", "New  Ctrl N", func() { e.blank(p) }),
		tool("FILE_FOLDER", "Open  Ctrl O", open),
		tool("FILE_TICK", "Save  Ctrl S", save),
		p.title, widgets.Spacer(),
		tool("SPLIT_VERTICAL", "Split side by side", vertical),
		tool("SPLIT_HORIZONTAL", "Split top and bottom", horizontal),
		tool("AREA_JOIN", "Join into a neighbor", join),
	)
}

func (e *editor) showDocuments(p *pane) {
	var items []menus.MenuItem

	for _, d := range e.docs {
		name := d.path
		if name == "" {
			name = d.name
		}
		if d.dirty() {
			name = "* " + name
		}
		items = append(items, menus.MenuItem{Text: name, Checked: new(d == p.doc), OnClick: func() { e.show(p, d) }})
	}
	menus.MenuShow(e.app.Ctx, p.title, items, menus.MenuOpts{Title: "Open documents"})
}

func (e *editor) blank(p *pane) {
	e.serial++
	e.add(p, &document{name: fmt.Sprintf("Untitled %d", e.serial)})
}

func (e *editor) add(p *pane, d *document) {
	d.history.Push(d.saved, 0)
	d.input = widgets.TextArea(
		d.saved,
		widgets.TextAreaOpts{Fill: true, Events: true, OnChange: func(value string) {
			d.history.Push(value, text.TextareaCaret(d.input))
			e.notice.SetVisible(false)
			d.refresh()
		}},
	)
	d.input.SetHTML(true)
	ui.On(d.input, ui.Handlers{
		Press: func(*kit.Node, int, int, int, int) { e.active = d.pane },
		Key: func(_ *kit.Node, _, key string, mods int) {
			for combo, fn := range e.shortcuts {
				if kit.ComboMatches(combo, mods, key) {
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
		text.TextareaSetText(d.input, src)
		text.TextareaSetCaret(d.input, caret)
		text.TextareaSee(d.input, caret)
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
	src := text.TextareaText(d.input)
	lang, spans := highlight(filepath.Ext(d.name), src)
	text.TextareaSetSpans(d.input, spans)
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
