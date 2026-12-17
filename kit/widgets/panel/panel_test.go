// Tests for the panel and tabs classes.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package panel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/stretchr/testify/require"
)

func TestPanelInitAndMeasure(t *testing.T) {
	p := NewPanel("")
	require.NotNil(t, p)
	body := p.Body
	require.NotNil(t, body)
	require.Same(t, &p.Base, body.Parent)
	require.Equal(t, kit.IRound(0.4*float32(testRD.Unit())), body.Padding)

	p.Text = "Header"
	first, second := labelNode("first"), labelNode("second")
	body.Add(first)
	body.Add(second)
	w, h := kit.Natural(p, testRD)
	require.Greater(t, w, 0)
	kit.Arrange(p, 0, 0, w, h, testRD)
	require.Equal(t, 5, second.Y-first.Y-first.H)
	require.Equal(t, h, second.Y+second.H+body.Padding)
	require.True(t, kit.Is[*Panel](p))
}

func TestPanelToggle(t *testing.T) {
	kit.SetAnimations(false)
	defer kit.SetAnimations(true)
	p := NewPanel("P")
	p.Body.Add(labelNode("content"))
	root := kit.NewColumn().BaseWidget()
	root.Add(p)
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 200, 200
	_ = ctx

	kit.Arrange(p, 0, 0, 200, 200, testRD)
	panelSetOpen(p, false)
	require.True(t, p.Collapsed)
	kit.Arrange(p, 0, 0, 200, 200, testRD)
	require.Zero(t, p.Body.Visible())

	panelSetOpen(p, true)
	kit.Arrange(p, 0, 0, 200, 200, testRD)
	require.NotZero(t, p.Body.Visible())
	require.False(t, p.Collapsed)
	_, h := kit.Natural(p, testRD)
	require.Greater(t, h, panelHeaderH(p))
}

func TestPanelDrawsBackdrop(t *testing.T) {
	r := drawRig(200, 120)
	p := NewPanel("Panel")
	p.Body.Add(labelNode("body content"))
	root := kit.NewColumn().BaseWidget()
	root.Add(p)
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 200, 120
	root.X, root.Y, root.W, root.H = 0, 0, 200, 120
	ctx.Layout()
	require.Greater(t, p.H, 0)
	kit.DrawTree(root, testRD)

	// the header is the theme's panel header color
	hp := pixel(r, p.X+p.W-20, p.Y+4)
	hc := kit.RGBA(testRD.ThemeSnapshot().PanelHeader)
	require.InDelta(t, hc[0], float64((hp>>16)&0xFF)/255, 0.02, "header red")

	// the open body is the panel back color
	bp := pixel(r, p.X+10, p.Y+panelHeaderH(p)+10)
	bc := kit.RGBA(testRD.ThemeSnapshot().PanelBack)
	require.InDelta(t, bc[0], float64((bp>>16)&0xFF)/255, 0.02, "body red")
}

func TestPanelDragReorders(t *testing.T) {
	root := kit.NewColumn().BaseWidget()
	a, b := NewPanel("A"), NewPanel("kit.B")
	root.Add(a)
	root.Add(b)
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 200, 400
	ctx.Layout()
	require.Same(t, &a.Base, root.Kids[0])

	a.DragMode = 1
	a.dragOrig = 0
	// drag A below B's middle
	a.Drag(&kit.InputEvent{X: 10, Y: b.Y + b.H - 1})
	require.Same(t, &b.Base, root.Kids[0])
	require.Same(t, &a.Base, root.Kids[1])
	from, to := -1, -1
	ctx.Tap = func(e kit.Event) {
		if m, ok := e.(kit.MoveEvent); ok {
			from, to = m.From, m.To
		}
	}
	a.Release(nil)
	require.Zero(t, a.DragMode)
	require.Equal(t, 0, from)
	require.Equal(t, 1, to)
}

func TestPanelIconCentersStayInTheHeader(t *testing.T) {
	// a panel far down the column must not draw its icons in the panel above
	p := NewPanel("")
	p.Y = 260
	y := panelIconY(p)
	require.Greater(t, y, float32(p.Y))
	require.Less(t, y, float32(p.Y+panelHeaderH(p)))
}

var testRD = kit.NewRenderer()

func labelNode(text string) *kit.Base {
	return kit.NewLabel(text).BaseWidget()
}

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
