// Tests for custom nodes: the event/frame/draw/free lifecycle, multi-button
// input, keys, wheel, gestures, touch modes and the frame timer.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

type customLog struct {
	events []CustomEvent
	frames int
	draws  int
	frees  int
	drawN  [4]int
}

type customTestClass struct {
	w, h int
	customLog
	freed any
}

func (c *customTestClass) NaturalSize() (int, int) {
	return c.w, c.h
}

func (c *customTestClass) Event(_ any, _ *Node, e *CustomEvent) int {
	c.events = append(c.events, *e)

	return 1
}

func (c *customTestClass) Frame(any, *Node) {
	c.frames++
}

func (c *customTestClass) Draw(_ any, _ *Node, _ *gpu.Raster, rect [4]int) {
	c.draws++
	c.drawN = rect
}

func (c *customTestClass) Free(data any, _ *Node) {
	c.frees++
	c.freed = data
}

func newCustomRig(t *testing.T, cls customTestClass, data any) (*Context, *Node, *customLog, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	root := InitBase(&Base{Meta: Metadata{Name: "roottest"}})
	ctx := NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n := NewCustom().BaseWidget()
	root.Add(n)
	require.True(t, CustomSet(n, &cls, data))
	w, h := Natural(n, testRD)
	n.X, n.Y, n.W, n.H = 0, 0, w, h
	ctx.Configure(300, 200)
	t.Cleanup(n.Free)

	return ctx, n, &cls.customLog, r
}

func customEvents(log *customLog, typ int) []CustomEvent {
	var out []CustomEvent

	for _, e := range log.events {
		if e.Type == typ {
			out = append(out, e)
		}
	}

	return out
}

func TestCustomLifecycle(t *testing.T) {
	cls := customTestClass{w: 40, h: 24}
	ctx, n, log, r := newCustomRig(t, cls, "payload")
	require.Equal(t, 40, n.W)
	require.Equal(t, 24, n.H)
	require.Equal(t, "payload", CustomData(n))
	require.Equal(t, ctx, NodeContext(n))

	ctx.Render(r, 300, 200, true)
	require.Equal(t, 1, log.frames, "the first render frames")
	require.GreaterOrEqual(t, log.draws, 1)
	require.Equal(t, [4]int{n.X, n.Y, n.W, n.H}, log.drawN)

	// a second frame with nothing pending: no frame callback
	ctx.Render(r, 300, 200, false)
	require.Equal(t, 1, log.frames)

	CustomRequestFrame(n, 0)
	require.True(t, ctx.Animating())
	ctx.Render(r, 300, 200, false)
	require.Equal(t, 2, log.frames)
	require.False(t, ctx.Animating())

	n.Free()
	require.Equal(t, 1, log.frees)
	require.Nil(t, customOf(n))
}

func TestCustomDefaultSize(t *testing.T) {
	ctx, n, _, _ := newCustomRig(t, customTestClass{}, nil)
	require.Equal(t, 8*Unit(), n.W)
	require.Equal(t, 8*Unit(), n.H)
	_ = ctx
}

func TestCustomMultiButtonAndFocus(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 80, h: 50}, nil)
	x, y := n.X+10, n.Y+10

	require.Equal(t, 1, ctx.Press(x, y, 0))
	press := customEvents(log, CustomPress)
	require.Len(t, press, 1)
	require.Equal(t, 1, press[0].Button)
	require.Equal(t, 1, press[0].Clicks)
	require.Equal(t, float32(10), press[0].X)
	require.Equal(t, float32(10), press[0].Y)
	require.Equal(t, n, ctx.Focus)
	require.True(t, CustomHasFocus(n))
	require.Len(t, customEvents(log, CustomFocus), 1)

	// every motion, no drag threshold
	require.False(t, ctx.Dragging)
	require.Equal(t, 1, ctx.Motion(x+1, y+1, 0))
	motion := customEvents(log, CustomMotion)
	require.Len(t, motion, 1)
	require.False(t, ctx.Dragging)

	// a host's pointer-left sentinel keeps the last position, no event
	require.Equal(t, 0, ctx.Motion(-100000, -100000, 0))
	require.Len(t, customEvents(log, CustomMotion), 1)
	require.Equal(t, n, ctx.Hover)

	// other buttons arrive as their own press/release
	require.Equal(t, 1, ctx.Button(x, y, 2, false, 0))
	require.Equal(t, 1, ctx.Button(x, y, 2, true, 0))
	press = customEvents(log, CustomPress)
	require.Len(t, press, 2)
	require.Equal(t, 2, press[1].Button)
	require.NotZero(t, press[1].Mods&Button2)
	rel := customEvents(log, CustomRelease)
	require.Len(t, rel, 1)
	require.Equal(t, 2, rel[0].Button)

	// the context menu is button 3 on the grabbed custom node
	require.Equal(t, 1, ctx.ContextMenu(x, y, 0))
	press = customEvents(log, CustomPress)
	require.Len(t, press, 3)
	require.Equal(t, 3, press[2].Button)

	require.Equal(t, 1, ctx.Release(x, y, 0))
	rel = customEvents(log, CustomRelease)
	require.Len(t, rel, 2)
	require.Equal(t, 1, rel[1].Button)
	require.Nil(t, ctx.Grab)
}

func TestCustomDoubleClickAndBlur(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 80, h: 50}, nil)
	x, y := n.X+10, n.Y+10
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	ctx.Press(x, y, 0)
	press := customEvents(log, CustomPress)
	require.Len(t, press, 2)
	require.Equal(t, 2, press[1].Clicks, "the second press is a double click")
	require.Nil(t, ctx.LastClickNode)

	ctx.EndEdit(true)
	require.Len(t, customEvents(log, CustomBlur), 1)
	require.Nil(t, ctx.Focus)
}

func TestCustomKeyAndWheel(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 80, h: 50}, nil)
	x, y := n.X+5, n.Y+5
	ctx.Press(x, y, 0)

	require.Equal(t, 1, ctx.Key("a", "a", Shift))
	keys := customEvents(log, CustomKey)
	require.Len(t, keys, 1)
	require.Equal(t, "a", keys[0].Text)
	require.Equal(t, "a", keys[0].Keysym)
	require.Equal(t, Shift, keys[0].Mods)

	require.Equal(t, 1, ctx.KeyRelease("a", Shift))
	ups := customEvents(log, CustomKeyUp)
	require.Len(t, ups, 1)
	require.Equal(t, "a", ups[0].Keysym)

	require.Equal(t, 1, ctx.Scroll(x, y, 0.5, -1.5, 0))
	wh := customEvents(log, CustomWheel)
	require.Len(t, wh, 1)
	require.Equal(t, float32(0.5), wh[0].WheelX)
	require.Equal(t, float32(-1.5), wh[0].WheelY)

	require.Equal(t, 1, ctx.Magnify(x, y, 0.25, 0))
	mag := customEvents(log, CustomMagnify)
	require.Len(t, mag, 1)
	require.Equal(t, float32(0.25), mag[0].Magnify)

	require.Equal(t, 1, ctx.Rotate(x, y, 12.5, 0))
	rot := customEvents(log, CustomRotate)
	require.Len(t, rot, 1)
	require.Equal(t, float32(12.5), rot[0].Rotate)
	ctx.Release(x, y, 0)
}

func TestCustomWheelFromDelta(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 60, h: 40}, nil)
	x, y := n.X+5, n.Y+5
	require.Equal(t, 1, ctx.Wheel(x, y, -1, 0))
	wh := customEvents(log, CustomWheel)
	require.Len(t, wh, 1)
	require.Equal(t, float32(-1), wh[0].WheelY)
}

func TestCustomCursor(t *testing.T) {
	ctx, n, _, _ := newCustomRig(t, customTestClass{w: 60, h: 40}, nil)
	ctx.Motion(n.X+5, n.Y+5, 0)
	require.Equal(t, n, ctx.Hover)
	CustomSetCursor(n, CursorHand)
	require.Equal(t, CursorHand, ctx.Cursor)
	CustomSetCursor(n, CursorDefault)
	require.Equal(t, CursorDefault, ctx.Cursor)
}

func TestCustomTouchModes(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 100, h: 100}, nil)
	x, y := float32(n.X+20), float32(n.Y+20)

	require.Equal(t, TouchModeScroll, customTouchMode(n))
	CustomSetTouch(n, TouchModeRaw)
	require.Equal(t, TouchModeRaw, customTouchMode(n))

	require.Equal(t, 1, ctx.Touch(7, TouchDown, x, y, 1000, 0))
	touch := customEvents(log, CustomTouch)
	require.Len(t, touch, 1)
	require.Equal(t, 7, touch[0].TouchID)
	require.Equal(t, TouchDown, touch[0].TouchPhase)
	require.Equal(t, n, ctx.Focus, "the first raw contact takes the focus")

	ctx.Touch(7, TouchMove, x+4, y, 1010, 0)
	ctx.Touch(7, TouchUp, x+4, y, 1020, 0)
	touch = customEvents(log, CustomTouch)
	require.Len(t, touch, 3)
	require.Equal(t, TouchMove, touch[1].TouchPhase)
	require.Equal(t, TouchUp, touch[2].TouchPhase)
}

func TestCustomPointerTouchMode(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 100, h: 100}, nil)
	CustomSetTouch(n, TouchModePointer)
	x, y := float32(n.X+20), float32(n.Y+20)
	require.Equal(t, 1, ctx.Touch(1, TouchDown, x, y, 1000, 0))
	require.Len(t, customEvents(log, CustomPress), 1)
	ctx.Touch(1, TouchMove, x+10, y, 1010, 0)
	require.NotEmpty(t, customEvents(log, CustomMotion))
	ctx.Touch(1, TouchUp, x+10, y, 1020, 0)
	require.NotEmpty(t, customEvents(log, CustomRelease))
}

func TestCustomFrameTimer(t *testing.T) {
	var fire []func()
	var requested int
	cls := customTestClass{w: 20, h: 20}
	ctx, n, log, r := newCustomRig(t, cls, nil)
	ctx.SetHost(HostFuncs{
		RequestFunc:  func() { requested++ },
		CanSchedule_: true,
		AfterFunc: func(ms int, f func()) Timer {
			fire = append(fire, f)

			return nil
		},
	})

	CustomRequestFrame(n, 50)
	require.NotEmpty(t, fire)

	ctx.Render(r, 300, 200, true) // the first render ran its frame
	before := log.frames

	// the wake is due: BK_timer fires it, then frames and renders
	c := customOf(n)
	c.wakeAt = NowSeconds() - 0.001
	fire[len(fire)-1]()
	require.True(t, c.wantFrame)
	require.True(t, ctx.Animating())
	require.Greater(t, requested, 0)
	ctx.Render(r, 300, 200, false)
	require.Equal(t, before+1, log.frames)

	// a demand frame requests the host right away
	requested = 0
	CustomRequestFrame(n, 0)
	require.Equal(t, 1, requested)
}

func TestCustomFreeFromNodeFree(t *testing.T) {
	cls := customTestClass{w: 20, h: 20}
	n := NewCustom().BaseWidget()
	require.True(t, CustomSet(n, &cls, "owned"))
	n.Free()
	require.Equal(t, "owned", cls.freed)
}

func TestCustomTouchFallback(t *testing.T) {
	require.Equal(t, TouchModeScroll, customTouchMode(NewLabel().BaseWidget()))
	n := NewCustom().BaseWidget()
	defer n.Free()
	require.True(t, CustomSet(n, new(frameCounter), nil))
	CustomSetTouch(n, TouchModeRaw)
	require.Equal(t, TouchModeScroll, customTouchMode(n))
}

func TestEvalNumberWrapper(t *testing.T) {
	v, ok := EvalNumber("2*pi")
	require.True(t, ok)
	require.InDelta(t, 6.28318, v, 1e-4)
	_, ok = EvalNumber("nope(")
	require.False(t, ok)
}
