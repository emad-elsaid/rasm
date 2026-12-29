// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type dragParent interface {
	rasm.Widget
	Add(child rasm.Widget) bool
	Remove(child rasm.Widget)
	ChildBase(i int) *rasm.Base
}

type dragRig struct {
	ctx        *rasm.Context
	root       dragParent
	a, b       *Panel
	horizontal bool
	gripX      int
	gripAY     int
}

// shared: panel gestures reuse the same table of drag scenarios.
var dragCases = []struct {
	name, parent string
	from, to     int
}{
	{"column forward", "column", 0, 1},
	{"column backward", "column", 1, 0},
	{"row forward", "row", 0, 1},
	{"row backward", "row", 1, 0},
	{"split forward", "split", 0, 1},
	{"split backward", "split", 1, 0},
}

func TestPanel_Layout(t *testing.T) {
	t.Run("narrow body fits above the next panel", func(t *testing.T) {
		label := &text.Text{String: "one two three four five six seven eight", Wrap: true}
		p := rasm.Init(&Panel{})
		p.Body.Add(label)

		rd := rasm.NewRenderer()
		rasm.Layout(p, rd, rasm.Tight(400, 100)).At(rd, 0, 0)

		_, height := rasm.Layout(p, rd, rasm.Loose(80)).Preferred()
		rasm.Layout(p, rd, rasm.Tight(80, height)).At(rd, 0, 0)
		require.LessOrEqual(t, label.Box().LayoutRect.Ymax, p.Body.Box().LayoutRect.Ymax)
		require.InDelta(t, p.Box().LayoutRect.Ymax, p.Body.Box().LayoutRect.Ymax, 0.001)
	})

	t.Run("header gaps", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a, b := labelNode("A"), labelNode("B")
		p := rasm.Init(&Panel{Header: []rasm.Widget{a, b}})
		width, height := rasm.Layout(p, rd, rasm.Loose(0)).Preferred()
		rasm.Layout(p, rd, rasm.Tight(width, height)).At(rd, 0, 0)
		require.InDelta(t, b.Box().LayoutRect.Xmax+2*rd.LayoutUnit(), width, 0.001)
	})

	rd := rasm.NewRenderer()
	p := rasm.Init(&Panel{})
	require.NotNil(t, p)

	body := &p.Body
	require.NotNil(t, body)
	require.Same(t, &p.Base, body.Parent())

	p.Title.SetText("Header")

	first, second := labelNode("first"), labelNode("second")
	body.Add(first)
	body.Add(second)

	w, h := rasm.Layout(p, rd, rasm.Loose(0)).Preferred()
	require.Positive(t, w)
	rasm.Layout(p, rd, rasm.Tight(w, h)).At(rd, 0, 0)

	require.Equal(t, 5, second.Box().Y-first.Box().Y-first.Box().H)
	require.InDelta(t, h, second.Box().LayoutRect.Ymax+rd.LayoutPad(), 0.0001)
	require.True(t, rasm.Is[*Panel](p))

	rd.ViewScale = 1.25
	w, h = rasm.Layout(p, rd, rasm.Loose(0)).Preferred()
	rasm.Layout(p, rd, rasm.Tight(w, h)).At(rd, 0.25, 0.75)
	require.InDelta(t, rd.LayoutPad(), first.Box().LayoutRect.Xmin-body.Box().LayoutRect.Xmin, 0.0001)
	require.InDelta(t, 31.375, body.Box().LayoutRect.Ymin, 0.0001)
	require.InDelta(t, p.Box().LayoutRect.Ymax, body.Box().LayoutRect.Ymax, 0.0001)
	require.Equal(t, body.Box().Y, p.Box().Y+panelHeaderH(p))
}

func TestPanel_Toggle(t *testing.T) {
	rd := rasm.NewRenderer()
	p := rasm.Init(&Panel{Title: text.Text{String: "P"}})
	p.Body.Add(labelNode("content"))

	root := rasm.Init(&column.Column{})
	root.Add(p)

	ctx := rasm.NewContext(root)
	ctx.SetAnimations(false)

	ctx.WinW, ctx.WinH = 200, 200

	rasm.Layout(p, rd, rasm.Tight(200, 200)).At(rd, 0, 0)
	panelSetOpen(p, false)
	require.True(t, p.Collapsed)
	rasm.Layout(p, rd, rasm.Tight(200, 200)).At(rd, 0, 0)
	require.Zero(t, p.Body.Visible())

	panelSetOpen(p, true)
	rasm.Layout(p, rd, rasm.Tight(200, 200)).At(rd, 0, 0)
	require.NotZero(t, p.Body.Visible())
	require.False(t, p.Collapsed)

	_, h := rasm.Layout(p, rd, rasm.Loose(0)).Preferred()
	require.Greater(t, h, 1.25*rd.LayoutUnit())
}

func TestPanel_Draw(t *testing.T) {
	t.Run("header click keeps the turning chevron hollow", func(t *testing.T) {
		p := rasm.Init(&Panel{Title: text.Text{String: "Details"}, Content: []rasm.Widget{labelNode("Body")}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{p}}), 240, 160)

		defer s.Close()

		s.Ctx.SetAnimationClock(s.Now)
		s.Frame()

		for _, collapsed := range []bool{true, false} {
			h := panelHeaderH(p)
			s.Click(p.Box().X+10, p.Box().Y+h/2, 0)
			require.Equal(t, collapsed, p.Collapsed)
			s.Frame()
			s.Advance(59 * time.Millisecond)

			r := s.Frame()
			x := p.Box().X + h/5 + s.Ctx.IconSize()/2
			y := int(panelIconY(p))
			pixel := func(x, y int) uint32 { return r.Pixels()[y*r.Width()+x] }

			require.Equal(t, pixel(x-7, y-1), pixel(x-1, y-1))

			stroke := false

			for j := y - 5; j <= y+5; j++ {
				for i := x - 5; i <= x+5; i++ {
					stroke = stroke || pixel(i, j) != pixel(x-7, j)
				}
			}

			require.True(t, stroke)
			s.Advance(time.Second)
			s.Frame()
		}
	})

	t.Run("PanelDrawsBackdrop", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 200, 120)
		p := rasm.Init(&Panel{Title: text.Text{String: "Panel"}, Icon: icons.Pinned()})
		p.Body.Add(labelNode("body content"))

		root := rasm.Init(&column.Column{})
		root.Add(p)

		ctx := rasm.NewContext(root)

		ctx.WinW, ctx.WinH = 200, 120

		layoutRD := rasm.RendererOf(root)
		rasm.Layout(root, layoutRD, rasm.Tight(200, 120)).At(layoutRD, 0, 0)

		ctx.Layout()

		require.Positive(t, p.Box().H)
		rasm.DrawTree(root, rd)
		require.Equal(t, icons.Pinned(), p.Icon)

		// the header is the theme's panel header color
		hp := pixel(r, p.Box().X+p.Box().W-20, p.Box().Y+4)
		hc := colors.RGBA(rd.ThemeSnapshot().PanelHeader)
		require.InDelta(t, hc[0], float64((hp>>16)&0xFF)/255, 0.02, "header red")

		// the open body is the panel back color
		bp := pixel(r, p.Box().X+10, p.Box().Y+panelHeaderH(p)+10)
		bc := colors.RGBA(rd.ThemeSnapshot().PanelBack)
		require.InDelta(t, bc[0], float64((bp>>16)&0xFF)/255, 0.02, "body red")
	})

	t.Run("PanelRenderGoldenNonDrag", func(t *testing.T) {
		root := rasm.Init(&column.Column{})

		for _, s := range []string{"Alpha", "Beta", "Gamma"} {
			body := rasm.Init(&text.Text{String: s + " body"})

			body.Inset = 1
			body.SetGeometry(rasm.Geom{Reqh: float32(rasm.Unit())})
			root.Add(rasm.Init(&Panel{Title: text.Text{String: s}, Content: []rasm.Widget{body}}))
		}

		ctx := rasm.NewContext(root)
		t.Cleanup(ctx.Free)

		ctx.SetTextMode(0)

		ctx.WinW, ctx.WinH = 240, 320

		img := gpu.NewRaster(240, 320)
		_, drawErr := ctx.Render(img, 240, 320, true)
		require.NoError(t, drawErr)

		h := sha256.New()

		var buf [4]byte

		for _, px := range img.Pixels() {
			binary.LittleEndian.PutUint32(buf[:], px)
			h.Write(buf[:])
		}

		got := hex.EncodeToString(h.Sum(nil))
		require.Equal(t, "4cf1676cc3f626f3aa99f7c22ef89a3e0d3c497c5939b948ab9e2d314c0114a7", got)
	})
}

func TestPanel_Drag(t *testing.T) {
	t.Run("PanelReorder", func(t *testing.T) {
		movedFrom, movedTo := -1, -1
		p1 := rasm.Init(&Panel{
			Title:   text.Text{String: "One"},
			OnMove:  func(f, to int) { movedFrom, movedTo = f, to },
			Content: []rasm.Widget{rasm.Init(&text.Text{String: "a"})},
		})
		p2 := rasm.Init(
			&Panel{Title: text.Text{String: "Two"}, Content: []rasm.Widget{rasm.Init(&text.Text{String: "b"})}},
		)
		orderRoot := rasm.Init(&column.Column{Content: []rasm.Widget{p1, p2}})
		s := coretest.New(orderRoot, 300, 300)

		defer s.Close()

		s.Ctx.SetAnimations(false)

		gx, gy := p1.Box().X+p1.Box().W-3, p1.Box().Y+5
		s.Press(gx, gy, 0)
		s.Motion(gx, p2.Box().Y+p2.Box().H/2+2, 0)
		s.Release(gx, p2.Box().Y+p2.Box().H/2+2, 0)
		require.Equal(t, 0, movedFrom)
		require.Equal(t, 1, movedTo)
		require.Same(t, p2, orderRoot.Child(0))
		require.Same(t, p1, orderRoot.Child(1))
	})
	t.Run("frame heading is excluded but content counts", func(t *testing.T) {
		root := rasm.Init(&frame.Frame{})
		root.SetText("Settings")

		var move [2]int

		a := rasm.Init(&Panel{
			Title: text.Text{String: "A"},
			OnMove: func(from, to int) {
				move = [2]int{from, to}
			},
		})
		b := rasm.Init(&Panel{Title: text.Text{String: "B"}})

		for _, child := range []rasm.Widget{rasm.Init(&text.Text{String: "Details"}), a, b} {
			root.Add(child)
			root.SetChildLayout(child, frame.Item{Manager: frame.GeomPack, Fill: 1})
		}

		s := coretest.New(root, 300, 400)
		defer s.Close()

		s.Frame()

		at := grip(a)
		y := b.Box().Y + b.Box().H - 1
		s.Press(at.X, at.Y, 0)
		s.Motion(at.X, y, 0)
		s.Release(at.X, y, 0)
		require.Equal(t, [2]int{1, 2}, move)
	})

	for _, tc := range []struct {
		name      string
		direction flex.Direction
		order     int
		move      [2]int
	}{
		{"reversed", flex.ColumnReverse, 0, [2]int{0, 1}},
		{"ordered", flex.Column, 2, [2]int{1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var moves [][2]int

			a := rasm.Init(&Panel{
				Title: text.Text{String: "A"},
				OnMove: func(from, to int) {
					moves = append(moves, [2]int{from, to})
				},
			})
			b := rasm.Init(&Panel{Title: text.Text{String: "B"}})
			root := rasm.Init(&flex.Flex{
				Direction: tc.direction,
				Items:     []flex.Item{{Order: tc.order}},
				Content:   []rasm.Widget{a, b},
			})
			s := coretest.New(root, 300, 400)

			defer s.Close()

			s.Frame()
			require.Greater(t, a.Box().Y, b.Box().Y)

			x := a.Box().X + a.Box().W - panelGripW(a)/2
			s.Ctx.Press(x, a.Box().Y+panelHeaderH(a)/2, 0)
			s.Ctx.Motion(x, b.Box().Y+1, 0)
			s.Frame()
			require.Less(t, a.Box().Y, b.Box().Y)

			s.Ctx.Cancel(0)
			s.Frame()
			require.Empty(t, moves)
			require.Greater(t, a.Box().Y, b.Box().Y)
			require.Equal(t, tc.order, root.Item(a).Order)

			s.Ctx.Press(x, a.Box().Y+panelHeaderH(a)/2, 0)
			s.Ctx.Motion(x, b.Box().Y+2, 0)
			s.Ctx.Motion(x, b.Box().Y+1, 0)
			s.Ctx.Release(x, b.Box().Y+1, 0)
			s.Frame()
			require.Less(t, a.Box().Y, b.Box().Y)
			require.Equal(t, [][2]int{tc.move}, moves)
		})
	}

	t.Run("drag behind the fixed header", func(t *testing.T) {
		p := rasm.Init(&Panel{
			Title:   text.Text{String: "Transform"},
			Content: []rasm.Widget{rasm.Init(&number.Number{Label: text.Text{String: "Location"}})},
		})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{p}}), 260, 240)

		defer s.Close()

		header := rasm.Init(&number.Number{Label: text.Text{String: "Header"}})
		s.Ctx.SetHeader(header)
		s.Frame()

		at := grip(p)
		s.Press(at.X, at.Y, 0)
		s.Motion(at.X, header.Box().H/2, 0)
		require.Same(t, &header.Base, s.Ctx.Hover)
	})

	t.Run("hover follows the floating header across the old field", func(t *testing.T) {
		field := rasm.Init(&number.Number{Label: text.Text{String: "Location"}})
		p := rasm.Init(&Panel{Title: text.Text{String: "Transform"}, Content: []rasm.Widget{field}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{p}}), 260, 240)

		defer s.Close()

		s.Frame()

		at := grip(p)
		x, y := field.Box().X+field.Box().W/2, field.Box().Y+field.Box().H/2
		s.Motion(x, y, 0)
		require.True(t, field.Hovered())
		s.Press(at.X, at.Y, 0)
		s.Motion(x, y, 0)
		s.Frame()

		require.False(t, field.Hovered())
		require.Same(t, &p.Base, s.Ctx.Hover)
		require.Same(t, &field.Base, s.Ctx.HitAt(x, y+y-at.Y))
		s.Release(x, y, 0)
		require.True(t, field.Hovered())
	})

	t.Run("PanelDragReorders", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		a, b := rasm.Init(&Panel{Title: text.Text{String: "A"}}), rasm.Init(&Panel{Title: text.Text{String: "B"}})
		root.Add(a)
		root.Add(b)

		ctx := rasm.NewContext(root)

		ctx.WinW, ctx.WinH = 200, 400
		ctx.Layout()
		require.Same(t, &a.Base, root.ChildBase(0))

		a.DragMode = 1
		a.dragOrig = 0
		// drag A below B's middle
		a.Drag(&input.Event{X: 10, Y: b.Box().Y + b.Box().H - 1})
		require.Same(t, &b.Base, root.ChildBase(0))
		require.Same(t, &a.Base, root.ChildBase(1))

		from, to := -1, -1

		ctx.Tap = func(e rasm.Event) {
			if m, ok := e.(rasm.MoveEvent); ok {
				from, to = m.From, m.To
			}
		}

		a.Release(nil)
		require.Zero(t, a.DragMode)
		require.Equal(t, 0, from)
		require.Equal(t, 1, to)
	})

	t.Run("PanelDragAncestorDetachDropsLift", func(t *testing.T) {
		outer, inner := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})
		a := rasm.Init(&Panel{Title: text.Text{String: "A"}})
		a.Body.Add(labelNode("content"))
		inner.Add(a)
		outer.Add(inner)

		ctx := rasm.NewContext(outer)
		ctx.SetAnimations(false)
		t.Cleanup(ctx.Free)

		ctx.WinW, ctx.WinH = 240, 400
		ctx.Layout()

		gripX := a.Box().X + a.Box().W - panelGripW(a)/2
		gripY := a.Box().Y + panelHeaderH(a)/2
		ctx.Press(gripX, gripY, 0)
		ctx.Motion(gripX, gripY+20, 0)
		require.Same(t, &a.Base, ctx.Overlay().Node)

		outer.Remove(inner) // the float's ancestor left the tree
		require.Nil(t, ctx.Overlay().Node)
	})

	t.Run("PanelDragEscapeRestoresOrder", func(t *testing.T) {
		r := newDragRig(t)

		var moves int

		r.ctx.Tap = func(e rasm.Event) {
			if _, ok := e.(rasm.MoveEvent); ok {
				moves++
			}
		}
		r.press(t, r.a)

		y := r.b.Box().Y + r.b.Box().H/2 + 2
		r.ctx.Motion(r.gripX, y, 0)
		require.Same(t, &r.b.Base, r.root.ChildBase(0))
		r.ctx.Key("", "Escape", 0)

		require.Same(t, &r.a.Base, r.root.ChildBase(0))
		require.Zero(t, r.a.DragMode)
		require.Nil(t, r.ctx.Overlay().Node)
		r.ctx.Release(r.gripX, y, 0)
		require.Same(t, &r.a.Base, r.root.ChildBase(0))
		require.Zero(t, moves, "a cancelled drag emits no EvMove")
	})

	t.Run("PanelDragSecondTouchCancels", func(t *testing.T) {
		r := newDragRig(t)

		var moves int

		r.ctx.Tap = func(e rasm.Event) {
			if _, ok := e.(rasm.MoveEvent); ok {
				moves++
			}
		}
		r.ctx.Touch(1, input.TouchDown, float32(r.gripX), float32(r.gripAY), 1000*time.Millisecond, 0)
		require.Same(t, &r.a.Base, r.ctx.Grab)
		r.ctx.Touch(
			1,
			input.TouchMove,
			float32(r.gripX),
			float32(r.b.Box().Y+r.b.Box().H/2+2),
			1010*time.Millisecond,
			0,
		)
		require.Same(t, &r.b.Base, r.root.ChildBase(0))

		r.ctx.Touch(2, input.TouchDown, float32(r.gripX), float32(r.gripAY+40), 1020*time.Millisecond, 0)
		require.Same(t, &r.a.Base, r.root.ChildBase(0), "the second finger cancels the drag")
		require.Zero(t, r.a.DragMode)
		require.Nil(t, r.ctx.Overlay().Node)
		require.Zero(t, moves)
	})

	t.Run("PanelDragCursorReverts", func(t *testing.T) {
		r := newDragRig(t)
		r.ctx.Motion(r.gripX, r.gripAY, 0)
		require.Equal(t, input.CursorMove, r.ctx.Cursor)
		r.ctx.Press(r.gripX, r.gripAY, 0)
		r.ctx.Motion(r.gripX, r.gripAY+60, 0)
		require.Equal(t, input.CursorMove, r.ctx.Cursor)
		r.ctx.Release(r.a.Box().X+10, r.a.Box().Y+panelHeaderH(r.a)+10, 0)
		require.Equal(t, input.CursorDefault, r.ctx.Cursor)
	})
}

func TestPanelHeaderH(t *testing.T) {
	t.Run("PanelIconCentersStayInTheHeader", func(t *testing.T) {
		// a panel far down the column must not draw its icons in the panel above
		p := rasm.Init(&Panel{})

		rd := rasm.RendererOf(p)
		rasm.Layout(p, rd, rasm.Tight(float32(p.Box().W), float32(p.Box().H))).
			At(rd, float32(p.Box().X), 260)

		y := panelIconY(p)
		require.Greater(t, y, float32(p.Box().Y))
		require.Less(t, y, float32(p.Box().Y+panelHeaderH(p)))
	})

	t.Run("PanelSubGripAndBodyDoNotDrag", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		parent := rasm.Init(&Panel{Title: text.Text{String: "Parent"}})
		sub := rasm.Init(&Panel{Title: text.Text{String: "Sub"}})
		sub.Body.Add(labelNode("sub body"))
		parent.Body.Add(sub)
		root.Add(parent)

		ctx := rasm.NewContext(root)
		ctx.SetAnimations(false)
		t.Cleanup(ctx.Free)

		ctx.WinW, ctx.WinH = 240, 320
		ctx.Layout()

		// a sub-panel has no grip: a right-edge header press toggles, never floats
		x, y := sub.Box().X+sub.Box().W-2, sub.Box().Y+panelHeaderH(sub)/2
		ctx.Press(x, y, 0)
		require.Zero(t, sub.DragMode)
		require.Nil(t, ctx.Overlay().Node)
		ctx.Motion(x, y+40, 0)
		require.Zero(t, sub.DragMode)
		require.Nil(t, ctx.Overlay().Node)
		ctx.Release(x, y+40, 0)

		// a header press away from the grip toggles, never floats
		ctx.Press(parent.Box().X+parent.Box().W/2, parent.Box().Y+panelHeaderH(parent)/2, 0)
		require.Zero(t, parent.DragMode)
		require.Nil(t, ctx.Overlay().Node)
		ctx.Release(parent.Box().X+parent.Box().W/2, parent.Box().Y+panelHeaderH(parent)/2, 0)

		// a body press reaches the body, not the panel's drag
		bx, by := parent.Box().X+5, parent.Box().Y+parent.Box().H-5
		ctx.Press(bx, by, 0)
		require.Zero(t, parent.DragMode)
		require.Nil(t, ctx.Overlay().Node)
		ctx.Release(bx, by, 0)
	})
}

func TestPanel_A11yDo(t *testing.T) {
	ctx, root := coretest.A11yRig(t, &column.Column{})
	defer ctx.Free()

	p := rasm.Init(&Panel{Title: text.Text{String: "Settings"}})
	root.Add(p)

	nodes, _ := a11y.Tree(ctx, "")
	an := coretest.A11yByRole(t, nodes, a11y.RoleGroup)
	require.Equal(t, "Settings", an.Name)
	require.NotZero(t, an.Flags&a11y.Expandable)
	require.NotZero(t, an.Flags&a11y.Expanded)

	require.True(t, a11y.Action(ctx, &a11y.Request{ID: an.ID, Action: a11y.Collapse}))

	nodes, _ = a11y.Tree(ctx, "")
	an = coretest.A11yByRole(t, nodes, a11y.RoleGroup)
	require.True(t, p.Collapsed)
	require.Zero(t, an.Flags&a11y.Expanded)

	require.True(t, a11y.Action(ctx, &a11y.Request{ID: an.ID, Action: a11y.Expand}))
	require.False(t, p.Collapsed)
}

func TestPanelDragState(t *testing.T) {
	t.Run("PanelDragFollowsPointerAndShiftsSiblings", func(t *testing.T) {
		for _, tc := range dragCases {
			t.Run(tc.name, func(t *testing.T) {
				r := newDragRigIn(t, tc.parent)
				panels := [2]*Panel{r.a, r.b}
				dragged, sibling := panels[tc.from], panels[tc.to]
				press := grip(dragged)
				origin := dragPoint{dragged.Box().X, dragged.Box().Y}
				siblingOld := dragPoint{sibling.Box().X, sibling.Box().Y}

				r.press(t, dragged)

				to := r.cross(sibling, tc.from)
				r.ctx.Motion(to.X, to.Y, 0)

				require.Same(t, &dragged.Base, r.ctx.Grab)
				require.Equal(t, input.CursorMove, r.ctx.Cursor, "the grip keeps its cursor while floating")

				st := panelDragState(dragged)
				require.NotNil(t, st)
				require.Equal(t, origin, st.origin)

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
				require.Same(t, &r.b.Base, r.root.ChildBase(0))
				require.Same(t, &r.a.Base, r.root.ChildBase(1))
				require.NotEqual(
					t,
					dragPoint{sibling.Box().X, sibling.Box().Y}, siblingOld,
					"the sibling shifts into the freed slot",
				)
				require.NotEqual(t, dragPoint{dragged.Box().X, dragged.Box().Y}, origin, "the dragged slot moved")
				require.NotEqual(
					t,
					dragPoint{dragged.Box().X, dragged.Box().Y},
					st.drawn,
					"the drawn origin is not the layout slot",
				)
				require.Equal(t, drawn, st.drawn, "relayout keeps the drawn pointer place")

				// and the panel is drawn at the pointer, not at its slot
				img := gpu.NewRaster(240, 400)
				_, drawErr := r.ctx.Render(img, 240, 400, true)
				require.NoError(t, drawErr)

				hc := colors.RGBA(r.ctx.ThemeSnapshot().PanelHeader)
				p := pixel(img, st.drawn.X+20, st.drawn.Y+4)
				require.InDelta(t, hc[0], float64((p>>16)&0xFF)/255, 0.02, "header at the drawn origin")
			})
		}
	})

	t.Run("PanelDragFloatsAboveSiblingBeforeReorder", func(t *testing.T) {
		r := newDragRig(t)
		r.press(t, r.a)
		r.ctx.Motion(r.gripX, r.b.Box().Y+panelHeaderH(r.b)+20, 0) // over B's body, before its midpoint
		require.Same(t, &r.a.Base, r.root.ChildBase(0), "no reorder yet")

		st := panelDragState(r.a)
		require.NotNil(t, st)
		require.Less(t, st.drawn.Y, r.b.Box().Y+r.b.Box().H/2)

		lifted := gpu.NewRaster(240, 400)
		_, drawErr := r.ctx.Render(lifted, 240, 400, true)
		require.NoError(t, drawErr)

		lift := r.ctx.Overlay()

		r.ctx.SetDragOverlay(rasm.DragOverlay{})

		plain := gpu.NewRaster(240, 400)

		_, drawErr = r.ctx.Render(plain, 240, 400, true)
		require.NoError(t, drawErr)

		r.ctx.SetDragOverlay(lift)

		lo := st.drawn.Y * 240
		hi := lo + panelHeaderH(r.a)*240
		require.NotEqual(
			t,
			lifted.Pixels()[lo:hi],
			plain.Pixels()[lo:hi],
			"the floating header draws above the sibling’s content",
		)
	})

	t.Run("PanelDragMidFramePNG", func(t *testing.T) {
		r := newDragRig(t)
		r.press(t, r.a)

		y := r.b.Box().Y + r.b.Box().H/2 + 2
		r.ctx.Motion(r.gripX, y, 0)

		img := gpu.NewRaster(240, 400)
		_, drawErr := r.ctx.Render(img, 240, 400, true)
		require.NoError(t, drawErr)

		st := panelDragState(r.a)
		require.NotNil(t, st)
		t.Logf(
			"floating %d..%d over sibling %d..%d",
			st.drawn.Y,
			st.drawn.Y+r.a.Box().H,
			r.b.Box().Y,
			r.b.Box().Y+r.b.Box().H,
		)
		// the dragged header sits inside B's old body and is drawn on top
		require.Greater(t, st.drawn.Y, r.b.Box().Y)
		require.Less(t, st.drawn.Y, r.b.Box().Y+r.b.Box().H, "the floating panel overlaps the sibling")
		require.Greater(t, st.drawn.Y+panelHeaderH(r.a), r.b.Box().Y)

		bp := pixel(img, r.a.Box().X+20, st.drawn.Y+4)
		hc := colors.RGBA(r.ctx.ThemeSnapshot().PanelHeader)
		require.InDelta(t, hc[0], float64((bp>>16)&0xFF)/255, 0.02)

		if dir := os.Getenv("RASM_PANEL_DRAG_PNG"); dir != "" {
			root, err := os.OpenRoot(dir)
			require.NoError(t, err)

			f, err := root.Create("panel-drag.png")
			require.NoError(t, err)
			require.NoError(t, png.Encode(f, img.Image()))
			require.NoError(t, f.Close())
			require.NoError(t, root.Close())
			t.Logf("wrote %s", filepath.Join(dir, "panel-drag.png"))
		}
	})

	t.Run("PanelDragDropDamagesDrawnRect", func(t *testing.T) {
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
				_, drawErr := r.ctx.Render(img, 240, 400, true)
				require.NoError(t, drawErr)

				r.press(t, r.a)
				r.ctx.Motion(r.gripX, r.a.Box().Y+300, 0)

				st := panelDragState(r.a)
				require.NotNil(t, st)

				_, drawErr = r.ctx.Render(img, 240, 400, true) // the float draws at its drawn place
				require.NoError(t, drawErr)

				tc.drop(r)

				regions, err := r.ctx.Render(img, 240, 400, false)
				require.NoError(t, err)
				require.Positive(t, regions, "the drop damages the float's drawn rect")

				partial := append([]uint32(nil), img.Pixels()...)

				_, drawErr = r.ctx.Render(img, 240, 400, true)
				require.NoError(t, drawErr)
				require.Equal(t, partial, img.Pixels(), "damage missed pixels the float drew")
			})
		}
	})

	t.Run("PanelDragAncestorHideDamagesFloat", func(t *testing.T) {
		outer := rasm.Init(&column.Column{})
		inner := rasm.Init(&column.Column{})
		a, b := rasm.Init(&Panel{Title: text.Text{String: "A"}}), rasm.Init(&Panel{Title: text.Text{String: "B"}})
		a.Body.Add(labelNode("A body content"))

		for range 5 {
			b.Body.Add(labelNode("B body content"))
		}

		inner.Add(a)
		inner.Add(b)
		outer.Add(inner)

		ctx := rasm.NewContext(outer)
		ctx.SetAnimations(false)
		t.Cleanup(ctx.Free)

		ctx.WinW, ctx.WinH = 240, 400
		ctx.Layout()

		img := gpu.NewRaster(240, 400)
		_, drawErr := ctx.Render(img, 240, 400, true)
		require.NoError(t, drawErr)

		gripX := a.Box().X + a.Box().W - panelGripW(a)/2
		gripY := a.Box().Y + panelHeaderH(a)/2
		ctx.Press(gripX, gripY, 0)
		ctx.Motion(gripX, inner.Box().Y+inner.Box().H+120, 0)

		st := panelDragState(a)

		require.NotNil(t, st)
		require.Greater(t, st.drawn.Y, inner.Box().Y+inner.Box().H, "the float leaves the hidden ancestor")

		_, drawErr = ctx.Render(img, 240, 400, true)
		require.NoError(t, drawErr)

		inner.SetVisible(false)

		regions, err := ctx.Render(img, 240, 400, false)
		require.NoError(t, err)
		require.Positive(t, regions, "hiding the ancestor damages the float")

		partial := append([]uint32(nil), img.Pixels()...)

		_, drawErr = ctx.Render(img, 240, 400, true)
		require.NoError(t, drawErr)
		require.Equal(t, partial, img.Pixels(), "damage missed pixels the float drew")
	})

	t.Run("PanelDragRaisesAboveFrameSiblings", func(t *testing.T) {
		parentFrame := rasm.Init(&frame.Frame{})
		top := rasm.Init(&column.Column{})
		cover := rasm.Init(&frame.Frame{}).BaseWidget()
		rasm.As[*frame.Frame](cover).SetBackgroundColor(color.NRGBA{0, 179, 0, 255})

		a := rasm.Init(&Panel{Title: text.Text{String: "A"}})
		a.Body.Add(labelNode("A body content"))
		top.Add(a)
		parentFrame.Add(top)
		parentFrame.Add(cover)

		for _, c := range []*rasm.Base{&top.Base, cover} {
			parentFrame.SetChildLayout(c, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})
		}

		ctx := rasm.NewContext(parentFrame)
		ctx.SetAnimations(false)
		t.Cleanup(ctx.Free)

		ctx.WinW, ctx.WinH = 240, 400
		ctx.Layout()
		require.Positive(t, a.Box().H)

		gripX := a.Box().X + a.Box().W - panelGripW(a)/2
		gripY := a.Box().Y + panelHeaderH(a)/2
		ctx.Press(gripX, gripY, 0)
		ctx.Motion(gripX, a.Box().Y+60, 0)

		st := panelDragState(a)
		require.NotNil(t, st)
		require.Greater(t, st.drawn.Y, cover.Box().Y)

		img := gpu.NewRaster(240, 400)
		_, drawErr := ctx.Render(img, 240, 400, true)
		require.NoError(t, drawErr)

		hc := colors.RGBA(ctx.ThemeSnapshot().PanelHeader)
		p := pixel(img, a.Box().X+20, st.drawn.Y+4)
		require.InDelta(t, hc[0], float64((p>>16)&0xFF)/255, 0.02, "the float draws above the later frame child")
	})

	t.Run("PanelDragReorderAxis", func(t *testing.T) {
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
					return dragPoint{r.b.Box().X + r.b.Box().W/2 + 2, start.Y}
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
					return dragPoint{start.X, r.b.Box().Y + r.b.Box().H/2 + 2}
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
					return dragPoint{start.X, r.b.Box().Y + r.b.Box().H/2 + 2}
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
					require.Same(t, &r.a.Base, r.root.ChildBase(0), "the wrong axis does not reorder")
					require.Equal(t, st.origin, st.drawn, "the wrong axis does not move the float")

					return
				}

				require.Same(t, &r.b.Base, r.root.ChildBase(0))
				require.Equal(t, dragDestination(st.origin, start, to, tc.axisX), st.drawn)
			})
		}
	})

	t.Run("PanelDragLiftRectCoversHorizontalOverhang", func(t *testing.T) {
		for _, parent := range []string{"row", "split"} {
			t.Run(parent, func(t *testing.T) {
				r := newDragRigIn(t, parent)
				r.press(t, r.a)

				to := r.past(r.b)
				r.ctx.Motion(to.X, to.Y, 0)

				st := panelDragState(r.a)
				require.NotNil(t, st)
				require.Same(t, &r.b.Base, r.root.ChildBase(0), "a horizontal parent reorders on X")
				require.Greater(t, st.drawn.X, r.a.Box().X, "the float overhangs its layout slot on X")

				const m = 6

				require.Equal(
					t,
					rasm.Pixels(st.drawn.X-m, st.drawn.Y-m, r.a.Box().W+2*m, r.a.Box().H+2*m),
					r.ctx.Overlay().Bounds,
					"the lift rect covers the horizontal overhang",
				)
			})
		}
	})
}

func TestPanelDragOffset(t *testing.T) {
	r := newDragRig(t)
	r.press(t, r.a)
	r.ctx.Motion(r.gripX, r.a.Box().Y+30, 0)

	dx, dy := panelDragOffset(r.a)
	require.NotZero(t, dx+dy)

	r.root.Remove(r.a) // the grab is forgotten with the panel
	require.Nil(t, r.ctx.Overlay().Node)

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
				_, drawErr := r.ctx.Render(img, 240, 400, true)
				require.NoError(t, drawErr)

				check := func(what string) {
					t.Helper()

					_, drawErr := r.ctx.Render(img, 240, 400, false)
					require.NoError(t, drawErr)

					partial := append([]uint32(nil), img.Pixels()...)

					_, drawErr = r.ctx.Render(img, 240, 400, true)
					require.NoError(t, drawErr)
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

					want := dragDestination(st.origin, start, dragPoint{x, y}, r.horizontal)
					require.Equal(t, want, st.drawn, "motion %d follows the stack axis", i)
					check(fmt.Sprintf("motion %d", i))
				}

				label := rasm.As[*text.Text](r.a.Body.Child(0))

				label.Color = &color.NRGBA{255, 0, 0, 255}
				label.Redraw()
				check("redraw while floating")

				last.Y = 280
				r.ctx.Motion(last.X, last.Y, 0)
				check("drag beyond layout slot")

				label.String += "\nSecond line"

				r.a.Redraw()
				check("grow while floating")

				r.ctx.Release(last.X, last.Y, 0)
				check("release")
			})
		}
	})

	t.Run("PanelDragDamageOutsideParent", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		inner := rasm.Init(&column.Column{})
		a, b := rasm.Init(&Panel{Title: text.Text{String: "A"}}), rasm.Init(&Panel{Title: text.Text{String: "B"}})
		a.Body.Add(labelNode("A body content"))

		for range 5 {
			b.Body.Add(labelNode("B body content"))
		}

		inner.Add(a)
		inner.Add(b)
		root.Add(inner)

		ctx := rasm.NewContext(root)
		ctx.SetAnimations(false)
		t.Cleanup(ctx.Free)

		ctx.WinW, ctx.WinH = 240, 400
		ctx.Layout()

		img := gpu.NewRaster(240, 400)
		_, drawErr := ctx.Render(img, 240, 400, true)
		require.NoError(t, drawErr)

		gripX := a.Box().X + a.Box().W - panelGripW(a)/2
		gripY := a.Box().Y + panelHeaderH(a)/2
		ctx.Press(gripX, gripY, 0)

		var st *dragState

		for i, y := range []int{inner.Box().Y + inner.Box().H + 40, inner.Box().Y + inner.Box().H + 100, 360} {
			ctx.Motion(gripX, y, 0)

			st = panelDragState(a)
			require.NotNil(t, st)
			require.Greater(t, st.drawn.Y, inner.Box().Y+inner.Box().H, "the float leaves the parent's layout rect")

			_, drawErr := ctx.Render(img, 240, 400, false)
			require.NoError(t, drawErr)

			partial := append([]uint32(nil), img.Pixels()...)

			_, drawErr = ctx.Render(img, 240, 400, true)

			require.NoError(t, drawErr)
			require.Equal(t, partial, img.Pixels(), "damage missed pixels: motion %d", i)
		}

		hc := colors.RGBA(ctx.ThemeSnapshot().PanelHeader)
		p := pixel(img, a.Box().X+20, st.drawn.Y+4)
		require.InDelta(t, hc[0], float64((p>>16)&0xFF)/255, 0.02, "the float draws outside the parent")
	})
}

func TestPanel_Release(t *testing.T) {
	t.Run("PanelDragReleaseCommitsOnce", func(t *testing.T) {
		for _, tc := range dragCases {
			t.Run(tc.name, func(t *testing.T) {
				r := newDragRigIn(t, tc.parent)

				var moves []rasm.MoveEvent

				r.ctx.Tap = func(e rasm.Event) {
					if m, ok := e.(rasm.MoveEvent); ok {
						moves = append(moves, m)
					}
				}

				panels := [2]*Panel{r.a, r.b}
				dragged, sibling := panels[tc.from], panels[tc.to]
				r.press(t, dragged)

				to := r.cross(sibling, tc.from)
				r.ctx.Motion(to.X, to.Y, 0)

				st := panelDragState(dragged)

				require.NotNil(t, st)
				require.NotEqual(t, dragPoint{dragged.Box().X, dragged.Box().Y}, st.drawn)

				r.ctx.Release(to.X, to.Y, 0)
				require.Len(t, moves, 1, "exactly one EvMove")
				require.Equal(t, tc.from, moves[0].From)
				require.Equal(t, tc.to, moves[0].To)
				require.Same(t, &r.b.Base, r.root.ChildBase(0))
				require.Same(t, &r.a.Base, r.root.ChildBase(1))

				require.Zero(t, dragged.DragMode)
				require.Nil(t, panelDragState(dragged))
				require.Nil(t, r.ctx.Overlay().Node)
				require.Nil(t, r.ctx.Grab)

				dx, dy := panelDragOffset(dragged)
				require.Zero(t, dx+dy, "the panel sits at its committed slot")

				r.ctx.Layout()

				if r.horizontal {
					require.GreaterOrEqual(t, r.a.Box().X, r.b.Box().X+r.b.Box().W)
				} else {
					require.GreaterOrEqual(t, r.a.Box().Y, r.b.Box().Y+r.b.Box().H)
				}
			})
		}
	})

	t.Run("PanelDragPressReleaseKeepsOrder", func(t *testing.T) {
		r := newDragRig(t)

		var moves int

		r.ctx.Tap = func(e rasm.Event) {
			if _, ok := e.(rasm.MoveEvent); ok {
				moves++
			}
		}
		r.press(t, r.a)
		r.ctx.Release(r.gripX, r.gripAY, 0)

		require.Same(t, &r.a.Base, r.root.ChildBase(0))
		require.Zero(t, moves, "a press without motion is not a move")
		require.Zero(t, r.a.DragMode)
		require.Nil(t, panelDragState(r.a))
		require.Nil(t, r.ctx.Overlay().Node)
	})
}

func TestPanel_Cancel(t *testing.T) {
	for _, parent := range []string{"row", "column"} {
		for _, gesture := range []string{"press", "cross"} {
			t.Run(parent+" append after "+gesture, func(t *testing.T) {
				r := newDragRigIn(t, parent)
				r.press(t, r.b)

				if gesture == "cross" {
					to := r.before(r.a)
					r.ctx.Motion(to.X, to.Y, 0)
					require.Same(t, r.b, r.root.Child(0))
				}

				c := &Panel{Title: text.Text{String: "C"}}
				require.True(t, r.root.Add(c))
				r.ctx.CancelPress(0)
				require.Same(t, r.a, r.root.Child(0))
				require.Same(t, r.b, r.root.Child(1))
				require.Same(t, c, r.root.Child(2))
			})
		}
	}

	for _, tc := range []struct {
		name          string
		from          int
		start, finish bool
	}{
		{"keep divider", 0, true, true},
		{"enable resize dragging right pane", 1, false, true},
		{"enable resize dragging left pane", 0, false, true},
		{"disable resize dragging right pane", 1, true, false},
		{"disable resize dragging left pane", 0, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newDragRigIn(t, "split")
			w := rasm.As[*split.Split](r.root)
			w.SetResizable(tc.start)
			r.ctx.Layout()

			panes := [2]*Panel{r.a, r.b}
			r.press(t, panes[tc.from])

			to := r.cross(panes[1-tc.from], tc.from)
			r.ctx.Motion(to.X, to.Y, 0)
			require.Same(t, r.b, w.Child(0))
			w.SetResizable(tc.finish)
			r.ctx.CancelPress(0)
			require.Same(t, r.a, w.Child(0))
			require.Same(t, r.b, w.Child(w.ChildCount()-1))
			require.Nil(t, r.ctx.Overlay().Node)

			if tc.finish {
				require.Same(t, w.Divider(), w.Child(1))
			} else {
				require.Equal(t, 2, w.ChildCount())
			}
		})
	}

	cases := []struct {
		name   string
		cancel func(r *dragRig) int
	}{
		{"right click", func(r *dragRig) int { return r.ctx.ContextMenu(r.gripX, r.b.Box().Y+r.b.Box().H/2+2, 0) }},
		{"context cancel", func(r *dragRig) int { return r.ctx.Cancel(0) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newDragRig(t)

			var moves int

			r.ctx.Tap = func(e rasm.Event) {
				if _, ok := e.(rasm.MoveEvent); ok {
					moves++
				}
			}
			r.press(t, r.a)

			y := r.b.Box().Y + r.b.Box().H/2 + 2
			r.ctx.Motion(r.gripX, y, 0)

			require.Same(t, &r.b.Base, r.root.ChildBase(0))
			require.Equal(t, 1, tc.cancel(r))
			require.Same(t, &r.a.Base, r.root.ChildBase(0), "the cancel restores the order")
			require.Zero(t, r.a.DragMode)
			require.Nil(t, r.ctx.Overlay().Node)
			r.ctx.Release(r.gripX, y, 0)
			require.Zero(t, moves, "a cancelled drag emits no EvMove")
		})
	}
}

func TestPanel_Init(t *testing.T) {
	empty := rasm.Init(&Panel{Title: text.Text{String: "Closed"}, Collapsed: true, Pinned: true, Category: "Cat"})
	require.Equal(t, "Cat", empty.Category)
	require.Zero(t, empty.Body.ChildCount())

	p := rasm.Init(&Panel{
		Title:     text.Text{String: "Title"},
		Collapsed: true,
		Pinned:    true,
		Content:   []rasm.Widget{rasm.Init(&text.Text{String: "body"})},
	})
	require.Equal(t, "Title", p.TextValue())
	require.True(t, p.Collapsed)
	require.True(t, p.Pinned)

	p.Toggle()
	require.False(t, p.Collapsed)
	p.SetCollapsed(true)
	require.True(t, p.Collapsed)
	p.SetPinned(false)
	require.False(t, p.Pinned)
}

func TestPanel_Press(t *testing.T) {
	t.Run("PanelToggle", func(t *testing.T) {
		opened := true
		hdr := rasm.Init(&button.Button{String: "H"})
		p := rasm.Init(&Panel{
			Title:    text.Text{String: "First"},
			Header:   []rasm.Widget{hdr},
			OnToggle: func(open bool) { opened = open },
			Content:  []rasm.Widget{rasm.Init(&text.Text{String: "inside"})},
		})
		require.Equal(t, "panel", p.Type())
		require.Equal(t, "First", p.TextValue())

		body := &p.Body

		require.NotNil(t, body)
		require.Equal(t, 1, body.ChildCount())
		require.Equal(t, "inside", rasm.As[*text.Text](body.Child(0)).String)
		require.Same(t, body, p.Child(0))
		require.Same(t, hdr, p.Child(1))

		root := rasm.Init(&column.Column{Content: []rasm.Widget{p}})
		s := coretest.New(root, 400, 300)

		defer s.Close()

		s.Ctx.SetAnimations(false)
		s.Click(p.Box().X+5, p.Box().Y+5, 0)
		require.False(t, opened)
		require.True(t, p.Collapsed)
	})
}

func labelNode(s string) *rasm.Base {
	return rasm.Init(&text.Text{String: s}).BaseWidget()
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func newDragRig(t *testing.T) *dragRig {
	t.Helper()

	return newDragRigIn(t, "column")
}

func newDragRigIn(t *testing.T, parent string) *dragRig {
	t.Helper()

	a, b := rasm.Init(&Panel{Title: text.Text{String: "A"}}), rasm.Init(&Panel{Title: text.Text{String: "B"}})
	a.Body.Add(labelNode("A body content"))

	for range 5 {
		b.Body.Add(labelNode("B body content"))
	}

	root := newParent(parent, a, b)
	ctx := rasm.NewContext(root)
	ctx.SetAnimations(false)
	t.Cleanup(ctx.Free)

	ctx.WinW, ctx.WinH = 240, 400
	ctx.Layout()
	require.Positive(t, a.Box().H)
	require.Positive(t, b.Box().H)

	horizontal, _ := flex.Axis(root)

	return &dragRig{
		ctx: ctx, root: root, a: a, b: b,
		horizontal: horizontal,
		gripX:      grip(a).X,
		gripAY:     grip(a).Y,
	}
}

// grip is the press point on a panel's header grip.
func grip(n *Panel) dragPoint {
	return dragPoint{X: n.Box().X + n.Box().W - panelGripW(n)/2, Y: n.Box().Y + panelHeaderH(n)/2}
}

// past is a pointer place beyond n's midpoint on the parent's stack axis.
func (r *dragRig) past(n *Panel) dragPoint {
	p := grip(n)
	if r.horizontal {
		p.X = n.Box().X + n.Box().W/2 + 2
	} else {
		p.Y = n.Box().Y + n.Box().H/2 + 2
	}

	return p
}

// before is a pointer place before n's midpoint on the parent's stack axis.
func (r *dragRig) before(n *Panel) dragPoint {
	p := grip(n)
	if r.horizontal {
		p.X = n.Box().X + n.Box().W/2 - 2
	} else {
		p.Y = n.Box().Y + n.Box().H/2 - 2
	}

	return p
}

func (r *dragRig) press(t *testing.T, n *Panel) {
	t.Helper()

	p := grip(n)
	r.ctx.Press(p.X, p.Y, 0)
	require.Equal(t, r.ctx, n.Ctx())
	require.Same(t, &n.Base, r.ctx.Grab)
	require.Same(t, &n.Base, r.ctx.Overlay().Node)
}

func dragDestination(origin, start, to dragPoint, horizontal bool) dragPoint {
	if horizontal {
		origin.X += to.X - start.X
	} else {
		origin.Y += to.Y - start.Y
	}

	return origin
}

func newParent(name string, a, b *Panel) dragParent {
	switch name {
	case "row":
		return &row.Row{Content: []rasm.Widget{a, b}}
	case "split":
		return &split.Split{Left: a, Right: b}
	case "column":
		return &column.Column{Content: []rasm.Widget{a, b}}
	}

	panic("newParent: unknown " + name)
}

func (r *dragRig) cross(sibling *Panel, from int) dragPoint {
	if from == 0 {
		return r.past(sibling)
	}

	return r.before(sibling)
}
