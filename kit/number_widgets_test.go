// Tests for the number field and slider classes: the value text, the
// expression parse, the drag/snap math pinned to hand-derived values,
// and the themed pixels.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func numberRig(t *testing.T, typ string) (*Context, *Node) {
	t.Helper()
	drawRig(160, 40)
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 160, 40
	root.X, root.Y, root.W, root.H = 0, 0, 160, 40
	n := NewNode(typ)
	root.Add(n)
	ctx.Layout()
	return ctx, n
}

func TestNumberText(t *testing.T) {
	num := NewNode("number")
	num.Value = 1.25
	require.Equal(t, "1.250", numberText(num))

	num.Flags |= NFInteger
	num.Value = 2.6
	require.Equal(t, "3", numberText(num), "integers round to nearest")
	num.Suffix = " px"
	require.Equal(t, "3 px", numberText(num), "integers keep the suffix")

	unit := NewNode("number")
	unit.Value = 1.25
	unit.Suffix = " m"
	require.Equal(t, "1.25 m", numberText(unit), "trailing zeros stripped")

	deg := NewNode("number")
	deg.Value = 90
	deg.Suffix = "°"
	require.Equal(t, "90°", numberText(deg))

	disp := NewNode("number")
	disp.Value = 1.25
	require.Equal(t, "1.250", BKNumberDisplay(disp), "number fields display their text")
	require.Equal(t, "", BKNumberDisplay(NewNode("button")))
}

func TestNumberFromText(t *testing.T) {
	n := NewNode("number")
	n.Suffix = " m"
	require.True(t, numberFromText(n, "2.5 m"), "the suffix comes off")
	require.InDelta(t, 2.5, n.Value, 1e-12)

	require.True(t, numberFromText(n, "1/3 + 2**2"))
	require.InDelta(t, 1.0/3.0+4.0, n.Value, 1e-12)

	before := n.Value
	require.False(t, numberFromText(n, "1 +"), "a bad expression is no number")
	require.Equal(t, before, n.Value)

	require.False(t, numberFromText(n, "1/0"), "a division by zero is no number")
	require.Equal(t, before, n.Value)

	i := NewNode("number")
	i.Flags |= NFInteger
	require.True(t, numberFromText(i, "7"))
	require.InDelta(t, 7.0, i.Value, 0)
}

func TestNumberSnap(t *testing.T) {
	integer := NewNode("number")
	integer.Flags |= NFInteger
	integer.Vmin, integer.Vmax = -100, 100
	require.InDelta(t, 20.0, snap(integer, 27, Ctrl), 1e-12)
	require.InDelta(t, 0.0, snap(integer, 27, Ctrl|Shift), 1e-12)

	float := NewNode("number")
	float.Vmin, float.Vmax = 0, 1
	require.InDelta(t, 0.4, snap(float, 0.37, Ctrl), 1e-12)
	require.InDelta(t, 0.37, snap(float, 0.37, Ctrl|Shift), 1e-12)
	float.Vmax = 1.04 // off the 0.1 snap grid, so the limit guard is visible
	require.InDelta(t, 1.04, snap(float, 1.04, Ctrl), 1e-12, "a limit never snaps")

	wide := NewNode("number")
	wide.Vmin, wide.Vmax = 0, 100
	require.InDelta(t, 37.0, snap(wide, 37.4, Ctrl), 1e-12, "unbounded floats snap as 20 wide")

	deg := NewNode("number")
	deg.Vmin, deg.Vmax = 0, 360
	deg.Suffix = "°"
	require.InDelta(t, 40.0, snap(deg, 37.4, Ctrl), 1e-12, "degrees keep their range")

	slider := NewNode("slider")
	require.InDelta(t, 0.4, snap(slider, 0.374, Ctrl), 1e-12)
	require.InDelta(t, 0.37, snap(slider, 0.374, Ctrl|Shift), 1e-12)
	slider.Vmin, slider.Vmax = 0, 100
	require.InDelta(t, 40.0, snap(slider, 37.44, Ctrl), 1e-12)
	require.InDelta(t, 37.0, snap(slider, 37.44, Ctrl|Shift), 1e-12)

	require.InDelta(t, 0.374, snap(float, 0.374, 0), 1e-12, "no Ctrl, no snap")
}

func TestNumberDragPastLimits(t *testing.T) {
	intNode := NewNode("number")
	intNode.Flags |= NFInteger
	intNode.Vmin, intNode.Vmax = 0, 10
	intNode.DragStart, intNode.DragX0 = 5, 100
	require.InDelta(t, 10.0, numberDragValue(intNode, 200, 0), 1e-12)
	require.InDelta(t, 116.0, intNode.DragX0, 1e-12, "the start point moved past the limit")
	require.InDelta(t, 9.0, numberDragValue(intNode, 190, 0), 1e-12, "dragging back responds at once")

	float := NewNode("number")
	float.Vmin, float.Vmax = 0, 1
	float.Step = 0.01
	float.DragStart, float.DragX0 = 0.9, 100
	require.InDelta(t, 1.0, numberDragValue(float, 120, 0), 1e-12)
	require.InDelta(t, 110.0, float.DragX0, 1e-9)
	require.InDelta(t, 0.99, numberDragValue(float, 119, 0), 1e-9)
}

func TestNumberCtrlClickBeginsEdit(t *testing.T) {
	ctx, n := numberRig(t, "number")
	n.SetValue(3.5)
	require.Equal(t, 1, n.Class.Press(n, &InputEvent{Mods: Ctrl}))
	require.NotNil(t, n.Edit)
	require.Equal(t, -1, n.DragMode)
	require.Equal(t, n, ctx.Focus)
	require.Equal(t, "3.500", n.Edit.Text)
	require.Equal(t, 0, n.Edit.Anchor)
	require.Equal(t, len(n.Edit.Text), n.Edit.Caret)
}

func TestNumberTypeAndReturnConfirms(t *testing.T) {
	_, n := numberRig(t, "number")
	n.SetValue(3.5)
	n.Class.Press(n, &InputEvent{Mods: Ctrl})
	require.NotNil(t, n.Edit)

	n.Class.Key(n, &InputEvent{Text: "2.5", Keysym: "2"})
	require.Equal(t, "2.5", n.Edit.Text)
	require.InDelta(t, 3.5, n.Value, 1e-12, "typing does not touch the value yet")

	require.Equal(t, 1, n.Class.Key(n, &InputEvent{Keysym: "Return"}))
	require.Nil(t, n.Edit)
	require.InDelta(t, 2.5, n.Value, 1e-12)
}

func TestNumberCancelRestoresDragOrig(t *testing.T) {
	ctx, n := numberRig(t, "number")
	linked := NewNode("number")
	n.Linked = []*Node{linked}
	n.LinkedStart = []float64{2}
	n.DragOrig = 3
	n.DragMode = 1
	n.SetValue(7)
	linked.SetValue(9)

	n.Class.Cancel(n)
	require.InDelta(t, 3.0, n.Value, 1e-12)
	require.InDelta(t, 2.0, linked.Value, 1e-12)
	require.Equal(t, -1, n.DragMode)

	// a multi-drag restores every collected field and drops the selection
	other := NewNode("number")
	other.Flags |= NFSelected
	other.SetValue(9)
	ctx.Multi = []*Node{other}
	ctx.MultiStart = []float64{4}
	n.DragMode = 2
	n.Class.Cancel(n)
	require.InDelta(t, 4.0, other.Value, 1e-12)
	require.Zero(t, other.Flags&NFSelected)
	require.Empty(t, ctx.Multi)

	// Escape while dragged cancels through the class hook
	t.Run("escape", func(t *testing.T) {
		ctx, n := numberRig(t, "number")
		n.SetValue(5)
		cx, cy := n.X+n.W/2, n.Y+n.H/2
		ctx.Press(cx, cy, 0)
		require.Equal(t, n, ctx.Grab)
		ctx.Motion(cx+40, cy, 0)
		require.Greater(t, n.Value, 5.0)
		require.Equal(t, 1, ctx.Key("", "Escape", 0))
		require.InDelta(t, 5.0, n.Value, 1e-12)
		require.Equal(t, -1, n.DragMode)
		ctx.Release(cx+40, cy, 0)
	})
}

func TestNumberAndSliderDraw(t *testing.T) {
	r := drawRig(140, 40)

	num := NewNode("number")
	num.Value = 3.5
	num.X, num.Y, num.W, num.H = 10, 10, 100, 20
	num.Class.Draw(testRD, num)
	require.Equal(t, uint32(0x00545454), pixel(r, num.X+num.W/2, num.Y+3),
		"the number field's inner color")

	sl := NewNode("slider")
	sl.Value = 0.5
	sl.X, sl.Y, sl.W, sl.H = 10, 10, 100, 20
	sl.Class.Draw(testRD, sl)
	require.Equal(t, uint32(0x004772B3), pixel(r, sl.X+10, sl.Y+3), "the filled half")
	require.Equal(t, uint32(0x00545454), pixel(r, sl.X+90, sl.Y+3), "the empty half")

	// the widget clamps the factor: past the range draws a full bar
	sl.Value = 2
	sl.Class.Draw(testRD, sl)
	require.Equal(t, uint32(0x004772B3), pixel(r, sl.X+90, sl.Y+3))
	sl.Value = -1
	sl.Class.Draw(testRD, sl)
	require.Equal(t, uint32(0x00545454), pixel(r, sl.X+10, sl.Y+3))
}

func TestNumberMultiDragCollectsAndEdits(t *testing.T) {
	SetAnimations(false)
	defer SetAnimations(true)
	a := NewNode("number")
	b := NewNode("number")
	for _, n := range []*Node{a, b} {
		n.Vmin, n.Vmax = 0, 100
	}
	a.Value, b.Value = 10, 20
	root := NewNode("column")
	a.Text = "A"
	b.Text = "B"
	root.Add(a)
	root.Add(b)
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 200
	root.X, root.Y, root.W, root.H = 0, 0, 200, 200
	ctx.Layout()

	require.Equal(t, 1, numberPress(a, &InputEvent{X: a.X + 10, Y: a.Y + 5}))
	require.Zero(t, a.DragMode)
	// a mostly vertical drag starts the gesture, collects B under the pointer
	ev := &InputEvent{X: a.X + 11, Y: b.Y + 5, Dx: 1, Dy: b.Y - a.Y}
	numberDrag(a, ev) // the gesture decides: collects the start field
	numberDrag(a, ev) // and the field under the pointer
	require.Equal(t, 2, a.DragMode)
	require.Len(t, ctx.Multi, 2)
	require.Contains(t, ctx.Multi, a)
	require.Contains(t, ctx.Multi, b)
	require.NotZero(t, b.Flags&NFSelected)

	// moving past the x threshold edits them all by the same motion
	ev2 := &InputEvent{X: ctx.MultiX0 + 10, Y: b.Y + 5, Dx: 10, Dy: b.Y - a.Y}
	numberDrag(a, ev2) // crosses the threshold: switch to editing
	require.Equal(t, 3, a.DragMode)
	numberDrag(a, &InputEvent{X: ctx.MultiX0 + 10, Y: b.Y + 5, Dx: 10, Dy: b.Y - a.Y})
	require.InDelta(t, 11.0, a.Value, 1e-9)
	require.InDelta(t, 21.0, b.Value, 1e-9)

	// release clears the collection and the selection flags
	require.Equal(t, 1, numberRelease(a, &InputEvent{Dragged: true}))
	require.Empty(t, ctx.Multi)
	require.Zero(t, b.Flags&NFSelected)
}

func TestForgetClearsMultiDrag(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	n := NewNode("number")
	root.Add(n)
	ctx.Multi = []*Node{n}
	ctx.MultiStart = []float64{1}
	ctx.forget(n)
	require.Empty(t, ctx.Multi)
}
