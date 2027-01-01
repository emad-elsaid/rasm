// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"strconv"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

// eventLog records the input events delivered to a widget.
type eventLog struct {
	press, release, motion, key int
	cancelled                   bool
	leave                       int
	clicks                      int
	dbl                         int
}

type eventClass struct {
	Base

	log *eventLog
}

type cursorTestClass struct{ Base }

type wheelTestClass struct {
	Base
	Container

	handle func(*input.Event) int
}

type menuItemsTestClass struct{ Base }

type menuItemTestClass struct{ Base }

type pressCountTestClass struct {
	Base

	count *int
}

type hotWidget struct {
	*Base
	*eventLog
}

type hoverProviderFixture struct {
	Base

	layer   HoverLayer
	onHover func()
}

type hoverFixture struct {
	freeFixture

	placed int
}

type remountProbe struct {
	Base

	move, leave func()
}

type remountHit struct {
	pointerProbe

	remount func()
	miss    bool
}

type closingKey struct{ Base }

type dropProbe struct {
	Base
	Container

	drop func()
}

type gestureProbe struct {
	Base

	handle func()
}

type pointerProbe struct {
	Base
	Container

	presses, releases, moves, keys, ups, wheels []input.Event
	double, blurred, cancelled                  bool
	finish                                      func()
	magnify, rotate                             float32
}

type contactProbe struct {
	Base

	ids, phases []int
	onCancel    func()
}

func (c *eventClass) Press(*input.Event) int {
	c.log.press++

	return 1
}

func (c *eventClass) Dbl(*input.Event) int {
	c.log.dbl++

	return 1
}

func (c *eventClass) Release(e *input.Event) int {
	c.log.release++
	if e.Inside {
		c.log.clicks++
	}

	return 1
}

func (c *eventClass) Drag(*input.Event) int {
	c.log.motion++

	return 1
}

func (c *eventClass) Key(*input.Event) int {
	c.log.key++

	return 1
}

func (c *eventClass) Cancel() {
	c.log.cancelled = true
}

func (c *eventClass) Leave() int {
	c.log.leave++

	return 1
}

func (*cursorTestClass) Press(*input.Event) int {
	return 1
}

func (*cursorTestClass) Drag(*input.Event) int {
	return 1
}

func (c *wheelTestClass) Wheel(e *input.Event) int {
	return c.handle(e)
}

func (*menuItemsTestClass) ContextItems() []MenuItem {
	return []MenuItem{{Text: "Copy"}, {Text: "Paste"}}
}

func (*menuItemTestClass) ContextItems() []MenuItem {
	return []MenuItem{{Text: "Item"}}
}

func (c *pressCountTestClass) Press(*input.Event) int {
	*c.count++

	return 1
}

func TestContext_Press(t *testing.T) {
	t.Run("remount during hit", func(t *testing.T) {
		ctx, n := hitRemountRig(t)
		ctx.Press(10, 10, 0)
		require.True(t, ctx.closed)
		require.Nil(t, ctx.Hover)
		require.Empty(t, n.presses)
	})

	t.Run("PressReleaseClicks", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		require.Equal(t, 1, ctx.Press(20, 20, 0))
		require.Equal(t, w.Base, ctx.Grab)
		require.Equal(t, w.Base, ctx.Hover)
		require.Equal(t, 1, w.press)
		require.Equal(t, 1, ctx.Release(20, 20, 0))
		require.Nil(t, ctx.Grab)
		require.Equal(t, 1, w.release)
		require.Equal(t, 1, w.clicks)
	})

	t.Run("DoubleClick", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		ctx.Press(20, 20, 0)
		ctx.Release(20, 20, 0)

		// A nearby second press within the double-click interval invokes Dbl instead of Press.
		before := w.press

		ctx.Press(21, 21, 0)
		require.Equal(t, before, w.press) // the double path skips Press
		require.Equal(t, 1, w.dbl)
		ctx.Release(21, 21, 0)
	})

	t.Run("DisabledWidgetIgnoresPress", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		w.SetEnabled(false)
		ctx.Press(20, 20, 0)
		require.Nil(t, ctx.Grab)
		require.Zero(t, w.press)
	})

	t.Run("ModalTakesPress", func(t *testing.T) {
		ctx, root, w := inputRig(t)
		tool := newTestStack().BaseWidget()
		ctx.BeginModal(tool)
		ctx.Press(20, 20, 0)
		require.Nil(t, ctx.Grab) // the widget never saw it
		require.Zero(t, w.press)
		ctx.EndModal()
		require.Nil(t, ctx.Modal)

		// now the widget takes it again
		ctx.Press(20, 20, 0)
		require.Equal(t, w.Base, ctx.Grab)

		_ = root
	})

	t.Run("PopupsCloseOnOutsideClick", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		pop := newTestStack().BaseWidget()

		pop.X, pop.Y, pop.W, pop.H = 100, 100, 60, 40
		ctx.Popups.Open(pop, w.Base, nil)
		require.Equal(t, 1, ctx.Popups.Len())

		ctx.Press(20, 20, 0) // outside the popup
		require.Zero(t, ctx.Popups.Len())
	})

	for _, scenario := range []string{"repeated reorder", "replace popup", "open submenu", "self removal"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, _, w := inputRig(t)
			defer ctx.Free()

			pop, next := newTestStack().BaseWidget(), newTestStack().BaseWidget()
			mover := &remountHit{miss: true}

			pop.X, pop.Y, pop.W, pop.H = 100, 100, 60, 40
			next.X, next.Y, next.W, next.H = 100, 100, 60, 40

			ctx.Popups.Open(pop, w.Base, nil)
			require.True(t, ctx.Layers.Mount(Layer{Widget: InitBase(mover), Position: AfterPopups, Input: LayerBlock}))

			mover.W, mover.H = 100, 100

			calls := 0

			mover.remount = func() {
				calls++

				switch scenario {
				case "repeated reorder":
					pos := AfterHover
					if calls == 2 {
						pos = AfterPopups
					}

					require.True(t, ctx.Layers.SetPosition(mover, pos))
				case "replace popup":
					ctx.Popups.CloseAll()
					ctx.Popups.Open(next, w.Base, nil)
				case "open submenu":
					ctx.Popups.Open(next, pop, pop)
					require.True(t, ctx.Layers.SetPosition(mover, BeforeRoot))
				case "self removal":
					require.True(t, ctx.Layers.Remove(mover))
				}
			}

			ctx.Press(20, 20, 0)
			require.Nil(t, ctx.Grab)

			switch scenario {
			case "repeated reorder":
				require.Equal(t, 2, calls)
				require.Same(t, pop, ctx.Popups.At(0))
			case "replace popup":
				require.Same(t, next, ctx.Popups.At(0))
			case "open submenu":
				require.Same(t, next, ctx.Popups.At(1))
			case "self removal":
				require.Zero(t, ctx.Popups.Len())
			}
		})
	}

	t.Run("ButtonsNodeTakesRightPress", func(t *testing.T) {
		ctx, root, _ := inputRig(t)
		presses := 0
		cls := &pressCountTestClass{
			Meta:  Metadata{Name: "editor-buttons", Flags: FlagInteractive | FlagExtraButtons},
			count: &presses,
		}
		editor := InitBase(cls)

		editor.X, editor.Y, editor.W, editor.H = 0, 40, 300, 100
		root.Add(editor)

		require.Equal(t, 1, ctx.ContextMenu(50, 60, 0))
		require.Equal(t, editor, ctx.Grab)
		require.Equal(t, 1, presses)
		require.Equal(t, 3, ctx.pressButton)
	})
}

func TestContext_Button(t *testing.T) {
	ctx, n := hitRemountRig(t)
	n.SetEvents(true)

	var events []Event

	n.On = func(e Event) { events = append(events, e) }

	ctx.Button(10, 10, 4, false, 0)
	require.True(t, ctx.closed)
	require.Empty(t, events)
}

func TestContext_Motion(t *testing.T) {
	t.Run("remount during hit", func(t *testing.T) {
		ctx, n := hitRemountRig(t)
		ctx.Motion(10, 10, 0)
		require.True(t, ctx.closed)
		require.Nil(t, ctx.Hover)
		require.Empty(t, n.moves)
	})

	for _, closer := range []string{"move", "leave", "raw leave"} {
		t.Run("remount from "+closer, func(t *testing.T) {
			probe := &remountProbe{}
			old := InitBase(probe)
			next := InitBase(&Base{})
			root := newTestStack(old, next)
			ctx := NewContext(root)
			t.Cleanup(ctx.Free)
			ctx.Configure(100, 40)
			old.SetEvents(true)
			next.SetEvents(true)

			old.W, old.H = 40, 40
			next.X, next.W, next.H = 50, 40, 40

			ctx.Motion(10, 10, 0)
			require.Same(t, old, ctx.Hover)

			var stale []Event

			remount := func() {
				ctx.Free()

				fresh := NewContext(root)
				t.Cleanup(fresh.Free)

				fresh.Tap = func(e Event) { stale = append(stale, e) }
			}

			switch closer {
			case "move":
				probe.move = remount

				ctx.Motion(15, 10, 0)
			case "leave":
				probe.leave = remount

				ctx.Motion(60, 10, 0)
			case "raw leave":
				On(old, Handlers{Leave: func(Widget, int) { remount() }})
				ctx.Motion(60, 10, 0)
			}

			require.NotSame(t, ctx, old.Ctx())
			require.Empty(t, stale)
		})
	}

	t.Run("enter remount stops motion", func(t *testing.T) {
		ctx, n := pointerRig(t)
		root := ctx.Root()

		n.SetEvents(true)
		On(n, Handlers{Enter: func(Widget, int) {
			ctx.Free()
			t.Cleanup(NewContext(root).Free)
		}})
		ctx.Motion(20, 20, 0)
		require.NotSame(t, ctx, n.Ctx())
		require.Empty(t, n.moves)
	})

	for _, action := range []string{"detach", "replace", "move across passive children"} {
		t.Run("hover provider "+action, func(t *testing.T) {
			freed := 0
			stale := &hoverFixture{free: func() { freed++ }}
			current := &hoverFixture{free: func() {}}

			InitBase(stale)
			InitBase(current)

			provider := &hoverProviderFixture{layer: stale}
			other := &hoverProviderFixture{layer: current}
			root := newTestStack(InitBase(provider))
			ctx := NewContext(root)

			defer ctx.Free()

			if action == "move across passive children" {
				root.Meta.Flags = FlagInteractive
				root.Add(newTestRow())
			} else {
				root.Add(InitBase(other))

				provider.Meta.Flags = FlagInteractive
				other.Meta.Flags = FlagInteractive
			}

			Arrange(root, 0, 0, 100, 40, ctx.RD)
			Arrange(provider, 0, 0, 40, 40, ctx.RD)
			Arrange(root.ChildBase(1), 50, 0, 40, 40, ctx.RD)

			provider.onHover = func() {
				if action == "detach" {
					root.Remove(provider)
				} else {
					ctx.Motion(60, 20, 0)
				}
			}

			ctx.Motion(20, 20, 0)
			require.Equal(t, 1, freed)
			require.Nil(t, stale.Parent())

			if action == "move across passive children" {
				require.Same(t, &root.Base, ctx.Hover)
			}

			if action != "replace" {
				require.Nil(t, ctx.HoverLayer())
			} else {
				require.Same(t, &current.Base, ctx.HoverLayer())
				require.Same(t, &other.Base, current.Parent())
			}
		})
	}

	t.Run("closing provider releases returned layer", func(t *testing.T) {
		freed := 0
		layer := &hoverFixture{}
		InitBase(layer)

		layer.free = func() { freed++ }

		provider := &hoverProviderFixture{layer: layer}
		root := InitBase(provider)

		root.Meta.Flags = FlagInteractive
		root.W, root.H = 40, 40

		ctx := NewContext(root)

		provider.onHover = ctx.Free
		ctx.Motion(20, 20, 0)
		require.Nil(t, root.Ctx())
		require.Nil(t, layer.Parent())
		require.Nil(t, ctx.HoverLayer())
		require.Equal(t, 1, freed)
	})

	t.Run("HoverEnterLeave", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		ctx.Motion(20, 20, 0)
		require.Equal(t, w.Base, ctx.Hover)
		ctx.Motion(200, 150, 0) // outside the widget
		require.Nil(t, ctx.Hover)
		require.Equal(t, 1, w.leave)
	})

	t.Run("DragThresholdAndMotion", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		ctx.Press(20, 20, 0)
		// below the threshold: no drag yet
		ctx.Motion(21, 21, 0)
		require.False(t, ctx.dragging)
		require.Zero(t, w.motion)
		// past the threshold: dragging begins and motion reaches the class
		ctx.Motion(40, 20, 0)
		require.True(t, ctx.dragging)
		require.Equal(t, 1, w.motion)
		ctx.Release(40, 20, 0)
		require.False(t, ctx.dragging)
		require.Equal(t, 1, w.release)
	})

	t.Run("CursorFollowsHoverAndDrag", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		ctx.WinW, ctx.WinH = 300, 200
		root.X, root.Y, root.W, root.H = 0, 0, 300, 200

		set := -1

		ctx.SetHost(HostFuncs{CursorFunc: func(c int) { set = c }})

		log := &eventLog{}
		cls := &cursorTestClass{
			Meta: Metadata{
				Name:       "cursor-test",
				Flags:      FlagInteractive,
				Cursor:     input.CursorText,
				DragCursor: input.CursorEW,
			},
		}
		w := InitBase(cls)

		w.X, w.Y, w.W, w.H = 10, 10, 50, 30
		root.Add(w)

		_ = log

		ctx.Motion(20, 20, 0)
		require.Equal(t, input.CursorText, set)
		ctx.Press(20, 20, 0)
		ctx.Motion(60, 20, 0) // drag: the drag cursor
		require.Equal(t, input.CursorEW, set)
	})
}

func TestContext_Key(t *testing.T) {
	t.Run("hover dismissal closes context", func(t *testing.T) {
		root := &hoverProviderFixture{}
		InitBase(root)

		ctx := NewContext(root)
		layer := &hoverFixture{free: ctx.Free}
		InitBase(layer)

		root.layer = layer

		_, err := ctx.Render(gpu.NewRaster(100, 40), 100, 40, false)
		require.NoError(t, err)

		ctx.Hover = &root.Base
		ctx.StartHover(true)
		require.NotNil(t, ctx.HoverLayer())
		require.NotPanics(t, func() { ctx.Key("a", "a", 0) })
		require.True(t, ctx.closed)
	})

	t.Run("closing child stops bubbling", func(t *testing.T) {
		ctx, parent := pointerRig(t)
		child := InitBase(&closingKey{})

		child.Meta.Flags = FlagInteractive
		child.W, child.H = 40, 40
		parent.Add(child)

		ctx.Motion(20, 20, 0)
		require.Same(t, child, ctx.Hover)

		ctx.Key("a", "a", 0)
		require.Nil(t, child.Ctx())
		require.Empty(t, parent.keys)
	})

	t.Run("EscapeCancelsDrag", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		ctx.Press(20, 20, 0)
		ctx.Motion(60, 20, 0) // drag
		require.True(t, ctx.dragging)
		require.Equal(t, 1, ctx.Key("", "Escape", 0))
		require.True(t, w.cancelled)
	})

	t.Run("KeyRouting", func(t *testing.T) {
		ctx, root, w := inputRig(t)
		// hover over the widget: keys reach its handler
		ctx.Motion(20, 20, 0)
		require.Equal(t, 1, ctx.Key("a", "a", 0))
		require.Equal(t, 1, w.key)

		// focus takes precedence
		other := newHotChild("other", 100, 100, 20, 20)
		root.Add(other.Base)

		ctx.Focus = other.Base
		ctx.Key("b", "b", 0)
		require.Equal(t, 1, other.key)
	})

	t.Run("KeyBindingEmitsCall", func(t *testing.T) {
		ctx, _, _ := inputRig(t)

		var calls int

		ctx.Tap = func(e Event) {
			n, kind, ref, a, b := rawOf(e)

			_ = n
			_ = kind
			_ = ref
			_ = a
			_ = b

			if kind == EvCall && ref == "bound" {
				calls++
			}
		}
		for i := range 100 {
			ctx.Bind("ctrl+F"+strconv.Itoa(i), i)
		}

		ctx.Bind("ctrl+s", "bound")
		require.Equal(t, 1, ctx.Key("", "s", input.Ctrl))
		require.Equal(t, 1, calls)
		// wrong modifiers: not the binding
		ctx.Key("", "s", 0)
		require.Equal(t, 1, calls)
	})

	t.Run("UndoKeys", func(t *testing.T) {
		ctx, root, _ := inputRig(t)
		n := &valueTestWidget{}
		InitBase(n)
		root.Add(n)
		inputBegin(ctx)
		n.SetValue(5)
		inputEnd(ctx)

		// Ctrl+Z through the key path
		require.Equal(t, 1, ctx.Key("", "z", input.Ctrl))
		require.InDelta(t, 0.0, n.Value, 0)
		require.Equal(t, 1, ctx.Key("", "z", input.Ctrl|input.Shift))
		require.InDelta(t, 5.0, n.Value, 0)
		require.Equal(t, 1, ctx.Key("", "z", input.Ctrl))
		require.Equal(t, 1, ctx.Key("", "y", input.Ctrl))
		require.InDelta(t, 5.0, n.Value, 0)
	})

	t.Run("KeyEventsNodeSeesKeysFirst", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		w.SetEvents(true)

		ctx.Focus = w.Base

		var sawKey int

		ctx.Tap = func(e Event) {
			n, kind, _, _, _ := rawOf(e)
			if kind == EvKey {
				require.Same(t, w.Base, n)

				sawKey++

				ctx.KeyTaken() // the binding acted on it
			}
		}
		require.Equal(t, 1, ctx.Key("a", "a", 0))
		require.Equal(t, 1, sawKey)
		require.Zero(t, w.key) // taken: no widget saw it
	})
}

func TestContext_CancelPress(t *testing.T) {
	ctx, _, w := inputRig(t)
	ctx.Press(20, 20, 0)
	require.Equal(t, 1, ctx.Cancel(0))
	require.Nil(t, ctx.Grab)
	require.True(t, w.cancelled)
	// no click: the release is seen outside
	require.Zero(t, w.clicks)
}

func TestContext_DropFiles(t *testing.T) {
	parent := &dropProbe{drop: func() { t.Fatal("stale drop reached parent") }}
	InitBase(parent, parent.Component())

	ctx := NewContext(parent)
	t.Cleanup(ctx.Free)

	child := InitBase(&dropProbe{drop: func() {
		ctx.Free()
		t.Cleanup(NewContext(parent).Free)
	}})

	parent.Add(child)
	ctx.Configure(100, 100)

	child.Meta.Flags = FlagInteractive
	child.W, child.H = 40, 40

	require.False(t, ctx.DropFiles(20, 20, []string{"file"}))
	require.NotSame(t, ctx, child.Ctx())
}

func TestContext_InGesture(t *testing.T) {
	t.Run("remount on hover dismissal", func(t *testing.T) {
		ctx, n := remountOnHoverDismissal(t)

		ctx.Magnify(20, 20, 0.5, 0)
		require.NotSame(t, ctx, n.Ctx())
		require.Zero(t, n.magnify)
	})

	for _, closer := range []string{"raw", "handler", "pinch"} {
		t.Run("remount from "+closer, func(t *testing.T) {
			ctx, parent := pointerRig(t)
			root := ctx.Root()
			remount := func() {
				ctx.Free()
				t.Cleanup(NewContext(root).Free)
			}
			probe := &gestureProbe{handle: remount}
			child := InitBase(probe)

			child.Meta.Flags = FlagInteractive
			child.W, child.H = 90, 90
			parent.Add(child)

			if closer == "raw" {
				child.SetEvents(true)
				On(child, Handlers{Gesture: func(Widget, int, float64) { remount() }})

				probe.handle = func() { t.Fatal("raw callback closed before gesture handler") }
			}

			switch closer {
			case "raw":
				ctx.Magnify(20, 20, 0.5, 0)
			case "handler":
				ctx.Rotate(20, 20, 30, 0)
			case "pinch":
				ctx.Touch(1, input.TouchDown, 30, 40, time.Second, 0)
				ctx.Touch(2, input.TouchDown, 60, 40, time.Second, 0)
				ctx.Touch(1, input.TouchMove, 20, 40, 1010*time.Millisecond, 0)
				ctx.Touch(2, input.TouchMove, 70, 40, 1020*time.Millisecond, 0)
			}

			require.NotSame(t, ctx, child.Ctx())
			require.Zero(t, parent.magnify)
			require.Zero(t, parent.rotate)
		})
	}
}

func TestContext_Wheel(t *testing.T) {
	t.Run("remount during hit", func(t *testing.T) {
		ctx, n := hitRemountRig(t)
		ctx.Wheel(10, 10, 1, 0)
		require.True(t, ctx.closed)
		require.Empty(t, n.wheels)
	})

	t.Run("remount on hover dismissal", func(t *testing.T) {
		ctx, n := remountOnHoverDismissal(t)
		handled := ctx.Wheel(20, 20, 1, 0)
		require.NotSame(t, ctx, n.Ctx())
		require.Empty(t, n.wheels)
		require.Equal(t, 1, handled)
	})

	for _, closer := range []string{"raw", "step", "precise"} {
		t.Run("close from "+closer, func(t *testing.T) {
			ctx, parent := pointerRig(t)
			calls := 0
			child := InitBase(&wheelTestClass{handle: func(*input.Event) int {
				calls++

				ctx.Free()

				return 0
			}})

			child.Meta.Flags = FlagInteractive
			child.W, child.H = 40, 40
			parent.Add(child)

			want := 1

			switch closer {
			case "raw":
				want = 0

				child.SetEvents(true)
				On(child, Handlers{Wheel: func(Widget, float64, int) { ctx.Free() }})
			case "precise":
				child.Meta.Flags |= FlagPreciseWheel
			}

			ctx.Scroll(20, 20, 1, 1, 0)
			require.Nil(t, child.Ctx())
			require.Equal(t, want, calls)
			require.Empty(t, parent.wheels)
		})
	}

	t.Run("PreciseWheelBubblesInNotches", func(t *testing.T) {
		var events []input.Event

		parent := &wheelTestClass{handle: func(e *input.Event) int {
			events = append(events, *e)

			return 1
		}}
		InitBase(parent, parent.Component())

		parent.Meta.Flags |= FlagPreciseWheel

		child := InitBase(&wheelTestClass{handle: func(*input.Event) int { return 0 }})

		child.Meta = Metadata{Flags: FlagInteractive | FlagPreciseWheel}
		parent.Add(child)

		ctx := NewContext(parent)
		t.Cleanup(ctx.Free)
		ctx.Configure(300, 200)

		parent.W, parent.H = 300, 200
		child.W, child.H = 100, 100

		ctx.Scroll(10, 10, 0.5, -0.25, 0)

		child.Meta.Flags &^= FlagPreciseWheel

		ctx.ScrollPx(10, 10, float32(Unit()), 0, 0)

		require.Len(t, events, 2)
		require.InDelta(t, float32(0.5), events[0].WheelX, 0)
		require.InDelta(t, float32(-0.25), events[0].WheelY, 0)
		require.InDelta(t, float32(0.5), events[1].WheelX, 0)
		require.Zero(t, events[1].WheelY)
		require.Zero(t, events[1].Mods)
	})

	t.Run("WheelReachesWidgetThenAncestors", func(t *testing.T) {
		parentWheel := 0
		root := &wheelTestClass{Meta: Metadata{Name: "wheel-parent"}, handle: func(*input.Event) int {
			parentWheel++

			return 0
		}}
		InitBase(root, root.Component())

		ctx := NewContext(root)

		ctx.WinW, ctx.WinH = 300, 200
		root.X, root.Y, root.W, root.H = 0, 0, 300, 200

		childWheel := 0
		childHandled := false
		cls := &wheelTestClass{
			Meta: Metadata{Name: "wheel-child", Flags: FlagInteractive},
			handle: func(*input.Event) int {
				childWheel++

				if childHandled {
					return 1
				}

				return 0
			},
		}
		w := InitBase(cls)

		w.X, w.Y, w.W, w.H = 10, 10, 50, 30
		root.Add(w)

		ctx.Wheel(20, 20, 2, 0)
		require.Equal(t, 1, childWheel)
		require.Equal(t, 1, parentWheel) // bubbled: the child returned 0

		// a child that handles stops the bubble
		childHandled = true

		ctx.Wheel(20, 20, 2, 0)
		require.Equal(t, 2, childWheel)
		require.Equal(t, 1, parentWheel)
	})

	t.Run("PreciseWheelDrainsViewChanges", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		t.Cleanup(ctx.Free)

		root.W, root.H = 300, 200

		viewer := newScrollTestWidget()

		n := InitBase(
			&wheelTestClass{
				Meta: Metadata{Flags: FlagInteractive | FlagPreciseWheel},
				handle: func(*input.Event) int {
					viewer.Scroll += 5

					return 1
				},
			},
		)

		n.W, n.H = 40, 20
		root.Add(n)
		ctx.Configure(300, 200)
		root.Add(viewer)

		var views int

		ctx.Tap = func(e Event) {
			if _, kind, _, _, _ := rawOf(e); kind == EvView {
				views++
			}
		}

		viewer.SetViewEvents(true)
		ctx.viewsCheck()

		views = 0

		require.Equal(t, 1, ctx.ScrollPx(n.X+5, n.Y+5, 0, float32(2*Unit()), 0))
		require.Positive(t, views, "a view change inside the handler reaches the host")
	})

	t.Run("WheelFallsBackToDeepestContainer", func(t *testing.T) {
		ctx, root, _ := inputRig(t)
		// the widget is interactive; a sibling area is a plain container
		scrolled := 0
		view := InitBase(&wheelTestClass{Meta: Metadata{Name: "view-scroller"}, handle: func(*input.Event) int {
			scrolled++

			return 1
		}})

		view.X, view.Y, view.W, view.H = 100, 50, 100, 100
		root.Add(view)

		ctx.Wheel(150, 100, 1, 0) // no interactive node: the container scrolls
		require.Equal(t, 1, scrolled)

		raw := 0

		root.SetEvents(true)
		On(root, Handlers{Wheel: func(Widget, float64, int) { raw++ }})
		ctx.ScrollPx(150, 100, 0, -3, 0)
		require.Equal(t, 2, scrolled)
		require.Equal(t, 1, raw)
		ctx.SetScrollPhase(input.ScrollEnd)
		ctx.ScrollPx(150, 100, 0, 0, 0)
		require.Equal(t, 2, raw)
	})
}

func TestContext_ContextMenu(t *testing.T) {
	for _, lookup := range []int{2, 3} {
		t.Run("remount during hit "+strconv.Itoa(lookup), func(t *testing.T) {
			ctx, n := hitRemountRig(t)
			n.SetEvents(true)

			if lookup == 3 {
				require.True(t, ctx.TakeFocus(n))
			}

			remount := n.remount
			hits := 0

			n.remount = func() {
				hits++
				if hits == lookup {
					remount()
				}
			}

			var events []Event

			n.On = func(e Event) { events = append(events, e) }

			ctx.ContextMenu(10, 10, 0)
			require.Equal(t, lookup, hits)
			require.True(t, ctx.closed)
			require.NotNil(t, n.Ctx())
			require.Empty(t, events)
		})
	}

	t.Run("ContextClickTargetsHitWidget", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		ctx.WinW, ctx.WinH = 300, 200
		root.X, root.Y, root.W, root.H = 0, 0, 300, 200

		var click PointerEvent

		ctx.On = func(e Event) {
			if e.EventKind() == BuiltinKind(EvContextClick) {
				var ok bool

				click, ok = e.(PointerEvent)
				require.True(t, ok)
			}
		}

		cls := &menuItemsTestClass{Meta: Metadata{Name: "menu-items", Flags: FlagInteractive}}
		w := InitBase(cls)

		w.X, w.Y, w.W, w.H = 10, 10, 50, 30
		root.Add(w)

		ctx.ContextMenu(20, 21, input.Shift)
		require.Equal(t, PointerEvent{N: w, Kind: EvContextClick, Mods: input.Shift, Button: 3, X: 20, Y: 21}, click)
	})

	t.Run("ContextClicksAreIndependent", func(t *testing.T) {
		first := NewContext(newTestStack())
		second := NewContext(newTestStack())

		defer first.Free()
		defer second.Free()

		calls := [2]int{}

		BindEvent(first, BuiltinKind(EvContextClick), func(Event) { calls[0]++ })
		BindEvent(second, BuiltinKind(EvContextClick), func(Event) { calls[1]++ })

		for _, ctx := range []*Context{first, second} {
			ctx.WinW, ctx.WinH = 100, 100
			ctx.Root().X, ctx.Root().Y, ctx.Root().W, ctx.Root().H = 0, 0, 100, 100

			node := InitBase(&menuItemTestClass{Meta: Metadata{Name: "menu-items", Flags: FlagInteractive}})

			node.X, node.Y, node.W, node.H = 0, 0, 100, 100
			As[*stackFixture](ctx.Root()).Add(node)
			ctx.ContextMenu(10, 10, 0)
		}

		require.Equal(t, [2]int{1, 1}, calls)
	})
}

func TestContext_Scroll(t *testing.T) {
	ctx, root, _ := inputRig(t)

	var gotMods, gotDelta int

	cls := &wheelTestClass{
		Meta: Metadata{Name: "scroll-owner", Flags: FlagInteractive},
		handle: func(e *input.Event) int {
			gotMods, gotDelta = e.Mods, e.Delta

			return 1
		},
	}
	owner := InitBase(cls)

	owner.X, owner.Y, owner.W, owner.H = 10, 10, 50, 30
	root.Add(owner)

	// dx > 0 is right: the wheel step is left (-1), with Shift
	ctx.Scroll(20, 20, 1, 0, 0)
	require.Equal(t, input.Shift, gotMods&(input.Shift|input.Ctrl|input.Alt))
	require.Equal(t, -1, gotDelta)
}

func TestContext_ScrollPx(t *testing.T) {
	t.Run("remount during scroll end hit", func(t *testing.T) {
		ctx, n := hitRemountRig(t)
		n.SetEvents(true)

		var events []Event

		n.On = func(e Event) { events = append(events, e) }

		ctx.SetScrollPhase(input.ScrollEnd)
		ctx.ScrollPx(10, 10, 0, 0, 0)
		require.True(t, ctx.closed)
		require.Empty(t, events)
	})

	ctx, root, _ := inputRig(t)
	root.SetEvents(true)

	var ref any

	ctx.Tap = func(e Event) {
		n, kind, r, a, b := rawOf(e)

		_ = n
		_ = kind
		_ = r
		_ = a
		_ = b

		if kind == EvWheel {
			ref = r
		}
	}
	ctx.SetScrollPhase(input.ScrollEnd)
	require.Equal(t, 1, ctx.ScrollPx(200, 150, 0, 0, 0))
	require.NotNil(t, ref)
}

func TestRawEvent(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 200, 150
	root.X, root.Y, root.W, root.H = 0, 0, 200, 150
	root.SetEvents(true)

	var (
		ref    any
		amount float64
	)

	ctx.Tap = func(e Event) {
		n, kind, r, a, b := rawOf(e)

		_ = n
		_ = kind
		_ = r
		_ = a
		_ = b

		if kind == EvGesture {
			ref, amount = r, a
		}
	}

	require.Equal(t, 1, ctx.Rotate(30, 40, 15, input.Alt))
	require.Equal(t, "4 2 30 40", ref) // mods Alt=4, kind rotate=2, node-relative pos
	require.InDelta(t, 15.0, amount, 1e-6)
}

func TestContext_CloseInput(t *testing.T) {
	ctx, n := pointerRig(t)
	ctx.Motion(10, 10, 0)
	ctx.Press(10, 10, 0)
	require.Same(t, &n.Base, ctx.Grab)
	require.Same(t, &n.Base, ctx.Hover)

	n.finish = func() {
		ctx.KeyRelease("a", 0)
		ctx.Button(10, 10, 3, false, 0)
		ctx.CancelPress(0)
	}

	ctx.Free()
	require.True(t, n.blurred)
	require.False(t, n.cancelled)
	require.Nil(t, ctx.Grab)
	require.Len(t, n.presses, 1)
	require.Empty(t, n.ups)
}

func TestContext_ExtraButton(t *testing.T) {
	ctx, n := pointerRig(t)
	x, y := n.X+10, n.Y+10

	require.Equal(t, 1, ctx.Press(x, y, 0))

	press := n.presses
	require.Len(t, press, 1)
	require.Equal(t, 1, press[0].Button)
	require.False(t, n.double)
	require.Equal(t, 10, press[0].Lx)
	require.Equal(t, 10, press[0].Ly)
	require.Same(t, &n.Base, ctx.Focus)

	// every motion, no drag threshold
	require.False(t, ctx.dragging)
	require.Equal(t, 1, ctx.Motion(x+1, y+1, 0))

	motion := n.moves
	require.Len(t, motion, 1)
	require.False(t, ctx.dragging)

	// a host's pointer-left sentinel keeps the last position, no event
	require.Equal(t, 0, ctx.Motion(-100000, -100000, 0))
	require.Len(t, n.moves, 1)
	require.Same(t, &n.Base, ctx.Hover)

	// other buttons arrive as their own press/release
	require.Equal(t, 1, ctx.Button(x, y, 2, false, 0))
	require.Equal(t, 1, ctx.Button(x, y, 2, true, 0))

	press = n.presses
	require.Len(t, press, 2)
	require.Equal(t, 2, press[1].Button)
	require.NotZero(t, press[1].Mods&input.Button2)

	rel := n.releases
	require.Len(t, rel, 1)
	require.Equal(t, 2, rel[0].Button)

	// the context menu is button 3 on the grabbed widget
	require.Equal(t, 1, ctx.ContextMenu(x, y, 0))

	press = n.presses
	require.Len(t, press, 3)
	require.Equal(t, 3, press[2].Button)

	require.Equal(t, 1, ctx.Release(x, y, 0))

	rel = n.releases
	require.Len(t, rel, 2)
	require.Equal(t, 1, rel[1].Button)
	require.Nil(t, ctx.Grab)
	ctx.Motion(x+2, y+2, 0)
	require.Zero(t, n.moves[len(n.moves)-1].Button)
}

func TestContext_EndPress(t *testing.T) {
	ctx, _, owner := inputRig(t)
	ctx.Press(20, 20, 0)

	pop := &pointerProbe{}
	InitBase(pop)
	ctx.Popups.Open(pop, owner.Base, nil)

	pop.X, pop.Y, pop.W, pop.H = 100, 100, 60, 40

	ctx.Motion(110, 110, 0)
	ctx.Release(110, 110, 0)

	require.Len(t, pop.releases, 1)
	require.Equal(t, 1, pop.releases[0].Button)
}

func TestContext_DispatchPress(t *testing.T) {
	ctx, n := pointerRig(t)
	x, y := n.X+10, n.Y+10
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	ctx.Press(x, y, 0)

	press := n.presses
	require.Len(t, press, 2)
	require.True(t, n.double, "the second press is a double click")
	require.Nil(t, ctx.lastClickNode)

	ctx.EndEdit(true)
	require.True(t, n.blurred)
	require.Nil(t, ctx.Focus)
}

func TestContext_KeyRelease(t *testing.T) {
	ctx, n := pointerRig(t)
	x, y := n.X+5, n.Y+5
	ctx.Press(x, y, 0)

	require.Equal(t, 1, ctx.Key("a", "a", input.Shift))

	keys := n.keys
	require.Len(t, keys, 1)
	require.Equal(t, "a", keys[0].Text)
	require.Equal(t, "a", keys[0].Keysym)
	require.Equal(t, input.Shift, keys[0].Mods)

	require.Equal(t, 1, ctx.KeyRelease("a", input.Shift))
	require.Empty(t, ctx.HeldKey())

	ups := n.ups
	require.Len(t, ups, 1)
	require.Equal(t, "a", ups[0].Keysym)

	ctx.Key("b", "b", 0)
	ctx.KeyRelease("a", 0)
	require.Equal(t, "b", ctx.HeldKey())
	ctx.CancelKeys()
	require.Empty(t, ctx.HeldKey())
	require.Len(t, n.ups, 2)

	require.Equal(t, 1, ctx.Scroll(x, y, 0.5, -1.5, 0))

	wh := n.wheels
	require.Len(t, wh, 1)
	require.InDelta(t, float32(0.5), wh[0].WheelX, 0)
	require.InDelta(t, float32(-1.5), wh[0].WheelY, 0)

	require.Equal(t, 1, ctx.Magnify(x, y, 0.25, 0))
	require.InDelta(t, float32(0.25), n.magnify, 0)

	require.Equal(t, 1, ctx.Rotate(x, y, 12.5, 0))
	require.InDelta(t, float32(12.5), n.rotate, 0)
	ctx.Release(x, y, 0)
}

func TestContext_InWheel(t *testing.T) {
	ctx, n := pointerRig(t)
	x, y := n.X+5, n.Y+5
	require.Equal(t, 1, ctx.Wheel(x, y, -1, 0))

	wh := n.wheels
	require.Len(t, wh, 1)
	require.InDelta(t, float32(-1), wh[0].WheelY, 0)
}

func TestBase_SetCursor(t *testing.T) {
	ctx, n := pointerRig(t)
	ctx.Motion(n.X+5, n.Y+5, 0)
	require.Same(t, &n.Base, ctx.Hover)
	n.SetCursor(input.CursorHand)
	require.Equal(t, input.CursorHand, ctx.Cursor)
	n.SetCursor(input.CursorDefault)
	require.Equal(t, input.CursorDefault, ctx.Cursor)

	require.Equal(t, 1, n.CursorOverride)
	n.SetCursor(-3)
	require.Zero(t, n.CursorOverride)
}

func TestContext_TouchRaw(t *testing.T) {
	n := &contactProbe{}
	InitBase(n)

	n.Meta.Flags = FlagInteractive

	ctx := NewContext(newTestStack(n))
	ctx.Configure(300, 200)
	t.Cleanup(ctx.Free)

	n.W, n.H = 100, 100

	require.Equal(t, 1, ctx.Touch(7, input.TouchDown, 20, 20, time.Second, 0))
	require.Same(t, &n.Base, ctx.Focus)

	ctx.Touch(7, input.TouchMove, 24, 20, 1010*time.Millisecond, 0)
	ctx.Touch(7, input.TouchUp, 24, 20, 1020*time.Millisecond, 0)
	require.Equal(t, []int{7, 7, 7}, n.ids)
	require.Equal(t, []int{input.TouchDown, input.TouchMove, input.TouchUp}, n.phases)

	n.onCancel = func() {
		ctx.Touch(2, input.TouchDown, 20, 20, 2*time.Second, 0)
	}

	ctx.Touch(1, input.TouchDown, 10, 10, 2*time.Second, 0)
	ctx.CancelTouches()

	before := len(n.phases)

	ctx.Touch(2, input.TouchMove, 21, 20, 3*time.Second, 0)
	require.Len(t, n.phases, before)
}

func TestContext_TouchPresses(t *testing.T) {
	ctx, n := pointerRig(t)

	n.Meta.Flags |= FlagTouchPress

	require.Equal(t, 1, ctx.Touch(1, input.TouchDown, 25, 25, time.Second, 0))
	require.Len(t, n.presses, 1)
	ctx.Touch(1, input.TouchMove, 35, 25, 1010*time.Millisecond, 0)
	require.NotEmpty(t, n.moves)
	ctx.Touch(1, input.TouchUp, 35, 25, 1020*time.Millisecond, 0)
	require.NotEmpty(t, n.releases)
}

func TestContext_GrabHitAt(t *testing.T) {
	t.Run("touch cleanup closes context", func(t *testing.T) {
		root := &touchTestClass{}
		ctx := NewContext(InitBase(root))

		defer ctx.Free()

		root.overlay = InitBase(&freeFixture{free: ctx.Free})
		require.True(t, ctx.TakeFocus(root))
		require.True(t, ctx.ShowTouchOverlay())
		require.True(t, ctx.Layers.Mount(Layer{
			Widget: InitBase(&pointerProbe{}), Position: AfterTouch, Input: LayerPassive,
		}))
		ctx.Configure(100, 100)

		ctx.Grab = ctx.TouchLayer()
		ctx.Focus = nil

		require.Nil(t, ctx.GrabHitAt(10, 10))
		require.True(t, ctx.closed)
	})

	for _, scenario := range []string{"peer", "self", "remount"} {
		t.Run(scenario, func(t *testing.T) {
			root, peer, mover := &pointerProbe{}, &pointerProbe{}, &remountHit{}

			root.Meta.Flags, peer.Meta.Flags = FlagInteractive, FlagInteractive

			ctx := NewContext(InitBase(root))
			defer ctx.Free()

			pos := AfterRoot
			if scenario == "self" {
				pos = BeforeRoot
			}

			require.True(t, ctx.Layers.Mount(Layer{Widget: InitBase(peer), Position: pos}))
			require.True(t, ctx.Layers.Mount(Layer{Widget: InitBase(mover), Position: AfterRoot}))
			ctx.Configure(100, 100)

			mover.miss = scenario != "self"
			mover.remount = func() {
				mover.remount = func() {}

				switch scenario {
				case "peer":
					require.True(t, ctx.Layers.SetPosition(peer, BeforeRoot))
				case "self":
					require.True(t, ctx.Layers.SetPosition(mover, BeforeRoot))
				case "remount":
					require.True(t, ctx.Layers.Remove(peer))
					require.True(t, ctx.Layers.Mount(Layer{Widget: peer, Position: AfterRoot}))
				}
			}

			require.Same(t, &root.Base, ctx.GrabHitAt(10, 10))
		})
	}
}

func newHotChild(name string, x, y, w, h int) *hotWidget {
	log := &eventLog{}
	n := InitBase(&eventClass{
		Meta: Metadata{Name: name, Flags: FlagInteractive, Cursor: input.CursorDefault},
		log:  log,
	})

	n.X, n.Y, n.W, n.H = x, y, w, h

	return &hotWidget{n, log}
}

// Track hover directly because the class has a leave hook but no enter hook.

func inputRig(t *testing.T) (*Context, *stackFixture, *hotWidget) {
	t.Helper()

	root := newTestStack()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200

	w := newHotChild("hot", 10, 10, 50, 30)
	root.Add(w.Base)

	return ctx, root, w
}

func (*hoverProviderFixture) HasHoverOverlay() bool {
	return true
}

func (n *hoverProviderFixture) HoverOverlay(*Base, bool) HoverLayer {
	if n.onHover != nil {
		n.onHover()
	}

	return n.layer
}

func (n *hoverFixture) PlaceHover(*Renderer) {
	n.placed++
}

func (n *remountProbe) PointerMove(*input.Event) int {
	if n.move != nil {
		n.move()
	}

	return 0
}

func (n *remountProbe) Leave() int {
	if n.leave != nil {
		n.leave()
	}

	return 0
}

func (n *remountHit) Hit(int, int) *Base {
	n.remount()

	if n.miss {
		return nil
	}

	return &n.Base
}

func hitRemountRig(t *testing.T) (*Context, *remountHit) {
	t.Helper()

	n := &remountHit{}
	ctx := NewContext(InitBase(n))
	ctx.Configure(100, 100)

	n.remount = func() {
		ctx.Free()

		next := NewContext(n)
		t.Cleanup(next.Free)
		Bind(next)
	}

	return ctx, n
}

func (n *closingKey) Key(*input.Event) int {
	n.Ctx().Free()

	return 0
}

func (n *dropProbe) DropFiles([]string) bool {
	n.drop()

	return false
}

func (n *gestureProbe) Gesture(*input.Event, int, float32) int {
	n.handle()

	return 0
}

func remountOnHoverDismissal(t *testing.T) (*Context, *pointerProbe) {
	t.Helper()

	ctx, n := pointerRig(t)
	root := ctx.Root()
	layer := &hoverFixture{}
	InitBase(layer)

	layer.free = func() {
		ctx.Free()
		t.Cleanup(NewContext(root).Free)
	}

	provider := InitBase(&hoverProviderFixture{layer: layer})
	require.True(t, n.Add(provider))

	ctx.Hover = provider
	ctx.StartHover(true)
	require.Same(t, &layer.Base, ctx.HoverLayer())

	return ctx, n
}

func (n *pointerProbe) Press(e *input.Event) int {
	n.Ctx().Focus = &n.Base
	n.presses = append(n.presses, *e)

	return 1
}

func (n *pointerProbe) Dbl(e *input.Event) int {
	n.double = true

	return n.Press(e)
}

func (n *pointerProbe) FinishEdit(bool) {
	n.blurred = true
	if n.finish != nil {
		n.finish()
	}
}

func (n *pointerProbe) Cancel() {
	n.cancelled = true
}

func (n *pointerProbe) Release(e *input.Event) int {
	n.releases = append(n.releases, *e)

	return 1
}

func (n *pointerProbe) PointerMove(e *input.Event) int {
	n.moves = append(n.moves, *e)

	return 1
}

func (n *pointerProbe) Key(e *input.Event) int {
	n.keys = append(n.keys, *e)

	return 1
}

func (n *pointerProbe) KeyUp(e *input.Event) int {
	n.ups = append(n.ups, *e)

	return 1
}

func (n *pointerProbe) Wheel(e *input.Event) int {
	n.wheels = append(n.wheels, *e)

	return 1
}

func (n *pointerProbe) Gesture(_ *input.Event, kind int, amount float32) int {
	if kind == input.GestureMagnify {
		n.magnify = amount
	} else {
		n.rotate = amount
	}

	return 1
}

func pointerRig(t *testing.T) (*Context, *pointerProbe) {
	t.Helper()

	n := &pointerProbe{}
	InitBase(n, n.Component())

	n.Meta = Metadata{Flags: FlagInteractive | FlagExtraButtons | FlagPointerGrab | FlagPreciseWheel}

	ctx := NewContext(newTestStack(n))
	ctx.Configure(300, 200)
	t.Cleanup(ctx.Free)

	n.X, n.Y, n.W, n.H = 5, 5, 100, 100

	return ctx, n
}

func (n *contactProbe) Touch(_ *input.Event, id, phase int) int {
	n.ids = append(n.ids, id)
	n.phases = append(n.phases, phase)

	if phase == input.TouchCancel && n.onCancel != nil {
		f := n.onCancel

		n.onCancel = nil

		f()
	}

	return 1
}
