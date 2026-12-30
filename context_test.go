// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

type timerWidget struct{ Base }

type testTimer struct {
	delay time.Duration
	fire  func()
	stops int
}

type timerHost struct {
	NoHost

	timers []*testTimer
}

type virtualTimerHost struct {
	timerHost

	now   time.Time
	reads int
}

type borrowedPanel struct {
	Base

	onBorrow func()
}

type redirectEditor struct {
	Base

	next *Base
}

type forwardingProbe struct {
	Base

	forward func() *Base
}

type redrawProbe struct {
	stackFixture

	invalidate func()
}

type closingViewport struct{ stackFixture }

type remountEditor struct {
	propFixture

	overlay Widget
	finish  func()
}

type closingFrame struct{ Base }

type modalFrame struct{ touchTestClass }

type closingDraw struct {
	Base
	Container

	draw func()
}

type wakeProbe struct {
	Base
	Container

	frames int
}

func (*timerWidget) Frame() {}

func (t *testTimer) Stop() {
	t.stops++
}

func (*timerHost) CanSchedule() bool {
	return true
}

func (h *timerHost) After(delay time.Duration, fire func()) Timer {
	timer := &testTimer{delay: delay, fire: fire}

	h.timers = append(h.timers, timer)

	return timer
}

func (h *virtualTimerHost) UIClock() time.Time {
	h.reads++

	return h.now
}

func (p *borrowedPanel) BorrowedBody(anchor *Base) *Base {
	if p.onBorrow != nil {
		p.onBorrow()
	}

	return anchor.ChildBase(0)
}

func TestContext_SetHost(t *testing.T) {
	t.Run("input-only modal child returns to ordinary tree", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		first := &virtualTimerHost{now: time.Unix(0, 0)}
		ctx.SetHost(first)

		child := InitBase(new(wakeProbe))
		ctx.BeginModal(newTestStack(child))
		child.RequestFrame(time.Hour)
		require.Empty(t, ctx.frameNodes())

		first.now = first.now.Add(time.Minute)

		second := &virtualTimerHost{now: time.Unix(7200, 0)}
		ctx.SetHost(second)
		require.Empty(t, second.timers)
		require.True(t, root.Add(child))
		require.Len(t, second.timers, 1)
		require.Equal(t, 59*time.Minute, second.timers[0].delay)
	})

	t.Run("freed popup without an owning root", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		popup := InitBase(new(timerWidget))
		popup.RequestFrame(time.Hour)
		ctx.Popups.Open(popup, nil, nil)
		popup.Free()

		host := &timerHost{}
		ctx.SetHost(host)
		require.Empty(t, host.timers)
		require.Nil(t, ctx.firstWake)
	})

	t.Run("borrowed popover body keeps its lead", func(t *testing.T) {
		child, sibling := InitBase(new(timerWidget)), InitBase(new(timerWidget))
		body := newTestStack(child).BaseWidget()
		owner := newTestStack(body).BaseWidget()
		ctx := NewContext(newTestStack(owner, sibling))

		defer ctx.Free()

		ctx.SetHost(&virtualTimerHost{now: time.Unix(0, 0)})
		child.RequestFrame(time.Hour)
		sibling.RequestFrame(2 * time.Hour)

		popup := newBorrowedPanel()
		ctx.Popups.Open(popup, owner, nil)
		require.Equal(t, []*Base{child, sibling}, ctx.frameNodes())

		host := &virtualTimerHost{now: time.Unix(7200, 0)}
		ctx.SetHost(host)
		require.Len(t, host.timers, 1)
		require.Equal(t, time.Hour, host.timers[0].delay)

		host.now = host.now.Add(time.Hour)
		host.timers[0].fire()
		require.Len(t, host.timers, 2)
		require.Equal(t, time.Hour, host.timers[1].delay)
	})

	t.Run("superseded and queued wakes", func(t *testing.T) {
		n := InitBase(&timerWidget{})
		ctx := NewContext(n.Widget())

		defer ctx.Free()

		first, second := &timerHost{}, &timerHost{}
		ctx.SetHost(first)

		for i := 5; i > 0; i-- {
			n.RequestFrame(time.Duration(i) * time.Hour)
		}

		ctx.SetHost(second)
		n.RequestFrame(2 * time.Hour)
		require.Len(t, first.timers, 5)
		require.Len(t, second.timers, 1)
		require.InDelta(t, time.Hour, second.timers[0].delay, float64(time.Second))

		for _, timer := range first.timers {
			require.Equal(t, 1, timer.stops)
			timer.fire()
		}

		require.Len(t, second.timers, 1)
		ctx.Free()
		require.Equal(t, 1, second.timers[0].stops)
	})

	t.Run("headless and virtual clocks", func(t *testing.T) {
		n := InitBase(&timerWidget{})
		ctx := NewContext(n.Widget())

		defer ctx.Free()

		n.RequestFrame(time.Hour)

		first := &virtualTimerHost{now: time.Unix(0, 0)}
		ctx.SetHost(first)
		require.Len(t, first.timers, 1)
		require.InDelta(t, time.Hour, first.timers[0].delay, float64(time.Second))

		ctx.Touch(1, input.TouchDown, 1, 1, 0, 0)
		require.Len(t, first.timers, 2)
		require.Equal(t, 1, first.timers[0].stops)
		first.timers[0].fire()
		require.Len(t, first.timers, 2)

		first.now = first.now.Add(longPress / 2)

		second := &virtualTimerHost{now: time.Unix(10000, 0)}
		ctx.SetHost(second)
		require.Len(t, second.timers, 1)
		require.Equal(t, longPress/2, second.timers[0].delay)

		second.now = second.now.Add(longPress / 2)
		second.timers[0].fire()
		require.Zero(t, ctx.touchDue())
		require.Len(t, second.timers, 2)
		require.Equal(t, first.timers[0].delay-longPress, second.timers[1].delay)

		ctx.Free()

		reads := second.reads
		second.timers[1].fire()
		require.Equal(t, reads, second.reads)
	})

	t.Run("media stays on real time", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		media := &TimedImage{Deadline: time.Now().Add(time.Hour), Advance: func(time.Time) {}}
		imageNoteTimed(ctx, media, image.Rect(0, 0, 1, 1))

		virtual := &virtualTimerHost{now: time.Unix(0, 0)}
		ctx.SetHost(virtual)
		require.Empty(t, virtual.timers)

		realHost := &timerHost{}
		ctx.SetHost(realHost)
		require.Len(t, realHost.timers, 1)
		require.InDelta(t, time.Hour, realHost.timers[0].delay, float64(time.Second))
		ctx.SetAnimations(false)
		require.Equal(t, 1, realHost.timers[0].stops)
	})
}

func TestBase_Pressed(t *testing.T) {
	ctx := &Context{}
	node := InitBase(&Base{})
	node.SetEnabled(true)

	node.ctxRoot = ctx

	ctx.Hover = node
	ctx.Grab = node

	if !node.Hovered() {
		t.Fatal("widget should report hovered")
	}

	if !node.Pressed() {
		t.Fatal("widget should report pressed")
	}

	ctx.Grab = nil

	if node.Pressed() {
		t.Fatal("widget without grab should not report pressed")
	}
}

func TestBase_Stale(t *testing.T) {
	node := InitBase(&Base{})

	node.natGen = new(LayoutEpoch)

	node.Relayout()

	if node.natGen != nil || !node.arrange {
		t.Fatal("relayout should stale and arrange the widget")
	}

	node.Invalidate()
	invalidateReach(node.widget)
}

func TestNewContext(t *testing.T) {
	var ctx Context

	ctx.PointerX, ctx.PointerY = 12, 34
	ctx.Layers.groups[LayerPopup] = append(
		ctx.Layers.groups[LayerPopup],
		&Layer{Widget: &Base{}, Position: LayerPopup},
	)
	ctx.transitions = append(ctx.transitions, &Base{})
	ctx.Dirty = append(ctx.Dirty, image.Rect(1, 2, 3, 4))
	ctx.History.applying = true

	if ctx.PointerX != 12 || ctx.PointerY != 34 {
		t.Fatal("zero-value context should expose promoted input state")
	}

	if ctx.Layers.Len(LayerPopup) != 1 || len(ctx.transitions) != 1 || len(ctx.Dirty) != 1 ||
		!ctx.History.applying {
		t.Fatal("zero-value context should support its lifecycle state")
	}
}

func TestContextInput_Forget(t *testing.T) {
	ctx := &Context{}
	parent := &Base{}
	field := newPropFixture()
	node := field.BaseWidget()

	node.parent = parent
	field.Edit = &text.Editor{}
	ctx.Hover, ctx.Grab, ctx.Focus, ctx.Modal = node, node, node, node
	ctx.lastClickNode = node

	ctx.contextInput.forget(parent, false)

	if ctx.Hover != nil || ctx.Grab != nil || ctx.Focus != nil || ctx.Modal != nil {
		t.Fatal("interaction targets in a forgotten subtree should be cleared")
	}

	if field.Edit != nil || ctx.lastClickNode != nil {
		t.Fatal("edit and click state should be cleared")
	}
}

func TestContextAnimation_Forget(t *testing.T) {
	var ctx Context

	parent := &Base{}
	removed := &Base{parent: parent}
	kept := &Base{}

	ctx.transitions = []*Base{removed, kept}
	ctx.animStart = []time.Time{time.Unix(1, 0), time.Unix(2, 0)}
	ctx.animFrom = []float32{3, 4}

	ctx.contextAnimation.forget(parent)

	if len(ctx.transitions) != 1 || ctx.transitions[0] != kept {
		t.Fatal("animation for the forgotten subtree should be removed")
	}

	require.Equal(t, []time.Time{time.Unix(2, 0)}, ctx.animStart)
	require.Equal(t, []float32{4}, ctx.animFrom)

	ctx.clear()

	if ctx.transitions != nil || ctx.animStart != nil || ctx.animFrom != nil {
		t.Fatal("clearing animation state should release its entries")
	}
}

func TestContextDamage_Add(t *testing.T) {
	ctx := &Context{Host: NoHost{}}
	ctx.DirtyRect(image.Rect(1, 2, 5, 6))
	ctx.DirtyRect(image.Rect(4, 4, 8, 9))

	want := image.Rect(1, 2, 8, 9)
	if len(ctx.Dirty) != 1 || ctx.Dirty[0] != want {
		t.Fatalf("overlapping damage should merge: got %#v, want %#v", ctx.Dirty, want)
	}

	ctx.FullDirty = true
	ctx.DirtyRect(image.Rect(10, 10, 11, 11))

	if len(ctx.Dirty) != 1 {
		t.Fatal("full damage should suppress additional damage rectangles")
	}
}

func TestHit(t *testing.T) {
	type hotWidget struct{ Base }

	interactive := &hotWidget{Meta: Metadata{Name: "hot", Flags: FlagInteractive}}

	root := newTestStack()

	root.X, root.Y, root.W, root.H = 0, 0, 100, 100

	btn := InitBase(interactive)

	btn.X, btn.Y, btn.W, btn.H = 10, 10, 20, 10
	root.Add(btn)

	require.Equal(t, btn, Hit(root, 15, 15))
	require.Nil(t, Hit(root, 50, 50))  // a plain container is not interactive
	require.Nil(t, Hit(root, 150, 15)) // outside

	// an invisible child is not hit
	btn.SetLayoutVisible(false)
	require.Nil(t, Hit(root, 15, 15))
}

func TestScrollTake(t *testing.T) {
	var rem float32

	require.Equal(t, 0, ScrollTake(&rem, 0.4)) // below a pixel carries
	require.Equal(t, 1, ScrollTake(&rem, 0.7)) // 1.1 -> 1, rem .1
	require.InDelta(t, 0.1, rem, 0.01)

	require.True(t, ScrollAtEnd(0, 10, 1))
	require.False(t, ScrollAtEnd(5, 10, -1))
}

func TestContext_Forget(t *testing.T) {
	t.Run("hiding an editor preserves focus transferred by ClearEdit", func(t *testing.T) {
		root := newTestStack()
		next := newTestStack().BaseWidget()
		editor := InitBase(&redirectEditor{next: next})
		root.Add(editor)
		root.Add(next)

		ctx := NewContext(root)

		defer ctx.Free()

		require.True(t, ctx.TakeFocus(editor))
		editor.SetVisible(false)
		require.Same(t, next, ctx.Focus)
	})

	t.Run("FlagForgetOnHide", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		child := newTestStack().BaseWidget()
		root.Add(child)

		ctx.Hover = child
		ctx.Grab = child

		root.SetVisible(false)
		require.Nil(t, ctx.Hover)
		require.Nil(t, ctx.Grab)
	})

	t.Run("ContextForgetAndFreeClearAnim", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		a, b, c := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
		root.Add(a)
		root.Add(b)
		root.Add(c)

		ctx.transitions = []*Base{a, b, c}
		ctx.animStart = []time.Time{time.Unix(1, 0), time.Unix(2, 0), time.Unix(3, 0)}
		ctx.animFrom = []float32{1, 2, 3}

		backing := ctx.transitions[:3:3]
		ctx.forget(a)
		require.Equal(t, []*Base{c, b}, ctx.transitions)
		require.Nil(t, backing[2], "vacated Anim slot must be cleared")

		ctx.transitions = []*Base{b, c}
		ctx.animStart = []time.Time{time.Unix(1, 0), time.Unix(2, 0)}
		ctx.animFrom = []float32{1, 2}
		ctx.Free()
		require.Nil(t, ctx.transitions)
		require.Nil(t, ctx.animStart)
		require.Nil(t, ctx.animFrom)
	})

	t.Run("ForgetClosesOwnedPopups", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		owner := newTestStack().BaseWidget()
		root.Add(owner)

		pop := newTestStack().BaseWidget()
		ctx.Popups.Open(pop, owner, nil)
		require.Equal(t, 1, ctx.Popups.Len())

		ctx.lastClickNode = owner
		ctx.forget(owner)

		require.Zero(t, ctx.Popups.Len())
		require.Nil(t, ctx.lastClickNode)
	})

	t.Run("forget removes dependents moved during popup destruction", func(t *testing.T) {
		owner := newTestStack().BaseWidget()
		root := newTestStack(owner)
		ctx := NewContext(root)

		defer ctx.Free()

		first, later := newTestStack().BaseWidget(), newTestStack().BaseWidget()
		require.True(t, ctx.Layers.AddAt(first, AfterHeader, owner))
		require.True(t, ctx.Layers.AddAt(later, AfterHeader, owner))

		popup := InitBase(&freeFixture{free: func() {
			require.True(t, ctx.Layers.SetPosition(later, AfterRoot))
		}})
		ctx.Popups.Open(popup, first, nil)
		require.Equal(t, 1, ctx.Popups.Len())

		root.Remove(owner)

		_, index := ctx.Layers.Position(later)
		require.Equal(t, -1, index)
		require.Nil(t, later.Parent())
		require.Nil(t, later.Ctx())
		require.True(t, ctx.Layers.Add(later))
	})
}

func TestNodeInPopup(t *testing.T) {
	item := newTestStack().BaseWidget()
	menu := newTestStack(item)

	ctx := NewContext(newTestStack())
	defer ctx.Free()

	ctx.Popups.Open(menu, ctx.Root(), nil)

	require.True(t, nodeInPopup(item))       // an item inside the popup
	require.True(t, nodeInPopup(&menu.Base)) // the popup itself
	require.False(t, nodeInPopup(newTestStack().BaseWidget()))
}

func TestContext_HitAt(t *testing.T) {
	t.Run("remounted passive layer is not a hit", func(t *testing.T) {
		root := InitBase(&pressFixture{Meta: Metadata{Flags: FlagInteractive}})
		ctx := NewContext(root)
		t.Cleanup(ctx.Free)

		layer := &remountHit{}
		InitBase(layer)
		require.True(t, ctx.Layers.Mount(Layer{Widget: layer, Position: AfterRoot}))
		ctx.Configure(100, 100)

		layer.remount = func() {
			require.True(t, ctx.Layers.Remove(layer))
			require.True(t, ctx.Layers.Mount(Layer{Widget: layer, Position: AfterRoot, Passive: true}))
		}

		require.Same(t, root, ctx.HitAt(10, 10))
	})

	t.Run("hidden blocking layer falls through", func(t *testing.T) {
		root := InitBase(&pressFixture{Meta: Metadata{Flags: FlagInteractive}})
		ctx := NewContext(root)
		t.Cleanup(ctx.Free)

		layer := InitBase(&Base{})
		require.True(t, ctx.Layers.Mount(Layer{Widget: layer, Position: AfterRoot, BlockInput: true}))
		ctx.Configure(100, 100)
		require.NotSame(t, root, ctx.HitAt(10, 10))
		layer.SetVisible(false)
		require.Same(t, root, ctx.HitAt(10, 10))
	})

	t.Run("custom clip survives bounds override", func(t *testing.T) {
		root := InitBase(&pressFixture{Meta: Metadata{Flags: FlagInteractive}})
		ctx := NewContext(root)
		t.Cleanup(ctx.Free)

		layer := InitBase(&pressFixture{Meta: Metadata{Flags: FlagInteractive}})
		require.True(t, ctx.Layers.Mount(Layer{
			Widget: layer, Position: AfterRoot,
			Clip: func(*Context) image.Rectangle { return image.Rect(0, 0, 20, 20) },
		}))
		ctx.Configure(100, 100)
		require.True(t, ctx.Layers.SetBounds(layer, R(0, 0, 80, 80)))
		ctx.Layout()

		require.Same(t, layer, ctx.HitAt(10, 10))
		require.Same(t, root, ctx.HitAt(30, 30))
	})

	root := newTestStack()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 200, 100
	root.X, root.Y, root.W, root.H = 0, 0, 200, 100

	b := InitBase(&pressFixture{Meta: Metadata{Name: "hit-probe", Flags: FlagInteractive}})

	b.X, b.Y, b.W, b.H = 10, 10, 50, 20
	root.Add(b)
	require.Equal(t, b, ctx.HitAt(20, 15))
}

func TestContext_Deliver(t *testing.T) {
	for _, closer := range []string{"forwarder", "target", "click action"} {
		t.Run("remount from "+closer, func(t *testing.T) {
			var click ClickAction

			target := InitBase(&Base{}, &click)
			probe := &forwardingProbe{}
			source := InitBase(probe)
			root := newTestStack(source, target)
			ctx := NewContext(root)
			t.Cleanup(ctx.Free)

			remount := func() {
				ctx.Free()
				t.Cleanup(NewContext(root).Free)
			}

			if closer == "click action" {
				click = remount
			}

			probe.forward = func() *Base {
				if closer == "forwarder" {
					remount()
				}

				return target
			}
			target.On = func(Event) {
				require.Equal(t, "target", closer)
				require.Same(t, ctx, target.Ctx())
				remount()
			}
			source.On = func(Event) { t.Fatal("stale event reached source") }

			ctx.Deliver(source, ClickEvent{N: source})
			require.NotSame(t, ctx, source.Ctx())
		})
	}
}

func TestContext_Emit(t *testing.T) {
	t.Run("NodeOnReceivesTypedChange", func(t *testing.T) {
		ctx, n := eventRig()

		var got ChangeEvent

		n.On = func(e Event) {
			if c, ok := e.(ChangeEvent); ok {
				got = c
			}
		}
		ctx.Emit(n, EvChange, nil, 3, 0.5)
		require.Same(t, n, got.N)
		require.InDelta(t, float64(3), got.A, 0)
		require.InDelta(t, 0.5, got.B, 0)
	})

	t.Run("ToggleCarriesColumnAndItem", func(t *testing.T) {
		ctx, n := eventRig()
		item := 7

		var got ToggleEvent

		n.On = func(e Event) {
			if te, ok := e.(ToggleEvent); ok {
				got = te
			}
		}
		ctx.Emit(n, EvToggle, item, -1, 1)
		require.Equal(t, -1, got.Column, "a pin or expand is column -1")
		require.True(t, got.On)
		require.Equal(t, item, got.Item)
	})

	t.Run("ContextOnReceivesCallables", func(t *testing.T) {
		ctx, n := eventRig()
		called := 0

		ctx.On = func(e Event) {
			if c, ok := e.(CallEvent); ok {
				if fn, ok := c.Fn.(func()); ok {
					fn()
				}
			}
		}
		ctx.Emit(nil, EvCall, func() { called++ }, 0, 0)
		require.Equal(t, 1, called)
		// a callable emitted with a node is still context-level
		ctx.Emit(n, EvCall, func() { called++ }, 0, 0)
		require.Equal(t, 2, called)
	})

	t.Run("TapSeesEveryEvent", func(t *testing.T) {
		ctx, n := eventRig()

		var kinds []EventKind

		ctx.Tap = func(e Event) { kinds = append(kinds, e.EventKind()) }
		n.On = func(Event) {}
		ctx.On = func(Event) {}
		ctx.Emit(n, EvClick, nil, 0, 0)
		ctx.Emit(nil, EvCall, func() {}, 0, 0)
		require.True(t, slices.Equal(kinds, []EventKind{BuiltinKind(EvClick), BuiltinKind(EvCall)}))
	})

	t.Run("EventsOffStopsDelivery", func(t *testing.T) {
		ctx, n := eventRig()
		calls := 0

		n.On = func(Event) { calls++ }
		ctx.Emit(n, EvClick, nil, 0, 0)
		require.Equal(t, 1, calls)
		Unbind(ctx)
		ctx.Emit(n, EvClick, nil, 0, 0)
		require.Equal(t, 1, calls)
	})
}

func TestContext_Bind(t *testing.T) {
	for _, action := range []string{"bind", "unbind"} {
		t.Run(action+" racing close", func(t *testing.T) {
			ctx := NewContext(nil)
			unbind := ctx.Bind("ctrl+k", new(int))
			done := make(chan struct{})

			go func() {
				defer close(done)

				if action == "bind" {
					unbind = ctx.Bind("ctrl+s", new(int))
				} else {
					unbind()
				}
			}()

			ctx.Free()
			<-done
			require.Nil(t, ctx.keys)
			unbind()
		})
	}
}

func TestContext_OnFree(t *testing.T) {
	ctx := NewContext(nil)
	done := make(chan struct{})

	var calls []string

	ctx.OnFree(func() {
		calls = append(calls, "first")

		ctx.OnFree(func() { t.Fatal("registered during cleanup") })
	})

	go func() {
		defer close(done)

		ctx.OnFree(func() { calls = append(calls, "second") })
	}()

	ctx.Free()
	<-done
	ctx.Free()
	require.Nil(t, ctx.cleanup)
	require.Contains(t, [][]string{{"first"}, {"first", "second"}}, calls)
}

func TestBase_RedrawTree(t *testing.T) {
	for _, scope := range []string{"widget", "window"} {
		t.Run(scope+" redraw remounts tree", func(t *testing.T) {
			root := &redrawProbe{}
			InitBase(root, root.Component())

			visits := 0

			require.True(t, root.Add(InitBase(&redrawProbe{invalidate: func() { visits++ }})))

			ctx := NewContext(root)

			root.invalidate = func() {
				ctx.Free()

				next := NewContext(root)
				t.Cleanup(next.Free)

				next.LayoutDirty = false
			}

			if scope == "widget" {
				root.Redraw()
			} else {
				ctx.Redraw()
			}

			require.True(t, ctx.closed)
			require.False(t, root.Ctx().LayoutDirty)
			require.Zero(t, visits)
		})
	}
}

func TestContext_PauseVirtualFrames(t *testing.T) {
	for _, name := range []string{"root", "header", "modal", "borrowed modal"} {
		t.Run("reuse virtual "+name, func(t *testing.T) {
			child := InitBase(new(timerWidget))
			tree := newTestStack(child)

			var src *Context

			switch name {
			case "header":
				src = NewContext(nil)
				src.SetHeader(tree)
			case "modal", "borrowed modal":
				child.Retained = true
				src = NewContext(newTestStack())
				src.BeginModal(tree)
			default:
				src = NewContext(tree)
			}

			clock := &virtualTimerHost{now: time.Unix(0, 0)}
			src.SetHost(clock)

			if name == "borrowed modal" {
				src.Popups.Open(newBorrowedPanel(), src.Modal, nil)
				require.Same(t, src.Popups.At(0), child.Parent())
			}

			child.RequestFrame(time.Hour)

			clock.now = clock.now.Add(time.Minute)

			src.Free()

			dst := NewContext(nil)
			defer dst.Free()

			host := &virtualTimerHost{now: time.Unix(7200, 0)}
			dst.SetHost(host)

			if name == "modal" || name == "borrowed modal" {
				tree = newTestStack(child)
			}

			dst.SetHeader(tree)
			require.Len(t, host.timers, 1)
			require.Equal(t, 59*time.Minute, host.timers[0].delay)
		})
	}
}

func TestContext_Free(t *testing.T) {
	t.Run("hover finalizer closes during anchor removal", func(t *testing.T) {
		root := InitBase(&Base{})
		ctx := NewContext(root)
		layer := &hoverFixture{free: ctx.Free}
		InitBase(layer)
		require.True(t, ctx.MountHover(layer, LayerHover, root))

		ctx.Layers.Remove(root)

		require.True(t, ctx.closed)
		require.Nil(t, ctx.HoverLayer())
		require.Nil(t, root.Ctx())
	})

	t.Run("font callback closes during frame setup", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		r := gpu.NewRaster(100, 40)
		sink := &gpu.FuncSink{MeasureTextFunc: func(string, int, float32, string) (float32, bool) {
			return 42, true
		}}
		r.AttachSink(sink)

		sink.FontFunc = func(string, int) { ctx.Free() }

		regions, err := ctx.Render(r, 100, 40, true)
		require.NoError(t, err)
		require.Zero(t, regions)
		require.True(t, ctx.closed)
		require.Nil(t, ctx.RD.currentFrame())
		require.False(t, ctx.RD.UsesBackendMetrics())
		require.Nil(t, ctx.RD.TextMetricsID())
	})

	t.Run("release backend text metrics", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		r := gpu.NewRaster(100, 40)
		r.AttachSink(&gpu.FuncSink{MeasureTextFunc: func(string, int, float32, string) (float32, bool) {
			return 42, true
		}})

		_, err := ctx.Render(r, 100, 40, true)
		require.NoError(t, err)
		require.True(t, ctx.RD.UsesBackendMetrics())
		require.Same(t, r.TextMetricsID(), ctx.RD.TextMetricsID())

		ctx.Free()
		require.False(t, ctx.RD.UsesBackendMetrics())
		require.Nil(t, ctx.RD.TextMetricsID())
	})

	t.Run("popup viewport", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		view := &closingViewport{}
		InitBase(view, view.Component())
		ctx.Popups.Open(view, root, nil)
		require.True(t, ctx.Layers.SetBounds(view, R(0, 0, 100, 100)))
		ctx.Layout()
		require.True(t, ctx.closed)
	})

	t.Run("viewport damage closes before clipped child", func(t *testing.T) {
		view := &closingViewport{}
		InitBase(view, view.Component())

		child := InitBase(&Base{})
		child.SetGeometry(Geom{HasClip: true, Clip: Pixels(0, 0, 10, 10)})
		require.True(t, view.Add(child))

		ctx := NewContext(view)
		ctx.Configure(100, 100)
		ctx.Layout()
		require.True(t, ctx.closed)
		require.Nil(t, ctx.clips)
	})

	for _, kind := range []string{"hover", "modal"} {
		t.Run("close while mounting "+kind, func(t *testing.T) {
			layer := &hoverFixture{}
			InitBase(layer)

			freed := 0

			layer.free = func() { freed++ }

			root := InitBase(&hoverProviderFixture{layer: layer})

			root.Meta.Flags = FlagInteractive
			root.W, root.H = 40, 40

			ctx := NewContext(root)

			var x int

			v := anim.DefaultMotionVars()

			v.Events = anim.EvMotionInterrupt
			v.On = func(*anim.Motion, int) {
				ctx.Free()
				t.Cleanup(NewContext(root).Free)
			}
			anim.Value(&x).To(1).Options(v).Play(ctx.Playback).Release()
			anim.Value(&x).To(2).Play(layer.AnimationPlayer()).Release()

			if kind == "hover" {
				ctx.Motion(20, 20, 0)
			} else {
				ctx.BeginModal(layer)
			}

			require.True(t, ctx.closed)
			require.Zero(t, layer.placed)
			require.Nil(t, ctx.Modal)
			require.Nil(t, ctx.HoverLayer())
			require.Nil(t, layer.Parent())
			require.Equal(t, 1, freed)
		})
	}

	t.Run("shortcut registered during cleanup", func(t *testing.T) {
		ctx := NewContext(newTestStack())

		var unbind func()

		ctx.OnFree(func() { unbind = ctx.Bind("ctrl+k", ctx.Root()) })
		ctx.Free()
		require.Empty(t, ctx.keys)
		unbind()
	})

	t.Run("popup replacement closes context", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		old := InitBase(&freeFixture{free: func() {
			ctx.Free()
			t.Cleanup(NewContext(root).Free)
		}})
		ctx.Popups.Open(old, root, nil)

		replacement := InitBase(&Base{})
		ctx.Popups.Open(replacement, root, nil)
		require.True(t, ctx.closed)
		require.Zero(t, ctx.Popups.Len())
		require.Nil(t, replacement.Parent())
	})

	for _, action := range []string{"close", "remove"} {
		t.Run(action+" during configure", func(t *testing.T) {
			root, child := newTestStack(), InitBase(&Base{})
			root.Add(child)

			ctx := NewContext(root)

			defer ctx.Free()

			Bind(ctx)
			root.SetEvents(true)
			child.SetEvents(true)

			root.On = func(e Event) {
				if _, ok := e.(ConfigureEvent); !ok {
					return
				}

				next := &root.Base

				if action == "close" {
					ctx.Free()
				} else {
					root.Remove(child)

					next = child
				}

				mounted := NewContext(next)
				Bind(mounted)
				t.Cleanup(mounted.Free)
			}
			child.On = func(e Event) {
				if _, ok := e.(ConfigureEvent); ok {
					t.Fatal("stale configure after remount")
				}
			}

			Arrange(root, 0, 0, 80, 40, ctx.RD)
			Arrange(child, 0, 0, 40, 20, ctx.RD)
			ctx.Key("", "Escape", 0)
			require.NotSame(t, ctx, child.Ctx())
		})
	}

	t.Run("event dispatch stays disabled", func(t *testing.T) {
		ctx := NewContext(nil)
		check := func() {
			Bind(ctx)

			called := false
			handled := ctx.Deliver(nil, CallEvent{Fn: func() { called = true }})

			require.False(t, called)
			require.False(t, handled)
			require.False(t, ctx.EventsEnabled())
		}
		ctx.OnFree(check)
		ctx.Free()
		check()
	})

	t.Run("root grab with active modal", func(t *testing.T) {
		root := InitBase(&pressFixture{})

		root.Meta.Flags = FlagInteractive
		root.W, root.H = 40, 40

		ctx := NewContext(root)
		ctx.Press(20, 20, 0)
		require.Same(t, root, ctx.Grab)

		freed := 0
		tool := InitBase(&freeFixture{free: func() { freed++ }})
		ctx.BeginModal(tool)
		require.Same(t, root, tool.Parent())

		ctx.Free()
		ctx.Free()
		require.Equal(t, 1, freed)
		require.Nil(t, tool.Parent())
		require.Nil(t, ctx.Grab)
	})

	t.Run("reentrant cleanup sees mounted trees once", func(t *testing.T) {
		root, header := newTestStack(), newTestStack()
		ctx := NewContext(root)
		ctx.SetHeader(header)

		var calls []string

		require.True(t, ctx.SetA11yHooks(a11y.Hooks{
			NodeFree: func(a11y.Source) { t.Fatal("destroyed borrowed tree") },
			CtxFree: func(a11y.Context) {
				calls = append(calls, "accessibility")

				require.Same(t, ctx, header.Ctx())

				if len(calls) == 1 {
					ctx.Free()
				}
			},
			Forget:  func(a11y.Context, a11y.Source) {},
			Publish: func(a11y.Context, string) {},
		}))
		ctx.OnFree(func() {
			calls = append(calls, "cleanup")

			require.Same(t, ctx, root.Ctx())
			ctx.Free()
		})
		ctx.Free()
		ctx.Free()
		require.Equal(t, []string{"accessibility", "cleanup"}, calls)
		require.Nil(t, root.Ctx())
		require.Nil(t, header.Ctx())
	})

	t.Run("ContextFreeForgetsImageWaiters", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		cache := NewImageCache()
		ctx.SetImageCache(cache)

		imageNoteWaiter(ctx, "nowhere.png", Pixels(0, 0, 4, 4), gpu.PixmapKey{})

		src := cache.source("nowhere.png")
		require.NotNil(t, src)
		require.NotEmpty(t, src.waiters)

		player := &TimedImage{}
		imageNoteTimed(ctx, player, Pixels(0, 0, 4, 4))
		ctx.Free()

		require.Empty(t, src.waiters)
		require.NotContains(t, cache.timed, player)
		require.Nil(t, cache.source("nowhere.png"))
	})

	t.Run("ContextFreeReleasesKeysAndPopups", func(t *testing.T) {
		root := newTestStack().BaseWidget()
		ctx := NewContext(root)
		ref := new(int)
		ctx.Bind("ctrl+k", ref)

		pop := newTestStack().BaseWidget()
		ctx.Popups.Open(pop, root, nil)
		require.Equal(t, 1, ctx.Popups.Len())

		ctx.Free()
		require.Empty(t, ctx.keys)
		require.Zero(t, ctx.Popups.Len())
		require.Nil(t, root.ctxRoot)
		require.Nil(t, ctx.Root())
	})
}

func TestContext_QueueImageDamage(t *testing.T) {
	ctx := NewContext(nil)

	ctx.FullDirty = false
	ctx.LayoutDirty = false

	done := make(chan struct{})

	go func() {
		defer close(done)

		for j := range 1000 {
			ctx.queueImageDamage(Pixels(j, 0, 1, 1))
		}
	}()

	for range 100 {
		ctx.flushImageDamage()
	}

	<-done
	require.True(t, ctx.NeedsRender())
	ctx.flushImageDamage()
	require.NotEmpty(t, ctx.Dirty)

	all := ctx.Dirty[0]
	for _, r := range ctx.Dirty {
		all = all.Union(r)
	}

	require.Equal(t, Pixels(0, 0, 1000, 1), all)
	ctx.Free()
	ctx.queueImageDamage(Pixels(0, 0, 1, 1))
	require.Empty(t, ctx.pending)
}

func TestContext_DirtyRect(t *testing.T) {
	ctx := NewContext(nil)

	ctx.FullDirty = false
	ctx.Dirty = nil
	ctx.DirtyRect(Pixels(0, 0, 10, 10))
	ctx.DirtyRect(Pixels(8, 8, 20, 10)) // overlaps the first: merged
	require.Len(t, ctx.Dirty, 1)
	require.Equal(t, Pixels(0, 0, 28, 18), ctx.Dirty[0])

	ctx.Dirty = nil
	for i := range 64 {
		ctx.DirtyRect(Pixels(i*20, 0, 5, 5))
		ctx.queueImageDamage(Pixels(i*20, 20, 5, 5))
	}

	ctx.flushImageDamage()
	require.Len(t, ctx.Dirty, 128)

	ctx.Dirty = append(ctx.Dirty, ctx.Dirty[0], Pixels(5, 0, 3, 5))
	ctx.compact()
	require.Len(t, ctx.Dirty, 128)
	require.Equal(t, Pixels(0, 0, 8, 5), ctx.Dirty[0])
}

func TestDamageMargin(t *testing.T) {
	type popupWidget struct{ Base }

	n := InitBase(&popupWidget{Meta: Metadata{Name: "popup-test"}})
	require.GreaterOrEqual(t, damageMargin(n, true),
		int(float32(DefaultTheme().MenuShadowWidth)*float32(1))+6)
}

func TestContext_EndEdit(t *testing.T) {
	for _, during := range []string{"overlay destruction", "finish edit"} {
		t.Run("detach during "+during, func(t *testing.T) {
			field := &remountEditor{}
			InitBase(field, field.Component())

			root := newTestStack(field)
			ctx := NewContext(root)
			require.True(t, ctx.TakeFocus(field))

			field.Edit = &text.Editor{}
			field.finish = func() { root.Remove(field) }

			if during == "overlay destruction" {
				finished := false

				field.finish = func() {
					require.Same(t, ctx, field.Ctx())
					require.False(t, finished)

					finished = true
				}
				field.overlay = InitBase(&freeFixture{free: func() {
					require.True(t, finished)
					root.Remove(field)
				}})

				require.True(t, ctx.ShowTouchOverlay())
			}

			ctx.Free()
			require.Nil(t, field.Parent())
			require.Nil(t, field.ActiveEdit())
		})

		t.Run("remount during "+during, func(t *testing.T) {
			field := &remountEditor{}
			InitBase(field, field.Component())

			root := newTestStack(field)
			ctx := NewContext(root)
			require.True(t, ctx.TakeFocus(field))

			edit := &text.Editor{}
			remount := func() {
				root.Remove(field)

				next := NewContext(field)
				t.Cleanup(next.Free)
				require.True(t, next.TakeFocus(field))

				field.Edit = edit
			}

			field.finish = remount

			if during == "overlay destruction" {
				finished := false

				field.finish = func() {
					require.Same(t, ctx, field.Ctx())
					require.False(t, finished)

					finished = true
				}
				field.overlay = InitBase(&freeFixture{free: func() {
					require.True(t, finished)
					remount()
				}})

				require.True(t, ctx.ShowTouchOverlay())
			}

			ctx.Free()

			field.finish = func() {}

			require.Same(t, &field.Base, field.Ctx().Focus)
			require.Same(t, edit, field.Edit)
		})
	}

	root := newTestStack()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	ctx.Focus = &n.Base
	n.Edit = &text.Editor{}

	ctx.EndEdit(false)
	require.Nil(t, ctx.Focus)
	require.Nil(t, n.Edit)
}

func TestContext_ViewsCheck(t *testing.T) {
	t.Run("touch child configured before overlay placement", func(t *testing.T) {
		child := newTestRow()
		controls := newTestStack(child)
		editor := &touchTestClass{log: &touchLog{}, overlay: controls}
		ctx := NewContext(InitBase(editor))

		defer ctx.Free()

		ctx.Focus = &editor.Base
		require.True(t, ctx.ShowTouchOverlay())

		var changes int

		child.SetEvents(true)
		On(child, Handlers{Configure: func(Widget, int, int) { changes++ }})
		Arrange(child, 0, 0, 40, 20, ctx.RD)
		ctx.viewsCheck()
		require.Zero(t, changes)

		Arrange(controls, 0, 0, 100, 60, ctx.RD)
		ctx.viewsCheck()
		ctx.viewsCheck()
		require.Equal(t, 1, changes)
		require.False(t, ctx.viewsPending)
	})

	t.Run("header removal releases its overlay stack", func(t *testing.T) {
		root, controls := newTestStack(), newTestStack()
		editor := &touchTestClass{log: &touchLog{}, overlay: controls}
		header := newTestStack(InitBase(editor))
		hover := &hoverFixture{free: func() {}}
		provider := &hoverProviderFixture{layer: hover}
		InitBase(hover)

		popup := newTestStack(InitBase(provider))
		ctx := NewContext(root)

		defer ctx.Free()

		ctx.SetHeader(header)

		ctx.Focus = &editor.Base
		require.True(t, ctx.ShowTouchOverlay())
		ctx.Popups.Open(popup, controls, nil)

		ctx.Hover = &provider.Base
		ctx.StartHover(true)

		layers := []*Base{&root.Base, &header.Base, &controls.Base, &hover.Base, &popup.Base}
		for _, layer := range layers {
			layer.SetViewEvents(true)
		}

		var seen []*Base

		ctx.Tap = func(e Event) {
			if event, ok := e.(ViewEvent); ok {
				seen = append(seen, event.N)
			}
		}
		ctx.Configure(320, 200)
		require.Equal(t, layers, seen)
		require.Equal(t, 320, controls.W)
		require.Greater(t, hover.placed, 1)

		ctx.SetHeader(nil)
		require.Nil(t, ctx.Header())
		require.Nil(t, ctx.HoverLayer())
		require.Zero(t, ctx.Popups.Len())

		for _, layer := range layers[1:] {
			require.Nil(t, layer.Ctx())
		}

		root.SetViewEvents(false)
		ctx.viewsCheck()
		require.False(t, ctx.viewsPending)
	})

	t.Run("header can dismiss a popup before its notifications", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		header, popup := newTestStack(), newTestStack()
		ctx.SetHeader(header)
		ctx.Popups.Open(popup, header, nil)
		require.Equal(t, 1, ctx.Popups.Len())

		header.SetEvents(true)
		popup.SetViewEvents(true)
		Arrange(header, 0, 0, 120, 40, ctx.RD)

		ctx.Tap = func(e Event) {
			switch e.(type) {
			case ConfigureEvent:
				ctx.Popups.CloseAll()
			case ViewEvent:
				t.Fatal("delivered a view event after dismissal")
			}
		}
		ctx.viewsCheck()
		require.Zero(t, ctx.Popups.Len())

		ctx.viewsCheck()
		require.False(t, ctx.viewsPending)
	})

	t.Run("borrowed body follows the popup then its owner", func(t *testing.T) {
		view := newScrollTestWidget()
		owner := newTestStack(view)
		ctx := NewContext(owner)

		defer ctx.Free()

		popup := newBorrowedPanel()
		ctx.Popups.Open(popup, owner, nil)
		require.Same(t, popup, view.Parent())

		view.SetViewEvents(true)

		var changes int

		ctx.Tap = func(e Event) {
			if event, ok := e.(ViewEvent); ok && event.N == &view.Base {
				changes++
			}
		}
		ctx.viewsCheck()
		require.Equal(t, 1, changes)

		ctx.Popups.CloseAll()

		view.Scroll++

		ctx.viewsCheck()
		require.Equal(t, 2, changes)
	})

	for _, layer := range []string{"root", "header", "popup", "touch", "hover"} {
		t.Run(layer, func(t *testing.T) {
			overlay := newTestStack()
			editor := &touchTestClass{log: &touchLog{}, overlay: overlay}
			hover := &hoverFixture{free: func() {}}
			provider := &hoverProviderFixture{layer: hover}
			InitBase(hover)

			root := newTestStack(InitBase(editor), InitBase(provider))
			ctx := NewContext(root)

			defer ctx.Free()

			n := ctx.Root()

			switch layer {
			case "header":
				ctx.SetHeader(overlay)

				n = ctx.Header()
			case "popup":
				ctx.Popups.Open(overlay, root, nil)

				n = ctx.Popups.At(0)
			case "touch":
				ctx.Focus = &editor.Base
				require.True(t, ctx.ShowTouchOverlay())

				n = &overlay.Base
			case "hover":
				ctx.Hover = &provider.Base
				ctx.StartHover(true)

				n = ctx.HoverLayer()
			}

			require.NotNil(t, n)

			var events []int

			ctx.Tap = func(e Event) {
				if node, kind, _, _, _ := rawOf(e); node == n {
					events = append(events, kind)
				}
			}

			n.SetEvents(true)
			n.SetViewEvents(true)

			if layer == "touch" {
				ctx.viewsCheck()
				require.Empty(t, events)
			}

			Arrange(n, 0, 0, 120, 40, ctx.RD)
			ctx.viewsCheck()
			ctx.viewsCheck()
			require.Equal(t, []int{EvConfigure, EvView}, events)
			require.True(t, ctx.viewsPending)

			n.SetViewEvents(false)
			ctx.viewsCheck()
			require.False(t, ctx.viewsPending)
		})
	}
}

func TestContext_RenderFrame(t *testing.T) {
	t.Run("after draw outside layer bounds", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		r := gpu.NewRaster(100, 100)

		_, err := ctx.Render(r, 100, 100, true)
		require.NoError(t, err)

		drawAt := func(x, previous int) {
			t.Helper()

			_, err := ctx.Render(r, 100, 100, false)
			require.NoError(t, err)

			pixel, ok := r.Sample(x, 12)
			require.True(t, ok)
			require.Equal(t, uint32(0xff0000), pixel)

			if previous >= 0 {
				pixel, ok = r.Sample(previous, 12)
				require.True(t, ok)
				require.NotEqual(t, uint32(0xff0000), pixel)
			}
		}

		layer := InitBase(&Base{})
		x := float32(20)

		require.True(t, ctx.Layers.Mount(Layer{
			Widget: layer, Position: AfterRoot, Bounds: R(10, 10, 10, 10),
			Place: func(n *Base, rd *Renderer) {
				Arrange(n, x, 10, 10, 10, rd)
			},
			AfterDraw: func(n *Base, rd *Renderer) {
				rd.FillF(float32(n.X+30), float32(n.Y), 5, 5, [4]float32{1, 0, 0, 1})
			},
		}))

		drawAt(42, -1)
		require.True(t, ctx.Layers.SetBounds(layer, R(20, 10, 10, 10)))
		drawAt(52, 42)
		require.True(t, ctx.Layers.SetBounds(layer, Rect{}))
		drawAt(52, -1)

		x = 30

		layer.Relayout()
		drawAt(62, 52)
	})

	t.Run("after draw survives bounds override", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		layer := InitBase(&Base{})
		calls := 0

		require.True(t, ctx.Layers.Mount(Layer{
			Widget: layer, Position: AfterRoot,
			AfterDraw: func(*Base, *Renderer) { calls++ },
		}))
		require.True(t, ctx.Layers.SetBounds(layer, R(0, 0, 40, 40)))

		_, err := ctx.Render(gpu.NewRaster(100, 100), 100, 100, true)
		require.NoError(t, err)
		require.Equal(t, 1, calls)
	})

	t.Run("blocked touch overlay closes before paint", func(t *testing.T) {
		root := &modalFrame{}
		ctx := NewContext(InitBase(root))

		root.overlay = InitBase(&freeFixture{free: ctx.Free})
		require.True(t, ctx.TakeFocus(root))
		require.True(t, ctx.ShowTouchOverlay())

		r := gpu.NewRaster(100, 40)
		begins := 0

		r.AttachSink(&gpu.FuncSink{BeginFrameFunc: func(int, int) { begins++ }})

		regions, err := ctx.Render(r, 100, 40, true)
		require.NoError(t, err)
		require.True(t, ctx.closed)
		require.Zero(t, regions)
		require.Nil(t, cached[ImageCache](&ctx.local))
		require.Zero(t, begins)
	})

	t.Run("remount during draw skips children and siblings", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		var draws []string

		first := &closingDraw{draw: func() {
			draws = append(draws, "first")

			ctx.Free()
			t.Cleanup(NewContext(root).Free)
		}}
		InitBase(first, first.Component())
		first.Add(InitBase(&closingDraw{draw: func() { draws = append(draws, "child") }}))
		root.Add(first)
		root.Add(InitBase(&closingDraw{draw: func() { draws = append(draws, "sibling") }}))

		_, err := ctx.Render(gpu.NewRaster(100, 40), 100, 40, true)
		require.NoError(t, err)
		require.Equal(t, []string{"first"}, draws)
	})

	t.Run("close during first dirty region", func(t *testing.T) {
		root := &closingDraw{}
		ctx := NewContext(InitBase(root))
		r := gpu.NewRaster(100, 40)
		ends := 0

		r.AttachSink(&gpu.FuncSink{EndFrameFunc: func() error {
			ends++

			return nil
		}})

		_, err := ctx.Render(r, 100, 40, true)
		require.NoError(t, err)

		root.draw = ctx.Free

		ctx.DirtyRect(Pixels(0, 0, 10, 10))
		ctx.DirtyRect(Pixels(80, 0, 10, 10))

		regions, err := ctx.Render(r, 100, 40, false)
		require.NoError(t, err)
		require.True(t, ctx.closed)
		require.Equal(t, 2, ends)
		require.Nil(t, cached[ImageCache](&ctx.local))
		require.Zero(t, regions)
	})

	t.Run("close when sink begins", func(t *testing.T) {
		ctx := NewContext(nil)
		r := gpu.NewRaster(32, 24)

		var calls []string

		r.AttachSink(&gpu.FuncSink{
			BeginFrameFunc: func(int, int) {
				calls = append(calls, "begin")

				ctx.Free()
			},
			EndFrameFunc: func() error {
				calls = append(calls, "end")

				return nil
			},
		})

		regions, err := ctx.Render(r, 32, 24, true)
		require.NoError(t, err)
		require.Equal(t, []string{"begin", "end"}, calls)
		require.Nil(t, cached[ImageCache](&ctx.local))
		require.Nil(t, ctx.RD.lastFrame)
		require.Zero(t, regions)
	})

	t.Run("close during submission", func(t *testing.T) {
		ctx := NewContext(nil)
		r := gpu.NewRaster(32, 24)
		r.AttachSink(&gpu.FuncSink{EndFrameFunc: func() error {
			ctx.Free()

			return nil
		}})

		_, err := ctx.Render(r, 32, 24, true)
		require.NoError(t, err)
		require.Nil(t, cached[ImageCache](&ctx.local))
		require.Nil(t, ctx.RD.lastFrame)
	})

	t.Run("close from frame callback", func(t *testing.T) {
		root := InitBase(&closingFrame{})
		ctx := NewContext(root)
		regions, err := ctx.Render(gpu.NewRaster(32, 24), 32, 24, true)
		require.NoError(t, err)
		require.Nil(t, root.Ctx())
		require.Nil(t, ctx.RD.lastFrame)
		require.Nil(t, cached[ImageCache](&ctx.local))
		require.Zero(t, regions)
	})

	t.Run("ThemeStableWithinFrame", func(t *testing.T) {
		ctx := NewContext(nil)

		defer ctx.Free()

		frame := newRenderFrame(ctx, gpu.NewRaster(8, 8), 8, 8)

		defer frame.renderer.EndFrame()

		ctx.RD.pushFrame(frame.renderer)

		before := frame.renderer.Theme

		require.True(t, ctx.SetTheme("light"))
		ctx.Layout()
		require.Same(t, before, frame.renderer.Theme)
		require.Same(t, before, ctx.ThemeSnapshot())
		ctx.RD.popFrame(frame.renderer)
		ctx.Layout()
		require.Same(t, ctx.Theme, ctx.ThemeSnapshot())
	})

	ctx := NewContext(nil)
	outerRaster := gpu.NewRaster(32, 24)
	innerRaster := gpu.NewRaster(8, 8)
	contextRenderer := ctx.RD

	outer := newRenderFrame(ctx, outerRaster, 32, 24)
	defer outer.renderer.EndFrame()

	outer.renderer.ClipPush(2, 3, 10, 11)

	outerClip := outer.renderer.Clip

	inner := newRenderFrame(ctx, innerRaster, 8, 8)
	defer inner.renderer.EndFrame()

	inner.renderer.ClipPush(1, 1, 3, 3)

	require.Same(t, contextRenderer, ctx.RD)
	require.Same(t, outerRaster, outer.renderer.R)
	require.Same(t, innerRaster, inner.renderer.R)
	require.Equal(t, outerClip, outer.renderer.Clip)
	require.NotEqual(t, outer.renderer.Clip, inner.renderer.Clip)
}

func TestContext_ScrollerRects(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	area := Pixels(0, 0, 200, 100)
	track, thumb := ctx.ScrollerRects(area, 0, 400, 255)
	require.Equal(t, Pixels(187, 0, 11, 100), track)
	require.Equal(t, Pixels(187, 0, 11, 30), thumb)

	// at the end the thumb is pinned inside the track
	_, thumb = ctx.ScrollerRects(area, 300, 400, 255)
	require.Equal(t, Pixels(187, 70, 11, 30), thumb)

	// a faint scrollbar is narrower
	track, _ = ctx.ScrollerRects(area, 0, 400, 0)
	require.Equal(t, 7, track.Dx())
}

func TestContext_RegionScrollUpdateAlpha(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 200, 100
	// content taller than the view: the scrollbar exists
	root.H = 400
	ctx.viewport.contentH = 400
	ctx.viewport.alpha = 255
	// far left: transparent
	require.Equal(t, 1, ctx.regionScrollUpdateAlpha(10, 50))
	require.Equal(t, 0, ctx.viewport.alpha)
	// the bar narrowed while faded ([191,198)); a point inside the full
	// track but outside the faded one is partially transparent
	require.Equal(t, 1, ctx.regionScrollUpdateAlpha(189, 50))
	require.Equal(t, 235, ctx.viewport.alpha)
	// over the narrow track: fully visible
	require.Equal(t, 1, ctx.regionScrollUpdateAlpha(194, 50))
	require.Equal(t, 255, ctx.viewport.alpha)
}

func TestContext_AnimBegin(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	// animations off: the target applies at once
	ctx.SetAnimations(false)

	n.Collapsed = true
	ctx.AnimBegin(n)
	require.InDelta(t, 0.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())

	// an open animation from 0 to the target after its time
	ctx.SetAnimations(true)

	n.Collapsed = false
	n.Anim = 0
	ctx.AnimBegin(n)

	require.True(t, ctx.Animating())

	ctx.animStart[0] = time.Now().Add(-time.Second) // the ease is done
	ctx.animStep()
	require.InDelta(t, 1.0, float64(n.Anim), 0)
	require.False(t, ctx.Animating())

	// reversing a running animation restarts from where it is
	n.Anim = 0.4
	n.Collapsed = true // target 0
	ctx.AnimBegin(n)
	require.Len(t, ctx.transitions, 1)
	require.InDelta(t, 0.4, float64(ctx.animFrom[0]), 1e-6)

	// a class time runs linearly: half the time is half the distance
	n.Anim = 0
	n.Collapsed = false

	oldAnimTime := n.Meta.AnimTime

	n.Meta.AnimTime = time.Second

	defer func() { n.Meta.AnimTime = oldAnimTime }()

	ctx.AnimBegin(n)

	ctx.animStart[0] = time.Now().Add(-500 * time.Millisecond)
	ctx.animStep()
	require.InDelta(t, 0.5, float64(n.Anim), 0.02)
}

func TestContext_Animating(t *testing.T) {
	t.Run("OtherFrameCannotDriveCallbacks", func(t *testing.T) {
		a := NewContext(newPropFixture())
		defer a.Free()

		b := NewContext(newTestStack())

		defer b.Free()

		r := gpu.NewRaster(100, 100)
		calls := 0
		v := anim.DefaultMotionVars()

		v.Events = anim.EvMotionUpdate
		v.On = func(*anim.Motion, int) { calls++ }

		m := anim.Setter(a.Root().SetHeight).To(1).Options(v).Play(a.Root().AnimationPlayer())

		defer m.Release()

		_, drawErr := b.Render(r, 100, 100, true)
		require.NoError(t, drawErr)
		require.Zero(t, calls)

		_, drawErr = a.Render(r, 100, 100, true)
		require.NoError(t, drawErr)
		require.Positive(t, calls)
	})

	t.Run("IndependentPlayback", func(t *testing.T) {
		run := func() {
			ctx := NewContext(newPropFixture())
			defer ctx.Free()

			r := gpu.NewRaster(100, 100)

			for range 8 {
				m := anim.Setter(ctx.Root().SetHeight).To(1).Play(ctx.Root().AnimationPlayer())
				_, drawErr := ctx.Render(r, 100, 100, true)
				require.NoError(t, drawErr)
				m.Cancel()
				m.Release()
			}
		}
		done := make(chan struct{})

		go func() {
			defer close(done)

			run()
		}()

		run()
		<-done
	})

	t.Run("OnlyVisibleOwnerNeedsFrames", func(t *testing.T) {
		panel := newPropFixture()

		child := newPropFixture()
		panel.Add(child)

		ctx := NewContext(panel)

		defer ctx.Free()

		other := NewContext(newTestStack())

		defer other.Free()

		m := anim.Setter(child.SetValue).To(1).Play(child.AnimationPlayer())
		defer m.Release()

		require.True(t, ctx.Animating())
		require.False(t, other.Animating())

		panel.Collapsed = true

		require.False(t, ctx.Animating())
		m.Pause()

		panel.Collapsed = false

		require.False(t, ctx.Animating())
		m.Resume()
		require.True(t, ctx.Animating())
	})

	n := newPropFixture()
	ctx := NewContext(n)

	defer ctx.Free()

	ctx.Playback.SetLagSmoothing(0, 0)
	ctx.Playback.SetClock(nil)

	anim.Setter(n.SetValue).To(10).Duration(time.Second).Ease(anim.Linear).Play(n.AnimationPlayer()).Release()
	require.True(t, ctx.Animating(), "an active tween keeps the host awake")

	ctx.Playback.Tick(time.Time{})
	ctx.Playback.Tick(time.Time{}.Add(time.Second))
	ctx.Playback.Tick(time.Time{}.Add(1010 * time.Millisecond))
	require.InDelta(t, 10.0, n.Value, 0)
	require.False(t, ctx.Animating())
}

func TestContext_SetAnimations(t *testing.T) {
	a, b := NewContext(nil), NewContext(nil)
	defer a.Free()
	defer b.Free()

	a.SetAnimations(false)
	require.True(t, a.Playback.ReducedMotion())
	require.False(t, a.AnimationsEnabled())
	require.True(t, b.AnimationsEnabled())
}

func TestContext_SetA11yHooks(t *testing.T) {
	t.Run("installation racing close is released or rejected", func(t *testing.T) {
		ctx := NewContext(nil)
		freed := false
		hooks := a11y.Hooks{
			NodeFree: func(a11y.Source) {},
			CtxFree:  func(a11y.Context) { freed = true },
			Forget:   func(a11y.Context, a11y.Source) {},
			Publish:  func(a11y.Context, string) {},
		}
		installed := make(chan bool)

		go func() { installed <- ctx.SetA11yHooks(hooks) }()

		ctx.Free()
		require.Equal(t, <-installed, freed)
		require.False(t, ctx.SetA11yHooks(hooks))
		require.Nil(t, ctx.a11yHooks.Load())
	})

	t.Run("RecursiveFreeUsesOwningHooks", func(t *testing.T) {
		child := newTestStack()
		root := newTestStack(child)
		ctx := NewContext(root)

		defer ctx.Free()

		var freed []a11y.Source

		require.True(t, ctx.SetA11yHooks(a11y.Hooks{
			NodeFree: func(n a11y.Source) { freed = append(freed, n) },
			CtxFree:  func(a11y.Context) {},
			Forget:   func(a11y.Context, a11y.Source) {},
			Publish:  func(a11y.Context, string) {},
		}))

		other := NewContext(newTestStack())
		defer other.Free()

		other.Root().Free()
		root.Free()
		require.Len(t, freed, 2)
		require.Same(t, root.BaseWidget(), freed[0])
		require.Same(t, child.BaseWidget(), freed[1])
	})

	t.Run("A11yHooksConcurrentPublication", func(t *testing.T) {
		ctx := NewContext(newTestStack())

		ctx.A11y.Publisher = func([]a11y.Node, a11y.ID) {}

		var calls atomic.Int32

		hooks := a11y.Hooks{
			NodeFree: func(a11y.Source) { calls.Add(1) },
			CtxFree:  func(a11y.Context) { calls.Add(1) },
			Forget:   func(a11y.Context, a11y.Source) { calls.Add(1) },
			Publish:  func(a11y.Context, string) { calls.Add(1) },
		}
		start := make(chan struct{})

		var wg sync.WaitGroup

		wg.Add(2)

		go func() {
			defer wg.Done()

			<-start

			for range 1000 {
				ctx.SetA11yHooks(hooks)
			}
		}()
		go func() {
			defer wg.Done()

			<-start

			for range 1000 {
				_, drawErr := ctx.Render(gpu.NewRaster(8, 8), 8, 8, true)
				if drawErr != nil {
					t.Error(drawErr)
				}
			}
		}()

		close(start)
		wg.Wait()

		got := ctx.a11yHooks.Load()
		require.NotNil(t, got)
		require.NotNil(t, got.NodeFree)
		require.NotNil(t, got.CtxFree)
		require.NotNil(t, got.Forget)
		require.NotNil(t, got.Publish)

		before := calls.Load()

		ctx.Free()
		require.Greater(t, calls.Load(), before)
	})

	t.Run("DefaultA11yHooksDoNotReplaceConfiguredHooks", func(t *testing.T) {
		ctx := new(Context)
		require.False(t, ctx.SetA11yHooks(a11y.Hooks{}))

		first := a11y.Hooks{
			NodeFree: func(a11y.Source) {},
			CtxFree:  func(a11y.Context) {},
			Forget:   func(a11y.Context, a11y.Source) {},
			Publish:  func(a11y.Context, string) {},
		}
		for _, incomplete := range []a11y.Hooks{
			{CtxFree: first.CtxFree, Forget: first.Forget, Publish: first.Publish},
			{NodeFree: first.NodeFree, Forget: first.Forget, Publish: first.Publish},
			{NodeFree: first.NodeFree, CtxFree: first.CtxFree, Publish: first.Publish},
			{NodeFree: first.NodeFree, CtxFree: first.CtxFree, Forget: first.Forget},
		} {
			require.False(t, ctx.SetA11yHooks(incomplete))
		}

		require.True(t, ctx.SetA11yHooks(first))

		configured := ctx.a11yHooks.Load()

		require.False(t, ctx.SetA11yHooks(first))
		require.Same(t, configured, ctx.a11yHooks.Load())
	})

	t.Run("CompetingA11yHookInstallers", func(t *testing.T) {
		ctx := new(Context)

		var (
			called [2][4]atomic.Int32
			won    [2]bool
			wg     sync.WaitGroup
		)

		start := make(chan struct{})

		for i := range won {
			wg.Go(func() {
				<-start

				won[i] = ctx.SetA11yHooks(a11y.Hooks{
					NodeFree: func(a11y.Source) { called[i][0].Add(1) },
					CtxFree:  func(a11y.Context) { called[i][1].Add(1) },
					Forget:   func(a11y.Context, a11y.Source) { called[i][2].Add(1) },
					Publish:  func(a11y.Context, string) { called[i][3].Add(1) },
				})
			})
		}

		close(start)
		wg.Wait()
		require.NotEqual(t, won[0], won[1])

		hooks := ctx.a11yHooks.Load()
		require.NotNil(t, hooks)
		hooks.NodeFree(nil)
		hooks.CtxFree(nil)
		hooks.Forget(nil, nil)
		hooks.Publish(nil, "")

		for i := range won {
			for j := range called[i] {
				require.Equal(t, map[bool]int32{true: 1}[won[i]], called[i][j].Load())
			}
		}
	})
}

func TestContext_SetAnimationClock(t *testing.T) {
	t.Run("ConcurrentTransitions", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		defer ctx.Free()

		var now time.Time

		ctx.SetAnimationClock(func() time.Time { return now })

		last := newPropFixture()

		last.Meta.AnimTime = time.Second
		last.Anim = 0

		for range 64 {
			ctx.AnimBegin(newPropFixture())
		}

		ctx.AnimBegin(last)

		now = now.Add(time.Second)

		ctx.animStep()
		require.InDelta(t, float32(1), last.Anim, 0)
	})

	t.Run("ContextAnimationClocksAreIndependent", func(t *testing.T) {
		ctx1 := NewContext(newTestStack())
		ctx2 := NewContext(newTestStack())

		defer ctx1.Free()
		defer ctx2.Free()

		now1, now2 := time.Unix(10, 0), time.Unix(20, 0)

		ctx1.SetAnimationClock(func() time.Time { return now1 })
		ctx2.SetAnimationClock(func() time.Time { return now2 })

		n1 := newPropFixture()
		n2 := newPropFixture()

		n1.Meta.AnimTime = time.Second
		n2.Meta.AnimTime = time.Second

		ctx1.AnimBegin(n1)
		ctx2.AnimBegin(n2)

		now1 = now1.Add(500 * time.Millisecond)
		now2 = now2.Add(250 * time.Millisecond)

		ctx1.animStep()
		ctx2.animStep()

		require.InDelta(t, 0.5, float64(n1.Anim), 0.02)
		require.InDelta(t, 0.25, float64(n2.Anim), 0.02)

		var now1New time.Time

		ctx1.SetAnimationClock(func() time.Time { return now1New })
		ctx1.animStep()
		require.InDelta(t, 0.5, float64(n1.Anim), 0.02)
		require.Len(t, ctx2.transitions, 1)

		now1New = now1New.Add(250 * time.Millisecond)

		ctx1.animStep()
		require.InDelta(t, 0.75, float64(n1.Anim), 0.02)

		now1New = now1New.Add(250 * time.Millisecond)

		ctx1.animStep()
		require.InDelta(t, float32(1), n1.Anim, 0)
		require.Empty(t, ctx1.transitions)
		require.Len(t, ctx2.transitions, 1)
	})
}

func TestContext_Now(t *testing.T) {
	ctx := &Context{}
	before := time.Now()
	now := ctx.Now()
	require.False(t, now.Before(before))
	require.False(t, now.After(time.Now()))
}

func TestContext_RefreshFrameWake(t *testing.T) {
	t.Run("input-only modal child moves between clocks", func(t *testing.T) {
		src := NewContext(newTestStack())
		defer src.Free()

		dst := NewContext(newTestStack())
		defer dst.Free()

		first := &virtualTimerHost{now: time.Unix(0, 0)}
		second := &virtualTimerHost{now: time.Unix(7200, 0)}

		src.SetHost(first)
		dst.SetHost(second)

		child := InitBase(new(wakeProbe))
		src.BeginModal(newTestStack(child))
		child.RequestFrame(time.Hour)
		require.Empty(t, src.frameNodes())
		require.Empty(t, first.timers)

		require.True(t, As[*stackFixture](dst.Root()).Add(child))
		require.Len(t, second.timers, 1)
		require.Equal(t, time.Hour, second.timers[0].delay)
	})

	for _, when := range []string{"before", "after", "borrowed on"} {
		t.Run("modal popup requested "+when+" opening", func(t *testing.T) {
			ctx := NewContext(newTestStack())
			defer ctx.Free()

			host := &virtualTimerHost{now: time.Unix(0, 0)}
			ctx.SetHost(host)

			probe := new(wakeProbe)
			child := InitBase(probe)

			var popup *Base

			if when == "borrowed on" {
				ctx.BeginModal(newTestStack(child))

				popup = newBorrowedPanel()
			} else {
				ctx.BeginModal(newTestStack())

				popup = newTestStack(child).BaseWidget()
			}

			if when == "before" {
				child.RequestFrame(time.Minute)
			}

			ctx.Popups.Open(popup, ctx.Modal, nil)

			if when != "before" {
				child.RequestFrame(time.Minute)
			}

			child.W, child.H = 10, 10

			ctx.updateFrames()
			require.Equal(t, 1, probe.frames)
			require.Len(t, host.timers, 1)
			require.InDelta(t, time.Minute, host.timers[0].delay, float64(time.Second))

			host.now = host.now.Add(time.Minute)
			host.timers[0].fire()
			ctx.updateFrames()
			require.Equal(t, 2, probe.frames)

			child.RequestFrame(time.Hour)

			if when == "borrowed on" {
				ctx.Popups.CloseAll()
				require.Zero(t, ctx.nextFrameWake())
			}

			ctx.EndModal()
			require.Zero(t, ctx.Popups.Len())
			require.Zero(t, ctx.nextFrameWake())
		})
	}

	for _, delay := range []time.Duration{0, -time.Second} {
		t.Run("immediate while paused "+delay.String(), func(t *testing.T) {
			probe := new(wakeProbe)
			child := InitBase(probe)
			ctx := NewContext(newTestStack(child))

			defer ctx.Free()

			ctx.SetHost(&virtualTimerHost{now: time.Unix(0, 0)})

			child.W, child.H = 10, 10

			ctx.updateFrames()
			require.Equal(t, 1, probe.frames)

			child.RequestFrame(time.Hour)
			As[*stackFixture](ctx.Root()).Remove(child)
			child.RequestFrame(delay)
			require.True(t, As[*stackFixture](ctx.Root()).Add(child))
			ctx.updateFrames()
			require.Equal(t, 2, probe.frames)
			require.Equal(t, time.Hour, ctx.nextFrameWake().Sub(ctx.Now()))
		})
	}

	t.Run("moving a borrowed body preserves its wake", func(t *testing.T) {
		child := InitBase(new(wakeProbe))
		body := newTestStack(child).BaseWidget()
		other := newTestStack()
		ctx := NewContext(newTestStack(body, other))

		defer ctx.Free()

		ctx.SetHost(&virtualTimerHost{now: time.Unix(0, 0)})
		child.RequestFrame(time.Hour)

		ctx.Popups.Open(newBorrowedPanel(), ctx.Root(), nil)
		require.Same(t, ctx.Popups.At(0), body.Parent())
		require.True(t, other.Add(body))
		require.Same(t, other.BaseWidget(), body.Parent())
		require.Equal(t, ctx.Now().Add(time.Hour), ctx.nextFrameWake())
		ctx.refreshFrameWake()
		require.Equal(t, ctx.Now().Add(time.Hour), ctx.nextFrameWake())

		dst := NewContext(newTestStack())
		defer dst.Free()

		host := &virtualTimerHost{now: time.Unix(7200, 0)}
		dst.SetHost(host)
		require.True(t, As[*stackFixture](dst.Root()).Add(body))
		require.Zero(t, ctx.nextFrameWake())
		require.Len(t, host.timers, 1)
		require.Equal(t, time.Hour, host.timers[0].delay)

		dst.refreshFrameWake()
		require.Equal(t, host.now.Add(time.Hour), dst.nextFrameWake())

		host.now = host.now.Add(time.Hour)
		host.timers[0].fire()
		require.True(t, child.frame.wantFrame)
		require.Zero(t, dst.nextFrameWake())
	})

	t.Run("move between virtual clocks", func(t *testing.T) {
		child := InitBase(new(wakeProbe))
		parent := newTestStack(child)
		src := NewContext(newTestStack(parent))

		defer src.Free()

		dst := NewContext(newTestStack())
		defer dst.Free()

		first := &virtualTimerHost{now: time.Unix(0, 0)}
		second := &virtualTimerHost{now: time.Unix(7200, 0)}

		src.SetHost(first)
		dst.SetHost(second)

		child.RequestFrame(time.Hour)

		first.now = first.now.Add(time.Minute)
		require.True(t, As[*stackFixture](dst.Root()).Add(parent))
		require.Equal(t, 1, first.timers[0].stops)
		require.Len(t, second.timers, 1)
		require.Equal(t, 59*time.Minute, second.timers[0].delay)

		As[*stackFixture](dst.Root()).Remove(parent)
		child.RequestFrame(time.Minute)
		require.True(t, As[*stackFixture](src.Root()).Add(parent))
		require.Len(t, first.timers, 2)
		require.Equal(t, time.Minute, first.timers[1].delay)
	})

	t.Run("same-context move redirected during Detached", func(t *testing.T) {
		other := NewContext(newTestStack())
		defer other.Free()

		parent := &detachFixture{
			detach: func(*Base) {},
			detached: func(child *Base) {
				require.True(t, As[*stackFixture](other.Root()).Add(child))
			},
		}
		InitBase(parent, parent.Component())

		child, sibling := InitBase(new(wakeProbe)), InitBase(new(wakeProbe))
		parent.Add(child)

		ctx := NewContext(newTestStack(parent, sibling))
		defer ctx.Free()

		child.RequestFrame(time.Hour)
		sibling.RequestFrame(2 * time.Hour)
		require.False(t, As[*stackFixture](ctx.Root()).Add(child))
		require.Equal(t, child.frame.wakeAt, other.nextFrameWake())

		child.Free()
		require.Equal(t, sibling.frame.wakeAt, ctx.nextFrameWake())
		require.Zero(t, other.nextFrameWake())
	})

	for _, name := range []string{"container", "frame listener", "declared children"} {
		t.Run(name, func(t *testing.T) {
			child, sibling := InitBase(new(wakeProbe)), InitBase(new(wakeProbe))

			var parent *Base

			switch name {
			case "container":
				parent = newTestStack(child).BaseWidget()
			case "frame listener":
				p := new(wakeProbe)

				parent = InitBase(p, p.Component())
				p.Add(child)
			case "declared children":
				parent = InitBase(&declaredChildrenFixture{first: child.Widget(), second: newTestStack()})
			}

			child.RequestFrame(time.Hour)

			ctx := NewContext(newTestStack(parent, sibling))
			defer ctx.Free()

			ctx.Playback = nil

			parent.RequestFrame(3 * time.Hour)
			sibling.RequestFrame(2 * time.Hour)
			require.Equal(t, child.frame.wakeAt, ctx.nextFrameWake())

			As[*stackFixture](ctx.Root()).Remove(parent)
			require.Equal(t, sibling.frame.wakeAt, ctx.nextFrameWake())
		})
	}
}

func newBorrowedPanel() *Base {
	panel := InitBase(new(borrowedPanel))

	return panel
}

func (e *redirectEditor) ClearEdit() {
	if ctx := e.Ctx(); ctx.Focus == &e.Base {
		ctx.TakeFocus(e.next)
	}
}

func (n *forwardingProbe) ForwardEvent(EventKind) *Base {
	return n.forward()
}

func (w *redrawProbe) InvalidateContent() {
	w.invalidate()
}

func (*closingViewport) DrawTree(*Renderer) {}

func (w *closingViewport) ViewportDamage() image.Rectangle {
	w.Ctx().Free()

	return NodeRect(w)
}

func (w *remountEditor) TouchOverlay() Widget {
	return w.overlay
}

func (w *remountEditor) FinishEdit(bool) {
	w.finish()
}

func (n *closingFrame) Frame() {
	n.Ctx().Free()
}

func (n *modalFrame) Frame() {
	n.Ctx().BeginModal(InitBase(&Base{}))
}

func (n *closingDraw) Draw(*Renderer) {
	if n.draw != nil {
		n.draw()
	}
}

func (n *wakeProbe) Frame() {
	n.frames++
}
