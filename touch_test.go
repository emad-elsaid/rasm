// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the touch model: tap, double tap, long press, the slop
// scroll, fling, two-finger pan/magnify/rotate and cancel.

package rasm

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scrollphysics"
	"github.com/stretchr/testify/require"
)

type touchLog struct {
	press, release, drag, dbl int
	cancelled                 bool
	wheels                    []input.Event
	gestures                  []struct {
		kind   int
		amount float32
	}
	items []MenuItem
}

type touchTestClass struct {
	Base
	log *touchLog
}

func (c *touchTestClass) Press(*input.Event) int {
	c.log.press++

	return 1
}

func (c *touchTestClass) Dbl(*input.Event) int {
	c.log.dbl++

	return 1
}

func (c *touchTestClass) Release(*input.Event) int {
	c.log.release++

	return 1
}

func (c *touchTestClass) Drag(*input.Event) int {
	c.log.drag++

	return 1
}

func (c *touchTestClass) Cancel() {
	c.log.cancelled = true
}

func (c *touchTestClass) Wheel(e *input.Event) int {
	c.log.wheels = append(c.log.wheels, *e)

	return 1
}

func (c *touchTestClass) ContextItems() []MenuItem {
	return c.log.items
}

func (c *touchTestClass) Gesture(_ *input.Event, kind int, amount float32) int {
	c.log.gestures = append(c.log.gestures, struct {
		kind   int
		amount float32
	}{kind, amount})

	return 1
}

func newTouchRig(t *testing.T, flags int) (*Context, *touchLog) {
	t.Helper()

	root := newTestStack().BaseWidget()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200

	log := &touchLog{}

	cls := &touchTestClass{
		Meta: Metadata{Name: "touchbot-" + t.Name(), Flags: flags},
		log:  log,
	}
	n := InitBase(cls)

	n.X, n.Y, n.W, n.H = 0, 0, 300, 200
	root.Add(n)
	t.Cleanup(n.Free)

	return ctx, log
}

func lastWheel(log *touchLog) *input.Event {
	if len(log.wheels) == 0 {
		return nil
	}

	return &log.wheels[len(log.wheels)-1]
}

func TestContext_Touch(t *testing.T) {
	t.Run("TouchTapNoHover", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)
		require.Equal(t, 0, ctx.Touch(1, input.TouchDown, 10, 10, 1000*time.Millisecond, 0))
		require.Equal(t, TouchTap, ctx.touch.State)
		require.Equal(t, 1, ctx.Touch(1, input.TouchUp, 10, 10, 1010*time.Millisecond, 0))
		require.Equal(t, 1, log.press)
		require.Equal(t, 1, log.release)
		require.Nil(t, ctx.Hover, "no hover stays behind a finger")
		require.Equal(t, TouchIdle, ctx.touch.State)
	})

	t.Run("TouchDoubleTap", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)
		ctx.Touch(1, input.TouchDown, 20, 20, 1000*time.Millisecond, 0)
		ctx.Touch(1, input.TouchUp, 20, 20, 1010*time.Millisecond, 0)
		ctx.Touch(2, input.TouchDown, 20, 20, 1100*time.Millisecond, 0)
		ctx.Touch(2, input.TouchUp, 20, 20, 1110*time.Millisecond, 0)
		require.Equal(t, 1, log.dbl)
	})

	t.Run("TouchLongPressContextMenu", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)

		log.items = []MenuItem{{Text: "Item"}}

		var click PointerEvent

		BindEvent(ctx, BuiltinKind(EvContextClick), func(e Event) {
			var ok bool

			click, ok = e.(PointerEvent)
			require.True(t, ok)
		})

		ctx.Touch(1, input.TouchDown, 30, 30, 1000*time.Millisecond, 0)

		ctx.touch.LongPressAt = Now() - 10*time.Millisecond
		ctx.touchTick()
		require.NotNil(t, click.N)
		require.NotZero(t, click.Mods&input.FromTouch)
		require.Equal(t, TouchSpent, ctx.touch.State)
		require.Zero(t, log.press, "a held finger clicks nothing")
		ctx.Touch(1, input.TouchUp, 30, 30, 2000*time.Millisecond, 0)
		require.Zero(t, log.press)
	})

	t.Run("TouchSlopScrollAndFling", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)
		ctx.Touch(1, input.TouchDown, 100, 100, 1000*time.Millisecond, 0)
		require.Equal(t, 0, ctx.Touch(1, input.TouchMove, 100, 104, 1005*time.Millisecond, 0))
		require.Equal(t, TouchTap, ctx.touch.State, "within the slop")
		require.Empty(t, log.wheels)

		ctx.Touch(1, input.TouchMove, 100, 112, 1010*time.Millisecond, 0)
		require.Equal(t, TouchScroll, ctx.touch.State)

		w := lastWheel(log)
		require.NotNil(t, w)
		require.Equal(t, input.ScrollDrag, w.Phase)
		require.InDelta(t, float32(4), w.WheelY, 0, "scrolled from just past the slop")

		ctx.Touch(1, input.TouchMove, 100, 136, 1015*time.Millisecond, 0)
		require.Equal(t, 1, ctx.Touch(1, input.TouchUp, 100, 160, 1020*time.Millisecond, 0))
		require.True(t, ctx.touchAnimating(), "the lift flings on")

		// a deterministic fling step into the next wheel
		ctx.touch.FlingX = scrollphysics.Fling{Duration: time.Millisecond}
		ctx.touch.FlingY = scrollphysics.Fling{DistancePx: -120, Duration: 200 * time.Millisecond}
		ctx.touch.FlingDoneX, ctx.touch.FlingDoneY = 0, 0
		ctx.touch.FlingT0 = Now() - 100*time.Millisecond
		ctx.touchFrame()

		w = lastWheel(log)
		require.NotNil(t, w)
		require.Equal(t, input.ScrollFling, w.Phase)
		require.Less(t, w.WheelY, float32(0))
	})

	t.Run("TouchTwoFingerPanMagnifyRotate", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)
		ctx.Touch(1, input.TouchDown, 100, 100, 1000*time.Millisecond, 0)
		require.Equal(t, TouchTap, ctx.touch.State)
		ctx.Touch(2, input.TouchDown, 140, 100, 1000*time.Millisecond, 0)
		require.Equal(t, TouchPinch, ctx.touch.State)

		// spread: 40 -> 60 px, both fingers moved since the last update
		ctx.Touch(1, input.TouchMove, 90, 100, 1010*time.Millisecond, 0)
		ctx.Touch(2, input.TouchMove, 150, 100, 1020*time.Millisecond, 0)
		require.NotEmpty(t, log.gestures)
		require.Equal(t, input.GestureMagnify, log.gestures[0].kind)
		require.InDelta(t, 0.5, log.gestures[0].amount, 0.01)

		// turn: the pair goes from horizontal to vertical
		ctx.Touch(2, input.TouchMove, 120, 160, 1030*time.Millisecond, 0)
		ctx.Touch(1, input.TouchMove, 120, 40, 1040*time.Millisecond, 0)

		var rot *struct {
			kind   int
			amount float32
		}

		for i := range log.gestures {
			if log.gestures[i].kind == input.GestureRotate {
				rot = &log.gestures[i]
			}
		}

		require.NotNil(t, rot)
		require.InDelta(t, -90, rot.amount, 1)

		// pan: both fingers move right, the content follows the centre
		before := len(log.wheels)

		ctx.Touch(1, input.TouchMove, 130, 40, 1050*time.Millisecond, 0)
		ctx.Touch(2, input.TouchMove, 130, 160, 1060*time.Millisecond, 0)
		require.Greater(t, len(log.wheels), before)
		require.Equal(t, input.ScrollDrag, lastWheel(log).Phase)

		// one lifts: nothing more until every finger is up
		ctx.Touch(1, input.TouchUp, 130, 40, 1070*time.Millisecond, 0)
		require.Equal(t, TouchSpent, ctx.touch.State)
		ctx.Touch(2, input.TouchUp, 130, 160, 1080*time.Millisecond, 0)
		require.Equal(t, TouchIdle, ctx.touch.State)
	})

	t.Run("TouchPressAndCancel", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive|ClsDrags)
		ctx.Touch(1, input.TouchDown, 50, 50, 1000*time.Millisecond, 0)
		require.Equal(t, TouchPress, ctx.touch.State)
		require.Equal(t, 1, log.press)
		ctx.Touch(1, input.TouchMove, 70, 50, 1010*time.Millisecond, 0)
		require.Equal(t, 1, log.drag)

		require.Equal(t, 1, ctx.Cancel(0))
		require.True(t, log.cancelled)
		require.Equal(t, 1, log.release, "the class sees a cancelled release")
		ctx.Touch(1, input.TouchUp, 70, 50, 1020*time.Millisecond, 0)
		require.Equal(t, 1, log.release)
	})

	t.Run("TouchCancelTapClicksNothing", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)
		ctx.Touch(1, input.TouchDown, 10, 10, 1000*time.Millisecond, 0)
		ctx.CancelTouches() // the host's window lost focus
		require.Equal(t, TouchSpent, ctx.touch.State)
		ctx.Touch(1, input.TouchUp, 10, 10, 1010*time.Millisecond, 0)
		require.Zero(t, log.press)
		require.Zero(t, log.release)
	})

	t.Run("TouchCancel", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)
		ctx.Touch(1, input.TouchDown, 10, 10, 1000*time.Millisecond, 0)
		require.Equal(t, 1, ctx.Cancel(0))
		require.Equal(t, TouchSpent, ctx.touch.State)
		ctx.Touch(1, input.TouchUp, 10, 10, 1010*time.Millisecond, 0)
		require.Zero(t, log.press)
		require.Zero(t, log.release)
	})

	t.Run("GestureWaitsForEveryContact", func(t *testing.T) {
		ctx, _ := newTouchRig(t, ClsInteractive)
		for id := range 24 {
			ctx.Touch(id, input.TouchDown, float32(id+10), 10, time.Second, 0)
		}

		for id := range 23 {
			ctx.Touch(id, input.TouchUp, float32(id+10), 10, 2*time.Second, 0)
		}

		require.Equal(t, TouchSpent, ctx.touch.State)
		ctx.Touch(23, input.TouchUp, 33, 10, 2*time.Second, 0)
		require.Equal(t, TouchIdle, ctx.touch.State)
	})

	t.Run("TouchRawFlagClearsOnLift", func(t *testing.T) {
		ctx, _ := newTouchRig(t, ClsInteractive)
		ctx.Touch(1, input.TouchDown, 10, 10, 1000*time.Millisecond, 0)
		require.Equal(t, TouchTap, ctx.touch.State)
		ctx.Touch(1, input.TouchUp, 10, 10, 1010*time.Millisecond, 0)

		for i := range ctx.touch.C {
			require.NotEqual(t, contactRaw, ctx.touch.C[i].role)
		}
	})
}
