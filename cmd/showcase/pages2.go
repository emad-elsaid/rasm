// More showcase pages: feedback, data views, editors, motion, layout,
// menus and screens.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"math"
	"os"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func tweenValue(from, to float64, transition map[string]any) ui.Opts {
	return ui.Opts{
		Initial:    map[string]any{"factor": from},
		Animate:    map[string]any{"factor": to},
		Transition: transition,
	}
}

func tweenColor(from, to string, transition map[string]any) ui.Opts {
	return ui.Opts{
		Initial:    map[string]any{"color": from},
		Animate:    map[string]any{"color": to},
		Transition: transition,
	}
}

func (d *demo) feedbackPage() *kit.Node {
	progress := section("Progress", "Value is clamped to 0..1; Text is optional. The last bar is a value tween from the motion engine.",
		ui.Progress(0.28, ui.ProgressOpts{Text: "28%"}),
		ui.Progress(0.62, ui.ProgressOpts{Text: "62%"}),
		ui.Progress(0.94, ui.ProgressOpts{Text: "94% · almost there"}),
		ui.Progress(0, ui.ProgressOpts{
			Opts: tweenValue(0, 1, map[string]any{
				"duration": 2.2, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
			Text: "ambient progress · yoyo",
		}),
	)

	meters := section("Meters", "Meter adds low/high/optimum thresholds, as HTML's meter element.",
		drow(
			ui.Label("low", ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}),
			ui.Meter(0.22, ui.MeterOpts{Low: ui.Ptr(0.33), High: ui.Ptr(0.66), Optimum: ui.Ptr(1.0)}),
		),
		drow(
			ui.Label("high", ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}),
			ui.Meter(0.88, ui.MeterOpts{Low: ui.Ptr(0.33), High: ui.Ptr(0.66), Optimum: ui.Ptr(0.0)}),
		),
	)

	vs := ui.Scrollbar(ui.ScrollbarOpts{First: 0.15, Last: 0.55, Opts: ui.Opts{Fixed: true}})
	hs := ui.Scrollbar(ui.ScrollbarOpts{Horizontal: true, First: 0.25, Last: 0.75})
	tall := ui.Separator(ui.SeparatorOpts{Factor: ui.Ptr(5.0), Opts: ui.Opts{Fixed: true}})
	bars := section("Scrollbars and separators", "The stand-alone Tk-style scrollbar reads First/Last fractions.",
		drow(ui.Label("vertical", ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}), vs, tall),
		drow(ui.Label("horizontal", ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}), hs),
		ui.Separator(ui.SeparatorOpts{Line: true}),
		ui.Label("a line separator above", ui.LabelOpts{Color: dim()}),
	)

	return page("Bars, gauges and the small feedback primitives.", progress, meters, bars)
}

func (d *demo) dataPage() *kit.Node {
	var list *kit.Node
	list = ui.ListView([]string{"Cube", "Camera", "Light", "Mesh", "Empty", "Armature"}, 0, ui.ListViewOpts{
		Rows:  6,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA", "ARMATURE_DATA"},
		OnChange: func(i int) {
			d.flash("list selected %d", i)
		},
		OnRename: func(i int, name string) {
			items := ui.ListViewItems(list)
			if i >= 0 && i < len(items) {
				items[i] = name
				ui.SetListViewItems(list, items)
			}
			d.flash("list renamed %d → %q", i, name)
		},
	})
	listPanel := section("List", "Wheel scrolls, arrows select, double-click or F2 renames.",
		list,
		row(
			ui.Button("Add", ui.ButtonOpts{OnClick: func() {
				items := append(ui.ListViewItems(list), fmt.Sprintf("Item %d", len(ui.ListViewItems(list))+1))
				ui.SetListViewItems(list, items)
				d.flash("list now has %d items", len(items))
			}}),
			ui.Button("Remove", ui.ButtonOpts{Flat: true, OnClick: func() {
				items := ui.ListViewItems(list)
				if len(items) > 1 {
					items = items[:len(items)-1]
					ui.SetListViewItems(list, items)
					d.flash("list now has %d items", len(items))
				}
			}}),
		),
	)

	tree := ui.TreeView([]*ui.TreeItem{
		ui.NewTreeItem("Scene", ui.TreeItemOpts{Icon: "SCENE_DATA", Data: "scene"},
			ui.NewTreeItem("Cube", ui.TreeItemOpts{Icon: "MESH_CUBE"}),
			ui.NewTreeItem("Camera", ui.TreeItemOpts{Icon: "CAMERA_DATA"}),
			ui.NewTreeItem("Collection", ui.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
				ui.NewTreeItem("Light", ui.TreeItemOpts{Icon: "LIGHT"}),
			),
		),
	}, ui.TreeViewOpts{
		Rows:    6,
		Columns: []string{"hide", "render"},
		OnChange: func(it *ui.TreeItem) {
			d.flash("tree selected %q", it.Label())
		},
		OnToggle: func(it *ui.TreeItem, column string, value bool) {
			d.flash("tree %q %s=%v", it.Label(), column, value)
		},
	})
	treePanel := section("Tree", "The outliner: expand, select, rename and toggle columns.",
		tree,
	)

	grid := ui.GridView([]ui.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: ptrColor(ui.Color3(0.9, 0.2, 0.2))},
		{Label: "Green", Color: ptrColor(ui.Color3(0.2, 0.9, 0.3))},
		{Label: "Blue", Color: ptrColor(ui.Color3(0.2, 0.35, 0.95))},
		{Label: "Orange", Color: ptrColor(ui.Color3(0.95, 0.55, 0.1))},
		{Label: "Image", Icon: "IMAGE_DATA"},
	}, 0, ui.GridViewOpts{
		Tile: 3,
		Rows: 2,
		OnChange: func(i int) {
			d.flash("grid selected %d", i)
		},
		OnActivate: func(i int) {
			d.flash("grid activated %d", i)
		},
	})
	gridPanel := section("Grid", "Preview tiles; a non-nil Color wins over Icon. Double-click activates.",
		grid,
	)

	home, _ := os.UserHomeDir()
	browser := ui.FileBrowser(home, ui.FileBrowserOpts{
		Mode:    kit.FBModeOpen,
		Filters: []string{"Images\t*.png *.jpg *.jpeg", "All Files\t*"},
		OnChange: func(dir string) {
			d.flash("browse → %s", dir)
		},
		OnSubmit: func(paths []string) {
			d.flash("browser submit → %d paths", len(paths))
		},
	})
	browser.SetHeight(10)
	browserPanel := section("File browser", "Reads the real file system; filters are label/tab/pattern entries.",
		browser,
	)

	views := ui.GridWith(ui.GridOpts{
		StackOpts: ui.StackOpts{Spacing: ui.Ptr(10)},
		Columns:   ui.Ptr(2),
	}, listPanel, treePanel, gridPanel, browserPanel)

	return page("Indexed views over your own slices and the file system.", views)
}

func ptrColor(c ui.Color) *ui.Color { return &c }

func (d *demo) editorsPage() *kit.Node {
	in := 0.5
	value := ui.GraphNode("Value", ui.GraphNodeOpts{
		Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-260, 20},
		Kind:     "input",
	})
	mathNode := ui.GraphNode("Math", ui.GraphNodeOpts{
		Inputs: []ui.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-20, 10},
		Kind:     "converter",
		Controls: []ui.Control{
			{Kind: "dropdown", Label: "Mode", Options: []string{"Add", "Multiply", "Subtract"}, Index: 0},
			{Kind: "button", Label: "Evaluate"},
		},
		OnChange: func(n *kit.Node, what string, v any) {
			d.flash("node %q %s → %v", n.Label, what, v)
		},
	})
	out := ui.GraphNode("Output", ui.GraphNodeOpts{
		Inputs:   []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{240, 20},
		Kind:     "output",
	})
	editor := ui.NodeEditor([]*kit.Node{value, mathNode, out}, ui.NodeEditorOpts{
		Height: ui.Ptr(9.0),
		Links: []ui.NodeLink{
			{From: value, Out: 0, To: mathNode, In: 0},
			{From: mathNode, Out: 0, To: out, In: 0},
		},
		OnLinks: func(links []ui.NodeLink) {
			d.flash("node editor now has %d links", len(links))
		},
	})
	graph := section("Node editor", "Pan, zoom, drag nodes and sockets; controls live in the node body.",
		editor,
	)

	ramp := ui.ColorRamp([]ui.ColorStop{
		{Pos: 0, Color: ui.Color3(0.05, 0.05, 0.12)},
		{Pos: 0.45, Color: ui.Color3(0.1, 0.5, 0.95)},
		{Pos: 0.75, Color: ui.Color3(0.95, 0.4, 0.2)},
		{Pos: 1, Color: ui.Color3(1, 0.95, 0.6)},
	}, ui.ColorRampOpts{
		Interpolation: "Ease",
		OnChange: func(stops []ui.ColorStop) {
			d.flash("ramp → %d stops", len(stops))
		},
	})
	curve := ui.CurveMapping([]ui.CurvePoint{
		{X: 0, Y: 0}, {X: 0.25, Y: 0.1}, {X: 0.5, Y: 0.55}, {X: 0.75, Y: 0.9}, {X: 1, Y: 1},
	}, ui.CurveMappingOpts{
		Channels: []string{"C", "R", "G", "B"},
		Height:   ui.Ptr(4.0),
		OnChange: func(channel string, points []ui.CurvePoint) {
			d.flash("curve %s → %d points", channel, len(points))
		},
	})
	rampPanel := section("Color ramp", "Click stops to select, drag to move, Ctrl+click to add, X to remove.",
		ramp,
	)
	curvePanel := section("Curve mapping", "Per-channel curves; click to add, drag points, X to remove.",
		curve,
	)

	ball := ui.NormalBall("Normal", [3]float64{0.4, -0.6, 0.7}, ui.NormalBallOpts{
		Size: ui.Ptr(4.0),
		OnChange: func(v [3]float64) {
			d.flash("normal → %.2f %.2f %.2f", v[0], v[1], v[2])
		},
	})
	bins := make([]float64, 64)
	for i := range bins {
		x := float64(i) / float64(len(bins)-1)
		bins[i] = math.Exp(-math.Pow((x-0.45)/0.18, 2)) + 0.15*math.Exp(-math.Pow((x-0.82)/0.09, 2))
	}
	hist := ui.Histogram(bins, ui.HistogramOpts{Height: ui.Ptr(4.0)})
	ballPanel := section("Normal ball", "Drag the sphere to aim a direction.", ball)
	histPanel := section("Histogram", "Display only; feed it normalized bins.", hist)

	templates := section("Templates", "IDSelector and PathField are composite property rows.",
		ui.IDSelector([]string{"Cube", "Sphere", "Glass", "Metal"}, "Cube", ui.IDSelectorOpts{
			Icon: "MESH_DATA",
			OnChange: func(name string) {
				d.flash("id selector → %q", name)
			},
			OnNew:    func(name string) { d.flash("id selector new → %q", name) },
			OnUnlink: func() { d.flash("id selector unlinked") },
		}),
		ui.PathField("Path", "/tmp/scene.blend", ui.PathFieldOpts{
			OnBrowse: func() string {
				d.flash("path field: host picker would open here")
				return ""
			},
			OnChange: func(p string) { d.flash("path → %s", p) },
		}),
	)

	grid := ui.GridWith(ui.GridOpts{StackOpts: ui.StackOpts{Spacing: ui.Ptr(10)}, Columns: ui.Ptr(2)},
		rampPanel, curvePanel, ballPanel, histPanel)
	return page("Blender's data editors and composite templates, all interactive.", graph, grid, templates)
}

func (d *demo) motionPage() *kit.Node {
	eases := []string{"linear", "easeIn", "easeOut", "easeInOut", "backOut", "elasticOut"}
	bars := make([]*kit.Node, 0, len(eases))
	for _, name := range eases {
		bars = append(bars, ui.ColumnWith(ui.StackOpts{Spacing: ui.Ptr(4)},
			ui.Label(name, ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}),
			ui.Progress(0, ui.ProgressOpts{
				Opts: tweenValue(0, 1, map[string]any{
					"duration": 1.8, "repeat": -1, "yoyo": true, "ease": name,
				}),
			}),
		))
	}
	easePanel := section("Easing", "The same 0→1 tween, one ease per bar. Each loops forever and reverses.",
		ui.GridWith(ui.GridOpts{StackOpts: ui.StackOpts{Spacing: ui.Ptr(8)}, Columns: ui.Ptr(2)}, bars...),
	)

	colors := make([]*kit.Node, 0, 4)
	pairs := [][2]string{
		{"#ff5a5f", "#2ec4b6"},
		{"#ff9f1c", "#5f0f40"},
		{"#3a86ff", "#ff006e"},
		{"#8338ec", "#fb5607"},
	}
	for i, p := range pairs {
		colors = append(colors, ui.ColorSwatch("", ui.Color3(0.2, 0.2, 0.2), ui.SwatchOpts{
			Opts: tweenColor(p[0], p[1], map[string]any{
				"duration": 1.2 + float64(i)*0.25, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
		}))
	}
	colorPanel := section("Animated color", "Animating the color property repaints the swatch each tick.",
		drow(colors...),
	)

	wave := make([]*kit.Node, 0, 12)
	for i := 0; i < 12; i++ {
		wave = append(wave, ui.ColorSwatch("", ui.Color3(0.2, 0.2, 0.25), ui.SwatchOpts{
			Opts: tweenColor("#313244", "#f5c2e7", map[string]any{
				"duration": 0.6,
				"repeat":   -1,
				"yoyo":     true,
				"delay":    float64(i) * 0.07,
				"ease":     "easeInOut",
			}),
		}))
	}
	wavePanel := section("Stagger by delay", "Twelve identical tweens, each delayed 70 ms more than the last.",
		drow(wave...),
	)

	pulse := ui.Progress(0, ui.ProgressOpts{Text: "press replay"})
	replay := func(ease string, spring bool) {
		vars := kit.MotionVarsDefault()
		vars.Duration = 0.9
		kit.EaseParse(ease, &vars.Ease)
		if spring {
			vars.Kind = kit.MotionSpringKind
			vars.Spring = kit.SpringDefault()
			vars.Duration = 0.8
		}
		kit.Tween(&kit.AnimNode, pulse, []kit.Track{{
			Prop: kit.AnimProp("factor"), N: 1, NKeys: 2, Values: []float32{0, 1},
		}}, &vars)
	}
	controls := section("Play it yourself", "These buttons start a one-shot tween on the bar above.",
		row(
			ui.Button("Replay", ui.ButtonOpts{Icon: "PLAY", OnClick: func() {
				replay("easeOut", false)
				d.flash("one-shot tween · easeOut")
			}}),
			ui.Button("Spring", ui.ButtonOpts{OnClick: func() {
				replay("easeOut", true)
				d.flash("one-shot spring")
			}}),
			ui.Button("Fast", ui.ButtonOpts{Flat: true, OnClick: func() {
				replay("linear", false)
				d.flash("one-shot linear")
			}}),
		),
		pulse,
		ui.EnumRow("Time scale", []string{"0.5×", "1×", "2×"}, "1×", ui.EnumOpts{
			ChoiceOpts: ui.ChoiceOpts{
				Opts: ui.Opts{Fixed: true},
				OnChange: func(v string) {
					scale := 1.0
					switch v {
					case "0.5×":
						scale = 0.5
					case "2×":
						scale = 2
					}
					kit.AnimSetTimeScale(scale)
					d.flash("animation time scale → %s", v)
				},
			},
		}),
	)

	return page("Motion is a first-class property of the kit; tabs, panels and these bars share one clock.",
		easePanel, colorPanel, wavePanel, controls)
}

func (d *demo) layoutPage() *kit.Node {
	cells := make([]*kit.Node, 0, 6)
	for i := 0; i < 6; i++ {
		cells = append(cells, ui.BoxWith(ui.StackOpts{Padding: 8},
			ui.Label(fmt.Sprintf("cell %d", i+1), ui.LabelOpts{Color: dim()})))
	}
	grid := section("Grid", "Columns fixes the count; tiles take equal width.",
		ui.GridWith(ui.GridOpts{StackOpts: ui.StackOpts{Spacing: ui.Ptr(6)}, Columns: ui.Ptr(3)}, cells...),
	)

	left := ui.BoxWith(ui.StackOpts{Padding: 8}, ui.Label("left · weight 1", ui.LabelOpts{}))
	mid := ui.BoxWith(ui.StackOpts{Padding: 8}, ui.Label("middle · weight 2", ui.LabelOpts{}))
	right := ui.BoxWith(ui.StackOpts{Padding: 8}, ui.Label("right · weight 3", ui.LabelOpts{}))
	left.SetWeight(1)
	mid.SetWeight(2)
	right.SetWeight(3)
	weights := section("Weights", "Weight shares the spare width in a row or height in a column.",
		ui.RowWith(ui.StackOpts{Spacing: ui.Ptr(6)}, left, mid, right),
	)

	splitLeft := ui.BoxWith(ui.StackOpts{Padding: 8}, ui.Label("left pane · 30%", ui.LabelOpts{Color: dim()}))
	splitRight := ui.BoxWith(ui.StackOpts{Padding: 8}, ui.Label("right pane · 70%", ui.LabelOpts{Color: dim()}))
	split := ui.Split(splitLeft, splitRight, ui.SplitOpts{Factor: ui.Ptr(0.3), StackOpts: ui.StackOpts{Spacing: ui.Ptr(0)}})
	split.SetHeight(4)
	splitPanel := section("Split", "Drag the divider; the factor is the left pane's share.",
		split,
	)

	rows := ui.ColumnWith(ui.StackOpts{Spacing: ui.Ptr(2)})
	for i := 0; i < 24; i++ {
		rows.Add(ui.Label(fmt.Sprintf("scroll row %02d · this viewport is 120 px tall", i+1),
			ui.LabelOpts{Color: dim()}))
	}
	scroll := ui.ScrollView(rows, ui.ScrollOpts{Height: 120})
	scrollPanel := section("Scroll view", "A fixed viewport over taller content; wheel over it.",
		scroll,
	)

	pageA := ui.Column(ui.Label("Geometry page", ui.LabelOpts{Bold: true}),
		ui.Button("A button in a nested tab", ui.ButtonOpts{Opts: ui.Opts{Fixed: true}}))
	pageB := ui.Column(ui.Label("Material page", ui.LabelOpts{Bold: true}),
		ui.ColorSwatch("Base color", ui.Color3(0.9, 0.4, 0.2), ui.SwatchOpts{Opts: ui.Opts{Fixed: true}}))
	pageC := ui.Column(ui.Label("Physics page", ui.LabelOpts{Bold: true}),
		ui.Checkbox("Enabled", true, ui.CheckOpts{Opts: ui.Opts{Fixed: true}}))
	nested := ui.Tabs([]ui.Tab{
		{Title: "Geometry", Page: pageA},
		{Title: "Material", Page: pageB},
		{Title: "Physics", Page: pageC},
	})
	nested.SetHeight(6)
	tabsPanel := section("Nested tabs", "Tabs work anywhere, including inside a page of the outer tabs.",
		nested,
	)

	open := ui.Panel("Open panel", ui.Label("This body can be folded from the header arrow.", ui.LabelOpts{Color: dim()}))
	closed := ui.PanelWith("Collapsed panel", ui.PanelOpts{Collapsed: true},
		ui.Label("You should not see this until you expand it.", ui.LabelOpts{}))
	pinned := ui.PanelWith("Pinned panel", ui.PanelOpts{Pinned: true},
		ui.Label("Pinned panels stay visible in a sidebar.", ui.LabelOpts{Color: dim()}))
	panels := section("Panels", "Collapse, expand and pin; the state is on the node.",
		open, closed, pinned,
	)

	return page("Containers decide the geometry: grids, weights, splits, scroll viewports and panels.",
		grid, weights, splitPanel, scrollPanel, tabsPanel, panels)
}

func (d *demo) menusPage() *kit.Node {
	fileMenu := ui.MenuButton("File", []ui.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", Description: "New file",
			OnClick: func() { d.flash("menu → New") }},
		{Text: "Open…", Icon: "FILEBROWSER", Shortcut: "Ctrl O",
			OnClick: func() { d.flash("menu → Open") }},
		{Text: "Save", Icon: "FILE_TICK", Shortcut: "Ctrl S",
			OnClick: func() { d.flash("menu → Save") }},
		ui.MenuSeparator(),
		{Text: "Recent", Sub: []ui.MenuItem{
			{Text: "scene.blend", OnClick: func() { d.flash("menu → recent scene.blend") }},
			{Text: "other.blend", OnClick: func() { d.flash("menu → recent other.blend") }},
		}},
		ui.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() { d.flash("menu → Quit (demo only)") }},
	}, ui.MenuButtonOpts{})

	editMenu := ui.MenuButton("Edit", []ui.MenuItem{
		{Text: "Undo", Shortcut: "Ctrl Z", OnClick: func() { d.flash("menu → Undo") }},
		{Text: "Redo", Shortcut: "Ctrl Shift Z", OnClick: func() { d.flash("menu → Redo") }},
		ui.MenuSeparator(),
		{Text: "Wireframe", Icon: "MESH_DATA", Checked: ui.Checked(true),
			OnClick: func() { d.flash("menu → Wireframe checked") }},
		{Text: "Locked", Disabled: true},
	}, ui.MenuButtonOpts{})

	bar := ui.MenuBar(ui.MenuBarOpts{Right: []*kit.Node{
		ui.Label("right side of the bar", ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}),
	}}, fileMenu, editMenu)
	menus := section("Menu bar", "MenuBar pulls down File and Edit; items carry icons, shortcuts, checks and submenus.", bar)

	popover := ui.Popover("Settings", ui.PopoverOpts{Icon: "PREFERENCES"},
		ui.Checkbox("Wireframe", true, ui.CheckOpts{}),
		ui.NumberSlider("Size", 0.5, ui.NumberOpts{}),
		ui.Dropdown("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", ui.DropdownOpts{}),
		ui.Label("A popover body is a normal component tree.", ui.LabelOpts{Color: dim()}),
	)
	pop := section("Popovers", "The button opens a floating body; everything inside is a normal component.",
		row(popover, ui.Button("Another popover", ui.ButtonOpts{Flat: true, OnClick: func() {
			d.flash("popovers are owned by the context")
		}})),
	)

	pieItems := []ui.MenuItem{
		{Text: "Object", OnClick: func() { d.flash("pie → Object") }},
		{Text: "Edit", OnClick: func() { d.flash("pie → Edit") }},
		{Text: "Sculpt", OnClick: func() { d.flash("pie → Sculpt") }},
		{Text: "Vertex", OnClick: func() { d.flash("pie → Vertex") }},
		{Text: "Weight", OnClick: func() { d.flash("pie → Weight") }},
		{Text: "Texture", OnClick: func() { d.flash("pie → Texture") }},
	}
	pie := section("Pie menu", "A radial menu at a fixed point; click a slice to pick.",
		row(ui.Button("Open pie menu", ui.ButtonOpts{Icon: "MODE_EDIT", OnClick: func() {
			ui.PieMenuShow(d.app.Ctx, pieItems, "Mode", 700, 400)
			d.flash("pie menu opened")
		}})),
	)

	codeMenu := section("Menus from code", "MenuShow also works with no owner, at an explicit point.",
		row(ui.Button("Open at 760, 480", ui.ButtonOpts{OnClick: func() {
			ui.MenuShow(d.app.Ctx, nil, []ui.MenuItem{
				{Text: "Alpha", OnClick: func() { d.flash("code menu → Alpha") }},
				{Text: "Beta", Checked: ui.Checked(true), OnClick: func() { d.flash("code menu → Beta") }},
				{Text: "Disabled", Disabled: true},
			}, ui.MenuOpts{Title: "From code", At: &[2]int{760, 480}})
			d.flash("code menu opened")
		}})),
	)

	ctxBox := ui.BoxWith(ui.StackOpts{Spacing: ui.Ptr(4), Padding: 10, Opts: ui.Opts{Events: true}},
		ui.Label("Right-click me", ui.LabelOpts{Bold: true}),
		ui.Label("A context menu from a raw press event.", ui.LabelOpts{Color: dim()}),
	)
	ui.On(ctxBox, ui.Handlers{Press: func(n *kit.Node, mods, button, x, y int) {
		if button != 3 {
			return
		}
		at := &[2]int{n.X + x, n.Y + y}
		ui.MenuShow(d.app.Ctx, n, []ui.MenuItem{
			{Text: "Cut", Shortcut: "Ctrl X", OnClick: func() { d.flash("context → Cut") }},
			{Text: "Copy", Shortcut: "Ctrl C", OnClick: func() { d.flash("context → Copy") }},
			{Text: "Paste", Shortcut: "Ctrl V", OnClick: func() { d.flash("context → Paste") }},
		}, ui.MenuOpts{Title: "Context", At: at})
		d.flash("context menu at %d,%d", at[0], at[1])
	}})
	context := section("Context menus", "Right-click in the box; the popup is placed at the pointer.", ctxBox)

	return page("Menus are ordinary context popups: pulldowns, pies and context menus.", menus, pop, pie, codeMenu, context)
}

func (d *demo) screenPage() *kit.Node {
	viewport := ui.ColumnWith(ui.StackOpts{Spacing: ui.Ptr(6)},
		ui.Label("3D viewport content", ui.LabelOpts{Bold: true}),
		ui.Label("(custom area body)", ui.LabelOpts{Color: dim()}),
		ui.Progress(0.4, ui.ProgressOpts{Text: "a widget in an area"}),
	)
	sidebar := ui.Sidebar([]*kit.Node{
		ui.PanelWith("Transform", ui.PanelOpts{Category: "Item"},
			ui.VectorField("Location", []float64{0, 0, 0}, ui.VectorOpts{Axes: "XYZ"}),
			ui.VectorField("Rotation", []float64{0, 0, 0}, ui.VectorOpts{Axes: "XYZ"}),
		),
		ui.PanelWith("Snap", ui.PanelOpts{Category: "Tool"},
			ui.Checkbox("Absolute Grid", false, ui.CheckOpts{}),
			ui.NumberField("Increment", 1, ui.NumberOpts{}),
		),
	})
	left := ui.Area("3D Viewport", viewport, ui.AreaOpts{
		Header: []*kit.Node{
			ui.Label("View", ui.LabelOpts{}),
			ui.Button("Options", ui.ButtonOpts{Flat: true, OnClick: func() { d.flash("area header → Options") }}),
		},
	})
	right := ui.Area("Properties", sidebar, ui.AreaOpts{
		Header: []*kit.Node{
			ui.Label("Properties", ui.LabelOpts{}),
		},
	})
	screen := ui.Screen(ui.ScreenOpts{
		Axis:   ui.AxisV,
		Factor: 0.62,
		OnChange: func(layout string) {
			d.flash("screen layout → %s", layout)
		},
	}, left, right)
	screen.SetHeight(20)

	tools := section("Area operations", "Areas split, dock and maximize from code; the layout text round-trips.",
		row(
			ui.Button("Split viewport", ui.ButtonOpts{OnClick: func() {
				if a := ui.AreaByEditor(screen, "3D Viewport"); a != nil {
					ui.SplitArea(a, ui.AxisV, 0.5)
					d.flash("split the 3D viewport")
				}
			}}),
			ui.Button("Maximize", ui.ButtonOpts{OnClick: func() {
				if a := ui.AreaByEditor(screen, "Properties"); a != nil {
					ui.MaximizeArea(a)
					d.flash("maximized Properties")
				}
			}}),
			ui.Button("Restore", ui.ButtonOpts{Flat: true, OnClick: func() {
				if a := ui.AreaByEditor(screen, "Properties"); a != nil {
					ui.RestoreArea(a)
					d.flash("restored Properties")
				}
			}}),
			ui.Label(fmt.Sprintf("layout: %s", ui.ScreenLayout(screen)), ui.LabelOpts{Color: dim()}),
		),
	)

	return page("Blender's screen/area subsystem: draggable splits, headers, a sidebar and named regions.", screen, tools)
}
