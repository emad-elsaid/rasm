// Tests for the panel class.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPanelInitAndMeasure(t *testing.T) {
	p := NewNode("panel")
	require.NotNil(t, p)
	body := PanelBody(p)
	require.NotNil(t, body)
	require.Equal(t, p, body.Parent)
	require.Equal(t, IRound(0.4*float32(Unit())), body.Padding)
	require.InDelta(t, 1.0, p.Value, 0)

	p.Text = "Header"
	PanelBody(p).Add(labelNode("content"))
	w, h := Natural(p, testRD)
	require.Greater(t, w, 0)
	require.Greater(t, h, panelHeaderH(p))
	require.True(t, panelIsPanel(p))
}

func TestPanelToggle(t *testing.T) {
	SetAnimations(false)
	defer SetAnimations(true)
	p := NewNode("panel")
	p.Text = "P"
	PanelBody(p).Add(labelNode("content"))
	root := NewNode("column")
	root.Add(p)
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 200
	_ = ctx

	Arrange(p, 0, 0, 200, 200, testRD)
	panelSetOpen(p, false)
	require.NotZero(t, p.Flags&NFCollapsed)
	require.InDelta(t, 0.0, p.Value, 0)
	Arrange(p, 0, 0, 200, 200, testRD)
	require.Zero(t, PanelBody(p).Flags&NFVisible)

	panelSetOpen(p, true)
	Arrange(p, 0, 0, 200, 200, testRD)
	require.NotZero(t, PanelBody(p).Flags&NFVisible)
	require.Zero(t, p.Flags&NFCollapsed)
	require.InDelta(t, 1.0, p.Value, 0)
	_, h := Natural(p, testRD)
	require.Greater(t, h, panelHeaderH(p))
}

func TestPanelDrawsBackdrop(t *testing.T) {
	r := drawRig(200, 120)
	p := NewNode("panel")
	p.Text = "Panel"
	PanelBody(p).Add(labelNode("body content"))
	root := NewNode("column")
	root.Add(p)
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 120
	root.X, root.Y, root.W, root.H = 0, 0, 200, 120
	ctx.Layout()
	require.Greater(t, p.H, 0)
	DrawTree(root, testRD)

	// the header is the theme's panel header color
	hp := pixel(r, p.X+p.W-20, p.Y+4)
	hc := RGBA(ActiveTheme().PanelHeader)
	require.InDelta(t, hc[0], float64((hp>>16)&0xFF)/255, 0.02, "header red")

	// the open body is the panel back color
	bp := pixel(r, p.X+10, p.Y+panelHeaderH(p)+10)
	bc := RGBA(ActiveTheme().PanelBack)
	require.InDelta(t, bc[0], float64((bp>>16)&0xFF)/255, 0.02, "body red")
}

func TestPanelDragReorders(t *testing.T) {
	root := NewNode("column")
	a, b := NewNode("panel"), NewNode("panel")
	a.Text, b.Text = "A", "B"
	root.Add(a)
	root.Add(b)
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 400
	ctx.Layout()
	require.Equal(t, a, root.Kids[0])

	a.DragMode = 1
	a.DragOrig = 0
	// drag A below B's middle
	panelDrag(a, &InputEvent{X: 10, Y: b.Y + b.H - 1})
	require.Equal(t, b, root.Kids[0])
	require.Equal(t, a, root.Kids[1])
	var from, to float64 = -1, -1
	ctx.Tap = func(e Event) {
		n, kind, ref, x, y := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = x
		_ = y
		if kind == EvMove {
			from, to = x, y
		}
	}
	panelRelease(a, &InputEvent{})
	require.Zero(t, a.DragMode)
	require.Equal(t, 0.0, from)
	require.Equal(t, 1.0, to)
}

func TestPanelIconCentersStayInTheHeader(t *testing.T) {
	// a panel far down the column must not draw its icons in the panel above
	p := NewNode("panel")
	p.Y = 260
	y := panelIconY(p)
	require.Greater(t, y, float32(p.Y))
	require.Less(t, y, float32(p.Y+panelHeaderH(p)))
}
