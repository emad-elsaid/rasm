// The showcase pages: one tab per component family, with variants.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/box"
	buttonw "github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	roww "github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	tabsw "github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
)

func page(intro string, content ...rasm.Widget) rasm.Widget {
	col := column.New(column.Opt{Spacing: new(10)},
		label.New(intro, label.Opt{Muted: true}))
	for _, c := range content {
		col.Add(c)
	}

	return scroll.New(col, scroll.Opt{
		Fill: true,
		Rows: new(30.0),
	})
}

func section(title, blurb string, content ...rasm.Widget) rasm.Widget {
	body := make([]rasm.Widget, 0, len(content)+1)
	if blurb != "" {
		body = append(body, label.New(blurb, label.Opt{Muted: true}))
	}

	body = append(body, content...)

	return panel.New(title, panel.Opt{}, body...)
}

func fixedRow(children ...rasm.Widget) rasm.Widget {
	for _, c := range children {
		if c != nil && c.BaseWidget().Type() != "separator" {
			c.BaseWidget().SetWeight(0)
		}
	}

	return roww.New(roww.Opt{Spacing: new(8)}, children...)
}

func drow(children ...rasm.Widget) rasm.Widget {
	return roww.New(roww.Opt{Spacing: new(8)}, children...)
}

func (d *demo) buildPages() ([]string, *tabsw.Tabs) {
	d.pages = []string{
		"Overview", "Buttons", "Inputs", "Choices", "Feedback", "Data",
		"Editors", "Motion", "Layout", "Menus", "Screen", "Media", "Custom",
		"Text", "Creative", "Workspace",
	}

	tabs := tabsw.New([]tabsw.Tab{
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
		{Title: d.pages[14], Page: d.creativePage()},
		{Title: d.pages[15], Page: d.workspacePage()},
	}, tabsw.Opt{
		Fill: true,
		OnChange: func(i int) {
			d.flash("tab %d · %s", i+1, d.pages[i])
		},
	})

	return d.pages, tabs
}

func (d *demo) overviewHeader() rasm.Widget {
	d.themeName = label.New("theme "+d.app.Ctx.ThemeName(), label.Opt{Fixed: true, Muted: true})

	return box.New(
		box.Opt{Spacing: new(6), Padding: 12},
		label.New("A working tour of Rasm", label.Opt{Bold: true}),
		label.New(
			"Blender's UI engine, ported to Go. Everything here is built with the same public widget constructors "+
				"you would use in an addon or tool: no demo-only widgets.",
			label.Opt{Muted: true},
		),
		roww.New(
			roww.Opt{Spacing: new(8), Align: true},
			label.New("rasm "+rasm.Version, label.Opt{Fixed: true, Bold: true}),
			d.themeName,
			label.New(
				fmt.Sprintf("animations %v", anim.Available()),
				label.Opt{Fixed: true, Muted: true},
			),
		),
	)
}

func (d *demo) overviewPage() rasm.Widget {
	hero := d.overviewHeader()

	nav := make([]rasm.Widget, 0, len(d.pages)-1)

	for i := 1; i < len(d.pages); i++ {
		index := i

		nav = append(nav, buttonw.New(d.pages[i], buttonw.Opt{
			Desc:    "Open the " + d.pages[i] + " tab",
			OnClick: func() { d.goTab(index) },
		}))
	}

	quick := section(
		"Jump in",
		"Each tab is a family: variants side by side, every callback wired to the footer status.",
		grid.New(grid.Opt{Spacing: new(6), Columns: new(4)}, nav...),
	)

	live := section(
		"Live at a glance",
		"These are real widgets, not screenshots. Drag the slider, toggle the box, press the button.",
		drow(
			checkbox.New("Enabled", true, checkbox.Opt{Fixed: true}),
			slider.New("Amount", 0.65, slider.Opt{Weight: 2, OnChange: func(v float64) {
				d.flash("slider → %.2f", v)
			}}),
			buttonw.New(
				"Say hello",
				buttonw.Opt{OnClick: func() { d.flash("hello from the overview") }},
			),
		),
		progress.New(0.65, progress.Opt{Text: "65% · plain progress"}),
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

func featureChips() rasm.Widget {
	traits := []string{
		"Typed events", "Typed properties", "Per-context theme", "X11 window",
		"Retained tree", "Layout weights", "Collapsible panels", "Scroll views",
		"Split panes", "Node editor", "Color ramp", "Curve mapping",
		"Data views", "Menus & pies", "Popovers", "Tooltips",
		"Accessibility", "Animation", "Custom nodes", "Display-list canvas",
	}

	cells := make([]rasm.Widget, 0, len(traits))
	for _, t := range traits {
		cells = append(cells, label.New(t, label.Opt{
			Fixed: true,
			Icon:  icons.Checkmark(),
			Muted: true,
		}))
	}

	chips := section("What the demo exercises", "Twenty of the capabilities that show up across the tabs.",
		grid.New(grid.Opt{Spacing: new(4), Columns: new(4)}, cells...))

	return chips
}

func (d *demo) buttonsPage() rasm.Widget {
	variants := section("Variants", "Same constructor, different options: flat, icon, both, disabled and fixed width.",
		fixedRow(
			buttonw.New("Default", buttonw.Opt{}),
			buttonw.New("Flat", buttonw.Opt{Flat: true}),
			buttonw.New("Save", buttonw.Opt{Icon: icons.FileTick()}),
			buttonw.New("Play", buttonw.Opt{Icon: icons.Play(), Flat: true}),
			buttonw.New("Disabled", buttonw.Opt{Disabled: true}),
			buttonw.New("Fixed", buttonw.Opt{Fixed: true}),
		),
		drow(
			buttonw.New("", buttonw.Opt{Icon: icons.TriaRight(), Flat: true, Desc: "Flat icon button"}),
			buttonw.New("", buttonw.Opt{Icon: icons.TriaLeft(), Desc: "Embossed icon button"}),
			buttonw.New("", buttonw.Opt{Icon: icons.Question(), Flat: true, Desc: "Another icon only"}),
		),
	)

	clicks := d.clickCounter()

	tips := section("Tooltips", "Hover and wait; Desc becomes Rasm's tooltip.",
		fixedRow(
			buttonw.New("Hover me", buttonw.Opt{Desc: "A tooltip from button.Opt.Desc"}),
			buttonw.New("And me", buttonw.Opt{Icon: icons.Info(), Desc: "Icons and text can be combined"}),
			checkbox.New("Toggle me", false, checkbox.Opt{Desc: "Booleans take tooltips too"}),
		),
	)

	weights := section("Weights in a row", "Weight shares the spare width; Fixed asks for the natural size.",
		drow(
			buttonw.New("weight 1", buttonw.Opt{Weight: 1}),
			buttonw.New("weight 2", buttonw.Opt{Weight: 2}),
			buttonw.New("weight 3", buttonw.Opt{Weight: 3}),
			buttonw.New("fixed", buttonw.Opt{Fixed: true}),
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

func (d *demo) clickCounter() rasm.Widget {
	counter := label.New("0 clicks", label.Opt{Bold: true})
	add := func(n int) func() {
		return func() { d.flash("counter +%d", n) }
	}
	clicks := section("Click feedback", "OnClick runs on release over the button. This row keeps a count.",
		drow(
			buttonw.New("+1", buttonw.Opt{Fixed: true, OnClick: func() {
				cur := 0

				_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+1))
				add(1)()
			}}),
			buttonw.New("+10", buttonw.Opt{Fixed: true, OnClick: func() {
				cur := 0

				_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+10))
				add(10)()
			}}),
			buttonw.New("Reset", buttonw.Opt{Fixed: true, Flat: true, OnClick: func() {
				counter.SetText("0 clicks")
				d.flash("counter reset")
			}}),
			counter,
		),
	)

	return clicks
}

func (d *demo) inputsPage() rasm.Widget {
	booleans := booleanInputs()
	text := d.textInputs()

	numbers := section("Numbers", "Integer and float fields, scrubbable values, sliders, ranges and suffixes.",
		drow(
			number.New("Count", 5, number.Opt{Integer: true, OnChange: func(v float64) { d.flash("int → %.0f", v) }}),
			number.New("Size", 1.25, number.Opt{
				Suffix: " m", Precision: new(2),
				OnChange: func(v float64) { d.flash("size → %.2f m", v) },
			}),
			number.New("Angle", 45, number.Opt{
				Suffix: "°", Min: new(0.0), Max: new(360.0),
				Step: new(5.0),
			}),
		),
		drow(
			slider.New(
				"Factor",
				0.35,
				slider.Opt{OnChange: func(v float64) { d.flash("factor → %.2f", v) }},
			),
			slider.New("Range", 0, slider.Opt{Min: new(-1.0), Max: new(1.0), Step: new(0.05)}),
		),
	)

	vectors := section(
		"Vectors and composite fields",
		"VectorField groups N scrubbable numbers; the label/axis options are all optional.",
		vectorfield.New("Location", []float64{0, 0, 0}, vectorfield.Opt{
			Axes:     "XYZ",
			OnChange: func(v []float64) { d.flash("location → %.2f %.2f %.2f", v[0], v[1], v[2]) },
		}),
		vectorfield.New("Color", []float64{0.8, 0.4, 0.1}, vectorfield.Opt{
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

func booleanInputs() rasm.Widget {
	return section("Booleans", "Checkbox, Toggle and Decorator share CheckOpts; Toggle can carry an on/off icon.",
		fixedRow(
			checkbox.New("Checkbox", true, checkbox.Opt{}),
			checkbox.New("Off", false, checkbox.Opt{}),
			checkbox.New("Disabled", true, checkbox.Opt{Disabled: true}),
		),
		fixedRow(
			toggle.New("Toggle", true, toggle.Opt{}),
			toggle.New("Icon", false, toggle.Opt{Icon: icons.Locked(), IconOn: icons.Unlocked()}),
			toggle.New("Flat", true, toggle.Opt{Flat: true}),
			decorator.New(true, decorator.Opt{}),
			decorator.New(false, decorator.Opt{}),
		),
	)
}

func (d *demo) textInputs() rasm.Widget {
	echo := label.New("the live field echoes here", label.Opt{Muted: true})
	text := section("Text", "Single line, live, search, hotkey and multi-line. OnChange gets the typed string.",
		drow(
			text.New("Name", "Cube", text.Opt{OnChange: func(v string) {
				echo.SetText("name → " + v)
				d.flash("text name → %q", v)
			}}),
			text.New("Live", "", text.Opt{
				Weight: 2, Placeholder: "type…", Live: true,
				OnChange: func(v string) { echo.SetText("live → " + v) },
			}),
		),
		drow(
			search.New("", search.Opt{Weight: 2, Placeholder: "Search", OnChange: func(v string) {
				d.flash("search → %q", v)
			}}),
			hotkey.New("Shortcut", "Ctrl+S", hotkey.Opt{}),
		),
		echo,
		textarea.New("Multi-line text\nsecond line\nthird line", textarea.Opt{
			Rows:     4,
			OnChange: func(v string) { d.flash("textarea → %d bytes", len(v)) },
		}),
	)

	return text
}

func (d *demo) typedEvents() rasm.Widget {
	events := box.New(
		box.Opt{Spacing: new(4), Padding: 10, Events: true},
		label.New("Raw event inspector", label.Opt{Bold: true}),
		label.New(
			"Click, drag, wheel or press a key while this box has focus.",
			label.Opt{Muted: true},
		),
	)
	rasm.On(events, rasm.Handlers{
		Press: func(_ rasm.Widget, mods, button, x, y int) {
			d.flash("raw press · button %d · mods %d · local %d,%d", button, mods, x, y)
		},
		Motion: func(_ rasm.Widget, mods, x, y int) {
			d.flash("raw motion · mods %d · local %d,%d", mods, x, y)
		},
		Key: func(_ rasm.Widget, text, keysym string, mods int) {
			d.flash("raw key · %q · %s · mods %d", text, keysym, mods)
		},
		Wheel: func(_ rasm.Widget, delta float64, mods int) {
			d.flash("raw wheel · %.2f · mods %d", delta, mods)
		},
	})

	raw := section("Typed events", "Opt.Events turns on raw delivery; the handler receives typed Rasm events.", events)

	return raw
}

func (d *demo) choicesPage() rasm.Widget {
	items := []string{"Cube", "Camera", "Light", "Mesh"}
	marks := []icons.Icon{icons.MeshCube(), icons.CameraData(), icons.Light(), icons.MeshData()}
	dropdowns := section(
		"Dropdowns and enums",
		"Dropdown is a menu button; EnumRow is an inline radio group. Icons are parallel to items.",
		fixedRow(
			dropdown.New("Object", items, "Cube", dropdown.Opt{
				OnChange: func(v string) { d.flash("object → %s", v) },
			}),
			dropdown.New("With icons", items, "Camera", dropdown.Opt{
				Icons: marks, OnChange: func(v string) { d.flash("icon object → %s", v) },
			}),
			dropdown.New("Icon only", items, "Light", dropdown.Opt{
				IconOnly: true,
				Icons:    marks, Desc: "Icon-only dropdown",
			}),
		),
		drow(
			enum.New("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", enum.Opt{
				OnChange: func(v string) { d.flash("mode → %s", v) },
			}),
		),
		drow(
			enum.New("Axis", []string{"X", "Y", "Z"}, "Y", enum.Opt{Vertical: true}),
			enum.New("Snap", []string{"GRID", "VERTEX", "FACE"}, "VERTEX", enum.Opt{
				IconOnly: true,
				Fixed:    true, Icons: []icons.Icon{icons.SnapGrid(), icons.SnapVertex(), icons.SnapFace()},
			}),
		),
	)

	preview := swatch.New("Preview", rasm.Color3(0.25, 0.55, 0.95), swatch.Opt{})
	colors := section("Color", "Swatches open the full picker on click; circle, square and no-alpha are options.",
		fixedRow(
			swatch.New(
				"Circle",
				rasm.Color3(0.9, 0.35, 0.2),
				swatch.Opt{OnChange: func(c rasm.Color) {
					preview.SetColor([4]float32(c))
					d.flash("color → rgba(%.2f %.2f %.2f %.2f)", c[0], c[1], c[2], c[3])
				}},
			),
			swatch.New("Square", rasm.Color3(0.2, 0.8, 0.4), swatch.Opt{Picker: "square"}),
			swatch.New("No alpha", rasm.Color3(0.9, 0.75, 0.2), swatch.Opt{NoAlpha: true}),
			swatch.New("Picker", rasm.Color{0.4, 0.4, 0.95, 1}, swatch.Opt{}),
		),
		drow(label.New("preview →", label.Opt{Fixed: true, Muted: true}), preview),
	)

	return page("Selection widgets: dropdowns, enum rows and color fields.", dropdowns, colors)
}
