// Tests for the number field and slider classes: the value text, the
// expression parse, the drag/snap math pinned to hand-derived values,
// and the themed pixels.
// SPDX-License-Identifier: GPL-3.0-or-later
package number

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestNumberSetters(t *testing.T) {
	w := NewNumber()
	w.SetRange(-4, 12)
	w.SetStep(0.25)
	w.SetPrecision(5)

	require.Equal(t, -4.0, w.Vmin)
	require.Equal(t, 12.0, w.Vmax)
	require.Equal(t, 0.25, w.Step)
	require.Equal(t, 5, w.Precision)
	require.NotZero(t, w.Flags&kit.NFHasMin)
	require.NotZero(t, w.Flags&kit.NFHasMax)

	slider := NewSlider()
	slider.SetRange(2, 8)
	require.Equal(t, 2.0, slider.Vmin)
	require.Equal(t, 8.0, slider.Vmax)

	var nilNumber *Number
	nilNumber.SetRange(0, 1)
	nilNumber.SetStep(1)
	nilNumber.SetPrecision(0)
}

func numberRig(t *testing.T) (*kit.Context, *kit.Node) {
	t.Helper()
	drawRig(160, 40)
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 160, 40
	root.X, root.Y, root.W, root.H = 0, 0, 160, 40
	n := NewNumber().BaseWidget()
	root.Add(n)
	ctx.Layout()

	return ctx, n
}

func TestNumberText(t *testing.T) {
	num := NewNumber().BaseWidget()
	num.Value = 1.25
	require.Equal(t, "1.250", numberText(num))

	num.Flags |= kit.NFInteger
	num.Value = 2.6
	require.Equal(t, "3", numberText(num), "integers round to nearest")
	num.Suffix = " px"
	require.Equal(t, "3 px", numberText(num), "integers keep the suffix")

	unit := NewNumber().BaseWidget()
	unit.Value = 1.25
	unit.Suffix = " m"
	require.Equal(t, "1.25 m", numberText(unit), "trailing zeros stripped")

	deg := NewNumber().BaseWidget()
	deg.Value = 90
	deg.Suffix = "°"
	require.Equal(t, "90°", numberText(deg))

	disp := NewNumber().BaseWidget()
	disp.Value = 1.25
	require.Equal(t, "1.250", NumberDisplay(disp), "number fields display their text")
	require.Equal(t, "", NumberDisplay(kit.NewLabel().BaseWidget()))
}

func TestNumberFromText(t *testing.T) {
	n := NewNumber().BaseWidget()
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

	i := NewNumber().BaseWidget()
	i.Flags |= kit.NFInteger
	require.True(t, numberFromText(i, "7"))
	require.InDelta(t, 7.0, i.Value, 0)
}

func TestNumberSnap(t *testing.T) {
	integer := NewNumber().BaseWidget()
	integer.Flags |= kit.NFInteger
	integer.Vmin, integer.Vmax = -100, 100
	require.InDelta(t, 20.0, Snap(integer, 27, kit.Ctrl), 1e-12)
	require.InDelta(t, 0.0, Snap(integer, 27, kit.Ctrl|kit.Shift), 1e-12)

	float := NewNumber().BaseWidget()
	float.Vmin, float.Vmax = 0, 1
	require.InDelta(t, 0.4, Snap(float, 0.37, kit.Ctrl), 1e-12)
	require.InDelta(t, 0.37, Snap(float, 0.37, kit.Ctrl|kit.Shift), 1e-12)
	float.Vmax = 1.04 // off the 0.1 snap grid, so the limit guard is visible
	require.InDelta(t, 1.04, Snap(float, 1.04, kit.Ctrl), 1e-12, "a limit never snaps")

	wide := NewNumber().BaseWidget()
	wide.Vmin, wide.Vmax = 0, 100
	require.InDelta(t, 37.0, Snap(wide, 37.4, kit.Ctrl), 1e-12, "unbounded floats snap as 20 wide")

	deg := NewNumber().BaseWidget()
	deg.Vmin, deg.Vmax = 0, 360
	deg.Suffix = "°"
	require.InDelta(t, 40.0, Snap(deg, 37.4, kit.Ctrl), 1e-12, "degrees keep their range")

	slider := NewSlider().BaseWidget()
	require.InDelta(t, 0.4, Snap(slider, 0.374, kit.Ctrl), 1e-12)
	require.InDelta(t, 0.37, Snap(slider, 0.374, kit.Ctrl|kit.Shift), 1e-12)
	slider.Vmin, slider.Vmax = 0, 100
	require.InDelta(t, 40.0, Snap(slider, 37.44, kit.Ctrl), 1e-12)
	require.InDelta(t, 37.0, Snap(slider, 37.44, kit.Ctrl|kit.Shift), 1e-12)

	require.InDelta(t, 0.374, Snap(float, 0.374, 0), 1e-12, "no kit.Ctrl, no snap")
}

func TestNumberDragKeepsPressTarget(t *testing.T) {
	ctx, n := numberRig(t)
	other := NewNumber().BaseWidget()
	ctx.Root.Add(other)
	ctx.WinH, ctx.Root.H = 120, 120
	ctx.Layout()
	n.Vmin, n.Vmax = 0, 100
	n.SetValue(50)
	x, y := n.X+n.W/2, n.Y+n.H/2
	oy := other.Y + other.H/2
	var wx, wy int
	ctx.SetHost(kit.HostFuncs{WarpFunc: func(x, y int) { wx, wy = x, y }})

	ctx.Press(x, y, 0)
	ctx.Motion(x+30, y, 0)
	first := n.Value
	ctx.Motion(x+40, oy, 0)
	require.Greater(t, n.Value, first)
	require.Same(t, n, ctx.Hover)
	require.Equal(t, [2]int{x, y}, [2]int{ctx.PointerX, ctx.PointerY})

	ctx.Motion(ctx.WinW+10, oy, 0)
	before := n.Value
	ctx.Motion(ctx.WinW+12, oy, 0)
	edge := n.Value
	require.Less(t, edge-before, 1.0)
	ctx.Motion(wx, wy, 0)
	require.Equal(t, edge, n.Value)
	ctx.Motion(wx-10, wy, 0)
	require.Less(t, n.Value, edge)
	ctx.Release(wx-10, wy, 0)
	require.Equal(t, [2]int{x, y}, [2]int{wx, wy})
	ctx.Motion(x, oy, 0)
	require.Same(t, other, ctx.Hover)
}

func TestSliderVerticalStartOnlyEditsSlider(t *testing.T) {
	ctx, angle := numberRig(t)
	defer ctx.Free()
	slider := NewSlider().BaseWidget()
	ctx.Root.Add(slider)
	ctx.WinH, ctx.Root.H = 120, 120
	ctx.Layout()
	angle.Vmin, angle.Vmax, angle.Value = 0, 360, 45
	slider.Vmin, slider.Vmax, slider.Value = -1, 1, 0
	x, y := slider.X+slider.W/2, slider.Y+slider.H/2
	above := angle.Y + angle.H/2

	ctx.Press(x, y, 0)
	ctx.Motion(x, y-8, 0)
	ctx.Motion(x, above, 0)
	ctx.Motion(x+15, above, 0)
	ctx.Motion(x+35, above, 0)
	require.Greater(t, slider.Value, 0.0)
	require.Equal(t, 45.0, angle.Value)
	require.Zero(t, angle.Flags&kit.NFSelected)
	ctx.Motion(x-20, above, 0)
	ctx.Release(x-20, above, 0)
	require.Less(t, slider.Value, 0.0)
	require.Equal(t, 45.0, angle.Value)
}

func TestNumberScrubsAfterVerticalStart(t *testing.T) {
	ctx, angle := numberRig(t)
	defer ctx.Free()
	slider := NewSlider().BaseWidget()
	ctx.Root.Add(slider)
	ctx.WinH, ctx.Root.H = 120, 120
	ctx.Layout()
	angle.Vmin, angle.Vmax, angle.Value, angle.Step = 0, 360, 45, 5
	slider.Vmin, slider.Vmax, slider.Value = -1, 1, 0
	x, y := angle.X+angle.W/2, angle.Y+angle.H/2

	ctx.Press(x, y, 0)
	ctx.Motion(x, y+8, 0)
	require.Equal(t, 45.0, angle.Value)
	ctx.Motion(x+12, y+8, 0)
	require.Greater(t, angle.Value, 45.0)
	require.Zero(t, angle.Flags&kit.NFSelected)
	ctx.Motion(x-6, slider.Y+slider.H/2, 0)
	ctx.Release(x-6, slider.Y+slider.H/2, 0)
	require.Less(t, angle.Value, 45.0)
	require.Zero(t, slider.Value)
}

func TestNumberDragPastLimits(t *testing.T) {
	intNode := NewNumber().BaseWidget()
	intNode.Flags |= kit.NFInteger
	intNode.Vmin, intNode.Vmax = 0, 10
	intWidget := intNode.Widget.(*Number)
	intWidget.DragStart, intWidget.DragX0 = 5, 100
	require.InDelta(t, 10.0, numberDragValue(intNode, 200, 0), 1e-12)
	require.InDelta(t, 116.0, intWidget.DragX0, 1e-12, "the start point moved past the limit")
	require.InDelta(t, 9.0, numberDragValue(intNode, 190, 0), 1e-12, "dragging back responds at once")

	float := NewNumber().BaseWidget()
	float.Vmin, float.Vmax = 0, 1
	float.Step = 0.01
	floatWidget := float.Widget.(*Number)
	floatWidget.DragStart, floatWidget.DragX0 = 0.9, 100
	require.InDelta(t, 1.0, numberDragValue(float, 120, 0), 1e-12)
	require.InDelta(t, 110.0, floatWidget.DragX0, 1e-9)
	require.InDelta(t, 0.99, numberDragValue(float, 119, 0), 1e-9)
}

func TestNumberCtrlClickBeginsEdit(t *testing.T) {
	ctx, n := numberRig(t)
	n.SetValue(3.5)
	require.Equal(t, 1, n.Widget.(kit.Presser).Press(&kit.InputEvent{Mods: kit.Ctrl}))
	require.NotNil(t, n.Edit)
	require.Equal(t, -1, n.DragMode)
	require.Equal(t, n, ctx.Focus)
	require.Equal(t, "3.500", n.Edit.Text)
	require.Equal(t, 0, n.Edit.Anchor)
	require.Equal(t, len(n.Edit.Text), n.Edit.Caret)
}

func TestNumberTypeAndReturnConfirms(t *testing.T) {
	_, n := numberRig(t)
	n.SetValue(3.5)
	n.Widget.(kit.Presser).Press(&kit.InputEvent{Mods: kit.Ctrl})
	require.NotNil(t, n.Edit)

	n.Widget.(kit.KeyHandler).Key(&kit.InputEvent{Text: "2.5", Keysym: "2"})
	require.Equal(t, "2.5", n.Edit.Text)
	require.InDelta(t, 3.5, n.Value, 1e-12, "typing does not touch the value yet")

	require.Equal(t, 1, n.Widget.(kit.KeyHandler).Key(&kit.InputEvent{Keysym: "Return"}))
	require.Nil(t, n.Edit)
	require.InDelta(t, 2.5, n.Value, 1e-12)
}

func TestNumberCancelRestoresDragOrig(t *testing.T) {
	_, n := numberRig(t)
	linked := NewNumber().BaseWidget()
	n.Linked = []*kit.Node{linked}
	n.LinkedStart = []float64{2}
	n.Widget.(*Number).DragOrig = 3
	n.DragMode = 1
	n.SetValue(7)
	linked.SetValue(9)

	n.Widget.(kit.Canceler).Cancel()
	require.InDelta(t, 3.0, n.Value, 1e-12)
	require.InDelta(t, 2.0, linked.Value, 1e-12)
	require.Equal(t, -1, n.DragMode)

	// a multi-drag restores every collected field and drops the selection
	other := NewNumber().BaseWidget()
	other.Flags |= kit.NFSelected
	other.SetValue(9)
	numberState(n).multi = []dragField{{other, 4}}
	n.DragMode = 2
	n.Widget.(kit.Canceler).Cancel()
	require.InDelta(t, 4.0, other.Value, 1e-12)
	require.Zero(t, other.Flags&kit.NFSelected)
	require.Empty(t, numberState(n).multi)

	// Escape while dragged cancels through the class hook
	t.Run("escape", func(t *testing.T) {
		ctx, n := numberRig(t)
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

func TestRemovingCollectedFieldEndsMultiDrag(t *testing.T) {
	root := kit.NewColumn()
	owner, other := NewNumber(), NewSlider()
	root.Add(owner)
	root.Add(other)
	ctx := kit.NewContext(root)
	defer ctx.Free()
	ctx.Grab = owner.BaseWidget()
	owner.DragMode = 2
	owner.Flags |= kit.NFSelected
	other.Flags |= kit.NFSelected
	owner.multi = []dragField{{ctx.Grab, 1}, {other.BaseWidget(), 2}}

	root.Remove(other)

	require.Empty(t, owner.multi)
	require.Equal(t, -1, owner.DragMode)
	require.Zero(t, owner.Flags&kit.NFSelected)
	require.Zero(t, other.Flags&kit.NFSelected)
}

func TestMultiDragStopsWhenCallbackRemovesField(t *testing.T) {
	for _, action := range []string{"drag", "cancel"} {
		t.Run(action, func(t *testing.T) {
			root := kit.NewColumn()
			owner, other := NewNumber(), NewNumber()
			root.Add(owner)
			root.Add(other)
			ctx := kit.NewContext(root)
			defer ctx.Free()
			ctx.Grab = owner.BaseWidget()
			owner.DragMode = 3
			owner.Value, other.Value = 5, 9
			owner.multi = []dragField{{ctx.Grab, 1}, {other.BaseWidget(), 2}}
			owner.OnChange = func(*kit.Node) { root.Remove(other) }

			if action == "cancel" {
				owner.Cancel()
			} else {
				owner.Drag(&kit.InputEvent{X: 10})
			}
			require.Nil(t, other.Parent)
			require.Equal(t, 9.0, other.Value)
		})
	}
}

func TestNumberAndSliderDraw(t *testing.T) {
	r := drawRig(140, 40)

	num := NewNumber().BaseWidget()
	num.Value = 3.5
	num.X, num.Y, num.W, num.H = 10, 10, 100, 20
	num.Widget.(kit.Drawer).Draw(testRD)
	require.Equal(t, uint32(0x00545454), pixel(r, num.X+num.W/2, num.Y+3),
		"the number field's inner color")

	sl := NewSlider().BaseWidget()
	sl.Value = 0.5
	sl.X, sl.Y, sl.W, sl.H = 10, 10, 100, 20
	sl.Widget.(kit.Drawer).Draw(testRD)
	require.Equal(t, uint32(0x004772B3), pixel(r, sl.X+10, sl.Y+3), "the filled half")
	require.Equal(t, uint32(0x00545454), pixel(r, sl.X+90, sl.Y+3), "the empty half")

	// the widget clamps the factor: past the range draws a full bar
	sl.Value = 2
	sl.Widget.(kit.Drawer).Draw(testRD)
	require.Equal(t, uint32(0x004772B3), pixel(r, sl.X+90, sl.Y+3))
	sl.Value = -1
	sl.Widget.(kit.Drawer).Draw(testRD)
	require.Equal(t, uint32(0x00545454), pixel(r, sl.X+10, sl.Y+3))
}

func TestNumberMultiDragCollectsAndEdits(t *testing.T) {
	kit.SetAnimations(false)
	defer kit.SetAnimations(true)
	a := NewNumber().BaseWidget()

	b := NewNumber().BaseWidget()
	for _, n := range []*kit.Node{a, b} {
		n.Vmin, n.Vmax = 0, 100
	}
	a.Value, b.Value = 10, 20
	root := kit.NewColumn().BaseWidget()
	a.Text = "A"
	b.Text = "B"
	root.Add(a)
	root.Add(b)
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 200, 200
	root.X, root.Y, root.W, root.H = 0, 0, 200, 200
	ctx.Layout()

	require.Equal(t, 1, numberPress(a, &kit.InputEvent{X: a.X + 10, Y: a.Y + 5}))
	require.Zero(t, a.DragMode)
	// a mostly vertical drag starts the gesture, collects B under the pointer
	ev := &kit.InputEvent{X: a.X + 11, Y: b.Y + 5, Dx: 1, Dy: b.Y - a.Y}
	numberDrag(a, ev) // the gesture decides: collects the start field
	numberDrag(a, ev) // and the field under the pointer
	require.Equal(t, 2, a.DragMode)
	require.Equal(t, []dragField{{a, 10}, {b, 20}}, numberState(a).multi)
	require.NotZero(t, b.Flags&kit.NFSelected)

	// moving past the x threshold edits them all by the same motion
	ev2 := &kit.InputEvent{X: ev.X + 10, Y: b.Y + 5, Dx: 10, Dy: b.Y - a.Y}
	numberDrag(a, ev2) // crosses the threshold: switch to editing
	require.Equal(t, 3, a.DragMode)
	ev2.X += 10
	numberDrag(a, ev2)
	require.InDelta(t, 11.0, a.Value, 1e-9)
	require.InDelta(t, 21.0, b.Value, 1e-9)

	// release clears the collection and the selection flags
	require.Equal(t, 1, numberRelease(a, &kit.InputEvent{Dragged: true}))
	require.Empty(t, numberState(a).multi)
	require.Zero(t, b.Flags&kit.NFSelected)
}
