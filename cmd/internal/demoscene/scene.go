// SPDX-License-Identifier: GPL-3.0-or-later

// Package demoscene builds the widget tree shared by window demos.
package demoscene

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"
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
	Root, Panel, Tabs, Scroll                  *kit.Node
	Button, Check, Toggle, Decorator, Progress *kit.Node
	Number, Slider, Text, Dropdown, Swatch     *kit.Node
	Collapsed, Scrollbar                       *kit.Node
}

// Build populates root with panels, tabs and scrollable controls.
func Build(root *kit.Node) Scene {
	p1 := panel.NewPanel().BaseWidget()
	p1.Text = "First Panel"
	body := p1.Body
	body.Add(demoutil.Label("A label in the first panel"))

	tabs := panel.NewTabs().BaseWidget()
	tabs.Items.V = []string{"Tab A", "Tab B"}
	pageA := kit.NewColumn().BaseWidget()
	pageA.Add(demoutil.Label("page A content"))
	pageB := kit.NewColumn().BaseWidget()
	pageB.Add(demoutil.Label("page B content"))
	tabs.Add(pageA)
	tabs.Add(pageB)
	body.Add(tabs)

	sc := kit.NewScroll().BaseWidget()
	sc.Rows = 3

	tall := kit.NewColumn().BaseWidget()
	for i := range 6 {
		tall.Add(demoutil.Label(fmt.Sprintf("scroll row %d", i+1)))
	}
	sc.Add(tall)
	body.Add(sc)

	scene := Scene{Root: root, Panel: p1, Tabs: tabs, Scroll: sc}
	scene.addButtons(body)
	scene.addValues(body)
	root.Add(p1)

	p2 := panel.NewPanel().BaseWidget()
	p2.Text = "Collapsed"
	p2.Flags |= kit.NFCollapsed
	p2.Body.Add(demoutil.Label("hidden body"))
	root.Add(p2)

	sb := kit.NewScrollbar().BaseWidget()
	sb.HeightUnits = 6
	sb.Weight = 0 // natural width in the row
	sb.Value, sb.Factor = 0.25, 0.5
	row := kit.NewRow().BaseWidget()
	row.Add(sb)
	root.Add(row)
	scene.Collapsed, scene.Scrollbar = p2, sb

	return scene
}

func (scene *Scene) addButtons(body *kit.Node) {
	leafRow := kit.NewRow().BaseWidget()
	btn := controls.NewButton().BaseWidget()
	btn.Text = "Button"
	btn.Weight = 0

	cb := controls.NewCheckbox().BaseWidget()
	cb.Label = "Check"
	cb.Value = 1
	cb.Weight = 0

	tg := controls.NewToggle().BaseWidget()
	tg.Label = "Toggle"
	tg.Value = 1
	tg.Weight = 0

	dec := controls.NewDecorator().BaseWidget()
	dec.Value = 1
	dec.Weight = 0

	leafRow.Add(btn)
	leafRow.Add(cb)
	leafRow.Add(tg)
	leafRow.Add(dec)
	body.Add(leafRow)

	pr := meter.NewProgress().BaseWidget()
	pr.Factor = 0.6
	pr.Text = "60%"
	body.Add(pr)
	scene.Button, scene.Check, scene.Toggle = btn, cb, tg
	scene.Decorator, scene.Progress = dec, pr
}

func (scene *Scene) addValues(body *kit.Node) {
	valueRow := kit.NewRow().BaseWidget()
	num := number.NewNumber().BaseWidget()
	num.SetMin(0)
	num.SetMax(100)
	num.Value = 42
	num.Weight = 0

	sl := number.NewSlider().BaseWidget()
	sl.SetMin(0)
	sl.SetMax(1)
	sl.Value = 0.4
	sl.Weight = 0

	tx := text.NewText().BaseWidget()
	tx.Text = "Type here"
	tx.Weight = 0
	dd := menus.NewDropdown().BaseWidget()
	dd.Items.V = []string{"Choice"}
	dd.Weight = 0

	sw := colorpicker.NewSwatch().BaseWidget()
	sw.Label = "Color"
	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}
	sw.Weight = 0

	valueRow.Add(num)
	valueRow.Add(sl)
	valueRow.Add(tx)
	valueRow.Add(dd)
	body.Add(valueRow)

	swRow := kit.NewRow().BaseWidget()
	swRow.Add(sw)
	body.Add(swRow)

	scene.Number, scene.Slider, scene.Text = num, sl, tx
	scene.Dropdown, scene.Swatch = dd, sw
}
