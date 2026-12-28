// SPDX-License-Identifier: GPL-3.0-or-later

// Package demoscene builds the widget tree shared by window demos.
package demoscene

import (
	"fmt"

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
	p1 := panel.New("First Panel", panel.Opt{})

	body := p1.Body
	body.Add(text.New("A label in the first panel", text.Opt{}))

	tabsWidget := tabs.New(nil, tabs.Opt{})

	tabsWidget.SetItems([]string{"Tab A", "Tab B"})

	pageA := column.New(column.Opt{})
	pageA.Add(text.New("page A content", text.Opt{}))

	pageB := column.New(column.Opt{})
	pageB.Add(text.New("page B content", text.Opt{}))
	tabsWidget.Add(pageA)
	tabsWidget.Add(pageB)
	body.Add(tabsWidget)

	sc := scroll.New(nil, scroll.Opt{})

	sc.SetHeight(3)

	tall := column.New(column.Opt{})
	for i := range 6 {
		tall.Add(text.New(fmt.Sprintf("scroll row %d", i+1), text.Opt{}))
	}

	sc.Add(tall)
	body.Add(sc)

	scene := Scene{Root: root, Panel: p1, Tabs: tabsWidget, Scroll: sc}
	scene.addButtons(body)
	scene.addValues(body)
	root.Add(p1)

	p2 := panel.New("Collapsed", panel.Opt{})

	p2.Collapsed = true
	p2.Body.Add(text.New("hidden body", text.Opt{}))
	root.Add(p2)

	sb := scrollbar.New(scrollbar.Opt{})

	sb.HeightUnits = 6

	sb.Value, sb.Factor = 0.25, 0.5

	root.Add(flex.New(flex.Opt{}, sb))

	scene.Collapsed, scene.Scrollbar = p2, sb

	return scene
}

func (scene *Scene) addButtons(body *panelbody.PanelBody) {
	btn := button.New("Button", button.Opt{})
	cb := checkbox.New("Check", true, checkbox.Opt{})
	tg := toggle.New("Toggle", true, toggle.Opt{})
	dec := decorator.New(true, decorator.Opt{})
	body.Add(flex.New(flex.Opt{}, btn, cb, tg, dec))

	pr := progress.New(0.6, progress.Opt{Text: "60%"})
	body.Add(pr)

	scene.Button, scene.Check, scene.Toggle = btn, cb, tg
	scene.Decorator, scene.Progress = dec, pr
}

func (scene *Scene) addValues(body *panelbody.PanelBody) {
	num := number.New("", 0, number.Opt{})
	num.SetMin(0)
	num.SetMax(100)

	num.Value = 42

	sl := slider.New("", 0, slider.Opt{})
	sl.SetMin(0)
	sl.SetMax(1)

	sl.Value = 0.4

	tx := textfield.New("", "", textfield.Opt{})

	tx.Text = "Type here"

	dd := dropdown.New("", nil, "", dropdown.Opt{})

	dd.Items = []string{"Choice"}

	sw := swatch.New("", colors.Color{}, swatch.Opt{})

	sw.SetLabel("Color")

	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}

	body.Add(flex.New(flex.Opt{}, num, sl, tx, dd))
	body.Add(flex.New(flex.Opt{}, sw))

	scene.Number, scene.Slider, scene.Text = num, sl, tx
	scene.Dropdown, scene.Swatch = dd, sw
}
