// Kit demo: a real node tree rendered through Context.Render, for
// visual verification of the panel/tabs/scroll classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"os"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/leaf"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/number"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/picker"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func label(text string) *kit.Node {
	n := kit.NewNode("label")
	n.Text = text
	return n
}

func main() {
	const W, H = 480, 360
	r := gpu.NewRaster(W, H)
	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	kit.SetAnimations(false)

	p1 := kit.NewNode("panel")
	p1.Text = "First Panel"
	body := p1.Ext.(*kit.Node)
	body.Add(label("A label in the first panel"))

	tabs := kit.NewNode("tabs")
	tabs.Items.V = []string{"Tab A", "Tab B"}
	pageA := kit.NewNode("column")
	pageA.Add(label("page A content"))
	pageB := kit.NewNode("column")
	pageB.Add(label("page B content"))
	tabs.Add(pageA)
	tabs.Add(pageB)
	body.Add(tabs)

	sc := kit.NewNode("scroll")
	sc.Rows = 3
	tall := kit.NewNode("column")
	for i := 0; i < 6; i++ {
		tall.Add(label(fmt.Sprintf("scroll row %d", i+1)))
	}
	sc.Add(tall)
	body.Add(sc)

	leafRow := kit.NewNode("row")
	btn := kit.NewNode("button")
	btn.Text = "Button"
	btn.Weight = 0
	cb := kit.NewNode("checkbox")
	cb.Label = "Check"
	cb.Value = 1
	cb.Weight = 0
	tg := kit.NewNode("toggle")
	tg.Label = "Toggle"
	tg.Value = 1
	tg.Weight = 0
	dec := kit.NewNode("decorator")
	dec.Value = 1
	dec.Weight = 0
	leafRow.Add(btn)
	leafRow.Add(cb)
	leafRow.Add(tg)
	leafRow.Add(dec)
	body.Add(leafRow)

	pr := kit.NewNode("progress")
	pr.Factor = 0.6
	pr.Text = "60%"
	body.Add(pr)

	valueRow := kit.NewNode("row")
	num := kit.NewNode("number")
	num.SetMin(0)
	num.SetMax(100)
	num.Value = 42
	num.Weight = 0
	sl := kit.NewNode("slider")
	sl.SetMin(0)
	sl.SetMax(1)
	sl.Value = 0.4
	sl.Weight = 0
	tx := kit.NewNode("text")
	tx.Text = "Type here"
	tx.Weight = 0
	dd := kit.NewNode("dropdown")
	dd.Items.V = []string{"Choice"}
	dd.Weight = 0
	sw := kit.NewNode("swatch")
	sw.Label = "Color"
	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}
	sw.Weight = 0
	valueRow.Add(num)
	valueRow.Add(sl)
	valueRow.Add(tx)
	valueRow.Add(dd)
	body.Add(valueRow)
	swRow := kit.NewNode("row")
	swRow.Add(sw)
	body.Add(swRow)
	root.Add(p1)

	p2 := kit.NewNode("panel")
	p2.Text = "Collapsed"
	p2.Flags |= kit.NFCollapsed
	p2.Ext.(*kit.Node).Add(label("hidden body"))
	root.Add(p2)

	sb := kit.NewNode("scrollbar")
	sb.HeightUnits = 6
	sb.Weight = 0 // natural width in the row
	sb.Value, sb.Factor = 0.25, 0.5
	row := kit.NewNode("row")
	row.Add(sb)
	root.Add(row)

	ctx.Render(r, W, H, true)
	fmt.Printf("panel1=%d,%d,%d,%d panel2=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d sb=%d,%d,%d,%d\n",
		p1.X, p1.Y, p1.W, p1.H, p2.X, p2.Y, p2.W, p2.H,
		tabs.X, tabs.Y, tabs.W, tabs.H, sc.X, sc.Y, sc.W, sc.H, sb.X, sb.Y, sb.W, sb.H)
	fmt.Printf("button=%d,%d,%d,%d check=%d,%d,%d,%d toggle=%d,%d,%d,%d dec=%d,%d,%d,%d progress=%d,%d,%d,%d\n",
		btn.X, btn.Y, btn.W, btn.H, cb.X, cb.Y, cb.W, cb.H, tg.X, tg.Y, tg.W, tg.H,
		dec.X, dec.Y, dec.W, dec.H, pr.X, pr.Y, pr.W, pr.H)
	fmt.Printf("number=%d,%d,%d,%d slider=%d,%d,%d,%d text=%d,%d,%d,%d dropdown=%d,%d,%d,%d swatch=%d,%d,%d,%d\n",
		num.X, num.Y, num.W, num.H, sl.X, sl.Y, sl.W, sl.H, tx.X, tx.Y, tx.W, tx.H,
		dd.X, dd.Y, dd.W, dd.H, sw.X, sw.Y, sw.W, sw.H)
	img := r.Image()
	f, err := os.Create("/tmp/opencode/kit-demo.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
	fmt.Println("wrote /tmp/opencode/kit-demo.png")
}
