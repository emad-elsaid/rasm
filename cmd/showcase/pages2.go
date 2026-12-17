// More showcase pages: feedback, data views, editors, motion, layout,
// menus and screens.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"math"
	"os"

	"github.com/emad-elsaid/bui-go/kit/templates"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/anim"
)

func tweenValue(from, to float64, transition map[string]any) kit.Opts {
	return kit.Opts{
		Initial:    map[int]any{kit.PropFactor: from},
		Animate:    map[int]any{kit.PropFactor: to},
		Transition: transition,
	}
}

func tweenColor(from, to string, transition map[string]any) kit.Opts {
	return kit.Opts{
		Initial:    map[int]any{anim.PropColor: from},
		Animate:    map[int]any{anim.PropColor: to},
		Transition: transition,
	}
}

func (d *demo) feedbackPage() kit.Widget {
	progress := section(
		"Progress",
		"Value is clamped to 0..1; Text is optional. The last bar is a value tween from the motion engine.",
		meter.NewProgress(0.28, meter.ProgressOpts{Text: "28%"}),
		meter.NewProgress(0.62, meter.ProgressOpts{Text: "62%"}),
		meter.NewProgress(0.94, meter.ProgressOpts{Text: "94% · almost there"}),
		meter.NewProgress(0, meter.ProgressOpts{
			Opts: tweenValue(0, 1, map[string]any{
				"duration": 2.2, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
			Text: "ambient progress · yoyo",
		}),
	)

	meters := section("Meters", "Meter adds low/high/optimum thresholds, as HTML's meter element.",
		drow(
			kit.NewLabel("low", kit.LabelOpts{Fixed: true, Color: dim()}),
			meter.NewMeter(0.22, meter.MeterOpts{Low: new(0.33), High: new(0.66), Optimum: new(1.0)}),
		),
		drow(
			kit.NewLabel("high", kit.LabelOpts{Fixed: true, Color: dim()}),
			meter.NewMeter(0.88, meter.MeterOpts{Low: new(0.33), High: new(0.66), Optimum: new(0.0)}),
		),
	)

	vs := kit.NewScrollbar(kit.ScrollbarOpts{First: 0.15, Last: 0.55, Fixed: true})
	hs := kit.NewScrollbar(kit.ScrollbarOpts{Horizontal: true, First: 0.25, Last: 0.75})
	tall := kit.NewSeparator(kit.SeparatorOpts{Factor: new(5.0), Fixed: true})
	bars := section("Scrollbars and separators", "The stand-alone Tk-style scrollbar reads First/Last fractions.",
		drow(kit.NewLabel("vertical", kit.LabelOpts{Fixed: true, Color: dim()}), vs, tall),
		drow(kit.NewLabel("horizontal", kit.LabelOpts{Fixed: true, Color: dim()}), hs),
		kit.NewSeparator(kit.SeparatorOpts{Line: true}),
		kit.NewLabel("a line separator above", kit.LabelOpts{Color: dim()}),
	)

	return page("Bars, gauges and the small feedback primitives.", progress, meters, bars)
}

func (d *demo) dataPage() kit.Widget {
	listPanel := d.listSection()

	treePanel := d.treeSection()

	grid := lists.NewGridView([]lists.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: new(kit.Color3(0.9, 0.2, 0.2))},
		{Label: "Green", Color: new(kit.Color3(0.2, 0.9, 0.3))},
		{Label: "Blue", Color: new(kit.Color3(0.2, 0.35, 0.95))},
		{Label: "Orange", Color: new(kit.Color3(0.95, 0.55, 0.1))},
		{Label: "Image", Icon: "IMAGE_DATA"},
	}, 0, lists.GridViewOpts{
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

	browserPanel := d.browserSection()

	views := kit.NewGridWith(kit.GridOpts{
		Spacing: new(10),
		Columns: new(2),
	}, listPanel, treePanel, gridPanel, browserPanel)

	return page("Indexed views over your own slices and the file system.", views)
}

func (d *demo) listSection() kit.Widget {
	var list *lists.List
	list = lists.NewListView([]string{"Cube", "Camera", "Light", "Mesh", "Empty", "Armature"}, 0, lists.ListViewOpts{
		Rows:  6,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA", "ARMATURE_DATA"},
		OnChange: func(i int) {
			d.flash("list selected %d", i)
		},
		OnRename: func(i int, name string) {
			items := lists.ListViewItems(list)
			if i >= 0 && i < len(items) {
				items[i] = name
				lists.SetListViewItems(list, items)
			}
			d.flash("list renamed %d → %q", i, name)
		},
	})
	listPanel := section("List", "Wheel scrolls, arrows select, double-click or F2 renames.",
		list,
		row(
			controls.NewButton("Add", controls.ButtonOpts{OnClick: func() {
				items := append(lists.ListViewItems(list), fmt.Sprintf("Item %d", len(lists.ListViewItems(list))+1))
				lists.SetListViewItems(list, items)
				d.flash("list now has %d items", len(items))
			}}),
			controls.NewButton("Remove", controls.ButtonOpts{Flat: true, OnClick: func() {
				items := lists.ListViewItems(list)
				if len(items) > 1 {
					items = items[:len(items)-1]
					lists.SetListViewItems(list, items)
					d.flash("list now has %d items", len(items))
				}
			}}),
		),
	)

	return listPanel
}

func (d *demo) treeSection() kit.Widget {
	tree := lists.NewTreeView([]*lists.TreeItem{
		lists.NewTreeItemWith("Scene", lists.TreeItemOpts{Icon: "SCENE_DATA", Data: "scene"},
			lists.NewTreeItemWith("Cube", lists.TreeItemOpts{Icon: "MESH_CUBE"}),
			lists.NewTreeItemWith("Camera", lists.TreeItemOpts{Icon: "CAMERA_DATA"}),
			lists.NewTreeItemWith("Collection", lists.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
				lists.NewTreeItemWith("Light", lists.TreeItemOpts{Icon: "LIGHT"}),
			),
		),
	}, lists.TreeViewOpts{
		Rows:    6,
		Columns: []string{"hide", "render"},
		OnChange: func(it *lists.TreeItem) {
			d.flash("tree selected %q", it.Label())
		},
		OnToggle: func(it *lists.TreeItem, column string, value bool) {
			d.flash("tree %q %s=%v", it.Label(), column, value)
		},
	})
	treePanel := section("Tree", "The outliner: expand, select, rename and toggle columns.",
		tree,
	)

	return treePanel
}

func (d *demo) browserSection() kit.Widget {
	home, _ := os.UserHomeDir()
	browser := filebrowser.NewFileBrowser(home, filebrowser.FileBrowserOpts{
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

	return browserPanel
}

//go:fix inline
func (d *demo) editorsPage() kit.Widget {
	graph := d.nodeGraph()

	rampPanel, curvePanel := d.colorEditors()

	ball := coloreditors.NewNormalBall("Normal", [3]float64{0.4, -0.6, 0.7}, coloreditors.NormalBallOpts{
		Size: new(4.0),
		OnChange: func(v [3]float64) {
			d.flash("normal → %.2f %.2f %.2f", v[0], v[1], v[2])
		},
	})

	bins := make([]float64, 64)
	for i := range bins {
		x := float64(i) / float64(len(bins)-1)
		bins[i] = math.Exp(-((x-0.45)/0.18)*((x-0.45)/0.18)) +
			0.15*math.Exp(-((x-0.82)/0.09)*((x-0.82)/0.09))
	}
	hist := coloreditors.NewHistogramView(bins, coloreditors.HistogramOpts{Height: new(4.0)})
	ballPanel := section("Normal ball", "Drag the sphere to aim a direction.", ball)
	histPanel := section("Histogram", "Display only; feed it normalized bins.", hist)

	templates := section("Templates", "IDSelector and PathField are composite property rows.",
		templates.NewIDSelector([]string{"Cube", "Sphere", "Glass", "Metal"}, "Cube", templates.IDSelectorOpts{
			Icon: "MESH_DATA",
			OnChange: func(name string) {
				d.flash("id selector → %q", name)
			},
			OnNew:    func(name string) { d.flash("id selector new → %q", name) },
			OnUnlink: func() { d.flash("id selector unlinked") },
		}),
		templates.NewPathField("Path", "/tmp/scene.blend", templates.PathFieldOpts{
			OnBrowse: func() string {
				d.flash("path field: host picker would open here")

				return ""
			},
			OnChange: func(p string) { d.flash("path → %s", p) },
		}),
	)

	grid := kit.NewGridWith(kit.GridOpts{Spacing: new(10), Columns: new(2)},
		rampPanel, curvePanel, ballPanel, histPanel)

	return page("Blender's data editors and composite templates, all interactive.", graph, grid, templates)
}

func (d *demo) nodeGraph() kit.Widget {
	in := 0.5
	value := nodeedit.NewGraphNodeWith("Value", nodeedit.GraphNodeOpts{
		Outputs:  []nodeedit.Socket{{Type: "float"}},
		Body:     number.NewNumberField("", 0, number.NumberOpts{Precision: new(3)}),
		Location: [2]float64{-260, 20},
		Kind:     "input",
	})
	mathNode := nodeedit.NewGraphNodeWith("Math", nodeedit.GraphNodeOpts{
		Inputs: []nodeedit.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-20, 10},
		Kind:     "converter",
		Body: kit.NewColumn(
			menus.NewDropdown("Mode", []string{"Add", "Multiply", "Subtract"}, "Add"),
			controls.NewButton("Evaluate", controls.ButtonOpts{OnClick: func() { d.flash("Evaluate clicked") }}),
		),
		OnChange: func(n *nodeedit.GraphNode, what string, v any) {
			d.flash("node %q %s → %v", n.Label, what, v)
		},
	})
	out := nodeedit.NewGraphNodeWith("Output", nodeedit.GraphNodeOpts{
		Inputs:   []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{240, 20},
		Kind:     "output",
	})
	editor := nodeedit.NewNodeEditorWith([]*nodeedit.GraphNode{value, mathNode, out}, nodeedit.NodeEditorOpts{
		Height: new(9.0),
		Links: []nodeedit.NodeLink{
			{From: value, Out: 0, To: mathNode, In: 0},
			{From: mathNode, Out: 0, To: out, In: 0},
		},
		OnLinks: func(links []nodeedit.NodeLink) {
			d.flash("node editor now has %d links", len(links))
		},
	})
	graph := section("Node editor", "Pan, zoom, drag nodes and sockets; controls live in the node body.",
		editor,
	)

	return graph
}

func (d *demo) colorEditors() (kit.Widget, kit.Widget) {
	ramp := templates.NewColorRamp([]templates.ColorStop{
		{Pos: 0, Color: kit.Color3(0.05, 0.05, 0.12)},
		{Pos: 0.45, Color: kit.Color3(0.1, 0.5, 0.95)},
		{Pos: 0.75, Color: kit.Color3(0.95, 0.4, 0.2)},
		{Pos: 1, Color: kit.Color3(1, 0.95, 0.6)},
	}, templates.ColorRampOpts{
		Interpolation: "Ease",
		OnChange: func(stops []templates.ColorStop) {
			d.flash("ramp → %d stops", len(stops))
		},
	})
	curve := templates.NewCurveMapping([]templates.CurvePoint{
		{X: 0, Y: 0}, {X: 0.25, Y: 0.1}, {X: 0.5, Y: 0.55}, {X: 0.75, Y: 0.9}, {X: 1, Y: 1},
	}, templates.CurveMappingOpts{
		Channels: []string{"C", "R", "G", "B"},
		Height:   new(4.0),
		OnChange: func(channel string, points []templates.CurvePoint) {
			d.flash("curve %s → %d points", channel, len(points))
		},
	})
	rampPanel := section("Color ramp", "Click stops to select, drag to move, Ctrl+click to add, X to remove.",
		ramp,
	)
	curvePanel := section("Curve mapping", "Per-channel curves; click to add, drag points, X to remove.",
		curve,
	)

	return rampPanel, curvePanel
}

func (d *demo) motionPage() kit.Widget {
	easePanel := easingBars()

	colors := make([]kit.Widget, 0, 4)

	pairs := [][2]string{
		{"#ff5a5f", "#2ec4b6"},
		{"#ff9f1c", "#5f0f40"},
		{"#3a86ff", "#ff006e"},
		{"#8338ec", "#fb5607"},
	}
	for i, p := range pairs {
		colors = append(colors, colorpicker.NewColorSwatch("", kit.Color3(0.2, 0.2, 0.2), colorpicker.SwatchOpts{
			Opts: tweenColor(p[0], p[1], map[string]any{
				"duration": 1.2 + float64(i)*0.25, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
		}))
	}
	colorPanel := section("Animated color", "Animating the color property repaints the swatch each tick.",
		drow(colors...),
	)

	wave := make([]kit.Widget, 0, 12)
	for i := range 12 {
		wave = append(wave, colorpicker.NewColorSwatch("", kit.Color3(0.2, 0.2, 0.25), colorpicker.SwatchOpts{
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

	controls := d.motionControls()

	return page("Motion is a first-class property of the kit; tabs, panels and these bars share one clock.",
		easePanel, colorPanel, wavePanel, controls)
}

func easingBars() kit.Widget {
	eases := []string{"linear", "easeIn", "easeOut", "easeInOut", "backOut", "elasticOut"}

	bars := make([]kit.Widget, 0, len(eases))
	for _, name := range eases {
		bars = append(bars, kit.NewColumnWith(kit.StackOpts{Spacing: new(4)},
			kit.NewLabel(name, kit.LabelOpts{Fixed: true, Color: dim()}),
			meter.NewProgress(0, meter.ProgressOpts{
				Opts: tweenValue(0, 1, map[string]any{
					"duration": 1.8, "repeat": -1, "yoyo": true, "ease": name,
				}),
			}),
		))
	}
	easePanel := section("Easing", "The same 0→1 tween, one ease per bar. Each loops forever and reverses.",
		kit.NewGridWith(kit.GridOpts{Spacing: new(8), Columns: new(2)}, bars...),
	)

	return easePanel
}

func (d *demo) motionControls() kit.Widget {
	pulse := meter.NewProgress(0, meter.ProgressOpts{Text: "press replay"})
	replay := func(ease string, spring bool) {
		vars := anim.DefaultMotionVars()
		vars.Duration = 0.9
		vars.Ease, _ = anim.ParseEase(ease)
		if spring {
			vars.Kind = anim.MotionSpringKind
			vars.Spring = anim.DefaultSpring()
			vars.Duration = 0.8
		}
		anim.Tween(pulse, []anim.Track{{
			Prop: kit.PropFactor, N: 1, NKeys: 2, Values: []float32{0, 1},
		}}, &vars).Release()
	}
	controls := section("Play it yourself", "These buttons start a one-shot tween on the bar above.",
		row(
			controls.NewButton("Replay", controls.ButtonOpts{Icon: "PLAY", OnClick: func() {
				replay("easeOut", false)
				d.flash("one-shot tween · easeOut")
			}}),
			controls.NewButton("Spring", controls.ButtonOpts{OnClick: func() {
				replay("easeOut", true)
				d.flash("one-shot spring")
			}}),
			controls.NewButton("Fast", controls.ButtonOpts{Flat: true, OnClick: func() {
				replay("linear", false)
				d.flash("one-shot linear")
			}}),
		),
		pulse,
		menus.NewEnumRow("Time scale", []string{"0.5×", "1×", "2×"}, "1×", menus.EnumOpts{
			Fixed: true,
			OnChange: func(v string) {
				scale := 1.0

				switch v {
				case "0.5×":
					scale = 0.5
				case "2×":
					scale = 2
				}
				anim.SetTimeScale(scale)
				d.flash("animation time scale → %s", v)
			},
		}),
	)

	return controls
}

func (d *demo) layoutPage() kit.Widget {
	cells := make([]kit.Widget, 0, 6)
	for i := range 6 {
		cells = append(cells, kit.NewBoxWith(kit.StackOpts{Padding: 8},
			kit.NewLabel(fmt.Sprintf("cell %d", i+1), kit.LabelOpts{Color: dim()})))
	}
	grid := section("Grid", "Columns fixes the count; tiles take equal width.",
		kit.NewGridWith(kit.GridOpts{Spacing: new(6), Columns: new(3)}, cells...),
	)

	left := kit.NewBoxWith(kit.StackOpts{Padding: 8}, kit.NewLabel("left · weight 1", kit.LabelOpts{}))
	mid := kit.NewBoxWith(kit.StackOpts{Padding: 8}, kit.NewLabel("middle · weight 2", kit.LabelOpts{}))
	right := kit.NewBoxWith(kit.StackOpts{Padding: 8}, kit.NewLabel("right · weight 3", kit.LabelOpts{}))
	left.SetWeight(1)
	mid.SetWeight(2)
	right.SetWeight(3)
	weights := section("Weights", "Weight shares the spare width in a row or height in a column.",
		kit.NewRowWith(kit.StackOpts{Spacing: new(6)}, left, mid, right),
	)

	splitLeft := kit.NewBoxWith(
		kit.StackOpts{Padding: 8},
		kit.NewLabel("left pane · 30%", kit.LabelOpts{Color: dim()}),
	)
	splitRight := kit.NewBoxWith(
		kit.StackOpts{Padding: 8},
		kit.NewLabel("right pane · 70%", kit.LabelOpts{Color: dim()}),
	)
	split := kit.NewSplitWith(splitLeft, splitRight, kit.SplitOpts{Factor: new(0.3), Spacing: new(0)})
	split.SetHeight(4)
	splitPanel := section("Split", "A factor of 0.3 gives the left pane 30% of the width.",
		split,
	)

	rows := kit.NewColumnWith(kit.StackOpts{Spacing: new(2)})
	for i := range 24 {
		rows.Add(kit.NewLabel(fmt.Sprintf("scroll row %02d · this viewport is 120 px tall", i+1),
			kit.LabelOpts{Color: dim()}))
	}
	scroll := kit.NewScrollView(rows, kit.ScrollOpts{Height: 120})
	scrollPanel := section("Scroll view", "A fixed viewport over taller content; wheel over it.",
		scroll,
	)

	tabsPanel := d.nestedTabs()

	open := panel.NewPanel(
		"Open panel",
		kit.NewLabel("This body can be folded from the header arrow.", kit.LabelOpts{Color: dim()}),
	)
	closed := panel.NewPanelWith("Collapsed panel", panel.PanelOpts{Collapsed: true},
		kit.NewLabel("You should not see this until you expand it.", kit.LabelOpts{}))
	pinned := panel.NewPanelWith("Pinned panel", panel.PanelOpts{Pinned: true},
		kit.NewLabel("Pinned panels stay visible in a sidebar.", kit.LabelOpts{Color: dim()}))
	panels := section("Panels", "Collapse, expand and pin; the state is on the node.",
		open, closed, pinned,
	)

	return page("Containers decide the geometry: grids, weights, splits, scroll viewports and panels.",
		grid, weights, splitPanel, scrollPanel, tabsPanel, panels)
}

func (d *demo) nestedTabs() kit.Widget {
	pageA := kit.NewColumn(kit.NewLabel("Geometry page", kit.LabelOpts{Bold: true}),
		controls.NewButton("A button in a nested tab", controls.ButtonOpts{Fixed: true}))
	pageB := kit.NewColumn(kit.NewLabel("Material page", kit.LabelOpts{Bold: true}),
		colorpicker.NewColorSwatch("Base color", kit.Color3(0.9, 0.4, 0.2), colorpicker.SwatchOpts{Fixed: true}))
	pageC := kit.NewColumn(kit.NewLabel("Physics page", kit.LabelOpts{Bold: true}),
		controls.NewCheckbox("Enabled", true, controls.CheckOpts{Fixed: true}))
	nested := panel.NewTabsWith([]panel.Tab{
		{Title: "Geometry", Page: pageA},
		{Title: "Material", Page: pageB},
		{Title: "Physics", Page: pageC},
	})
	nested.SetHeight(6)
	tabsPanel := section("Nested tabs", "Tabs work anywhere, including inside a page of the outer tabs.",
		nested,
	)

	return tabsPanel
}

func (d *demo) menusPage() kit.Widget {
	menusView := d.menuBar()

	popover := menus.NewPopoverButton("Settings", menus.PopoverOpts{Icon: "PREFERENCES"},
		controls.NewCheckbox("Wireframe", true, controls.CheckOpts{}),
		number.NewNumberSlider("Size", 0.5, number.NumberOpts{}),
		menus.NewDropdown("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", menus.DropdownOpts{}),
		kit.NewLabel("A popover body is a normal component tree.", kit.LabelOpts{Color: dim()}),
	)
	pop := section("Popovers", "The button opens a floating body; everything inside is a normal component.",
		row(popover, controls.NewButton("Another popover", controls.ButtonOpts{Flat: true, OnClick: func() {
			d.flash("popovers are owned by the context")
		}})),
	)

	pieItems := []menus.MenuItem{
		{Text: "Object", OnClick: func() { d.flash("pie → Object") }},
		{Text: "Edit", OnClick: func() { d.flash("pie → Edit") }},
		{Text: "Sculpt", OnClick: func() { d.flash("pie → Sculpt") }},
		{Text: "Vertex", OnClick: func() { d.flash("pie → Vertex") }},
		{Text: "Weight", OnClick: func() { d.flash("pie → Weight") }},
		{Text: "Texture", OnClick: func() { d.flash("pie → Texture") }},
	}
	pie := section("Pie menu", "A radial menu at a fixed point; click a slice to pick.",
		row(controls.NewButton("Open pie menu", controls.ButtonOpts{Icon: "MODE_EDIT", OnClick: func() {
			menus.PieMenuShow(d.app.Ctx, pieItems, "Mode", 700, 400)
			d.flash("pie menu opened")
		}})),
	)

	codeMenu := section("Menus from code", "MenuShow also works with no owner, at an explicit point.",
		row(controls.NewButton("Open at 760, 480", controls.ButtonOpts{OnClick: func() {
			menus.MenuShow(d.app.Ctx, nil, []menus.MenuItem{
				{Text: "Alpha", OnClick: func() { d.flash("code menu → Alpha") }},
				{Text: "Beta", Checked: new(true), OnClick: func() { d.flash("code menu → Beta") }},
				{Text: "Disabled", Disabled: true},
			}, menus.MenuOpts{Title: "From code", At: &[2]int{760, 480}})
			d.flash("code menu opened")
		}})),
	)

	context := d.contextMenu()

	return page(
		"Menus are ordinary context popups: pulldowns, pies and context menus.",
		menusView,
		pop,
		pie,
		codeMenu,
		context,
	)
}

func (d *demo) menuBar() kit.Widget {
	fileMenu := menus.NewMenuButton("File", []menus.MenuItem{
		{
			Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", Description: "New file",
			OnClick: func() { d.flash("menu → New") },
		},
		{
			Text: "Open…", Icon: "FILEBROWSER", Shortcut: "Ctrl O",
			OnClick: func() { d.flash("menu → Open") },
		},
		{
			Text: "Save", Icon: "FILE_TICK", Shortcut: "Ctrl S",
			OnClick: func() { d.flash("menu → Save") },
		},
		menus.MenuSeparator(),
		{Text: "Recent", Sub: []menus.MenuItem{
			{Text: "scene.blend", OnClick: func() { d.flash("menu → recent scene.blend") }},
			{Text: "other.blend", OnClick: func() { d.flash("menu → recent other.blend") }},
		}},
		menus.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() { d.flash("menu → Quit (demo only)") }},
	}, menus.MenuButtonOpts{})

	editMenu := menus.NewMenuButton("Edit", []menus.MenuItem{
		{Text: "Undo", Shortcut: "Ctrl Z", OnClick: func() { d.flash("menu → Undo") }},
		{Text: "Redo", Shortcut: "Ctrl Shift Z", OnClick: func() { d.flash("menu → Redo") }},
		menus.MenuSeparator(),
		{
			Text: "Wireframe", Icon: "MESH_DATA", Checked: new(true),
			OnClick: func() { d.flash("menu → Wireframe checked") },
		},
		{Text: "Locked", Disabled: true},
	}, menus.MenuButtonOpts{})

	bar := menus.NewMenuBar(menus.MenuBarOpts{Right: []kit.Widget{
		kit.NewLabel("right side of the bar", kit.LabelOpts{Fixed: true, Color: dim()}),
	}}, fileMenu, editMenu)
	menus := section(
		"Menu bar",
		"MenuBar pulls down File and Edit; items carry icons, shortcuts, checks and submenus.",
		bar,
	)

	return menus
}

func (d *demo) contextMenu() kit.Widget {
	ctxBox := kit.NewBoxWith(kit.StackOpts{Spacing: new(4), Padding: 10, Events: true},
		kit.NewLabel("Right-click me", kit.LabelOpts{Bold: true}),
		kit.NewLabel("A context menu from a raw press event.", kit.LabelOpts{Color: dim()}),
	)
	kit.On(ctxBox, kit.Handlers{Press: func(_ kit.Widget, mods, button, x, y int) {
		if button != 3 {
			return
		}
		at := &[2]int{ctxBox.X + x, ctxBox.Y + y}
		menus.MenuShow(d.app.Ctx, ctxBox, []menus.MenuItem{
			{Text: "Cut", Shortcut: "Ctrl X", OnClick: func() { d.flash("context → Cut") }},
			{Text: "Copy", Shortcut: "Ctrl C", OnClick: func() { d.flash("context → Copy") }},
			{Text: "Paste", Shortcut: "Ctrl V", OnClick: func() { d.flash("context → Paste") }},
		}, menus.MenuOpts{Title: "Context", At: at})
		d.flash("context menu at %d,%d", at[0], at[1])
	}})
	context := section("Context menus", "Right-click in the box; the popup is placed at the pointer.", ctxBox)

	return context
}

func (d *demo) screenPage() kit.Widget {
	screenView := d.splitScreen()

	tools := section("Area operations", "Areas split, dock and maximize from code; the layout text round-trips.",
		row(
			controls.NewButton("Split viewport", controls.ButtonOpts{OnClick: func() {
				if a := screen.AreaByEditor(screenView, "3D Viewport"); a != nil {
					screen.SplitArea(a, screen.AxisV, 0.5)
					d.flash("split the 3D viewport")
				}
			}}),
			controls.NewButton("Maximize", controls.ButtonOpts{OnClick: func() {
				if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
					screen.MaximizeArea(a)
					d.flash("maximized Properties")
				}
			}}),
			controls.NewButton("Restore", controls.ButtonOpts{Flat: true, OnClick: func() {
				if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
					screen.RestoreArea(a)
					d.flash("restored Properties")
				}
			}}),
			kit.NewLabel(
				fmt.Sprintf("layout: %s", screenView.Layout()),
				kit.LabelOpts{Color: dim()},
			),
		),
	)

	return page(
		"Blender's screenView/area subsystem: draggable splits, headers, a sidebar and named regions.",
		screenView,
		tools,
	)
}

func (d *demo) splitScreen() *screen.Screen {
	viewport := kit.NewColumnWith(kit.StackOpts{Spacing: new(6)},
		kit.NewLabel("3D viewport content", kit.LabelOpts{Bold: true}),
		kit.NewLabel("(custom area body)", kit.LabelOpts{Color: dim()}),
		meter.NewProgress(0.4, meter.ProgressOpts{Text: "a widget in an area"}),
	)
	sidebar := screen.NewSidebarWith([]kit.Widget{
		panel.NewPanelWith("Transform", panel.PanelOpts{Category: "Item"},
			number.NewVectorField("Location", []float64{0, 0, 0}, number.VectorOpts{Axes: "XYZ"}),
			number.NewVectorField("Rotation", []float64{0, 0, 0}, number.VectorOpts{Axes: "XYZ"}),
		),
		panel.NewPanelWith("Snap", panel.PanelOpts{Category: "Tool"},
			controls.NewCheckbox("Absolute Grid", false, controls.CheckOpts{}),
			number.NewNumberField("Increment", 1, number.NumberOpts{}),
		),
	})
	left := screen.NewAreaWith("3D Viewport", viewport, screen.AreaOpts{
		Header: []kit.Widget{
			kit.NewLabel("View", kit.LabelOpts{}),
			controls.NewButton(
				"Options",
				controls.ButtonOpts{Flat: true, OnClick: func() { d.flash("area header → Options") }},
			),
		},
	})
	right := screen.NewAreaWith("Properties", sidebar, screen.AreaOpts{
		Header: []kit.Widget{
			kit.NewLabel("Properties", kit.LabelOpts{}),
		},
	})
	screen := screen.NewScreenWith(screen.ScreenOpts{
		Axis:   screen.AxisV,
		Factor: 0.62,
		OnChange: func(layout string) {
			d.flash("screen layout → %s", layout)
		},
	}, left, right)
	screen.SetHeight(20)

	return screen
}
