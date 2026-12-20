// More showcase pages: feedback, data views, editors, motion, layout,
// menus and screens.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"math"
	"os"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	buttonw "github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorramp"
	columnw "github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/curvemapping"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	gridw "github.com/emad-elsaid/bui-go/kit/widgets/grid"
	"github.com/emad-elsaid/bui-go/kit/widgets/gridview"
	"github.com/emad-elsaid/bui-go/kit/widgets/histogram"
	"github.com/emad-elsaid/bui-go/kit/widgets/idselector"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	listw "github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubar"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeeditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/normal"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/pathfield"
	"github.com/emad-elsaid/bui-go/kit/widgets/pie"
	popoverw "github.com/emad-elsaid/bui-go/kit/widgets/popover"
	progressw "github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	scrollw "github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/scrollbar"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	sidebarw "github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	splitw "github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	treew "github.com/emad-elsaid/bui-go/kit/widgets/tree"
	"github.com/emad-elsaid/bui-go/kit/widgets/vectorfield"
)

func tweenValue(from, to float64, transition map[string]any) kit.Opt {
	return kit.Opt{
		Initial:    map[int]any{kit.PropFactor: from},
		Animate:    map[int]any{kit.PropFactor: to},
		Transition: transition,
	}
}

func tweenColor(from, to string, transition map[string]any) kit.Opt {
	return kit.Opt{
		Initial:    map[int]any{anim.PropColor: from},
		Animate:    map[int]any{anim.PropColor: to},
		Transition: transition,
	}
}

func (d *demo) feedbackPage() kit.Widget {
	progress := section(
		"Progress",
		"Value is clamped to 0..1; Text is optional. The last bar is a value tween from the motion engine.",
		progressw.New(0.28, progressw.Opt{Text: "28%"}),
		progressw.New(0.62, progressw.Opt{Text: "62%"}),
		progressw.New(0.94, progressw.Opt{Text: "94% · almost there"}),
		progressw.New(0, progressw.Opt{
			Opt: tweenValue(0, 1, map[string]any{
				"duration": 2200 * time.Millisecond, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
			Text: "ambient progress · yoyo",
		}),
	)

	meters := section("Meters", "Meter adds low/high/optimum thresholds, as HTML's meter element.",
		drow(
			label.New("low", label.Opt{Fixed: true, Muted: true}),
			meter.New(0.22, meter.Opt{Low: new(0.33), High: new(0.66), Optimum: new(1.0)}),
		),
		drow(
			label.New("high", label.Opt{Fixed: true, Muted: true}),
			meter.New(0.88, meter.Opt{Low: new(0.33), High: new(0.66), Optimum: new(0.0)}),
		),
	)

	vs := scrollbar.New(scrollbar.Opt{First: 0.15, Last: 0.55, Fixed: true})
	hs := scrollbar.New(scrollbar.Opt{Horizontal: true, First: 0.25, Last: 0.75})
	tall := separator.New(separator.Opt{Factor: new(5.0), Fixed: true})
	bars := section("Scrollbars and separators", "The stand-alone Tk-style scrollbar reads First/Last fractions.",
		drow(label.New("vertical", label.Opt{Fixed: true, Muted: true}), vs, tall),
		drow(label.New("horizontal", label.Opt{Fixed: true, Muted: true}), hs),
		separator.New(separator.Opt{Line: true}),
		label.New("a line separator above", label.Opt{Muted: true}),
	)

	return page("Bars, gauges and the small feedback primitives.", progress, meters, bars)
}

func (d *demo) dataPage() kit.Widget {
	listPanel := d.listSection()

	treePanel := d.treeSection()

	grid := gridview.New([]gridview.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: new(kit.Color3(0.9, 0.2, 0.2))},
		{Label: "Green", Color: new(kit.Color3(0.2, 0.9, 0.3))},
		{Label: "Blue", Color: new(kit.Color3(0.2, 0.35, 0.95))},
		{Label: "Orange", Color: new(kit.Color3(0.95, 0.55, 0.1))},
		{Label: "Image", Icon: "IMAGE_DATA"},
	}, 0, gridview.Opt{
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

	views := gridw.New(gridw.Opt{
		Spacing: new(10),
		Columns: new(2),
	}, listPanel, treePanel, gridPanel, browserPanel)

	return page("Indexed views over your own slices and the file system.", views)
}

func (d *demo) listSection() kit.Widget {
	var list *listw.List
	list = listw.New([]string{"Cube", "Camera", "Light", "Mesh", "Empty", "Armature"}, 0, listw.Opt{
		Rows:  6,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA", "ARMATURE_DATA"},
		OnChange: func(i int) {
			d.flash("list selected %d", i)
		},
		OnRename: func(i int, name string) {
			items := listw.ListViewItems(list)
			if i >= 0 && i < len(items) {
				items[i] = name
				listw.SetListViewItems(list, items)
			}
			d.flash("list renamed %d → %q", i, name)
		},
	})
	listPanel := section("List", "Wheel scrolls, arrows select, double-click or F2 renames.",
		list,
		fixedRow(
			buttonw.New("Add", buttonw.Opt{OnClick: func() {
				items := append(listw.ListViewItems(list), fmt.Sprintf("Item %d", len(listw.ListViewItems(list))+1))
				listw.SetListViewItems(list, items)
				d.flash("list now has %d items", len(items))
			}}),
			buttonw.New("Remove", buttonw.Opt{Flat: true, OnClick: func() {
				items := listw.ListViewItems(list)
				if len(items) > 1 {
					items = items[:len(items)-1]
					listw.SetListViewItems(list, items)
					d.flash("list now has %d items", len(items))
				}
			}}),
		),
	)

	return listPanel
}

func (d *demo) treeSection() kit.Widget {
	tree := treew.New([]*treew.TreeItem{
		treew.Item("Scene", treew.TreeItemOpts{Icon: "SCENE_DATA", Data: "scene"},
			treew.Item("Cube", treew.TreeItemOpts{Icon: "MESH_CUBE"}),
			treew.Item("Camera", treew.TreeItemOpts{Icon: "CAMERA_DATA"}),
			treew.Item("Collection", treew.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
				treew.Item("Light", treew.TreeItemOpts{Icon: "LIGHT"}),
			),
		),
	}, treew.Opt{
		Rows:    6,
		Columns: []string{"hide", "render"},
		OnChange: func(it *treew.TreeItem) {
			d.flash("tree selected %q", it.Label())
		},
		OnToggle: func(it *treew.TreeItem, column string, value bool) {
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
	browser := filebrowser.New(home, filebrowser.Opt{
		Mode:    filebrowser.FBModeOpen,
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

	ball := normal.New("Normal", [3]float64{0.4, -0.6, 0.7}, normal.Opt{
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
	hist := histogram.New(bins, histogram.Opt{Height: new(4.0)})
	ballPanel := section("Normal ball", "Drag the sphere to aim a direction.", ball)
	histPanel := section("Histogram", "Display only; feed it normalized bins.", hist)

	templates := section("Templates", "IDSelector and PathField are composite property rows.",
		idselector.New([]string{"Cube", "Sphere", "Glass", "Metal"}, "Cube", idselector.Opt{
			Icon: "MESH_DATA",
			OnChange: func(name string) {
				d.flash("id selector → %q", name)
			},
			OnNew:    func(name string) { d.flash("id selector new → %q", name) },
			OnUnlink: func() { d.flash("id selector unlinked") },
		}),
		pathfield.New("Path", "/tmp/scene.blend", pathfield.Opt{
			OnBrowse: func() string {
				d.flash("path field: host picker would open here")

				return ""
			},
			OnChange: func(p string) { d.flash("path → %s", p) },
		}),
	)

	grid := gridw.New(gridw.Opt{Spacing: new(10), Columns: new(2)},
		rampPanel, curvePanel, ballPanel, histPanel)

	return page("Blender's data editors and composite templates, all interactive.", graph, grid, templates)
}

func (d *demo) nodeGraph() kit.Widget {
	tools := graphnode.New("Inspector", graphnode.Opt{
		Location: [2]float64{-460, 20},
		Body:     d.inspectorButton("Open inspector"),
	})
	in := 0.5
	value := graphnode.New("Value", graphnode.Opt{
		Outputs:  []nodeeditor.Socket{{Type: "float"}},
		Body:     number.New("", 0, number.Opt{Precision: new(3)}),
		Location: [2]float64{-260, 20},
		Kind:     "input",
	})
	mathNode := graphnode.New("Math", graphnode.Opt{
		Inputs: []nodeeditor.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-20, 10},
		Kind:     "converter",
		Body: columnw.New(
			columnw.Opt{}, dropdown.New("Mode", []string{"Add", "Multiply", "Subtract"}, "Add", dropdown.Opt{}),
			buttonw.New("Evaluate", buttonw.Opt{OnClick: func() { d.flash("Evaluate clicked") }}),
		),
		OnChange: func(n *graphnode.GraphNode, what string, v any) {
			d.flash("node %q %s → %v", n.Label, what, v)
		},
	})
	out := graphnode.New("Output", graphnode.Opt{
		Inputs:   []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{240, 20},
		Kind:     "output",
	})
	editor := nodeeditor.New(nodeeditor.Opt{
		Height: new(9.0),
		Links: []nodeeditor.NodeLink{
			{From: value, Out: 0, To: mathNode, In: 0},
			{From: mathNode, Out: 0, To: out, In: 0},
		},
		OnLinks: func(links []nodeeditor.NodeLink) {
			d.flash("node editor now has %d links", len(links))
		},
	}, tools, value, mathNode, out)
	graph := section("Node editor", "Pan, zoom, drag nodes and sockets; controls live in the node body.",
		editor,
	)

	return graph
}

func (d *demo) colorEditors() (kit.Widget, kit.Widget) {
	ramp := colorramp.New([]colorramp.ColorStop{
		{Pos: 0, Color: kit.Color3(0.05, 0.05, 0.12)},
		{Pos: 0.45, Color: kit.Color3(0.1, 0.5, 0.95)},
		{Pos: 0.75, Color: kit.Color3(0.95, 0.4, 0.2)},
		{Pos: 1, Color: kit.Color3(1, 0.95, 0.6)},
	}, colorramp.Opt{
		Interpolation: "Ease",
		OnChange: func(stops []colorramp.ColorStop) {
			d.flash("ramp → %d stops", len(stops))
		},
	})
	curve := curvemapping.New([]curvemapping.CurvePoint{
		{X: 0, Y: 0}, {X: 0.25, Y: 0.1}, {X: 0.5, Y: 0.55}, {X: 0.75, Y: 0.9}, {X: 1, Y: 1},
	}, curvemapping.Opt{
		Channels: []string{"C", "R", "G", "B"},
		Height:   new(4.0),
		OnChange: func(channel string, points []curvemapping.CurvePoint) {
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
		colors = append(colors, swatch.New("", kit.Color3(0.2, 0.2, 0.2), swatch.Opt{
			Opt: tweenColor(p[0], p[1], map[string]any{
				"duration": time.Duration(1200+250*i) * time.Millisecond,
				"repeat":   -1,
				"yoyo":     true,
				"ease":     "easeInOut",
			}),
		}))
	}
	colorPanel := section("Animated color", "Animating the color property repaints the swatch each tick.",
		drow(colors...),
	)

	wave := make([]kit.Widget, 0, 12)
	for i := range 12 {
		wave = append(wave, swatch.New("", kit.Color3(0.2, 0.2, 0.25), swatch.Opt{
			Opt: tweenColor("#313244", "#f5c2e7", map[string]any{
				"duration": 600 * time.Millisecond,
				"repeat":   -1,
				"yoyo":     true,
				"delay":    time.Duration(i) * 70 * time.Millisecond,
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
		bars = append(bars, columnw.New(columnw.Opt{Spacing: new(4)},
			label.New(name, label.Opt{Fixed: true, Muted: true}),
			progressw.New(0, progressw.Opt{
				Opt: tweenValue(0, 1, map[string]any{
					"duration": 1800 * time.Millisecond, "repeat": -1, "yoyo": true, "ease": name,
				}),
			}),
		))
	}
	easePanel := section("Easing", "The same 0→1 tween, one ease per bar. Each loops forever and reverses.",
		gridw.New(gridw.Opt{Spacing: new(8), Columns: new(2)}, bars...),
	)

	return easePanel
}

func (d *demo) motionControls() kit.Widget {
	pulse := progressw.New(0, progressw.Opt{Text: "press replay"})
	replay := func(ease string, spring bool) {
		vars := anim.DefaultMotionVars()
		vars.Duration = 900 * time.Millisecond
		vars.Ease, _ = anim.ParseEase(ease)
		if spring {
			vars.Kind = anim.MotionSpringKind
			vars.Spring = anim.DefaultSpring()
			vars.Duration = 800 * time.Millisecond
		}
		anim.Tween(pulse, []anim.Track{{
			Prop: kit.PropFactor, N: 1, NKeys: 2, Values: []float32{0, 1},
		}}, &vars).Release()
	}
	controls := section("Play it yourself", "These buttons start a one-shot tween on the bar above.",
		fixedRow(
			buttonw.New("Replay", buttonw.Opt{Icon: "PLAY", OnClick: func() {
				replay("easeOut", false)
				d.flash("one-shot tween · easeOut")
			}}),
			buttonw.New("Spring", buttonw.Opt{OnClick: func() {
				replay("easeOut", true)
				d.flash("one-shot spring")
			}}),
			buttonw.New("Fast", buttonw.Opt{Flat: true, OnClick: func() {
				replay("linear", false)
				d.flash("one-shot linear")
			}}),
		),
		pulse,
		enum.New("Time scale", []string{"0.5×", "1×", "2×"}, "1×", enum.Opt{
			Fixed: true,
			OnChange: func(v string) {
				scale := 1.0

				switch v {
				case "0.5×":
					scale = 0.5
				case "2×":
					scale = 2
				}
				pulse.AnimationPlayer().SetTimeScale(scale)
				d.flash("animation time scale → %s", v)
			},
		}),
	)

	return controls
}

func (d *demo) layoutPage() kit.Widget {
	cells := make([]kit.Widget, 0, 6)
	for i := range 6 {
		cells = append(cells, box.New(box.Opt{Padding: 8},
			label.New(fmt.Sprintf("cell %d", i+1), label.Opt{Muted: true})))
	}
	grid := section("Grid", "Columns fixes the count; tiles take equal width.",
		gridw.New(gridw.Opt{Spacing: new(6), Columns: new(3)}, cells...),
	)

	left := box.New(box.Opt{Padding: 8}, label.New("left · weight 1", label.Opt{}))
	mid := box.New(box.Opt{Padding: 8}, label.New("middle · weight 2", label.Opt{}))
	right := box.New(box.Opt{Padding: 8}, label.New("right · weight 3", label.Opt{}))
	left.SetWeight(1)
	mid.SetWeight(2)
	right.SetWeight(3)
	weights := section("Weights", "Weight shares the spare width in a row or height in a column.",
		row.New(row.Opt{Spacing: new(6)}, left, mid, right),
	)

	splitLeft := box.New(
		box.Opt{Padding: 8},
		label.New("left pane · 30%", label.Opt{Muted: true}),
	)
	splitRight := box.New(
		box.Opt{Padding: 8},
		label.New("right pane · 70%", label.Opt{Muted: true}),
	)
	split := splitw.New(splitLeft, splitRight, splitw.Opt{Factor: new(0.3), Spacing: new(0)})
	split.SetHeight(4)
	splitPanel := section("Split", "A factor of 0.3 gives the left pane 30% of the width.",
		split,
	)

	rows := columnw.New(columnw.Opt{Spacing: new(2)})
	for i := range 24 {
		rows.Add(label.New(fmt.Sprintf("scroll row %02d · this viewport is 120 px tall", i+1),
			label.Opt{Muted: true}))
	}
	scroll := scrollw.New(rows, scrollw.Opt{Height: 120})
	scrollPanel := section("Scroll view", "A fixed viewport over taller content; wheel over it.",
		scroll,
	)

	tabsPanel := d.nestedTabs()

	open := panel.New(
		"Open panel",
		panel.Opt{}, label.New("This body can be folded from the header arrow.", label.Opt{Muted: true}),
	)
	closed := panel.New("Collapsed panel", panel.Opt{Collapsed: true},
		label.New("You should not see this until you expand it.", label.Opt{}))
	pinned := panel.New("Pinned panel", panel.Opt{Pinned: true},
		label.New("Pinned panels stay visible in a sidebar.", label.Opt{Muted: true}))
	panels := section("Panels", "Collapse, expand and pin; the state is on the node.",
		open, closed, pinned,
	)

	return page("Containers decide the geometry: grids, weights, splits, scroll viewports and panels.",
		grid, weights, splitPanel, scrollPanel, tabsPanel, panels)
}

func (d *demo) nestedTabs() kit.Widget {
	pageA := columnw.New(columnw.Opt{}, label.New("Geometry page", label.Opt{Bold: true}),
		buttonw.New("A button in a nested tab", buttonw.Opt{Fixed: true}))
	pageB := columnw.New(columnw.Opt{}, label.New("Material page", label.Opt{Bold: true}),
		swatch.New("Base color", kit.Color3(0.9, 0.4, 0.2), swatch.Opt{Fixed: true}))
	pageC := columnw.New(columnw.Opt{}, label.New("Physics page", label.Opt{Bold: true}),
		checkbox.New("Enabled", true, checkbox.Opt{Fixed: true}))
	nested := tabs.New([]tabs.Tab{
		{Title: "Geometry", Page: pageA},
		{Title: "Material", Page: pageB},
		{Title: "Physics", Page: pageC},
	}, tabs.Opt{})
	nested.SetHeight(6)
	tabsPanel := section("Nested tabs", "Tabs work anywhere, including inside a page of the outer tabs.",
		nested,
	)

	return tabsPanel
}

func (d *demo) menusPage() kit.Widget {
	menusView := d.menuBar()

	popover := popoverw.New("Settings", popoverw.Opt{Icon: "PREFERENCES"},
		checkbox.New("Wireframe", true, checkbox.Opt{}),
		slider.New("Size", 0.5, slider.Opt{}),
		dropdown.New("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", dropdown.Opt{}),
		label.New("A popover body is a normal component tree.", label.Opt{Muted: true}),
	)
	pop := section("Popovers", "The button opens a floating body; everything inside is a normal component.",
		fixedRow(popover, buttonw.New("Another popover", buttonw.Opt{Flat: true, OnClick: func() {
			d.flash("popovers are owned by the context")
		}})),
	)

	pieItems := []menu.MenuItem{
		{Text: "Object", OnClick: func() { d.flash("pie → Object") }},
		{Text: "Edit", OnClick: func() { d.flash("pie → Edit") }},
		{Text: "Sculpt", OnClick: func() { d.flash("pie → Sculpt") }},
		{Text: "Vertex", OnClick: func() { d.flash("pie → Vertex") }},
		{Text: "Weight", OnClick: func() { d.flash("pie → Weight") }},
		{Text: "Texture", OnClick: func() { d.flash("pie → Texture") }},
	}
	pie := section("Pie menu", "A radial menu at a fixed point; click a slice to pick.",
		fixedRow(buttonw.New("Open pie menu", buttonw.Opt{Icon: "MODE_EDIT", OnClick: func() {
			pie.PieMenuShow(d.app.Ctx, pieItems, "Mode", 700, 400)
			d.flash("pie menu opened")
		}})),
	)

	codeMenu := section("Menus from code", "MenuShow also works with no owner, at an explicit point.",
		fixedRow(buttonw.New("Open at 760, 480", buttonw.Opt{OnClick: func() {
			menu.MenuShow(d.app.Ctx, nil, []menu.MenuItem{
				{Text: "Alpha", OnClick: func() { d.flash("code menu → Alpha") }},
				{Text: "Beta", Checked: new(true), OnClick: func() { d.flash("code menu → Beta") }},
				{Text: "Disabled", Disabled: true},
			}, menu.MenuOpts{Title: "From code", At: &[2]int{760, 480}})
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
	fileMenu := menubutton.New("File", []menu.MenuItem{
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
		menu.MenuSeparator(),
		{Text: "Recent", Sub: []menu.MenuItem{
			{Text: "scene.blend", OnClick: func() { d.flash("menu → recent scene.blend") }},
			{Text: "other.blend", OnClick: func() { d.flash("menu → recent other.blend") }},
		}},
		menu.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() { d.flash("menu → Quit (demo only)") }},
	}, menubutton.Opt{})

	editMenu := menubutton.New("Edit", []menu.MenuItem{
		{Text: "Undo", Shortcut: "Ctrl Z", OnClick: func() { d.flash("menu → Undo") }},
		{Text: "Redo", Shortcut: "Ctrl Shift Z", OnClick: func() { d.flash("menu → Redo") }},
		menu.MenuSeparator(),
		{
			Text: "Wireframe", Icon: "MESH_DATA", Checked: new(true),
			OnClick: func() { d.flash("menu → Wireframe checked") },
		},
		{Text: "Locked", Disabled: true},
	}, menubutton.Opt{})

	bar := menubar.New(menubar.Opt{Right: []kit.Widget{
		label.New("right side of the bar", label.Opt{Fixed: true, Muted: true}),
	}}, fileMenu, editMenu)
	menus := section(
		"Menu bar",
		"MenuBar pulls down File and Edit; items carry icons, shortcuts, checks and submenus.",
		bar,
	)

	return menus
}

func (d *demo) contextMenu() kit.Widget {
	ctxBox := box.New(box.Opt{Spacing: new(4), Padding: 10, Events: true},
		label.New("Right-click me", label.Opt{Bold: true}),
		label.New("A context menu from a raw press event.", label.Opt{Muted: true}),
	)
	kit.On(ctxBox, kit.Handlers{Press: func(_ kit.Widget, mods, button, x, y int) {
		if button != 3 {
			return
		}
		at := &[2]int{ctxBox.X + x, ctxBox.Y + y}
		menu.MenuShow(d.app.Ctx, ctxBox, []menu.MenuItem{
			{Text: "Cut", Shortcut: "Ctrl X", OnClick: func() { d.flash("context → Cut") }},
			{Text: "Copy", Shortcut: "Ctrl C", OnClick: func() { d.flash("context → Copy") }},
			{Text: "Paste", Shortcut: "Ctrl V", OnClick: func() { d.flash("context → Paste") }},
		}, menu.MenuOpts{Title: "Context", At: at})
		d.flash("context menu at %d,%d", at[0], at[1])
	}})
	context := section("Context menus", "Right-click in the box; the popup is placed at the pointer.", ctxBox)

	return context
}

func (d *demo) screenPage() kit.Widget {
	screenView := d.splitScreen()

	tools := section("Area operations", "Areas split, dock and maximize from code; the layout text round-trips.",
		fixedRow(
			buttonw.New("Split viewport", buttonw.Opt{OnClick: func() {
				if a := screen.AreaByEditor(screenView, "3D Viewport"); a != nil {
					screen.SplitArea(a, screen.AxisV, 0.5)
					d.flash("split the 3D viewport")
				}
			}}),
			buttonw.New("Maximize", buttonw.Opt{OnClick: func() {
				if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
					screen.MaximizeArea(a)
					d.flash("maximized Properties")
				}
			}}),
			buttonw.New("Restore", buttonw.Opt{Flat: true, OnClick: func() {
				if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
					screen.RestoreArea(a)
					d.flash("restored Properties")
				}
			}}),
			label.New(
				fmt.Sprintf("layout: %s", screenView.Layout()),
				label.Opt{Muted: true},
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
	viewport := columnw.New(columnw.Opt{Spacing: new(6)},
		label.New("3D viewport content", label.Opt{Bold: true}),
		label.New("(custom area body)", label.Opt{Muted: true}),
		progressw.New(0.4, progressw.Opt{Text: "a widget in an area"}),
	)
	sidebar := sidebarw.New(sidebarw.Opt{}, []kit.Widget{
		panel.New("Transform", panel.Opt{Category: "Item"},
			vectorfield.New("Location", []float64{0, 0, 0}, vectorfield.Opt{Axes: "XYZ"}),
			vectorfield.New("Rotation", []float64{0, 0, 0}, vectorfield.Opt{Axes: "XYZ"}),
		),
		panel.New("Snap", panel.Opt{Category: "Tool"},
			checkbox.New("Absolute Grid", false, checkbox.Opt{}),
			number.New("Increment", 1, number.Opt{}),
		),
	}...)
	left := area.New("3D Viewport", viewport, area.Opt{
		Header: []kit.Widget{
			label.New("View", label.Opt{}),
			buttonw.New(
				"Options",
				buttonw.Opt{Flat: true, OnClick: func() { d.flash("area header → Options") }},
			),
		},
	})
	right := area.New("Properties", sidebar, area.Opt{
		Header: []kit.Widget{
			label.New("Properties", label.Opt{}),
		},
	})
	screen := screen.New(screen.Opt{
		Axis:   screen.AxisV,
		Factor: 0.62,
		OnChange: func(layout string) {
			d.flash("screen layout → %s", layout)
		},
	}, left, right)
	screen.SetHeight(20)

	return screen
}
