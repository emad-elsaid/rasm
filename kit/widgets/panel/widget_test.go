// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/stretchr/testify/require"
)

func TestPanel_Measure(t *testing.T) {
	p := New("", Opt{})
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

func TestPanel_Toggle(t *testing.T) {
	kit.SetAnimations(false)
	defer kit.SetAnimations(true)
	p := New("P", Opt{})
	p.Body.Add(labelNode("content"))
	root := column.New(column.Opt{}).BaseWidget()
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

func TestPanel_Draw(t *testing.T) {
	t.Run("PanelDrawsBackdrop", func(t *testing.T) {
		r := drawRig(200, 120)
		p := New("Panel", Opt{})
		p.Body.Add(labelNode("body content"))
		root := column.New(column.Opt{}).BaseWidget()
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
	})

	t.Run("PanelRenderGoldenNonDrag", func(t *testing.T) {
		mode := kit.TextMode()
		kit.SetTextMode(0)
		t.Cleanup(func() { kit.SetTextMode(mode) })

		root := column.New(column.Opt{}).BaseWidget()

		for _, s := range []string{"Alpha", "Beta", "Gamma"} {
			p := New(s, Opt{})
			p.Body.Add(labelNode(s + " body"))
			root.Add(p)
		}
		ctx := kit.NewContext(root)
		t.Cleanup(ctx.Free)
		ctx.WinW, ctx.WinH = 240, 320
		img := gpu.NewRaster(240, 320)
		ctx.Render(img, 240, 320, true)

		h := sha256.New()

		var buf [4]byte
		for _, px := range img.Pixels() {
			binary.LittleEndian.PutUint32(buf[:], px)
			h.Write(buf[:])
		}
		got := fmt.Sprintf("%x", h.Sum(nil))
		require.Equal(t, "4cf1676cc3f626f3aa99f7c22ef89a3e0d3c497c5939b948ab9e2d314c0114a7", got)
	})
}

func TestPanel_Drag(t *testing.T) {
	t.Run("PanelDragReorders", func(t *testing.T) {
		root := column.New(column.Opt{}).BaseWidget()
		a, b := New("A", Opt{}), New("B", Opt{})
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
	})

	t.Run("PanelDragAncestorDetachDropsLift", func(t *testing.T) {
		kit.SetAnimations(false)
		t.Cleanup(func() { kit.SetAnimations(true) })
		outer, inner := column.New(column.Opt{}).BaseWidget(), column.New(column.Opt{}).BaseWidget()
		a := New("A", Opt{})
		a.Body.Add(labelNode("content"))
		inner.Add(a)
		outer.Add(inner)
		ctx := kit.NewContext(outer)
		t.Cleanup(ctx.Free)
		ctx.WinW, ctx.WinH = 240, 400
		ctx.Layout()

		gripX := a.X + a.W - panelGripW(a)/2
		gripY := a.Y + panelHeaderH(a)/2
		ctx.Press(gripX, gripY, 0)
		ctx.Motion(gripX, gripY+20, 0)
		require.Same(t, &a.Base, ctx.DragLift)

		outer.Remove(inner) // the float's ancestor left the tree
		require.Nil(t, ctx.DragLift)
	})

	t.Run("PanelDragEscapeRestoresOrder", func(t *testing.T) {
		r := newDragRig(t)
		var moves int
		r.ctx.Tap = func(e kit.Event) {
			if _, ok := e.(kit.MoveEvent); ok {
				moves++
			}
		}
		r.press(t, r.a)
		y := r.b.Y + r.b.H/2 + 2
		r.ctx.Motion(r.gripX, y, 0)
		require.Same(t, &r.b.Base, r.root.Kids[0])
		r.ctx.Key("", "Escape", 0)
		require.Same(t, &r.a.Base, r.root.Kids[0])
		require.Zero(t, r.a.DragMode)
		require.Nil(t, r.ctx.DragLift)
		r.ctx.Release(r.gripX, y, 0)
		require.Same(t, &r.a.Base, r.root.Kids[0])
		require.Zero(t, moves, "a cancelled drag emits no EvMove")
	})

	t.Run("PanelDragSecondTouchCancels", func(t *testing.T) {
		r := newDragRig(t)
		var moves int
		r.ctx.Tap = func(e kit.Event) {
			if _, ok := e.(kit.MoveEvent); ok {
				moves++
			}
		}
		r.ctx.Touch(1, kit.TouchDown, float32(r.gripX), float32(r.gripAY), 1000, 0)
		require.Same(t, &r.a.Base, r.ctx.Grab)
		r.ctx.Touch(1, kit.TouchMove, float32(r.gripX), float32(r.b.Y+r.b.H/2+2), 1010, 0)
		require.Same(t, &r.b.Base, r.root.Kids[0])

		r.ctx.Touch(2, kit.TouchDown, float32(r.gripX), float32(r.gripAY+40), 1020, 0)
		require.Same(t, &r.a.Base, r.root.Kids[0], "the second finger cancels the drag")
		require.Zero(t, r.a.DragMode)
		require.Nil(t, r.ctx.DragLift)
		require.Zero(t, moves)
	})

	t.Run("PanelDragCursorReverts", func(t *testing.T) {
		r := newDragRig(t)
		r.ctx.Motion(r.gripX, r.gripAY, 0)
		require.Equal(t, kit.CursorMove, r.ctx.Cursor)
		r.ctx.Press(r.gripX, r.gripAY, 0)
		r.ctx.Motion(r.gripX, r.gripAY+60, 0)
		require.Equal(t, kit.CursorMove, r.ctx.Cursor)
		r.ctx.Release(r.a.X+10, r.a.Y+panelHeaderH(r.a)+10, 0)
		require.Equal(t, kit.CursorDefault, r.ctx.Cursor)
	})
}

func TestPanelHeaderH(t *testing.T) {
	t.Run("PanelIconCentersStayInTheHeader", func(t *testing.T) {
		// a panel far down the column must not draw its icons in the panel above
		p := New("", Opt{})
		p.Y = 260
		y := panelIconY(p)
		require.Greater(t, y, float32(p.Y))
		require.Less(t, y, float32(p.Y+panelHeaderH(p)))
	})

	t.Run("PanelSubGripAndBodyDoNotDrag", func(t *testing.T) {
		kit.SetAnimations(false)
		t.Cleanup(func() { kit.SetAnimations(true) })
		root := column.New(column.Opt{}).BaseWidget()
		parent := New("Parent", Opt{})
		sub := New("Sub", Opt{})
		sub.Body.Add(labelNode("sub body"))
		parent.Body.Add(sub)
		root.Add(parent)
		ctx := kit.NewContext(root)
		t.Cleanup(ctx.Free)
		ctx.WinW, ctx.WinH = 240, 320
		ctx.Layout()

		// a sub-panel has no grip: a right-edge header press toggles, never floats
		x, y := sub.X+sub.W-2, sub.Y+panelHeaderH(sub)/2
		ctx.Press(x, y, 0)
		require.Zero(t, sub.DragMode)
		require.Nil(t, ctx.DragLift)
		ctx.Motion(x, y+40, 0)
		require.Zero(t, sub.DragMode)
		require.Nil(t, ctx.DragLift)
		ctx.Release(x, y+40, 0)

		// a header press away from the grip toggles, never floats
		ctx.Press(parent.X+parent.W/2, parent.Y+panelHeaderH(parent)/2, 0)
		require.Zero(t, parent.DragMode)
		require.Nil(t, ctx.DragLift)
		ctx.Release(parent.X+parent.W/2, parent.Y+panelHeaderH(parent)/2, 0)

		// a body press reaches the body, not the panel's drag
		bx, by := parent.X+5, parent.Y+parent.H-5
		ctx.Press(bx, by, 0)
		require.Zero(t, parent.DragMode)
		require.Nil(t, ctx.DragLift)
		ctx.Release(bx, by, 0)
	})
}

var testRD = kit.NewRenderer()

func labelNode(text string) *kit.Base {
	return label.New(text, label.Opt{}).BaseWidget()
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

func init() {
	a11y.Install()
}

func a11yRig() (*kit.Context, *kit.Base) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func a11yByRole(t *testing.T, nodes []kit.A11yNode, role uint16) kit.A11yNode {
	t.Helper()

	for _, n := range nodes {
		if n.Role == role {
			return n
		}
	}
	t.Fatalf("no accessibility node with role %d", role)

	return kit.A11yNode{}
}

func TestPanel_A11yDo(t *testing.T) {
	ctx, root := a11yRig()
	p := New("", Opt{})
	root.Add(p)

	nodes, _ := a11y.Tree(ctx, "")
	an := a11yByRole(t, nodes, kit.RoleGroup)
	require.NotZero(t, an.Flags&kit.A11yExpandable)
	require.NotZero(t, an.Flags&kit.A11yExpanded)

	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: an.ID, Action: kit.A11yCollapse}))
	nodes, _ = a11y.Tree(ctx, "")
	an = a11yByRole(t, nodes, kit.RoleGroup)
	require.True(t, p.Collapsed)
	require.Zero(t, an.Flags&kit.A11yExpanded)

	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: an.ID, Action: kit.A11yExpand}))
	require.False(t, p.Collapsed)
}

type dragRig struct {
	ctx        *kit.Context
	root       *kit.Base
	a, b       *Panel
	horizontal bool
	gripX      int
	gripAY     int
	gripBY     int
}

func newDragRig(t *testing.T) *dragRig {
	return newDragRigIn(t, "column")
}

func newDragRigIn(t *testing.T, parent string) *dragRig {
	t.Helper()
	kit.SetAnimations(false)
	t.Cleanup(func() { kit.SetAnimations(true) })
	root := newParent(parent)
	a, b := New("A", Opt{}), New("B", Opt{})
	a.Body.Add(labelNode("A body content"))

	for range 5 {
		b.Body.Add(labelNode("B body content"))
	}
	root.Add(a)
	root.Add(b)
	ctx := kit.NewContext(root)
	t.Cleanup(ctx.Free)
	ctx.WinW, ctx.WinH = 240, 400
	ctx.Layout()
	require.Greater(t, a.H, 0)
	require.Greater(t, b.H, 0)

	return &dragRig{
		ctx: ctx, root: root, a: a, b: b,
		horizontal: kit.IsHorizontalStack(root),
		gripX:      grip(a).X,
		gripAY:     grip(a).Y,
		gripBY:     grip(b).Y,
	}
}

// grip is the press point on a panel's header grip.
func grip(n *Panel) dragPoint {
	return dragPoint{X: n.X + n.W - panelGripW(n)/2, Y: n.Y + panelHeaderH(n)/2}
}

// past is a pointer place beyond n's midpoint on the parent's stack axis.
func (r *dragRig) past(n *Panel) dragPoint {
	p := grip(n)
	if r.horizontal {
		p.X = n.X + n.W/2 + 2
	} else {
		p.Y = n.Y + n.H/2 + 2
	}

	return p
}

// before is a pointer place before n's midpoint on the parent's stack axis.
func (r *dragRig) before(n *Panel) dragPoint {
	p := grip(n)
	if r.horizontal {
		p.X = n.X + n.W/2 - 2
	} else {
		p.Y = n.Y + n.H/2 - 2
	}

	return p
}

func (r *dragRig) press(t *testing.T, n *Panel) {
	t.Helper()
	p := grip(n)
	r.ctx.Press(p.X, p.Y, 0)
	require.Equal(t, r.ctx, n.Ctx())
	require.Same(t, &n.Base, r.ctx.Grab)
	require.Same(t, &n.Base, r.ctx.DragLift)
}

func TestPanelDragState(t *testing.T) {
	t.Run("PanelDragFollowsPointerAndShiftsSiblings", testPanelDragFollowsPointerAndShiftsSiblings)
	t.Run("PanelDragFloatsAboveSiblingBeforeReorder", testPanelDragFloatsAboveSiblingBeforeReorder)
	t.Run("PanelDragMidFramePNG", testPanelDragMidFramePNG)
	t.Run("PanelDragDropDamagesDrawnRect", testPanelDragDropDamagesDrawnRect)
	t.Run("PanelDragAncestorHideDamagesFloat", testPanelDragAncestorHideDamagesFloat)
	t.Run("PanelDragRaisesAboveFrameSiblings", testPanelDragRaisesAboveFrameSiblings)
	t.Run("PanelDragReorderAxis", testPanelDragReorderAxis)
	t.Run("PanelDragLiftRectCoversHorizontalOverhang", testPanelDragLiftRectCoversHorizontalOverhang)
}

func testPanelDragFollowsPointerAndShiftsSiblings(t *testing.T) {
	cases := []struct {
		parent string
		back   bool
	}{
		{"column", false},
		{"column", true},
		{"row", false},
		{"row", true},
		{"split", false},
		{"split", true},
	}
	for _, tc := range cases {
		name := fmt.Sprintf("%s forward", tc.parent)
		if tc.back {
			name = fmt.Sprintf("%s backward", tc.parent)
		}
		t.Run(name, func(t *testing.T) {
			r := newDragRigIn(t, tc.parent)
			dragged, sibling := r.a, r.b
			if tc.back {
				dragged, sibling = r.b, r.a
			}
			press := grip(dragged)
			origin := dragPoint{dragged.X, dragged.Y}
			siblingOld := dragPoint{sibling.X, sibling.Y}
			r.press(t, dragged)
			to := r.past(sibling)
			if tc.back {
				to = r.before(sibling)
			}
			r.ctx.Motion(to.X, to.Y, 0)
			require.True(t, r.ctx.Dragging)
			require.Equal(t, kit.CursorMove, r.ctx.Cursor, "the grip keeps its cursor while floating")

			st := panelDragState(dragged)
			require.NotNil(t, st)
			require.Equal(t, origin, st.origin)
			require.Equal(t, dragPoint{press.X - origin.X, press.Y - origin.Y}, st.grab)
			drawn := dragPoint{origin.X + to.X - press.X, origin.Y + to.Y - press.Y}
			require.Equal(t, drawn, st.drawn, "the panel follows the pointer")
			dx, dy := panelDragOffset(dragged)
			require.Equal(t, to.X-press.X, dx)
			require.Equal(t, to.Y-press.Y, dy)
			if r.horizontal {
				require.Zero(t, dy, "a horizontal stack floats on X only")
			} else {
				require.Zero(t, dx, "a vertical stack floats on Y only")
			}

			// the sibling previews its new slot; the dragged slot moved too
			r.ctx.Layout()
			require.Same(t, &r.b.Base, r.root.Kids[0])
			require.Same(t, &r.a.Base, r.root.Kids[1])
			require.NotEqual(
				t,
				siblingOld,
				dragPoint{sibling.X, sibling.Y},
				"the sibling shifts into the freed slot",
			)
			require.NotEqual(t, origin, dragPoint{dragged.X, dragged.Y}, "the dragged slot moved")
			require.NotEqual(
				t,
				dragPoint{dragged.X, dragged.Y},
				st.drawn,
				"the drawn origin is not the layout slot",
			)
			require.Equal(t, drawn, st.drawn, "relayout keeps the drawn pointer place")

			// and the panel is drawn at the pointer, not at its slot
			img := gpu.NewRaster(240, 400)
			r.ctx.Render(img, 240, 400, true)
			hc := kit.RGBA(r.ctx.ThemeSnapshot().PanelHeader)
			p := pixel(img, st.drawn.X+20, st.drawn.Y+4)
			require.InDelta(t, hc[0], float64((p>>16)&0xFF)/255, 0.02, "header at the drawn origin")
		})
	}
}

func testPanelDragFloatsAboveSiblingBeforeReorder(t *testing.T) {
	r := newDragRig(t)
	r.press(t, r.a)
	r.ctx.Motion(r.gripX, r.b.Y+panelHeaderH(r.b)+20, 0) // over B's body, before its midpoint
	require.Same(t, &r.a.Base, r.root.Kids[0], "no reorder yet")
	st := panelDragState(r.a)
	require.NotNil(t, st)
	require.Less(t, st.drawn.Y, r.b.Y+r.b.H/2)

	lifted := gpu.NewRaster(240, 400)
	r.ctx.Render(lifted, 240, 400, true)
	lift := r.ctx.DragLift
	r.ctx.DragLift = nil // the old draw order: the sibling after it covers it
	plain := gpu.NewRaster(240, 400)
	r.ctx.Render(plain, 240, 400, true)
	r.ctx.DragLift = lift

	diff := 0

	for y := st.drawn.Y; y < st.drawn.Y+panelHeaderH(r.a); y++ {
		for x := range 240 {
			if pixel(lifted, x, y) != pixel(plain, x, y) {
				diff++
			}
		}
	}
	require.Greater(t, diff, 0, "the floating header draws above the sibling's content")
}

func testPanelDragMidFramePNG(t *testing.T) {
	r := newDragRig(t)
	r.press(t, r.a)
	y := r.b.Y + r.b.H/2 + 2
	r.ctx.Motion(r.gripX, y, 0)
	img := gpu.NewRaster(240, 400)
	r.ctx.Render(img, 240, 400, true)

	st := panelDragState(r.a)
	require.NotNil(t, st)
	t.Logf("floating %d..%d over sibling %d..%d", st.drawn.Y, st.drawn.Y+r.a.H, r.b.Y, r.b.Y+r.b.H)
	// the dragged header sits inside B's old body and is drawn on top
	require.Greater(t, st.drawn.Y, r.b.Y)
	require.Less(t, st.drawn.Y, r.b.Y+r.b.H, "the floating panel overlaps the sibling")
	require.Greater(t, st.drawn.Y+panelHeaderH(r.a), r.b.Y)
	bp := pixel(img, r.a.X+20, st.drawn.Y+4)
	hc := kit.RGBA(r.ctx.ThemeSnapshot().PanelHeader)
	require.InDelta(t, hc[0], float64((bp>>16)&0xFF)/255, 0.02)

	if dir := os.Getenv("BUI_PANEL_DRAG_PNG"); dir != "" {
		path := filepath.Join(dir, "panel-drag.png")
		f, err := os.Create(path)
		require.NoError(t, err)
		require.NoError(t, png.Encode(f, img.Image()))
		require.NoError(t, f.Close())
		t.Logf("wrote %s", path)
	}
}

func testPanelDragDropDamagesDrawnRect(t *testing.T) {
	cases := []struct {
		name string
		drop func(r *dragRig)
	}{
		{"detach", func(r *dragRig) { r.root.Remove(r.a) }},
		{"free", func(r *dragRig) { r.a.Free() }},
		{"hide panel", func(r *dragRig) { r.a.SetVisible(false) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newDragRig(t)
			img := gpu.NewRaster(240, 400)
			r.ctx.Render(img, 240, 400, true)

			r.press(t, r.a)
			r.ctx.Motion(r.gripX, r.a.Y+300, 0)
			st := panelDragState(r.a)
			require.NotNil(t, st)
			r.ctx.Render(img, 240, 400, true) // the float draws at its drawn place

			tc.drop(r)
			regions := r.ctx.Render(img, 240, 400, false)
			require.Greater(t, regions, 0, "the drop damages the float's drawn rect")
			partial := append([]uint32(nil), img.Pixels()...)
			r.ctx.Render(img, 240, 400, true)
			require.Equal(t, partial, img.Pixels(), "damage missed pixels the float drew")
		})
	}
}

func testPanelDragAncestorHideDamagesFloat(t *testing.T) {
	kit.SetAnimations(false)
	t.Cleanup(func() { kit.SetAnimations(true) })
	outer := column.New(column.Opt{}).BaseWidget()
	inner := column.New(column.Opt{}).BaseWidget()
	a, b := New("A", Opt{}), New("B", Opt{})
	a.Body.Add(labelNode("A body content"))

	for range 5 {
		b.Body.Add(labelNode("B body content"))
	}
	inner.Add(a)
	inner.Add(b)
	outer.Add(inner)
	ctx := kit.NewContext(outer)
	t.Cleanup(ctx.Free)
	ctx.WinW, ctx.WinH = 240, 400
	ctx.Layout()

	img := gpu.NewRaster(240, 400)
	ctx.Render(img, 240, 400, true)
	gripX := a.X + a.W - panelGripW(a)/2
	gripY := a.Y + panelHeaderH(a)/2
	ctx.Press(gripX, gripY, 0)
	ctx.Motion(gripX, inner.Y+inner.H+120, 0)
	st := panelDragState(a)
	require.NotNil(t, st)
	require.Greater(t, st.drawn.Y, inner.Y+inner.H, "the float leaves the hidden ancestor")
	ctx.Render(img, 240, 400, true)

	inner.SetVisible(false)
	regions := ctx.Render(img, 240, 400, false)
	require.Greater(t, regions, 0, "hiding the ancestor damages the float")
	partial := append([]uint32(nil), img.Pixels()...)
	ctx.Render(img, 240, 400, true)
	require.Equal(t, partial, img.Pixels(), "damage missed pixels the float drew")
}

func testPanelDragRaisesAboveFrameSiblings(t *testing.T) {
	kit.SetAnimations(false)
	t.Cleanup(func() { kit.SetAnimations(true) })
	parentFrame := frame.New().BaseWidget()
	top := column.New(column.Opt{}).BaseWidget()
	cover := frame.New().BaseWidget()
	kit.As[*frame.Frame](cover).SetBG([4]float32{0, 0.7, 0, 1})
	a := New("A", Opt{})
	a.Body.Add(labelNode("A body content"))
	top.Add(a)
	parentFrame.Add(top)
	parentFrame.Add(cover)

	for _, c := range []*kit.Base{top, cover} {
		c.SetGeometry(kit.Geom{Manager: kit.GeomPlace, Relwidth: 1, Relheight: 1})
	}
	ctx := kit.NewContext(parentFrame)
	t.Cleanup(ctx.Free)
	ctx.WinW, ctx.WinH = 240, 400
	ctx.Layout()
	require.Greater(t, a.H, 0)

	gripX := a.X + a.W - panelGripW(a)/2
	gripY := a.Y + panelHeaderH(a)/2
	ctx.Press(gripX, gripY, 0)
	ctx.Motion(gripX, a.Y+60, 0)
	st := panelDragState(a)
	require.NotNil(t, st)
	require.Greater(t, st.drawn.Y, cover.Y)

	img := gpu.NewRaster(240, 400)
	ctx.Render(img, 240, 400, true)
	hc := kit.RGBA(ctx.ThemeSnapshot().PanelHeader)
	p := pixel(img, a.X+20, st.drawn.Y+4)
	require.InDelta(t, hc[0], float64((p>>16)&0xFF)/255, 0.02, "the float draws above the later frame child")
}

func testPanelDragReorderAxis(t *testing.T) {
	cases := []struct {
		name    string
		parent  string
		pointer func(r *dragRig, start dragPoint) dragPoint
		axisX   bool
		swaps   bool
	}{
		{
			name:   "column follows Y down",
			parent: "column",
			pointer: func(r *dragRig, start dragPoint) dragPoint {
				return r.past(r.b)
			},
			swaps: true,
		},
		{
			name:   "column ignores X across the sibling midpoint",
			parent: "column",
			pointer: func(r *dragRig, start dragPoint) dragPoint {
				return dragPoint{r.b.X + r.b.W/2 + 2, start.Y}
			},
		},

		{
			name:   "row follows X",
			parent: "row",
			pointer: func(r *dragRig, start dragPoint) dragPoint {
				return r.past(r.b)
			},
			axisX: true,
			swaps: true,
		},
		{
			name:   "row ignores Y across the sibling midpoint",
			parent: "row",
			pointer: func(r *dragRig, start dragPoint) dragPoint {
				return dragPoint{start.X, r.b.Y + r.b.H/2 + 2}
			},
		},

		{
			name:   "split follows X",
			parent: "split",
			pointer: func(r *dragRig, start dragPoint) dragPoint {
				return r.past(r.b)
			},
			axisX: true,
			swaps: true,
		},
		{
			name:   "split ignores Y across the sibling midpoint",
			parent: "split",
			pointer: func(r *dragRig, start dragPoint) dragPoint {
				return dragPoint{start.X, r.b.Y + r.b.H/2 + 2}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newDragRigIn(t, tc.parent)
			start := grip(r.a)
			r.press(t, r.a)
			to := tc.pointer(r, start)
			r.ctx.Motion(to.X, to.Y, 0)
			st := panelDragState(r.a)
			require.NotNil(t, st)
			if !tc.swaps {
				require.Same(t, &r.a.Base, r.root.Kids[0], "the wrong axis does not reorder")
				require.Equal(t, st.origin, st.drawn, "the wrong axis does not move the float")

				return
			}
			require.Same(t, &r.b.Base, r.root.Kids[0])
			if tc.axisX {
				require.Equal(t, st.origin.X+to.X-start.X, st.drawn.X, "the float follows the pointer on X")
				require.Equal(t, st.origin.Y, st.drawn.Y, "and stays put on Y")
			} else {
				require.Equal(t, st.origin.Y+to.Y-start.Y, st.drawn.Y, "the float follows the pointer on Y")
				require.Equal(t, st.origin.X, st.drawn.X, "and stays put on X")
			}
		})
	}
}

func testPanelDragLiftRectCoversHorizontalOverhang(t *testing.T) {
	for _, parent := range []string{"row", "split"} {
		t.Run(parent, func(t *testing.T) {
			r := newDragRigIn(t, parent)
			r.press(t, r.a)
			to := r.past(r.b)
			r.ctx.Motion(to.X, to.Y, 0)
			st := panelDragState(r.a)
			require.NotNil(t, st)
			require.Same(t, &r.b.Base, r.root.Kids[0], "a horizontal parent reorders on X")
			require.Greater(t, st.drawn.X, r.a.X, "the float overhangs its layout slot on X")
			const m = 6
			require.Equal(t, kit.R(st.drawn.X-m, st.drawn.Y-m, r.a.W+2*m, r.a.H+2*m), r.ctx.LiftRect,
				"the lift rect covers the horizontal overhang")
		})
	}
}

func TestPanelDragOffset(t *testing.T) {
	r := newDragRig(t)
	r.press(t, r.a)
	r.ctx.Motion(r.gripX, r.a.Y+30, 0)
	dx, dy := panelDragOffset(r.a)
	require.NotZero(t, dx+dy)

	r.root.Remove(r.a) // the grab is forgotten with the panel
	require.Nil(t, r.ctx.DragLift)
	dx, dy = panelDragOffset(r.a)
	require.Zero(t, dx+dy, "a detached panel keeps no float")

	r.root.Add(r.a)
	r.ctx.Layout()
	dx, dy = panelDragOffset(r.a)
	require.Zero(t, dx+dy, "a reattached panel keeps no float")
}

func TestPanelDragDamage(t *testing.T) {
	t.Run("PanelDragDamageMatchesFullFrame", func(t *testing.T) {
		for _, parent := range []string{"column", "row", "split"} {
			t.Run(parent, func(t *testing.T) {
				r := newDragRigIn(t, parent)
				img := gpu.NewRaster(240, 400)
				r.ctx.Render(img, 240, 400, true)

				check := func(what string) {
					t.Helper()
					r.ctx.Render(img, 240, 400, false)
					partial := append([]uint32(nil), img.Pixels()...)
					r.ctx.Render(img, 240, 400, true)
					require.Equal(t, partial, img.Pixels(), "damage missed pixels: %s", what)
				}

				r.press(t, r.a)
				check("press")
				start, end := grip(r.a), r.past(r.b)

				last := start
				for i := 1; i <= 6; i++ {
					x := start.X + i*(end.X-start.X)/6
					y := start.Y + i*(end.Y-start.Y)/6
					if !r.horizontal { // a wrong-axis wobble must not move the float
						x = start.X + i*7
					} else {
						y = start.Y + i*7
					}
					last = dragPoint{x, y}
					r.ctx.Motion(x, y, 0)
					st := panelDragState(r.a)
					require.NotNil(t, st)
					if r.horizontal {
						require.Equal(t, st.origin.X+x-start.X, st.drawn.X, "motion %d follows the pointer", i)
						require.Equal(t, st.origin.Y, st.drawn.Y, "motion %d stays on X", i)
					} else {
						require.Equal(t, st.origin.Y+y-start.Y, st.drawn.Y, "motion %d follows the pointer", i)
						require.Equal(t, st.origin.X, st.drawn.X, "motion %d stays on Y", i)
					}
					check(fmt.Sprintf("motion %d", i))
				}
				r.ctx.Release(last.X, last.Y, 0)
				check("release")
			})
		}
	})

	t.Run("PanelDragDamageOutsideParent", func(t *testing.T) {
		kit.SetAnimations(false)
		t.Cleanup(func() { kit.SetAnimations(true) })
		root := column.New(column.Opt{}).BaseWidget()
		inner := column.New(column.Opt{}).BaseWidget()
		a, b := New("A", Opt{}), New("B", Opt{})
		a.Body.Add(labelNode("A body content"))

		for range 5 {
			b.Body.Add(labelNode("B body content"))
		}
		inner.Add(a)
		inner.Add(b)
		root.Add(inner)
		ctx := kit.NewContext(root)
		t.Cleanup(ctx.Free)
		ctx.WinW, ctx.WinH = 240, 400
		ctx.Layout()

		img := gpu.NewRaster(240, 400)
		ctx.Render(img, 240, 400, true)
		gripX := a.X + a.W - panelGripW(a)/2
		gripY := a.Y + panelHeaderH(a)/2
		ctx.Press(gripX, gripY, 0)
		var st *dragState

		for i, y := range []int{inner.Y + inner.H + 40, inner.Y + inner.H + 100, 360} {
			ctx.Motion(gripX, y, 0)
			st = panelDragState(a)
			require.NotNil(t, st)
			require.Greater(t, st.drawn.Y, inner.Y+inner.H, "the float leaves the parent's layout rect")
			ctx.Render(img, 240, 400, false)
			partial := append([]uint32(nil), img.Pixels()...)
			ctx.Render(img, 240, 400, true)
			require.Equal(t, partial, img.Pixels(), "damage missed pixels: motion %d", i)
		}
		hc := kit.RGBA(ctx.ThemeSnapshot().PanelHeader)
		p := pixel(img, a.X+20, st.drawn.Y+4)
		require.InDelta(t, hc[0], float64((p>>16)&0xFF)/255, 0.02, "the float draws outside the parent")
	})
}

func TestPanel_Release(t *testing.T) {
	t.Run("PanelDragReleaseCommitsOnce", testPanelDragReleaseCommitsOnce)
	t.Run("PanelDragPressReleaseKeepsOrder", testPanelDragPressReleaseKeepsOrder)
}

func testPanelDragReleaseCommitsOnce(t *testing.T) {
	cases := []struct {
		parent string
		back   bool
		from   int
		to     int
	}{
		{"column", false, 0, 1},
		{"column", true, 1, 0},
		{"row", false, 0, 1},
		{"row", true, 1, 0},
		{"split", false, 0, 1},
		{"split", true, 1, 0},
	}
	for _, tc := range cases {
		name := fmt.Sprintf("%s forward", tc.parent)
		if tc.back {
			name = fmt.Sprintf("%s backward", tc.parent)
		}
		t.Run(name, func(t *testing.T) {
			r := newDragRigIn(t, tc.parent)
			var moves []kit.MoveEvent
			r.ctx.Tap = func(e kit.Event) {
				if m, ok := e.(kit.MoveEvent); ok {
					moves = append(moves, m)
				}
			}
			dragged, sibling := r.a, r.b
			if tc.back {
				dragged, sibling = r.b, r.a
			}
			r.press(t, dragged)
			to := r.past(sibling)
			if tc.back {
				to = r.before(sibling)
			}
			r.ctx.Motion(to.X, to.Y, 0)
			st := panelDragState(dragged)
			require.NotNil(t, st)
			require.NotEqual(t, dragPoint{dragged.X, dragged.Y}, st.drawn)

			r.ctx.Release(to.X, to.Y, 0)
			require.Equal(t, 1, len(moves), "exactly one EvMove")
			require.Equal(t, tc.from, moves[0].From)
			require.Equal(t, tc.to, moves[0].To)
			require.Same(t, &r.b.Base, r.root.Kids[0])
			require.Same(t, &r.a.Base, r.root.Kids[1])
			require.Zero(t, dragged.DragMode)
			require.Nil(t, panelDragState(dragged))
			require.Nil(t, r.ctx.DragLift)
			require.Nil(t, r.ctx.Grab)
			dx, dy := panelDragOffset(dragged)
			require.Zero(t, dx+dy, "the panel sits at its committed slot")

			r.ctx.Layout()
			if r.horizontal {
				require.GreaterOrEqual(t, r.a.X, r.b.X+r.b.W)
			} else {
				require.GreaterOrEqual(t, r.a.Y, r.b.Y+r.b.H)
			}
		})
	}
}

func testPanelDragPressReleaseKeepsOrder(t *testing.T) {
	r := newDragRig(t)
	var moves int
	r.ctx.Tap = func(e kit.Event) {
		if _, ok := e.(kit.MoveEvent); ok {
			moves++
		}
	}
	r.press(t, r.a)
	r.ctx.Release(r.gripX, r.gripAY, 0)
	require.Same(t, &r.a.Base, r.root.Kids[0])
	require.Zero(t, moves, "a press without motion is not a move")
	require.Zero(t, r.a.DragMode)
	require.Nil(t, panelDragState(r.a))
	require.Nil(t, r.ctx.DragLift)
}

func TestPanel_Cancel(t *testing.T) {
	cases := []struct {
		name   string
		cancel func(r *dragRig) int
	}{
		{"right click", func(r *dragRig) int { return r.ctx.ContextMenu(r.gripX, r.b.Y+r.b.H/2+2, 0) }},
		{"context cancel", func(r *dragRig) int { return r.ctx.Cancel(0) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newDragRig(t)
			var moves int
			r.ctx.Tap = func(e kit.Event) {
				if _, ok := e.(kit.MoveEvent); ok {
					moves++
				}
			}
			r.press(t, r.a)
			y := r.b.Y + r.b.H/2 + 2
			r.ctx.Motion(r.gripX, y, 0)
			require.Same(t, &r.b.Base, r.root.Kids[0])
			require.Equal(t, 1, tc.cancel(r))
			require.Same(t, &r.a.Base, r.root.Kids[0], "the cancel restores the order")
			require.Zero(t, r.a.DragMode)
			require.Nil(t, r.ctx.DragLift)
			r.ctx.Release(r.gripX, y, 0)
			require.Zero(t, moves, "a cancelled drag emits no EvMove")
		})
	}
}

func newParent(name string) *kit.Base {
	switch name {
	case "row":
		return row.New(row.Opt{}).BaseWidget()
	case "split":
		return split.New(nil, nil, split.Opt{}).BaseWidget()
	case "column":
		return column.New(column.Opt{}).BaseWidget()
	}
	panic("newParent: unknown " + name)
}

func TestNew(t *testing.T) {
	p := New("Title", Opt{Collapsed: true, Pinned: true},
		label.New("body", label.Opt{}))
	require.Equal(t, "Title", p.Text)
	require.True(t, p.Collapsed)
	require.True(t, p.Pinned)

	p.Toggle()
	require.False(t, p.Collapsed)
	p.SetCollapsed(true)
	require.True(t, p.Collapsed)
	p.SetPinned(false)
	require.False(t, p.Pinned)
}
