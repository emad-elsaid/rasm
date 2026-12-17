// The showcase pages: one tab per component family, with variants.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/anim"
)

func dim() *kit.Color {
	c := kit.Color3(0.55, 0.60, 0.68)

	return &c
}

func accent() *kit.Color {
	c := kit.Color3(0.45, 0.75, 1.0)

	return &c
}

func page(intro string, content ...kit.Widget) kit.Widget {
	col := kit.NewColumnWith(kit.StackOpts{Spacing: new(10)},
		kit.NewLabel(intro, kit.LabelOpts{Color: dim()}))
	for _, c := range content {
		col.Add(c)
	}

	return kit.NewScrollView(col, kit.ScrollOpts{
		Fill: true,
		Rows: new(30.0),
	})
}

func section(title, blurb string, content ...kit.Widget) kit.Widget {
	body := make([]kit.Widget, 0, len(content)+1)
	if blurb != "" {
		body = append(body, kit.NewLabel(blurb, kit.LabelOpts{Color: dim()}))
	}
	body = append(body, content...)

	return panel.NewPanel(title, body...)
}

func row(children ...kit.Widget) kit.Widget {
	for _, c := range children {
		if c != nil && c.BaseWidget().Type() != "separator" {
			c.BaseWidget().SetWeight(0)
		}
	}

	return kit.NewRowWith(kit.StackOpts{Spacing: new(8)}, children...)
}

func drow(children ...kit.Widget) kit.Widget {
	return kit.NewRowWith(kit.StackOpts{Spacing: new(8)}, children...)
}

func (d *demo) buildPages() ([]string, *panel.Tabs) {
	d.pages = []string{
		"Overview", "Buttons", "Inputs", "Choices", "Feedback", "Data",
		"Editors", "Motion", "Layout", "Menus", "Screen", "Media", "Custom",
		"Text",
	}
	tabs := panel.NewTabsWith([]panel.Tab{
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
		{Title: d.pages[13], Page: textPage()},
	}, panel.TabsOpts{
		Fill: true,
		OnChange: func(i int) {
			d.flash("tab %d · %s", i+1, d.pages[i])
		},
	})

	return d.pages, tabs
}

func (d *demo) overviewPage() kit.Widget {
	hero := kit.NewBoxWith(
		kit.StackOpts{Spacing: new(6), Padding: 12},
		kit.NewLabel("A working tour of bui-go", kit.LabelOpts{Bold: true}),
		kit.NewLabel(
			"Blender's UI engine, ported to Go. Everything here is built with the same public widget constructors "+
				"you would use in an addon or tool: no demo-only widgets.",
			kit.LabelOpts{Color: dim()},
		),
		kit.NewRowWith(
			kit.StackOpts{Spacing: new(8), Align: true},
			kit.NewLabel("kit "+kit.Version, kit.LabelOpts{Fixed: true, Color: accent()}),
			kit.NewLabel(fmt.Sprintf("theme %s", kit.ThemeName()), kit.LabelOpts{Fixed: true, Color: dim()}),
			kit.NewLabel(
				fmt.Sprintf("animations %v", anim.Available()),
				kit.LabelOpts{Fixed: true, Color: dim()},
			),
		),
	)

	nav := make([]kit.Widget, 0, len(d.pages)-1)
	for i := 1; i < len(d.pages); i++ {
		index := i
		nav = append(nav, controls.NewButton(d.pages[i], controls.ButtonOpts{
			Desc:    "Open the " + d.pages[i] + " tab",
			OnClick: func() { d.goTab(index) },
		}))
	}
	quick := section(
		"Jump in",
		"Each tab is a family: variants side by side, every callback wired to the footer status.",
		kit.NewGridWith(kit.GridOpts{Spacing: new(6), Columns: new(4)}, nav...),
	)

	live := section(
		"Live at a glance",
		"These are real widgets, not screenshots. Drag the slider, toggle the box, press the button.",
		drow(
			controls.NewCheckbox("Enabled", true, controls.CheckOpts{Fixed: true}),
			number.NewNumberSlider("Amount", 0.65, number.NumberOpts{Weight: 2, OnChange: func(v float64) {
				d.flash("slider → %.2f", v)
			}}),
			controls.NewButton(
				"Say hello",
				controls.ButtonOpts{OnClick: func() { d.flash("hello from the overview") }},
			),
		),
		meter.NewProgress(0.65, meter.ProgressOpts{Text: "65% · plain progress"}),
	)

	chips := featureChips()

	return page(
		"Start anywhere. The tab strip stays put; the footer echoes what just happened.",
		hero,
		quick,
		live,
		chips,
	)
}

func featureChips() kit.Widget {
	traits := []string{
		"Typed events", "Typed properties", "Per-context theme", "X11 window",
		"Retained tree", "Layout weights", "Collapsible panels", "Scroll views",
		"Split panes", "Node editor", "Color ramp", "Curve mapping",
		"Data views", "Menus & pies", "Popovers", "Tooltips",
		"Accessibility", "Animation", "Custom nodes", "Display-list canvas",
	}

	cells := make([]kit.Widget, 0, len(traits))
	for _, t := range traits {
		cells = append(cells, kit.NewLabel(t, kit.LabelOpts{
			Fixed: true,
			Icon:  "CHECKMARK",
			Color: dim(),
		}))
	}
	chips := section("What the demo exercises", "Twenty of the capabilities that show up across the tabs.",
		kit.NewGridWith(kit.GridOpts{Spacing: new(4), Columns: new(4)}, cells...))

	return chips
}

func (d *demo) buttonsPage() kit.Widget {
	variants := section("Variants", "Same constructor, different options: flat, icon, both, disabled and fixed width.",
		row(
			controls.NewButton("Default", controls.ButtonOpts{}),
			controls.NewButton("Flat", controls.ButtonOpts{Flat: true}),
			controls.NewButton("Save", controls.ButtonOpts{Icon: "FILE_TICK"}),
			controls.NewButton("Play", controls.ButtonOpts{Icon: "PLAY", Flat: true}),
			controls.NewButton("Disabled", controls.ButtonOpts{Disabled: true}),
			controls.NewButton("Fixed", controls.ButtonOpts{Fixed: true}),
		),
		drow(
			controls.NewIconButton("TRIA_RIGHT", controls.IconButtonOpts{Desc: "Flat icon button"}),
			controls.NewIconButton("TRIA_LEFT", controls.IconButtonOpts{Emboss: true, Desc: "Embossed icon button"}),
			controls.NewIconButton("QUESTION", controls.IconButtonOpts{Desc: "Another icon only"}),
		),
	)

	clicks := d.clickCounter()

	tips := section("Tooltips", "Hover and wait; Desc becomes the kit's tooltip.",
		row(
			controls.NewButton("Hover me", controls.ButtonOpts{Desc: "A tooltip from ButtonOpts.Opts.Desc"}),
			controls.NewButton("And me", controls.ButtonOpts{Icon: "INFO", Desc: "Icons and text can be combined"}),
			controls.NewCheckbox("Toggle me", false, controls.CheckOpts{Desc: "Booleans take tooltips too"}),
		),
	)

	weights := section("Weights in a row", "Weight shares the spare width; Fixed asks for the natural size.",
		drow(
			controls.NewButton("weight 1", controls.ButtonOpts{Weight: 1}),
			controls.NewButton("weight 2", controls.ButtonOpts{Weight: 2}),
			controls.NewButton("weight 3", controls.ButtonOpts{Weight: 3}),
			controls.NewButton("fixed", controls.ButtonOpts{Fixed: true}),
		),
	)

	return page(
		"Buttons are the simplest interactive leaf. Notice the flat, icon and disabled states.",
		variants,
		clicks,
		tips,
		weights,
	)
}

func (d *demo) clickCounter() kit.Widget {
	counter := kit.NewLabel("0 clicks", kit.LabelOpts{Bold: true})
	add := func(n int) func() {
		return func() { d.flash("counter +%d", n) }
	}
	clicks := section("Click feedback", "OnClick runs on release over the button. This row keeps a count.",
		drow(
			controls.NewButton("+1", controls.ButtonOpts{Fixed: true, OnClick: func() {
				cur := 0
				_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+1))
				add(1)()
			}}),
			controls.NewButton("+10", controls.ButtonOpts{Fixed: true, OnClick: func() {
				cur := 0
				_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+10))
				add(10)()
			}}),
			controls.NewButton("Reset", controls.ButtonOpts{Fixed: true, Flat: true, OnClick: func() {
				counter.SetText("0 clicks")
				d.flash("counter reset")
			}}),
			counter,
		),
	)

	return clicks
}

func (d *demo) inputsPage() kit.Widget {
	booleans := section("Booleans", "Checkbox, Toggle and Decorator share CheckOpts; Toggle can carry an on/off icon.",
		row(
			controls.NewCheckbox("Checkbox", true, controls.CheckOpts{}),
			controls.NewCheckbox("Off", false, controls.CheckOpts{}),
			controls.NewCheckbox("Disabled", true, controls.CheckOpts{Disabled: true}),
		),
		row(
			controls.NewToggle("Toggle", true, controls.CheckOpts{}),
			controls.NewToggle("Icon", false, controls.CheckOpts{Icon: "LOCKED", IconOn: "UNLOCKED"}),
			controls.NewToggle("Flat", true, controls.CheckOpts{Flat: true}),
			controls.NewDecorator(true, controls.CheckOpts{}),
			controls.NewDecorator(false, controls.CheckOpts{}),
		),
	)

	text := d.textInputs()

	numbers := section("Numbers", "Integer and float fields, scrubbable values, sliders, ranges and suffixes.",
		drow(
			number.NewInt("Count", 5, number.NumberOpts{OnChange: func(v float64) { d.flash("int → %.0f", v) }}),
			number.NewNumberField("Size", 1.25, number.NumberOpts{
				Suffix: " m", Precision: new(2),
				OnChange: func(v float64) { d.flash("size → %.2f m", v) },
			}),
			number.NewNumberField("Angle", 45, number.NumberOpts{
				Suffix: "°", Min: new(0.0), Max: new(360.0),
				Step: new(5.0),
			}),
		),
		drow(
			number.NewNumberSlider(
				"Factor",
				0.35,
				number.NumberOpts{OnChange: func(v float64) { d.flash("factor → %.2f", v) }},
			),
			number.NewNumberSlider("Range", 0, number.NumberOpts{Min: new(-1.0), Max: new(1.0), Step: new(0.05)}),
		),
	)

	vectors := section(
		"Vectors and composite fields",
		"VectorField groups N scrubbable numbers; the label/axis options are all optional.",
		number.NewVectorField("Location", []float64{0, 0, 0}, number.VectorOpts{
			Axes:     "XYZ",
			OnChange: func(v []float64) { d.flash("location → %.2f %.2f %.2f", v[0], v[1], v[2]) },
		}),
		number.NewVectorField("Color", []float64{0.8, 0.4, 0.1}, number.VectorOpts{
			Axes: "RGB", Min: new(0.0), Max: new(1.0),
			Precision: new(2),
		}),
	)

	raw := d.typedEvents()

	return page(
		"Text, numbers, booleans and vectors. The footer reports the latest change.",
		booleans,
		text,
		numbers,
		vectors,
		raw,
	)
}

func (d *demo) textInputs() kit.Widget {
	echo := kit.NewLabel("the live field echoes here", kit.LabelOpts{Color: dim()})
	text := section("Text", "Single line, live, search, hotkey and multi-line. OnChange gets the typed string.",
		drow(
			text.NewTextField("Name", "Cube", text.TextOpts{OnChange: func(v string) {
				echo.SetText("name → " + v)
				d.flash("text name → %q", v)
			}}),
			text.NewTextField("Live", "", text.TextOpts{
				Weight: 2, Placeholder: "type…", Live: true,
				OnChange: func(v string) { echo.SetText("live → " + v) },
			}),
		),
		drow(
			text.NewSearchField("", text.TextOpts{Weight: 2, Placeholder: "Search", OnChange: func(v string) {
				d.flash("search → %q", v)
			}}),
			text.NewHotkeyField("Shortcut", "Ctrl+S", text.TextOpts{}),
		),
		echo,
		text.NewTextArea("Multi-line text\nsecond line\nthird line", text.TextAreaOpts{
			Rows:     4,
			OnChange: func(v string) { d.flash("textarea → %d bytes", len(v)) },
		}),
	)

	return text
}

func (d *demo) typedEvents() kit.Widget {
	events := kit.NewBoxWith(
		kit.StackOpts{Spacing: new(4), Padding: 10, Events: true},
		kit.NewLabel("Raw event inspector", kit.LabelOpts{Bold: true}),
		kit.NewLabel(
			"Click, drag, wheel or press a key while this box has focus.",
			kit.LabelOpts{Color: dim()},
		),
	)
	kit.On(events, kit.Handlers{
		Press: func(_ kit.Widget, mods, button, x, y int) {
			d.flash("raw press · button %d · mods %d · local %d,%d", button, mods, x, y)
		},
		Motion: func(_ kit.Widget, mods, x, y int) {
			d.flash("raw motion · mods %d · local %d,%d", mods, x, y)
		},
		Key: func(_ kit.Widget, text, keysym string, mods int) {
			d.flash("raw key · %q · %s · mods %d", text, keysym, mods)
		},
		Wheel: func(_ kit.Widget, delta float64, mods int) {
			d.flash("raw wheel · %.2f · mods %d", delta, mods)
		},
	})
	raw := section("Typed events", "Opts.Events turns on raw delivery; the handler receives typed kit events.", events)

	return raw
}

func (d *demo) choicesPage() kit.Widget {
	items := []string{"Cube", "Camera", "Light", "Mesh"}
	icons := []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA"}
	dropdowns := section(
		"Dropdowns and enums",
		"Dropdown is a menu button; EnumRow is an inline radio group. Icons are parallel to items.",
		row(
			menus.NewDropdown("Object", items, "Cube", menus.DropdownOpts{
				OnChange: func(v string) { d.flash("object → %s", v) },
			}),
			menus.NewDropdown("With icons", items, "Camera", menus.DropdownOpts{
				Icons: icons, OnChange: func(v string) { d.flash("icon object → %s", v) },
			}),
			menus.NewDropdown("Icon only", items, "Light", menus.DropdownOpts{
				IconOnly: true,
				Icons:    icons, Desc: "Icon-only dropdown",
			}),
		),
		drow(
			menus.NewEnumRow("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", menus.EnumOpts{
				OnChange: func(v string) { d.flash("mode → %s", v) },
			}),
		),
		drow(
			menus.NewEnumRow("Axis", []string{"X", "Y", "Z"}, "Y", menus.EnumOpts{Vertical: true}),
			menus.NewEnumRow("Snap", []string{"GRID", "VERTEX", "FACE"}, "VERTEX", menus.EnumOpts{
				IconOnly: true,
				Fixed:    true, Icons: []string{"SNAP_GRID", "SNAP_VERTEX", "SNAP_FACE"},
			}),
		),
	)

	preview := colorpicker.NewColorSwatch("Preview", kit.Color3(0.25, 0.55, 0.95), colorpicker.SwatchOpts{})
	colors := section("Color", "Swatches open the full picker on click; circle, square and no-alpha are options.",
		row(
			colorpicker.NewColorSwatch(
				"Circle",
				kit.Color3(0.9, 0.35, 0.2),
				colorpicker.SwatchOpts{OnChange: func(c kit.Color) {
					preview.SetColor([4]float32(c))
					d.flash("color → rgba(%.2f %.2f %.2f %.2f)", c[0], c[1], c[2], c[3])
				}},
			),
			colorpicker.NewColorSwatch("Square", kit.Color3(0.2, 0.8, 0.4), colorpicker.SwatchOpts{Picker: "square"}),
			colorpicker.NewColorSwatch("No alpha", kit.Color3(0.9, 0.75, 0.2), colorpicker.SwatchOpts{NoAlpha: true}),
			colorpicker.NewColorSwatch("Picker", kit.Color{0.4, 0.4, 0.95, 1}, colorpicker.SwatchOpts{}),
		),
		drow(kit.NewLabel("preview →", kit.LabelOpts{Fixed: true, Color: dim()}), preview),
	)

	return page("Selection widgets: dropdowns, enum rows and color fields.", dropdowns, colors)
}
