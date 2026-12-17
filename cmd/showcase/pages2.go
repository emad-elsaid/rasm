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
	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/emad-elsaid/bui-go/ui"
	uieditors "github.com/emad-elsaid/bui-go/ui/editors"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
	uinodes "github.com/emad-elsaid/bui-go/ui/nodes"
	uipopover "github.com/emad-elsaid/bui-go/ui/popover"
	uiscreen "github.com/emad-elsaid/bui-go/ui/screen"
	uitemplates "github.com/emad-elsaid/bui-go/ui/templates"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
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
	progress := section(
		"Progress",
		"Value is clamped to 0..1; Text is optional. The last bar is a value tween from the motion engine.",
		uiwidgets.Progress(0.28, uiwidgets.ProgressOpts{Text: "28%"}),
		uiwidgets.Progress(0.62, uiwidgets.ProgressOpts{Text: "62%"}),
		uiwidgets.Progress(0.94, uiwidgets.ProgressOpts{Text: "94% · almost there"}),
		uiwidgets.Progress(0, uiwidgets.ProgressOpts{
			Opts: tweenValue(0, 1, map[string]any{
				"duration": 2.2, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
			Text: "ambient progress · yoyo",
		}),
	)

	meters := section("Meters", "Meter adds low/high/optimum thresholds, as HTML's meter element.",
		drow(
			uiwidgets.Label("low", uiwidgets.LabelOpts{Fixed: true, Color: dim()}),
			uiwidgets.Meter(0.22, uiwidgets.MeterOpts{Low: new(0.33), High: new(0.66), Optimum: new(1.0)}),
		),
		drow(
			uiwidgets.Label("high", uiwidgets.LabelOpts{Fixed: true, Color: dim()}),
			uiwidgets.Meter(0.88, uiwidgets.MeterOpts{Low: new(0.33), High: new(0.66), Optimum: new(0.0)}),
		),
	)

	vs := uiwidgets.Scrollbar(uiwidgets.ScrollbarOpts{First: 0.15, Last: 0.55, Fixed: true})
	hs := uiwidgets.Scrollbar(uiwidgets.ScrollbarOpts{Horizontal: true, First: 0.25, Last: 0.75})
	tall := uiwidgets.Separator(uiwidgets.SeparatorOpts{Factor: new(5.0), Fixed: true})
	bars := section("Scrollbars and separators", "The stand-alone Tk-style scrollbar reads First/Last fractions.",
		drow(uiwidgets.Label("vertical", uiwidgets.LabelOpts{Fixed: true, Color: dim()}), vs, tall),
		drow(uiwidgets.Label("horizontal", uiwidgets.LabelOpts{Fixed: true, Color: dim()}), hs),
		uiwidgets.Separator(uiwidgets.SeparatorOpts{Line: true}),
		uiwidgets.Label("a line separator above", uiwidgets.LabelOpts{Color: dim()}),
	)

	return page("Bars, gauges and the small feedback primitives.", progress, meters, bars)
}

func (d *demo) dataPage() *kit.Node {
	listPanel := d.listSection()

	treePanel := d.treeSection()

	grid := uiviews.GridView([]uiviews.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: new(ui.Color3(0.9, 0.2, 0.2))},
		{Label: "Green", Color: new(ui.Color3(0.2, 0.9, 0.3))},
		{Label: "Blue", Color: new(ui.Color3(0.2, 0.35, 0.95))},
		{Label: "Orange", Color: new(ui.Color3(0.95, 0.55, 0.1))},
		{Label: "Image", Icon: "IMAGE_DATA"},
	}, 0, uiviews.GridViewOpts{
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

	views := ui.GridWith(ui.GridOpts{
		Spacing: new(10),
		Columns: new(2),
	}, listPanel, treePanel, gridPanel, browserPanel)

	return page("Indexed views over your own slices and the file system.", views)
}

func (d *demo) listSection() *kit.Node {
	var list *kit.Node
	list = uiviews.ListView([]string{"Cube", "Camera", "Light", "Mesh", "Empty", "Armature"}, 0, uiviews.ListViewOpts{
		Rows:  6,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA", "ARMATURE_DATA"},
		OnChange: func(i int) {
			d.flash("list selected %d", i)
		},
		OnRename: func(i int, name string) {
			items := uiviews.ListViewItems(list)
			if i >= 0 && i < len(items) {
				items[i] = name
				uiviews.SetListViewItems(list, items)
			}
			d.flash("list renamed %d → %q", i, name)
		},
	})
	listPanel := section("List", "Wheel scrolls, arrows select, double-click or F2 renames.",
		list,
		row(
			uiwidgets.Button("Add", uiwidgets.ButtonOpts{OnClick: func() {
				items := append(uiviews.ListViewItems(list), fmt.Sprintf("Item %d", len(uiviews.ListViewItems(list))+1))
				uiviews.SetListViewItems(list, items)
				d.flash("list now has %d items", len(items))
			}}),
			uiwidgets.Button("Remove", uiwidgets.ButtonOpts{Flat: true, OnClick: func() {
				items := uiviews.ListViewItems(list)
				if len(items) > 1 {
					items = items[:len(items)-1]
					uiviews.SetListViewItems(list, items)
					d.flash("list now has %d items", len(items))
				}
			}}),
		),
	)

	return listPanel
}

func (d *demo) treeSection() *kit.Node {
	tree := uiviews.TreeView([]*uiviews.TreeItem{
		uiviews.NewTreeItem("Scene", uiviews.TreeItemOpts{Icon: "SCENE_DATA", Data: "scene"},
			uiviews.NewTreeItem("Cube", uiviews.TreeItemOpts{Icon: "MESH_CUBE"}),
			uiviews.NewTreeItem("Camera", uiviews.TreeItemOpts{Icon: "CAMERA_DATA"}),
			uiviews.NewTreeItem("Collection", uiviews.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
				uiviews.NewTreeItem("Light", uiviews.TreeItemOpts{Icon: "LIGHT"}),
			),
		),
	}, uiviews.TreeViewOpts{
		Rows:    6,
		Columns: []string{"hide", "render"},
		OnChange: func(it *uiviews.TreeItem) {
			d.flash("tree selected %q", it.Label())
		},
		OnToggle: func(it *uiviews.TreeItem, column string, value bool) {
			d.flash("tree %q %s=%v", it.Label(), column, value)
		},
	})
	treePanel := section("Tree", "The outliner: expand, select, rename and toggle columns.",
		tree,
	)

	return treePanel
}

func (d *demo) browserSection() *kit.Node {
	home, _ := os.UserHomeDir()
	browser := uiviews.FileBrowser(home, uiviews.FileBrowserOpts{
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
func (d *demo) editorsPage() *kit.Node {
	graph := d.nodeGraph()

	rampPanel, curvePanel := d.colorEditors()

	ball := uieditors.NormalBall("Normal", [3]float64{0.4, -0.6, 0.7}, uieditors.NormalBallOpts{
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
	hist := uieditors.Histogram(bins, uieditors.HistogramOpts{Height: new(4.0)})
	ballPanel := section("Normal ball", "Drag the sphere to aim a direction.", ball)
	histPanel := section("Histogram", "Display only; feed it normalized bins.", hist)

	templates := section("Templates", "IDSelector and PathField are composite property rows.",
		uitemplates.IDSelector([]string{"Cube", "Sphere", "Glass", "Metal"}, "Cube", uitemplates.IDSelectorOpts{
			Icon: "MESH_DATA",
			OnChange: func(name string) {
				d.flash("id selector → %q", name)
			},
			OnNew:    func(name string) { d.flash("id selector new → %q", name) },
			OnUnlink: func() { d.flash("id selector unlinked") },
		}),
		uitemplates.PathField("Path", "/tmp/scene.blend", uitemplates.PathFieldOpts{
			OnBrowse: func() string {
				d.flash("path field: host picker would open here")

				return ""
			},
			OnChange: func(p string) { d.flash("path → %s", p) },
		}),
	)

	grid := ui.GridWith(ui.GridOpts{Spacing: new(10), Columns: new(2)},
		rampPanel, curvePanel, ballPanel, histPanel)

	return page("Blender's data editors and composite templates, all interactive.", graph, grid, templates)
}

func (d *demo) nodeGraph() *kit.Node {
	in := 0.5
	value := uinodes.GraphNode("Value", uinodes.GraphNodeOpts{
		Outputs:  []uinodes.Socket{{Type: "float"}},
		Body:     uiwidgets.NumberField("", 0, uiwidgets.NumberOpts{Precision: new(3)}),
		Location: [2]float64{-260, 20},
		Kind:     "input",
	})
	mathNode := uinodes.GraphNode("Math", uinodes.GraphNodeOpts{
		Inputs: []uinodes.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-20, 10},
		Kind:     "converter",
		Body: ui.Column(
			uiwidgets.Dropdown("Mode", []string{"Add", "Multiply", "Subtract"}, "Add"),
			uiwidgets.Button("Evaluate", uiwidgets.ButtonOpts{OnClick: func() { d.flash("Evaluate clicked") }}),
		),
		OnChange: func(n *kit.Node, what string, v any) {
			d.flash("node %q %s → %v", n.Label, what, v)
		},
	})
	out := uinodes.GraphNode("Output", uinodes.GraphNodeOpts{
		Inputs:   []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{240, 20},
		Kind:     "output",
	})
	editor := uinodes.NodeEditor([]*kit.Node{value, mathNode, out}, uinodes.NodeEditorOpts{
		Height: new(9.0),
		Links: []uinodes.NodeLink{
			{From: value, Out: 0, To: mathNode, In: 0},
			{From: mathNode, Out: 0, To: out, In: 0},
		},
		OnLinks: func(links []uinodes.NodeLink) {
			d.flash("node editor now has %d links", len(links))
		},
	})
	graph := section("Node editor", "Pan, zoom, drag nodes and sockets; controls live in the node body.",
		editor,
	)

	return graph
}

func (d *demo) colorEditors() (*kit.Node, *kit.Node) {
	ramp := uieditors.ColorRamp([]uieditors.ColorStop{
		{Pos: 0, Color: ui.Color3(0.05, 0.05, 0.12)},
		{Pos: 0.45, Color: ui.Color3(0.1, 0.5, 0.95)},
		{Pos: 0.75, Color: ui.Color3(0.95, 0.4, 0.2)},
		{Pos: 1, Color: ui.Color3(1, 0.95, 0.6)},
	}, uieditors.ColorRampOpts{
		Interpolation: "Ease",
		OnChange: func(stops []uieditors.ColorStop) {
			d.flash("ramp → %d stops", len(stops))
		},
	})
	curve := uieditors.CurveMapping([]uieditors.CurvePoint{
		{X: 0, Y: 0}, {X: 0.25, Y: 0.1}, {X: 0.5, Y: 0.55}, {X: 0.75, Y: 0.9}, {X: 1, Y: 1},
	}, uieditors.CurveMappingOpts{
		Channels: []string{"C", "R", "G", "B"},
		Height:   new(4.0),
		OnChange: func(channel string, points []uieditors.CurvePoint) {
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

func (d *demo) motionPage() *kit.Node {
	easePanel := easingBars()

	colors := make([]*kit.Node, 0, 4)

	pairs := [][2]string{
		{"#ff5a5f", "#2ec4b6"},
		{"#ff9f1c", "#5f0f40"},
		{"#3a86ff", "#ff006e"},
		{"#8338ec", "#fb5607"},
	}
	for i, p := range pairs {
		colors = append(colors, uiwidgets.ColorSwatch("", ui.Color3(0.2, 0.2, 0.2), uiwidgets.SwatchOpts{
			Opts: tweenColor(p[0], p[1], map[string]any{
				"duration": 1.2 + float64(i)*0.25, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
		}))
	}
	colorPanel := section("Animated color", "Animating the color property repaints the swatch each tick.",
		drow(colors...),
	)

	wave := make([]*kit.Node, 0, 12)
	for i := range 12 {
		wave = append(wave, uiwidgets.ColorSwatch("", ui.Color3(0.2, 0.2, 0.25), uiwidgets.SwatchOpts{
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

func easingBars() *kit.Node {
	eases := []string{"linear", "easeIn", "easeOut", "easeInOut", "backOut", "elasticOut"}

	bars := make([]*kit.Node, 0, len(eases))
	for _, name := range eases {
		bars = append(bars, ui.ColumnWith(ui.StackOpts{Spacing: new(4)},
			uiwidgets.Label(name, uiwidgets.LabelOpts{Fixed: true, Color: dim()}),
			uiwidgets.Progress(0, uiwidgets.ProgressOpts{
				Opts: tweenValue(0, 1, map[string]any{
					"duration": 1.8, "repeat": -1, "yoyo": true, "ease": name,
				}),
			}),
		))
	}
	easePanel := section("Easing", "The same 0→1 tween, one ease per bar. Each loops forever and reverses.",
		ui.GridWith(ui.GridOpts{Spacing: new(8), Columns: new(2)}, bars...),
	)

	return easePanel
}

func (d *demo) motionControls() *kit.Node {
	pulse := uiwidgets.Progress(0, uiwidgets.ProgressOpts{Text: "press replay"})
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
			Prop: anim.Prop("factor"), N: 1, NKeys: 2, Values: []float32{0, 1},
		}}, &vars).Release()
	}
	controls := section("Play it yourself", "These buttons start a one-shot tween on the bar above.",
		row(
			uiwidgets.Button("Replay", uiwidgets.ButtonOpts{Icon: "PLAY", OnClick: func() {
				replay("easeOut", false)
				d.flash("one-shot tween · easeOut")
			}}),
			uiwidgets.Button("Spring", uiwidgets.ButtonOpts{OnClick: func() {
				replay("easeOut", true)
				d.flash("one-shot spring")
			}}),
			uiwidgets.Button("Fast", uiwidgets.ButtonOpts{Flat: true, OnClick: func() {
				replay("linear", false)
				d.flash("one-shot linear")
			}}),
		),
		pulse,
		uiwidgets.EnumRow("Time scale", []string{"0.5×", "1×", "2×"}, "1×", uiwidgets.EnumOpts{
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

func (d *demo) layoutPage() *kit.Node {
	cells := make([]*kit.Node, 0, 6)
	for i := range 6 {
		cells = append(cells, ui.BoxWith(ui.StackOpts{Padding: 8},
			uiwidgets.Label(fmt.Sprintf("cell %d", i+1), uiwidgets.LabelOpts{Color: dim()})))
	}
	grid := section("Grid", "Columns fixes the count; tiles take equal width.",
		ui.GridWith(ui.GridOpts{Spacing: new(6), Columns: new(3)}, cells...),
	)

	left := ui.BoxWith(ui.StackOpts{Padding: 8}, uiwidgets.Label("left · weight 1", uiwidgets.LabelOpts{}))
	mid := ui.BoxWith(ui.StackOpts{Padding: 8}, uiwidgets.Label("middle · weight 2", uiwidgets.LabelOpts{}))
	right := ui.BoxWith(ui.StackOpts{Padding: 8}, uiwidgets.Label("right · weight 3", uiwidgets.LabelOpts{}))
	left.SetWeight(1)
	mid.SetWeight(2)
	right.SetWeight(3)
	weights := section("Weights", "Weight shares the spare width in a row or height in a column.",
		ui.RowWith(ui.StackOpts{Spacing: new(6)}, left, mid, right),
	)

	splitLeft := ui.BoxWith(
		ui.StackOpts{Padding: 8},
		uiwidgets.Label("left pane · 30%", uiwidgets.LabelOpts{Color: dim()}),
	)
	splitRight := ui.BoxWith(
		ui.StackOpts{Padding: 8},
		uiwidgets.Label("right pane · 70%", uiwidgets.LabelOpts{Color: dim()}),
	)
	split := ui.Split(splitLeft, splitRight, ui.SplitOpts{Factor: new(0.3), Spacing: new(0)})
	split.SetHeight(4)
	splitPanel := section("Split", "A factor of 0.3 gives the left pane 30% of the width.",
		split,
	)

	rows := ui.ColumnWith(ui.StackOpts{Spacing: new(2)})
	for i := range 24 {
		rows.Add(uiwidgets.Label(fmt.Sprintf("scroll row %02d · this viewport is 120 px tall", i+1),
			uiwidgets.LabelOpts{Color: dim()}))
	}
	scroll := ui.ScrollView(rows, ui.ScrollOpts{Height: 120})
	scrollPanel := section("Scroll view", "A fixed viewport over taller content; wheel over it.",
		scroll,
	)

	tabsPanel := d.nestedTabs()

	open := ui.Panel(
		"Open panel",
		uiwidgets.Label("This body can be folded from the header arrow.", uiwidgets.LabelOpts{Color: dim()}),
	)
	closed := ui.PanelWith("Collapsed panel", ui.PanelOpts{Collapsed: true},
		uiwidgets.Label("You should not see this until you expand it.", uiwidgets.LabelOpts{}))
	pinned := ui.PanelWith("Pinned panel", ui.PanelOpts{Pinned: true},
		uiwidgets.Label("Pinned panels stay visible in a sidebar.", uiwidgets.LabelOpts{Color: dim()}))
	panels := section("Panels", "Collapse, expand and pin; the state is on the node.",
		open, closed, pinned,
	)

	return page("Containers decide the geometry: grids, weights, splits, scroll viewports and panels.",
		grid, weights, splitPanel, scrollPanel, tabsPanel, panels)
}

func (d *demo) nestedTabs() *kit.Node {
	pageA := ui.Column(uiwidgets.Label("Geometry page", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Button("A button in a nested tab", uiwidgets.ButtonOpts{Fixed: true}))
	pageB := ui.Column(uiwidgets.Label("Material page", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.ColorSwatch("Base color", ui.Color3(0.9, 0.4, 0.2), uiwidgets.SwatchOpts{Fixed: true}))
	pageC := ui.Column(uiwidgets.Label("Physics page", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Checkbox("Enabled", true, uiwidgets.CheckOpts{Fixed: true}))
	nested := ui.Tabs([]ui.Tab{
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

func (d *demo) menusPage() *kit.Node {
	menus := d.menuBar()

	popover := uipopover.Popover("Settings", uipopover.PopoverOpts{Icon: "PREFERENCES"},
		uiwidgets.Checkbox("Wireframe", true, uiwidgets.CheckOpts{}),
		uiwidgets.NumberSlider("Size", 0.5, uiwidgets.NumberOpts{}),
		uiwidgets.Dropdown("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", uiwidgets.DropdownOpts{}),
		uiwidgets.Label("A popover body is a normal component tree.", uiwidgets.LabelOpts{Color: dim()}),
	)
	pop := section("Popovers", "The button opens a floating body; everything inside is a normal component.",
		row(popover, uiwidgets.Button("Another popover", uiwidgets.ButtonOpts{Flat: true, OnClick: func() {
			d.flash("popovers are owned by the context")
		}})),
	)

	pieItems := []uimenus.MenuItem{
		{Text: "Object", OnClick: func() { d.flash("pie → Object") }},
		{Text: "Edit", OnClick: func() { d.flash("pie → Edit") }},
		{Text: "Sculpt", OnClick: func() { d.flash("pie → Sculpt") }},
		{Text: "Vertex", OnClick: func() { d.flash("pie → Vertex") }},
		{Text: "Weight", OnClick: func() { d.flash("pie → Weight") }},
		{Text: "Texture", OnClick: func() { d.flash("pie → Texture") }},
	}
	pie := section("Pie menu", "A radial menu at a fixed point; click a slice to pick.",
		row(uiwidgets.Button("Open pie menu", uiwidgets.ButtonOpts{Icon: "MODE_EDIT", OnClick: func() {
			uimenus.PieMenuShow(d.app.Ctx, pieItems, "Mode", 700, 400)
			d.flash("pie menu opened")
		}})),
	)

	codeMenu := section("Menus from code", "MenuShow also works with no owner, at an explicit point.",
		row(uiwidgets.Button("Open at 760, 480", uiwidgets.ButtonOpts{OnClick: func() {
			uimenus.MenuShow(d.app.Ctx, nil, []uimenus.MenuItem{
				{Text: "Alpha", OnClick: func() { d.flash("code menu → Alpha") }},
				{Text: "Beta", Checked: new(true), OnClick: func() { d.flash("code menu → Beta") }},
				{Text: "Disabled", Disabled: true},
			}, uimenus.MenuOpts{Title: "From code", At: &[2]int{760, 480}})
			d.flash("code menu opened")
		}})),
	)

	context := d.contextMenu()

	return page(
		"Menus are ordinary context popups: pulldowns, pies and context menus.",
		menus,
		pop,
		pie,
		codeMenu,
		context,
	)
}

func (d *demo) menuBar() *kit.Node {
	fileMenu := uimenus.MenuButton("File", []uimenus.MenuItem{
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
		uimenus.MenuSeparator(),
		{Text: "Recent", Sub: []uimenus.MenuItem{
			{Text: "scene.blend", OnClick: func() { d.flash("menu → recent scene.blend") }},
			{Text: "other.blend", OnClick: func() { d.flash("menu → recent other.blend") }},
		}},
		uimenus.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() { d.flash("menu → Quit (demo only)") }},
	}, uimenus.MenuButtonOpts{})

	editMenu := uimenus.MenuButton("Edit", []uimenus.MenuItem{
		{Text: "Undo", Shortcut: "Ctrl Z", OnClick: func() { d.flash("menu → Undo") }},
		{Text: "Redo", Shortcut: "Ctrl Shift Z", OnClick: func() { d.flash("menu → Redo") }},
		uimenus.MenuSeparator(),
		{
			Text: "Wireframe", Icon: "MESH_DATA", Checked: new(true),
			OnClick: func() { d.flash("menu → Wireframe checked") },
		},
		{Text: "Locked", Disabled: true},
	}, uimenus.MenuButtonOpts{})

	bar := uimenus.MenuBar(uimenus.MenuBarOpts{Right: []*kit.Node{
		uiwidgets.Label("right side of the bar", uiwidgets.LabelOpts{Fixed: true, Color: dim()}),
	}}, fileMenu, editMenu)
	menus := section(
		"Menu bar",
		"MenuBar pulls down File and Edit; items carry icons, shortcuts, checks and submenus.",
		bar,
	)

	return menus
}

func (d *demo) contextMenu() *kit.Node {
	ctxBox := ui.BoxWith(ui.StackOpts{Spacing: new(4), Padding: 10, Events: true},
		uiwidgets.Label("Right-click me", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("A context menu from a raw press event.", uiwidgets.LabelOpts{Color: dim()}),
	)
	ui.On(ctxBox, ui.Handlers{Press: func(n *kit.Node, mods, button, x, y int) {
		if button != 3 {
			return
		}
		at := &[2]int{n.X + x, n.Y + y}
		uimenus.MenuShow(d.app.Ctx, n, []uimenus.MenuItem{
			{Text: "Cut", Shortcut: "Ctrl X", OnClick: func() { d.flash("context → Cut") }},
			{Text: "Copy", Shortcut: "Ctrl C", OnClick: func() { d.flash("context → Copy") }},
			{Text: "Paste", Shortcut: "Ctrl V", OnClick: func() { d.flash("context → Paste") }},
		}, uimenus.MenuOpts{Title: "Context", At: at})
		d.flash("context menu at %d,%d", at[0], at[1])
	}})
	context := section("Context menus", "Right-click in the box; the popup is placed at the pointer.", ctxBox)

	return context
}

func (d *demo) screenPage() *kit.Node {
	screen := d.splitScreen()

	tools := section("Area operations", "Areas split, dock and maximize from code; the layout text round-trips.",
		row(
			uiwidgets.Button("Split viewport", uiwidgets.ButtonOpts{OnClick: func() {
				if a := uiscreen.AreaByEditor(screen, "3D Viewport"); a != nil {
					uiscreen.SplitArea(a, uiscreen.AxisV, 0.5)
					d.flash("split the 3D viewport")
				}
			}}),
			uiwidgets.Button("Maximize", uiwidgets.ButtonOpts{OnClick: func() {
				if a := uiscreen.AreaByEditor(screen, "Properties"); a != nil {
					uiscreen.MaximizeArea(a)
					d.flash("maximized Properties")
				}
			}}),
			uiwidgets.Button("Restore", uiwidgets.ButtonOpts{Flat: true, OnClick: func() {
				if a := uiscreen.AreaByEditor(screen, "Properties"); a != nil {
					uiscreen.RestoreArea(a)
					d.flash("restored Properties")
				}
			}}),
			uiwidgets.Label(
				fmt.Sprintf("layout: %s", uiscreen.ScreenLayout(screen)),
				uiwidgets.LabelOpts{Color: dim()},
			),
		),
	)

	return page(
		"Blender's screen/area subsystem: draggable splits, headers, a sidebar and named regions.",
		screen,
		tools,
	)
}

func (d *demo) splitScreen() *kit.Node {
	viewport := ui.ColumnWith(ui.StackOpts{Spacing: new(6)},
		uiwidgets.Label("3D viewport content", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("(custom area body)", uiwidgets.LabelOpts{Color: dim()}),
		uiwidgets.Progress(0.4, uiwidgets.ProgressOpts{Text: "a widget in an area"}),
	)
	sidebar := ui.Sidebar([]*kit.Node{
		ui.PanelWith("Transform", ui.PanelOpts{Category: "Item"},
			uiwidgets.VectorField("Location", []float64{0, 0, 0}, uiwidgets.VectorOpts{Axes: "XYZ"}),
			uiwidgets.VectorField("Rotation", []float64{0, 0, 0}, uiwidgets.VectorOpts{Axes: "XYZ"}),
		),
		ui.PanelWith("Snap", ui.PanelOpts{Category: "Tool"},
			uiwidgets.Checkbox("Absolute Grid", false, uiwidgets.CheckOpts{}),
			uiwidgets.NumberField("Increment", 1, uiwidgets.NumberOpts{}),
		),
	})
	left := uiscreen.Area("3D Viewport", viewport, uiscreen.AreaOpts{
		Header: []*kit.Node{
			uiwidgets.Label("View", uiwidgets.LabelOpts{}),
			uiwidgets.Button(
				"Options",
				uiwidgets.ButtonOpts{Flat: true, OnClick: func() { d.flash("area header → Options") }},
			),
		},
	})
	right := uiscreen.Area("Properties", sidebar, uiscreen.AreaOpts{
		Header: []*kit.Node{
			uiwidgets.Label("Properties", uiwidgets.LabelOpts{}),
		},
	})
	screen := uiscreen.Screen(uiscreen.ScreenOpts{
		Axis:   uiscreen.AxisV,
		Factor: 0.62,
		OnChange: func(layout string) {
			d.flash("screen layout → %s", layout)
		},
	}, left, right)
	screen.SetHeight(20)

	return screen
}
