// SPDX-License-Identifier: GPL-3.0-or-later

// Package demoscene builds the widget tree shared by window demos.
package demoscene

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/panelbody"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

// Scene holds the root and controls used for layout and pixel checks.
type Scene struct {
	Root             *column.Column
	Panel, Collapsed *panel.Panel
	Tabs             *tabs.Tabs
	Scroll           *scroll.Scroll
	Button           *button.Button
	Check            *checkbox.Checkbox
	Toggle           *toggle.Toggle
	Decorator        *decorator.Decorator
	Progress         *progress.Progress
	Number           *number.Number
	Slider           *slider.Slider
	Text             *textfield.TextField
	Dropdown         *dropdown.Dropdown
	Swatch           *swatch.Swatch
	Scrollbar        *scrollbar.Scrollbar
}

// Build populates root with panels, tabs and scrollable controls.
func Build(root *column.Column) Scene {
	p1 := rasm.Init(&panel.Panel{Title: "First Panel"})

	body := &p1.Body
	body.Add(rasm.Init(&text.Text{Text: "A label in the first panel"}))

	tabsWidget := rasm.Init(&tabs.Tabs{})

	tabsWidget.SetItems([]string{"Tab A", "Tab B"})

	pageA := rasm.Init(&column.Column{})
	pageA.Add(rasm.Init(&text.Text{Text: "page A content"}))

	pageB := rasm.Init(&column.Column{})
	pageB.Add(rasm.Init(&text.Text{Text: "page B content"}))
	tabsWidget.Add(pageA)
	tabsWidget.Add(pageB)
	body.Add(tabsWidget)

	sc := rasm.Init(&scroll.Scroll{})

	sc.SetHeight(3)

	tall := rasm.Init(&column.Column{})
	for i := range 6 {
		tall.Add(rasm.Init(&text.Text{Text: fmt.Sprintf("scroll row %d", i+1)}))
	}

	sc.Add(tall)
	body.Add(sc)

	scene := Scene{Root: root, Panel: p1, Tabs: tabsWidget, Scroll: sc}
	scene.addButtons(body)
	scene.addValues(body)
	root.Add(p1)

	p2 := rasm.Init(&panel.Panel{Title: "Collapsed"})

	p2.Collapsed = true
	p2.Body.Add(rasm.Init(&text.Text{Text: "hidden body"}))
	root.Add(p2)

	sb := rasm.Init(&scrollbar.Scrollbar{})

	sb.HeightUnits = 6

	sb.Value, sb.Factor = 0.25, 0.5

	root.Add(rasm.Init(&flex.Flex{Content: []rasm.Widget{sb}}))

	scene.Collapsed, scene.Scrollbar = p2, sb

	return scene
}

func (scene *Scene) addButtons(body *panelbody.PanelBody) {
	btn := rasm.Init(&button.Button{Caption: text.Text{Text: "Button"}})
	cb := rasm.Init(&checkbox.Checkbox{Label: "Check", Value: 1})
	tg := rasm.Init(&toggle.Toggle{Label: "Toggle", Value: 1})
	dec := rasm.Init(&decorator.Decorator{Value: 1})
	body.Add(rasm.Init(&flex.Flex{Content: []rasm.Widget{btn, cb, tg, dec}}))

	pr := rasm.Init(&progress.Progress{Factor: 0.6, Text: "60%"})
	body.Add(pr)

	scene.Button, scene.Check, scene.Toggle = btn, cb, tg
	scene.Decorator, scene.Progress = dec, pr
}

func (scene *Scene) addValues(body *panelbody.PanelBody) {
	num := rasm.Init(&number.Number{})
	num.SetMin(0)
	num.SetMax(100)

	num.Value = 42

	sl := rasm.Init(&slider.Slider{})
	sl.SetMin(0)
	sl.SetMax(1)

	sl.Value = 0.4

	tx := rasm.Init(&textfield.TextField{})

	tx.Text = "Type here"

	dd := rasm.Init(&dropdown.Dropdown{})

	dd.Items = []string{"Choice"}

	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{}})

	sw.SetLabel("Color")

	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}

	body.Add(rasm.Init(&flex.Flex{Content: []rasm.Widget{num, sl, tx, dd}}))
	body.Add(rasm.Init(&flex.Flex{Content: []rasm.Widget{sw}}))

	scene.Number, scene.Slider, scene.Text = num, sl, tx
	scene.Dropdown, scene.Swatch = dd, sw
}
