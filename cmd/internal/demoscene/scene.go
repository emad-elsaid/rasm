// SPDX-License-Identifier: GPL-3.0-or-later

// Package demoscene builds the widget tree shared by window demos.
package demoscene

import (
	"fmt"

	"github.com/emad-elsaid/rasm/widgets/panelbody"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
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
	Text             *text.Text
	Dropdown         *dropdown.Dropdown
	Swatch           *swatch.Swatch
	Scrollbar        *scrollbar.Scrollbar
}

// Build populates root with panels, tabs and scrollable controls.
func Build(root *column.Column) Scene {
	p1 := panel.New("", panel.Opt{})

	p1.Text = "First Panel"

	body := p1.Body
	body.Add(label.New("A label in the first panel", label.Opt{}))

	tabsWidget := tabs.New(nil, tabs.Opt{})

	tabsWidget.Items = []string{"Tab A", "Tab B"}

	pageA := column.New(column.Opt{})
	pageA.Add(label.New("page A content", label.Opt{}))

	pageB := column.New(column.Opt{})
	pageB.Add(label.New("page B content", label.Opt{}))
	tabsWidget.Add(pageA)
	tabsWidget.Add(pageB)
	body.Add(tabsWidget)

	sc := scroll.New(nil, scroll.Opt{})

	sc.SetHeight(3)

	tall := column.New(column.Opt{})
	for i := range 6 {
		tall.Add(label.New(fmt.Sprintf("scroll row %d", i+1), label.Opt{}))
	}

	sc.Add(tall)
	body.Add(sc)

	scene := Scene{Root: root, Panel: p1, Tabs: tabsWidget, Scroll: sc}
	scene.addButtons(body)
	scene.addValues(body)
	root.Add(p1)

	p2 := panel.New("", panel.Opt{})

	p2.Text = "Collapsed"
	p2.Collapsed = true
	p2.Body.Add(label.New("hidden body", label.Opt{}))
	root.Add(p2)

	sb := scrollbar.New(scrollbar.Opt{})

	sb.HeightUnits = 6
	sb.Weight = 0 // natural width in the row
	sb.Value, sb.Factor = 0.25, 0.5

	line := row.New(row.Opt{})
	line.Add(sb)
	root.Add(line)

	scene.Collapsed, scene.Scrollbar = p2, sb

	return scene
}

func (scene *Scene) addButtons(body *panelbody.PanelBody) {
	leafRow := row.New(row.Opt{})
	btn := button.New("Button", button.Opt{})

	btn.Weight = 0

	cb := checkbox.New("Check", true, checkbox.Opt{})

	cb.Weight = 0

	tg := toggle.New("Toggle", true, toggle.Opt{})

	tg.Weight = 0

	dec := decorator.New(true, decorator.Opt{})

	dec.Weight = 0

	leafRow.Add(btn)
	leafRow.Add(cb)
	leafRow.Add(tg)
	leafRow.Add(dec)
	body.Add(leafRow)

	pr := progress.New(0.6, progress.Opt{})

	pr.Text = "60%"
	body.Add(pr)

	scene.Button, scene.Check, scene.Toggle = btn, cb, tg
	scene.Decorator, scene.Progress = dec, pr
}

func (scene *Scene) addValues(body *panelbody.PanelBody) {
	valueRow := row.New(row.Opt{})
	num := number.New("", 0, number.Opt{})
	num.SetMin(0)
	num.SetMax(100)

	num.Value = 42
	num.Weight = 0

	sl := slider.New("", 0, slider.Opt{})
	sl.SetMin(0)
	sl.SetMax(1)

	sl.Value = 0.4
	sl.Weight = 0

	tx := text.New("", "", text.Opt{})

	tx.Text = "Type here"
	tx.Weight = 0

	dd := dropdown.New("", nil, "", dropdown.Opt{})

	dd.Items = []string{"Choice"}
	dd.Weight = 0

	sw := swatch.New("", rasm.Color{}, swatch.Opt{})

	sw.Label = "Color"
	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}
	sw.Weight = 0

	valueRow.Add(num)
	valueRow.Add(sl)
	valueRow.Add(tx)
	valueRow.Add(dd)
	body.Add(valueRow)

	swRow := row.New(row.Opt{})
	swRow.Add(sw)
	body.Add(swRow)

	scene.Number, scene.Slider, scene.Text = num, sl, tx
	scene.Dropdown, scene.Swatch = dd, sw
}
