// Tests for the touch model: tap, double tap, long press, the slop
// scroll, fling, two-finger pan/magnify/rotate and cancel.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strconv"

	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

type touchLog struct {
	press, release, drag, dbl int
	cancelled                 bool
	wheels                    []InputEvent
	gestures                  []struct {
		kind   int
		amount float32
	}
	items []MenuItem
}

func newTouchRig(t *testing.T, flags int) (*Context, *Node, *touchLog) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	log := &touchLog{}
	cls := NewClassFromFuncs(&Funcs{
		Name:  "touchbot-" + strconv.Itoa(len(defaultRegistry.classes)),
		Flags: flags,
		Press: func(n *Node, e *InputEvent) int { log.press++; return 1 },
		Dbl:   func(n *Node, e *InputEvent) int { log.dbl++; return 1 },
		Release: func(n *Node, e *InputEvent) int {
			log.release++
			return 1
		},
		Drag:         func(n *Node, e *InputEvent) int { log.drag++; return 1 },
		Cancel:       func(n *Node) { log.cancelled = true },
		Wheel:        func(n *Node, e *InputEvent) int { log.wheels = append(log.wheels, *e); return 1 },
		ContextItems: func(n *Node) []MenuItem { return log.items },
		Gesture: func(n *Node, e *InputEvent, kind int, amount float32) int {
			log.gestures = append(log.gestures, struct {
				kind   int
				amount float32
			}{kind, amount})
			return 1
		},
	})
	n := NewNodeOfClass(cls)
	n.X, n.Y, n.W, n.H = 0, 0, 300, 200
	root.Add(n)
	t.Cleanup(n.Free)
	return ctx, n, log
}

func lastWheel(log *touchLog) *InputEvent {
	if len(log.wheels) == 0 {
		return nil
	}
	return &log.wheels[len(log.wheels)-1]
}

func TestTouchTapNoHover(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	require.Equal(t, 0, ctx.Touch(1, TouchDown, 10, 10, 1000, 0))
	require.Equal(t, TouchTap, ctx.touch.State)
	require.Equal(t, 1, ctx.Touch(1, TouchUp, 10, 10, 1010, 0))
	require.Equal(t, 1, log.press)
	require.Equal(t, 1, log.release)
	require.Nil(t, ctx.Hover, "no hover stays behind a finger")
	require.Equal(t, TouchIdle, ctx.touch.State)
}

func TestTouchDoubleTap(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	ctx.Touch(1, TouchDown, 20, 20, 1000, 0)
	ctx.Touch(1, TouchUp, 20, 20, 1010, 0)
	ctx.Touch(2, TouchDown, 20, 20, 1100, 0)
	ctx.Touch(2, TouchUp, 20, 20, 1110, 0)
	require.Equal(t, 1, log.dbl)
}

func TestTouchLongPressContextMenu(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	log.items = []MenuItem{{Text: "Item"}}
	var opened *Node
	old := openMenu
	openMenu = func(c *Context, owner *Node, items []MenuItem, title, current string, x, y int) {
		opened = owner
	}
	t.Cleanup(func() { openMenu = old })

	ctx.Touch(1, TouchDown, 30, 30, 1000, 0)
	ctx.touch.LongPressAt = nowSeconds() - 0.01
	ctx.touchTick()
	require.NotNil(t, opened)
	require.Equal(t, TouchSpent, ctx.touch.State)
	require.Zero(t, log.press, "a held finger clicks nothing")
	ctx.Touch(1, TouchUp, 30, 30, 2000, 0)
	require.Zero(t, log.press)
}

func TestTouchSlopScrollAndFling(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	ctx.Touch(1, TouchDown, 100, 100, 1000, 0)
	require.Equal(t, 0, ctx.Touch(1, TouchMove, 100, 104, 1005, 0))
	require.Equal(t, TouchTap, ctx.touch.State, "within the slop")
	require.Empty(t, log.wheels)

	ctx.Touch(1, TouchMove, 100, 112, 1010, 0)
	require.Equal(t, TouchScroll, ctx.touch.State)
	w := lastWheel(log)
	require.NotNil(t, w)
	require.Equal(t, ScrollDrag, w.Phase)
	require.Equal(t, float32(4), w.WheelY, "scrolled from just past the slop")

	ctx.Touch(1, TouchMove, 100, 136, 1015, 0)
	require.Equal(t, 1, ctx.Touch(1, TouchUp, 100, 160, 1020, 0))
	require.True(t, ctx.touchAnimating(), "the lift flings on")

	// a deterministic fling step into the next wheel
	ctx.touch.FlingX = fling{DurationMS: 1}
	ctx.touch.FlingY = fling{DistancePx: -120, DurationMS: 200}
	ctx.touch.FlingDoneX, ctx.touch.FlingDoneY = 0, 0
	ctx.touch.FlingT0 = nowSeconds() - 0.1
	ctx.touchFrame()
	w = lastWheel(log)
	require.NotNil(t, w)
	require.Equal(t, ScrollFling, w.Phase)
	require.Less(t, w.WheelY, float32(0))
}

func TestTouchTwoFingerPanMagnifyRotate(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	ctx.Touch(1, TouchDown, 100, 100, 1000, 0)
	require.Equal(t, TouchTap, ctx.touch.State)
	ctx.Touch(2, TouchDown, 140, 100, 1000, 0)
	require.Equal(t, TouchPinch, ctx.touch.State)

	// spread: 40 -> 60 px, both fingers moved since the last update
	ctx.Touch(1, TouchMove, 90, 100, 1010, 0)
	ctx.Touch(2, TouchMove, 150, 100, 1020, 0)
	require.NotEmpty(t, log.gestures)
	require.Equal(t, GestureMagnify, log.gestures[0].kind)
	require.InDelta(t, 0.5, log.gestures[0].amount, 0.01)

	// turn: the pair goes from horizontal to vertical
	ctx.Touch(2, TouchMove, 120, 160, 1030, 0)
	ctx.Touch(1, TouchMove, 120, 40, 1040, 0)
	var rot *struct {
		kind   int
		amount float32
	}
	for i := range log.gestures {
		if log.gestures[i].kind == GestureRotate {
			rot = &log.gestures[i]
		}
	}
	require.NotNil(t, rot)
	require.InDelta(t, -90, rot.amount, 1)

	// pan: both fingers move right, the content follows the centre
	before := len(log.wheels)
	ctx.Touch(1, TouchMove, 130, 40, 1050, 0)
	ctx.Touch(2, TouchMove, 130, 160, 1060, 0)
	require.Greater(t, len(log.wheels), before)
	require.Equal(t, ScrollDrag, lastWheel(log).Phase)

	// one lifts: nothing more until every finger is up
	ctx.Touch(1, TouchUp, 130, 40, 1070, 0)
	require.Equal(t, TouchSpent, ctx.touch.State)
	ctx.Touch(2, TouchUp, 130, 160, 1080, 0)
	require.Equal(t, TouchIdle, ctx.touch.State)
}

func TestTouchPressAndCancel(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive|ClsDrags)
	ctx.Touch(1, TouchDown, 50, 50, 1000, 0)
	require.Equal(t, TouchPress, ctx.touch.State)
	require.Equal(t, 1, log.press)
	ctx.Touch(1, TouchMove, 70, 50, 1010, 0)
	require.Equal(t, 1, log.drag)

	require.Equal(t, 1, ctx.Cancel(0))
	require.True(t, log.cancelled)
	require.Equal(t, 1, log.release, "the class sees a cancelled release")
	ctx.Touch(1, TouchUp, 70, 50, 1020, 0)
	require.Equal(t, 1, log.release)
}

func TestTouchCancelTapClicksNothing(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	ctx.Touch(1, TouchDown, 10, 10, 1000, 0)
	ctx.CancelTouches() // the host's window lost focus
	require.Equal(t, TouchSpent, ctx.touch.State)
	ctx.Touch(1, TouchUp, 10, 10, 1010, 0)
	require.Zero(t, log.press)
	require.Zero(t, log.release)
}

func TestTouchCancel(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	ctx.Touch(1, TouchDown, 10, 10, 1000, 0)
	require.Equal(t, 1, ctx.Cancel(0))
	require.Equal(t, TouchSpent, ctx.touch.State)
	ctx.Touch(1, TouchUp, 10, 10, 1010, 0)
	require.Zero(t, log.press)
	require.Zero(t, log.release)
}

func TestTouchRawFlagClearsOnLift(t *testing.T) {
	ctx, _, _ := newTouchRig(t, ClsInteractive)
	ctx.Touch(1, TouchDown, 10, 10, 1000, 0)
	require.Equal(t, TouchTap, ctx.touch.State)
	ctx.Touch(1, TouchUp, 10, 10, 1010, 0)
	for i := 0; i < maxTouch; i++ {
		require.NotEqual(t, contactRaw, ctx.touch.C[i].role)
	}
}

func TestWindowTouchForwards(t *testing.T) {
	ctx, _, log := newTouchRig(t, ClsInteractive)
	w := &Window{ctx: ctx}
	require.Equal(t, 0, w.Touch(1, TouchDown, 20, 20, 1000, 0))
	require.Equal(t, 1, w.Touch(1, TouchUp, 20, 20, 1010, 0))
	require.Equal(t, 1, log.press)
	require.Equal(t, 0, (&Window{}).Touch(1, TouchDown, 0, 0, 0, 0))
}
