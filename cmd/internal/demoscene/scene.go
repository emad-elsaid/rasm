// SPDX-License-Identifier: GPL-3.0-or-later

// Package demoscene builds the widget tree shared by window demos.
package demoscene

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

// Scene holds the root and controls used for layout and pixel checks.
type Scene struct {
	Root             *kit.Column
	Panel, Collapsed *panel.Panel
	Tabs             *panel.Tabs
	Scroll           *kit.Scroll
	Button           *controls.Button
	Check            *controls.Checkbox
	Toggle           *controls.Toggle
	Decorator        *controls.Decorator
	Progress         *meter.Progress
	Number           *number.Number
	Slider           *number.Slider
	Text             *text.Text
	Dropdown         *menus.Dropdown
	Swatch           *colorpicker.Swatch
	Scrollbar        *kit.Scrollbar
}

// Build populates root with panels, tabs and scrollable controls.
func Build(root *kit.Column) Scene {
	p1 := panel.NewPanel("")
	p1.Text = "First Panel"
	body := p1.Body
	body.Add(kit.NewLabel("A label in the first panel"))

	tabs := panel.NewTabs()
	tabs.Items = []string{"Tab A", "Tab B"}
	pageA := kit.NewColumn()
	pageA.Add(kit.NewLabel("page A content"))
	pageB := kit.NewColumn()
	pageB.Add(kit.NewLabel("page B content"))
	tabs.Add(pageA)
	tabs.Add(pageB)
	body.Add(tabs)

	sc := kit.NewScroll()
	sc.Rows = 3

	tall := kit.NewColumn()
	for i := range 6 {
		tall.Add(kit.NewLabel(fmt.Sprintf("scroll row %d", i+1)))
	}
	sc.Add(tall)
	body.Add(sc)

	scene := Scene{Root: root, Panel: p1, Tabs: tabs, Scroll: sc}
	scene.addButtons(body)
	scene.addValues(body)
	root.Add(p1)

	p2 := panel.NewPanel("")
	p2.Text = "Collapsed"
	p2.Collapsed = true
	p2.Body.Add(kit.NewLabel("hidden body"))
	root.Add(p2)

	sb := kit.NewScrollbar()
	sb.HeightUnits = 6
	sb.Weight = 0 // natural width in the row
	sb.Value, sb.Factor = 0.25, 0.5
	row := kit.NewRow()
	row.Add(sb)
	root.Add(row)
	scene.Collapsed, scene.Scrollbar = p2, sb

	return scene
}

func (scene *Scene) addButtons(body *panel.Content) {
	leafRow := kit.NewRow()
	btn := controls.NewButton("Button")
	btn.Weight = 0

	cb := controls.NewCheckbox("Check", true)
	cb.Weight = 0

	tg := controls.NewToggle("Toggle", true)
	tg.Weight = 0

	dec := controls.NewDecorator(true)
	dec.Weight = 0

	leafRow.Add(btn)
	leafRow.Add(cb)
	leafRow.Add(tg)
	leafRow.Add(dec)
	body.Add(leafRow)

	pr := meter.NewProgress(0.6)
	pr.Text = "60%"
	body.Add(pr)
	scene.Button, scene.Check, scene.Toggle = btn, cb, tg
	scene.Decorator, scene.Progress = dec, pr
}

func (scene *Scene) addValues(body *panel.Content) {
	valueRow := kit.NewRow()
	num := number.NewNumber()
	num.SetMin(0)
	num.SetMax(100)
	num.Value = 42
	num.Weight = 0

	sl := number.NewSlider()
	sl.SetMin(0)
	sl.SetMax(1)
	sl.Value = 0.4
	sl.Weight = 0

	tx := text.NewText()
	tx.Text = "Type here"
	tx.Weight = 0
	dd := menus.NewEmptyDropdown()
	dd.Items = []string{"Choice"}
	dd.Weight = 0

	sw := colorpicker.NewSwatch()
	sw.Label = "Color"
	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}
	sw.Weight = 0

	valueRow.Add(num)
	valueRow.Add(sl)
	valueRow.Add(tx)
	valueRow.Add(dd)
	body.Add(valueRow)

	swRow := kit.NewRow()
	swRow.Add(sw)
	body.Add(swRow)

	scene.Number, scene.Slider, scene.Text = num, sl, tx
	scene.Dropdown, scene.Swatch = dd, sw
}
