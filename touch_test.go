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
	destroy                   int
	cancelled                 bool
	wheels                    []input.Event
	gestures                  []touchGesture
	items                     []MenuItem
}

type touchGesture struct {
	kind   int
	amount float32
}

type touchTestClass struct {
	Base

	log     *touchLog
	overlay Widget
}

func (c *touchTestClass) TouchOverlay() Widget {
	return c.overlay
}

func (c *touchTestClass) Destroy() {
	c.log.destroy++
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
	c.log.gestures = append(c.log.gestures, touchGesture{kind, amount})

	return 1
}

func TestContext_Touch(t *testing.T) {
	t.Run("close during pinch midpoint hit", func(t *testing.T) {
		target := &remountHit{}
		ctx := NewContext(newTestStack(InitBase(target)))
		ctx.Configure(100, 100)
		Layout(target, ctx.RD, Tight(20, 20)).At(ctx.RD, 40, 40)

		target.remount = ctx.Free

		ctx.Touch(1, input.TouchDown, 20, 50, time.Second, 0)
		ctx.Touch(2, input.TouchDown, 80, 50, time.Second, 0)
		require.True(t, ctx.closed)
		require.Nil(t, ctx.touch.PinchTarget)
	})

	t.Run("a second finger cannot reach through a captured overlay", func(t *testing.T) {
		ctx, target := touchOverlayRig(t)
		under := &contactProbe{}
		InitBase(under)

		under.Meta.Flags = ClsInteractive
		As[*stackFixture](ctx.Root).Add(under)
		Layout(under, ctx.RD, Tight(120, 80)).At(ctx.RD, 0, 0)
		require.Same(t, &under.Base, ctx.HitAt(10, 10))

		ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
		ctx.Touch(2, input.TouchDown, 30, 20, 0, 0)
		ctx.Touch(2, input.TouchUp, 30, 20, 0, 0)
		ctx.Touch(1, input.TouchUp, 10, 10, 0, 0)
		require.Empty(t, under.ids)
		require.Equal(t, 1, target.log.release)
	})

	t.Run("overlay root frees itself on press", func(t *testing.T) {
		ctx, _ := newTouchRig(t, ClsInteractive)
		owner := As[*touchTestClass](ctx.Root.ChildBase(0))
		layer := &touchTestClass{Meta: Metadata{Flags: ClsInteractive}, log: &touchLog{}}
		InitBase(layer)
		layer.SetEvents(true)
		On(layer, Handlers{Press: func(Widget, int, int, int, int) { layer.Free() }})

		owner.overlay = layer
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())
		Layout(layer, ctx.RD, Tight(120, 80)).At(ctx.RD, 0, 0)
		ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
		ctx.Touch(1, input.TouchUp, 10, 10, 0, 0)
		require.Equal(t, 1, layer.log.destroy)
		require.Nil(t, ctx.touch.layer)
	})

	t.Run("detach captured child during overlay drag", func(t *testing.T) {
		ctx, target := touchOverlayRig(t)
		On(target, Handlers{Motion: func(Widget, int, int, int) { target.Free() }})
		ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
		ctx.Touch(1, input.TouchMove, 30, 20, 0, 0)
		ctx.CancelTouches()
		require.Nil(t, ctx.Grab)
		require.False(t, ctx.dragging)
		require.Zero(t, target.log.release)
	})

	for name, phase := range map[string]int{"release": input.TouchUp, "cancel": input.TouchCancel} {
		t.Run("regrab after "+name, func(t *testing.T) {
			ctx, target := touchOverlayRig(t)
			ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
			ctx.Touch(1, phase, 10, 10, 0, 0)
			ctx.Touch(2, input.TouchDown, 10, 10, 0, 0)
			ctx.Touch(2, input.TouchMove, 40, 20, 0, 0)
			ctx.Touch(2, input.TouchUp, 40, 20, 0, 0)

			require.Equal(t, 2, target.log.press)
			require.Zero(t, target.log.dbl)
		})

		t.Run(
			"overlay "+name,
			func(t *testing.T) {
				ctx, target := touchOverlayRig(t)
				log := target.log

				var events []string

				On(target, Handlers{
					Press: func(Widget, int, int, int, int) {
						require.Zero(t, log.press)

						events = append(events, "press")
					},
					Motion: func(Widget, int, int, int) {
						require.Positive(t, log.drag)

						events = append(events, "motion")
					},
					Release: func(Widget, int, int, int, int) {
						require.Equal(t, 1, log.release)

						events = append(events, "release")
					},
				})

				ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)

				pressed := target.Pressed() && target.Hovered()

				ctx.Touch(1, input.TouchMove, 130, 20, 0, 0)
				require.False(t, target.Pressed())
				ctx.Touch(1, phase, 10, 10, 0, 0)

				require.Equal(t, phase == input.TouchCancel, log.cancelled)
				require.Equal(t, 1, log.release)
				require.True(t, pressed)
				require.False(t, target.Hovered())
				require.Same(t, ctx.Root.ChildBase(0), ctx.Focus)

				want := []string{"press", "motion"}
				if phase == input.TouchUp {
					want = append(want, "release")
				}

				require.Equal(t, want, events)
			},
		)
	}

	t.Run("dismiss overlay from press handler", func(t *testing.T) {
		ctx, target := touchOverlayRig(t)
		log := target.log
		On(target, Handlers{Press: func(Widget, int, int, int, int) { ctx.HideTouchOverlay() }})
		ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
		ctx.Touch(1, input.TouchUp, 10, 10, 0, 0)
		require.Zero(t, log.press)
		require.Zero(t, log.release)
		require.Nil(t, ctx.Grab)
	})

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

	t.Run("close during timer long press", func(t *testing.T) {
		ctx, log := newTouchRig(t, ClsInteractive)

		log.items = []MenuItem{{Text: "Item"}}

		BindEvent(ctx, BuiltinKind(EvContextClick), func(Event) { ctx.Free() })
		ctx.Touch(1, input.TouchDown, 30, 30, time.Second, 0)

		ctx.touch.LongPressAt = ctx.Now()
		ctx.frameTimer()
		require.True(t, ctx.closed)
		require.Nil(t, cached[ImageCache](&ctx.local))
		require.Zero(t, ctx.touch.State)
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

		ctx.touch.LongPressAt = time.Now().Add(-10 * time.Millisecond)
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
		ctx.touch.FlingT0 = time.Now().Add(-100 * time.Millisecond)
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

		var rot *touchGesture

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

func newTouchRig(t *testing.T, flags int) (*Context, *touchLog) {
	t.Helper()

	root := newTestStack()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 300, 200
	root.geometry().X, root.geometry().Y, root.geometry().W, root.geometry().H = 0, 0, 300, 200

	log := &touchLog{}

	cls := &touchTestClass{
		Meta: Metadata{Name: "touchbot-" + t.Name(), Flags: flags},
		log:  log,
	}
	n := InitBase(cls)

	n.geometry().X, n.geometry().Y, n.geometry().W, n.geometry().H = 0, 0, 300, 200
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

func touchOverlayRig(t *testing.T) (*Context, *touchTestClass) {
	t.Helper()

	ctx, _ := newTouchRig(t, ClsInteractive)
	owner := As[*touchTestClass](ctx.Root.ChildBase(0))
	target := &touchTestClass{Meta: Metadata{Flags: ClsInteractive}, log: &touchLog{}}
	InitBase(target)

	owner.overlay = newTestStack(target)
	ctx.Focus = &owner.Base
	require.True(t, ctx.ShowTouchOverlay())

	Layout(owner.overlay, ctx.RD, Tight(120, 80)).At(ctx.RD, 0, 0)
	Layout(target, ctx.RD, Tight(120, 80)).At(ctx.RD, 0, 0)
	target.SetEvents(true)

	return ctx, target
}
