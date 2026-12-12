// The showcase pages: one tab per component family, with variants.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func dim() *ui.Color {
	c := ui.Color3(0.55, 0.60, 0.68)
	return &c
}

func accent() *ui.Color {
	c := ui.Color3(0.45, 0.75, 1.0)
	return &c
}

func page(intro string, content ...*kit.Node) *kit.Node {
	col := ui.ColumnWith(ui.StackOpts{Spacing: ui.Ptr(10)},
		ui.Label(intro, ui.LabelOpts{Color: dim()}))
	for _, c := range content {
		col.Add(c)
	}
	return ui.ScrollView(col, ui.ScrollOpts{
		Opts: ui.Opts{Fill: true},
		Rows: ui.Ptr(30.0),
	})
}

func section(title, blurb string, content ...*kit.Node) *kit.Node {
	body := make([]*kit.Node, 0, len(content)+1)
	if blurb != "" {
		body = append(body, ui.Label(blurb, ui.LabelOpts{Color: dim()}))
	}
	body = append(body, content...)
	return ui.Panel(title, body...)
}

func row(children ...*kit.Node) *kit.Node {
	for _, c := range children {
		if c != nil && c.Type() != "separator" {
			c.SetWeight(0)
		}
	}
	return ui.RowWith(ui.StackOpts{Spacing: ui.Ptr(8)}, children...)
}

func drow(children ...*kit.Node) *kit.Node {
	return ui.RowWith(ui.StackOpts{Spacing: ui.Ptr(8)}, children...)
}

func (d *demo) buildPages() ([]string, *kit.Node) {
	d.pages = []string{
		"Overview", "Buttons", "Inputs", "Choices", "Feedback", "Data",
		"Editors", "Motion", "Layout", "Menus", "Screen", "Media", "Custom",
	}
	tabs := ui.Tabs([]ui.Tab{
		{Title: d.pages[0], Page: d.overviewPage()},
		{Title: d.pages[1], Page: d.buttonsPage()},
		{Title: d.pages[2], Page: d.inputsPage()},
		{Title: d.pages[3], Page: d.choicesPage()},
		{Title: d.pages[4], Page: d.feedbackPage()},
		{Title: d.pages[5], Page: d.dataPage()},
		{Title: d.pages[6], Page: d.editorsPage()},
		{Title: d.pages[7], Page: d.motionPage()},
		{Title: d.pages[8], Page: d.layoutPage()},
		{Title: d.pages[9], Page: d.menusPage()},
		{Title: d.pages[10], Page: d.screenPage()},
		{Title: d.pages[11], Page: d.mediaPage()},
		{Title: d.pages[12], Page: d.customPage()},
	}, ui.TabsOpts{
		Opts: ui.Opts{Fill: true},
		OnChange: func(i int) {
			d.flash("tab %d · %s", i+1, d.pages[i])
		},
	})
	return d.pages, tabs
}

func (d *demo) overviewPage() *kit.Node {
	hero := ui.BoxWith(ui.StackOpts{Spacing: ui.Ptr(6), Padding: 12},
		ui.Label("A working tour of bui-go", ui.LabelOpts{Bold: true}),
		ui.Label("Blender's UI engine, ported to Go. Everything here is built with the same public ui constructors "+
			"you would use in an addon or tool: no demo-only widgets.", ui.LabelOpts{Color: dim()}),
		ui.RowWith(ui.StackOpts{Spacing: ui.Ptr(8), Align: true},
			ui.Label("kit "+kit.Version, ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: accent()}),
			ui.Label(fmt.Sprintf("theme %s", kit.ThemeName()), ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}),
			ui.Label(fmt.Sprintf("animations %v", kit.AnimAvailable()), ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}),
		),
	)

	nav := make([]*kit.Node, 0, len(d.pages)-1)
	for i := 1; i < len(d.pages); i++ {
		index := i
		nav = append(nav, ui.Button(d.pages[i], ui.ButtonOpts{
			Opts:    ui.Opts{Desc: "Open the " + d.pages[i] + " tab"},
			OnClick: func() { d.goTab(index) },
		}))
	}
	quick := section("Jump in", "Each tab is a family: variants side by side, every callback wired to the footer status.",
		ui.GridWith(ui.GridOpts{StackOpts: ui.StackOpts{Spacing: ui.Ptr(6)}, Columns: ui.Ptr(4)}, nav...))

	live := section("Live at a glance", "These are real widgets, not screenshots. Drag the slider, toggle the box, press the button.",
		drow(
			ui.Checkbox("Enabled", true, ui.CheckOpts{Opts: ui.Opts{Fixed: true}}),
			ui.NumberSlider("Amount", 0.65, ui.NumberOpts{Opts: ui.Opts{Weight: 2}, OnChange: func(v float64) {
				d.flash("slider → %.2f", v)
			}}),
			ui.Button("Say hello", ui.ButtonOpts{OnClick: func() { d.flash("hello from the overview") }}),
		),
		ui.Progress(0.65, ui.ProgressOpts{Text: "65% · plain progress"}),
	)

	traits := []string{
		"Typed events", "Typed properties", "Per-context theme", "X11 window",
		"Retained tree", "Layout weights", "Collapsible panels", "Scroll views",
		"Split panes", "Node editor", "Color ramp", "Curve mapping",
		"Data views", "Menus & pies", "Popovers", "Tooltips",
		"Accessibility", "Animation", "Custom nodes", "Display-list canvas",
	}
	cells := make([]*kit.Node, 0, len(traits))
	for _, t := range traits {
		cells = append(cells, ui.Label(t, ui.LabelOpts{
			Opts:  ui.Opts{Fixed: true},
			Icon:  "CHECKMARK",
			Color: dim(),
		}))
	}
	chips := section("What the demo exercises", "Twenty of the capabilities that show up across the tabs.",
		ui.GridWith(ui.GridOpts{StackOpts: ui.StackOpts{Spacing: ui.Ptr(4)}, Columns: ui.Ptr(4)}, cells...))

	return page("Start anywhere. The tab strip stays put; the footer echoes what just happened.", hero, quick, live, chips)
}

func (d *demo) buttonsPage() *kit.Node {
	variants := section("Variants", "Same constructor, different options: flat, icon, both, disabled and fixed width.",
		row(
			ui.Button("Default", ui.ButtonOpts{}),
			ui.Button("Flat", ui.ButtonOpts{Flat: true}),
			ui.Button("Save", ui.ButtonOpts{Icon: "FILE_TICK"}),
			ui.Button("Play", ui.ButtonOpts{Icon: "PLAY", Flat: true}),
			ui.Button("Disabled", ui.ButtonOpts{Opts: ui.Opts{Disabled: true}}),
			ui.Button("Fixed", ui.ButtonOpts{Opts: ui.Opts{Fixed: true}}),
		),
		drow(
			ui.IconButton("TRIA_RIGHT", ui.IconButtonOpts{Opts: ui.Opts{Desc: "Flat icon button"}}),
			ui.IconButton("TRIA_LEFT", ui.IconButtonOpts{Emboss: true, Opts: ui.Opts{Desc: "Embossed icon button"}}),
			ui.IconButton("QUESTION", ui.IconButtonOpts{Opts: ui.Opts{Desc: "Another icon only"}}),
		),
	)

	counter := ui.Label("0 clicks", ui.LabelOpts{Bold: true})
	add := func(n int) func() {
		return func() { d.flash("counter +%d", n) }
	}
	clicks := section("Click feedback", "OnClick runs on release over the button. This row keeps a count.",
		drow(
			ui.Button("+1", ui.ButtonOpts{Opts: ui.Opts{Fixed: true}, OnClick: func() {
				cur := 0
				fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+1))
				add(1)()
			}}),
			ui.Button("+10", ui.ButtonOpts{Opts: ui.Opts{Fixed: true}, OnClick: func() {
				cur := 0
				fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+10))
				add(10)()
			}}),
			ui.Button("Reset", ui.ButtonOpts{Opts: ui.Opts{Fixed: true}, Flat: true, OnClick: func() {
				counter.SetText("0 clicks")
				d.flash("counter reset")
			}}),
			counter,
		),
	)

	tips := section("Tooltips", "Hover and wait; Desc becomes the kit's tooltip.",
		row(
			ui.Button("Hover me", ui.ButtonOpts{Opts: ui.Opts{Desc: "A tooltip from ButtonOpts.Opts.Desc"}}),
			ui.Button("And me", ui.ButtonOpts{Icon: "INFO", Opts: ui.Opts{Desc: "Icons and text can be combined"}}),
			ui.Checkbox("Toggle me", false, ui.CheckOpts{Opts: ui.Opts{Desc: "Booleans take tooltips too"}}),
		),
	)

	weights := section("Weights in a row", "Weight shares the spare width; Fixed asks for the natural size.",
		drow(
			ui.Button("weight 1", ui.ButtonOpts{Opts: ui.Opts{Weight: 1}}),
			ui.Button("weight 2", ui.ButtonOpts{Opts: ui.Opts{Weight: 2}}),
			ui.Button("weight 3", ui.ButtonOpts{Opts: ui.Opts{Weight: 3}}),
			ui.Button("fixed", ui.ButtonOpts{Opts: ui.Opts{Fixed: true}}),
		),
	)

	return page("Buttons are the simplest interactive leaf. Notice the flat, icon and disabled states.", variants, clicks, tips, weights)
}

func (d *demo) inputsPage() *kit.Node {
	booleans := section("Booleans", "Checkbox, Toggle and Decorator share CheckOpts; Toggle can carry an on/off icon.",
		row(
			ui.Checkbox("Checkbox", true, ui.CheckOpts{}),
			ui.Checkbox("Off", false, ui.CheckOpts{}),
			ui.Checkbox("Disabled", true, ui.CheckOpts{Opts: ui.Opts{Disabled: true}}),
		),
		row(
			ui.Toggle("Toggle", true, ui.CheckOpts{}),
			ui.Toggle("Icon", false, ui.CheckOpts{Icon: "LOCKED", IconOn: "UNLOCKED"}),
			ui.Toggle("Flat", true, ui.CheckOpts{Flat: true}),
			ui.Decorator(true, ui.CheckOpts{}),
			ui.Decorator(false, ui.CheckOpts{}),
		),
	)

	echo := ui.Label("the live field echoes here", ui.LabelOpts{Color: dim()})
	text := section("Text", "Single line, live, search, hotkey and multi-line. OnChange gets the typed string.",
		drow(
			ui.TextField("Name", "Cube", ui.TextOpts{OnChange: func(v string) {
				echo.SetText("name → " + v)
				d.flash("text name → %q", v)
			}}),
			ui.TextField("Live", "", ui.TextOpts{Opts: ui.Opts{Weight: 2}, Placeholder: "type…", Live: true,
				OnChange: func(v string) { echo.SetText("live → " + v) }}),
		),
		drow(
			ui.SearchField("", ui.TextOpts{Opts: ui.Opts{Weight: 2}, OnChange: func(v string) {
				d.flash("search → %q", v)
			}}),
			ui.HotkeyField("Shortcut", "Ctrl+S", ui.TextOpts{}),
		),
		echo,
		ui.TextArea("Multi-line text\nsecond line\nthird line", ui.TextAreaOpts{Rows: 4,
			OnChange: func(v string) { d.flash("textarea → %d bytes", len(v)) }}),
	)

	numbers := section("Numbers", "Integer and float fields, scrubbable values, sliders, ranges and suffixes.",
		drow(
			ui.Int("Count", 5, ui.NumberOpts{OnChange: func(v float64) { d.flash("int → %.0f", v) }}),
			ui.NumberField("Size", 1.25, ui.NumberOpts{Suffix: " m", Precision: ui.Ptr(2),
				OnChange: func(v float64) { d.flash("size → %.2f m", v) }}),
			ui.NumberField("Angle", 45, ui.NumberOpts{Suffix: "°", Min: ui.Ptr(0.0), Max: ui.Ptr(360.0),
				Step: ui.Ptr(5.0)}),
		),
		drow(
			ui.NumberSlider("Factor", 0.35, ui.NumberOpts{OnChange: func(v float64) { d.flash("factor → %.2f", v) }}),
			ui.NumberSlider("Range", 0, ui.NumberOpts{Min: ui.Ptr(-1.0), Max: ui.Ptr(1.0), Step: ui.Ptr(0.05)}),
		),
	)

	vectors := section("Vectors and composite fields", "VectorField groups N scrubbable numbers; the label/axis options are all optional.",
		ui.VectorField("Location", []float64{0, 0, 0}, ui.VectorOpts{Axes: "XYZ",
			OnChange: func(v []float64) { d.flash("location → %.2f %.2f %.2f", v[0], v[1], v[2]) }}),
		ui.VectorField("Color", []float64{0.8, 0.4, 0.1}, ui.VectorOpts{Axes: "RGB", Min: ui.Ptr(0.0), Max: ui.Ptr(1.0),
			Precision: ui.Ptr(2)}),
	)

	events := ui.BoxWith(ui.StackOpts{Spacing: ui.Ptr(4), Padding: 10, Opts: ui.Opts{Events: true}},
		ui.Label("Raw event inspector", ui.LabelOpts{Bold: true}),
		ui.Label("Click, drag, wheel or press a key while this box has focus.", ui.LabelOpts{Color: dim()}),
	)
	ui.On(events, ui.Handlers{
		Press: func(n *kit.Node, mods, button, x, y int) {
			d.flash("raw press · button %d · mods %d · local %d,%d", button, mods, x, y)
		},
		Motion: func(n *kit.Node, mods, x, y int) {
			d.flash("raw motion · mods %d · local %d,%d", mods, x, y)
		},
		Key: func(n *kit.Node, text, keysym string, mods int) {
			d.flash("raw key · %q · %s · mods %d", text, keysym, mods)
		},
		Wheel: func(n *kit.Node, delta float64, mods int) {
			d.flash("raw wheel · %.2f · mods %d", delta, mods)
		},
	})
	raw := section("Typed events", "Opts.Events turns on raw delivery; the handler receives typed kit events.", events)

	return page("Text, numbers, booleans and vectors. The footer reports the latest change.", booleans, text, numbers, vectors, raw)
}

func (d *demo) choicesPage() *kit.Node {
	items := []string{"Cube", "Camera", "Light", "Mesh"}
	icons := []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA"}
	dropdowns := section("Dropdowns and enums", "Dropdown is a menu button; EnumRow is an inline radio group. Icons are parallel to items.",
		row(
			ui.Dropdown("Object", items, "Cube", ui.DropdownOpts{
				ChoiceOpts: ui.ChoiceOpts{OnChange: func(v string) { d.flash("object → %s", v) }},
			}),
			ui.Dropdown("With icons", items, "Camera", ui.DropdownOpts{
				ChoiceOpts: ui.ChoiceOpts{Icons: icons, OnChange: func(v string) { d.flash("icon object → %s", v) }},
			}),
			ui.Dropdown("Icon only", items, "Light", ui.DropdownOpts{
				IconOnly:   true,
				ChoiceOpts: ui.ChoiceOpts{Icons: icons, Opts: ui.Opts{Desc: "Icon-only dropdown"}},
			}),
		),
		drow(
			ui.EnumRow("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", ui.EnumOpts{
				ChoiceOpts: ui.ChoiceOpts{OnChange: func(v string) { d.flash("mode → %s", v) }},
			}),
		),
		drow(
			ui.EnumRow("Axis", []string{"X", "Y", "Z"}, "Y", ui.EnumOpts{Vertical: true}),
			ui.EnumRow("Snap", []string{"GRID", "VERTEX", "FACE"}, "VERTEX", ui.EnumOpts{
				IconOnly:   true,
				ChoiceOpts: ui.ChoiceOpts{Opts: ui.Opts{Fixed: true}, Icons: []string{"SNAP_GRID", "SNAP_VERTEX", "SNAP_FACE"}},
			}),
		),
	)

	preview := ui.ColorSwatch("Preview", ui.Color3(0.25, 0.55, 0.95), ui.SwatchOpts{})
	colors := section("Color", "Swatches open the full picker on click; circle, square and no-alpha are options.",
		row(
			ui.ColorSwatch("Circle", ui.Color3(0.9, 0.35, 0.2), ui.SwatchOpts{OnChange: func(c ui.Color) {
				preview.SetColor([4]float32(c))
				d.flash("color → rgba(%.2f %.2f %.2f %.2f)", c[0], c[1], c[2], c[3])
			}}),
			ui.ColorSwatch("Square", ui.Color3(0.2, 0.8, 0.4), ui.SwatchOpts{Picker: "square"}),
			ui.ColorSwatch("No alpha", ui.Color3(0.9, 0.75, 0.2), ui.SwatchOpts{NoAlpha: true}),
			ui.ColorPicker("Picker", ui.Color{0.4, 0.4, 0.95, 1}, ui.ColorPickerOpts{}),
		),
		drow(ui.Label("preview →", ui.LabelOpts{Opts: ui.Opts{Fixed: true}, Color: dim()}), preview),
	)

	return page("Selection widgets: dropdowns, enum rows and color fields.", dropdowns, colors)
}
