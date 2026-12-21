// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/anim"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

// a widget class for the input tests: interactive, records what it got
type eventLog struct {
	press, release, motion, key int
	cancelled                   bool
	leave                       int
	clicks                      int
	dbl                         int
}

// shared: synthetic hit targets need distinct names across test fixtures.
var hotSerial int

type eventClass struct {
	Base
	log *eventLog
}

func (c *eventClass) Press(*InputEvent) int {
	c.log.press++

	return 1
}

func (c *eventClass) Dbl(*InputEvent) int {
	c.log.dbl++

	return 1
}

func (c *eventClass) Release(e *InputEvent) int {
	c.log.release++
	if e.Inside {
		c.log.clicks++
	}

	return 1
}

func (c *eventClass) Drag(*InputEvent) int {
	c.log.motion++

	return 1
}

func (c *eventClass) Key(*InputEvent) int {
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

type cursorTestClass struct{ Base }

func (*cursorTestClass) Press(*InputEvent) int {
	return 1
}

func (*cursorTestClass) Drag(*InputEvent) int {
	return 1
}

type wheelTestClass struct {
	Base
	handle func(*InputEvent) int
}

func (c *wheelTestClass) Wheel(e *InputEvent) int {
	return c.handle(e)
}

type menuItemsTestClass struct{ Base }

func (*menuItemsTestClass) ContextItems() []MenuItem {
	return []MenuItem{{Text: "Copy"}, {Text: "Paste"}}
}

type menuItemTestClass struct{ Base }

func (*menuItemTestClass) ContextItems() []MenuItem {
	return []MenuItem{{Text: "Item"}}
}

type pressCountTestClass struct {
	Base
	count *int
}

func (c *pressCountTestClass) Press(*InputEvent) int {
	*c.count++

	return 1
}

func newEventClass(log *eventLog, cursor int) *eventClass {
	hotSerial++

	return &eventClass{
		Meta: Metadata{Name: "hot-" + strconv.Itoa(hotSerial), Flags: ClsInteractive, Cursor: cursor},
		log:  log,
	}
}

type hotWidget struct {
	*Base
	*eventLog
}

func newHotChild(log *eventLog, x, y, w, h int) *hotWidget {
	cls := newEventClass(log, CursorDefault)
	n := InitBase(cls)

	n.X, n.Y, n.W, n.H = x, y, w, h

	return &hotWidget{n, log}
}

// Track hover directly because the class has a leave hook but no enter hook.

func inputRig(t *testing.T) (*Context, *Base, *hotWidget) {
	t.Helper()

	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)

	root := newTestStack().BaseWidget()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200

	log := &eventLog{}

	w := newHotChild(log, 10, 10, 50, 30)
	root.Add(w.Base)

	return ctx, root, w
}

func TestContext_Press(t *testing.T) {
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
		ctx.OpenPopup(pop, w.Base, nil)
		require.Equal(t, 1, ctx.PopupCount())

		ctx.Press(20, 20, 0) // outside the popup
		require.Zero(t, ctx.PopupCount())
	})

	t.Run("ButtonsNodeTakesRightPress", func(t *testing.T) {
		ctx, root, _ := inputRig(t)
		presses := 0
		cls := &pressCountTestClass{
			Meta:  Metadata{Name: "editor-buttons", Flags: ClsInteractive | ClsButtons},
			count: &presses,
		}
		editor := InitBase(cls)

		editor.X, editor.Y, editor.W, editor.H = 0, 40, 300, 100
		root.Add(editor)

		require.Equal(t, 1, ctx.ContextMenu(50, 60, 0))
		require.Equal(t, editor, ctx.Grab)
		require.Equal(t, 1, presses)
		require.Zero(t, ctx.NextButton)
		require.Equal(t, 3, ctx.PressButton)
	})
}

func TestContext_Motion(t *testing.T) {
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
		require.False(t, ctx.Dragging)
		require.Zero(t, w.motion)
		// past the threshold: dragging begins and motion reaches the class
		ctx.Motion(40, 20, 0)
		require.True(t, ctx.Dragging)
		require.Equal(t, 1, w.motion)
		ctx.Release(40, 20, 0)
		require.False(t, ctx.Dragging)
		require.Equal(t, 1, w.release)
	})

	t.Run("CursorFollowsHoverAndDrag", func(t *testing.T) {
		r := gpu.NewRaster(300, 200)
		testFrame(r)
		testRD.ClipReset(300, 200)

		root := newTestStack().BaseWidget()
		ctx := NewContext(root)

		ctx.WinW, ctx.WinH = 300, 200
		root.X, root.Y, root.W, root.H = 0, 0, 300, 200

		set := -1

		ctx.SetHost(HostFuncs{CursorFunc: func(c int) { set = c }})

		log := &eventLog{}
		cls := &cursorTestClass{
			Meta: Metadata{Name: "cursor-test", Flags: ClsInteractive, Cursor: CursorText, DragCursor: CursorEW},
		}
		w := InitBase(cls)

		w.X, w.Y, w.W, w.H = 10, 10, 50, 30
		root.Add(w)

		_ = log

		ctx.Motion(20, 20, 0)
		require.Equal(t, CursorText, set)
		ctx.Press(20, 20, 0)
		ctx.Motion(60, 20, 0) // drag: the drag cursor
		require.Equal(t, CursorEW, set)
	})

	t.Run("TooltipTimer", func(t *testing.T) {
		r := gpu.NewRaster(300, 200)
		testFrame(r)
		testRD.ClipReset(300, 200)

		root := newTestStack().BaseWidget()

		ctx := NewContext(root)

		ctx.WinW, ctx.WinH = 300, 200
		root.X, root.Y, root.W, root.H = 0, 0, 300, 200

		var (
			scheduled time.Duration
			fire      func()
		)

		ctx.SetHost(HostFuncs{CanSchedule_: true, AfterFunc: func(delay time.Duration, f func()) Timer {
			scheduled = delay
			fire = f

			return nil
		}})

		type tooltipWidget struct{ Base }

		cls := &tooltipWidget{Meta: Metadata{Name: "tip", Flags: ClsInteractive}}
		w := InitBase(cls)

		w.Desc = "a tooltip"
		w.X, w.Y, w.W, w.H = 10, 10, 50, 30
		root.Add(w)

		ctx.Motion(20, 20, 0)
		require.Equal(t, tooltipDelay, scheduled)
		fire()
		require.True(t, ctx.TooltipVisible())
	})

	if !anim.Available() {
		return
	}

	t.Run("MotionColorTrack", func(t *testing.T) {
		m := &Motion{
			Initial: map[int]any{anim.PropColor: "#000000"},
			Animate: map[int]any{anim.PropColor: "#ffffff"},
		}
		tr, ok := motionTrack(anim.PropColor, m.Initial[anim.PropColor], m.Animate[anim.PropColor])
		require.True(t, ok)
		require.Equal(t, 4, tr.N)
		require.Equal(t, anim.UnitColor, tr.Unit)
		require.Equal(t, 2, tr.NKeys)
	})

	t.Run("MotionKeyframeDefaults", func(t *testing.T) {
		vars := anim.DefaultMotionVars()
		applyTransition(&vars, nil, 3)
		require.Equal(t, 800*time.Millisecond, vars.Duration, "Motion's keyframe duration")
		applyTransition(&vars, map[string]any{"duration": 200 * time.Millisecond}, 3)
		require.Equal(t, 200*time.Millisecond, vars.Duration)
	})

	t.Run("MotionScalarTracks", func(t *testing.T) {
		tests := []struct {
			name     string
			start    float64
			from, to any
			want     float64
		}{
			{"absolute", 5, nil, 10.0, 7.5},
			{"relative add", 5, nil, "+=10", 10},
			{"relative sub", 5, nil, "-=10", 0},
			{"px", 0, "0px", "10px", 5},
			{"percent", 0, "0%", "50%", 25},
			{"em", 0, "0em", "2em", 1},
			{"unitless start with unit", 0, 0.0, "8px", 4},
			{"mixed units rejected", 3, "0px", "50%", 3},
			{"mixed keyframes rejected", 3, nil, []any{"0px", "1em", "2px"}, 3},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				m := &Motion{
					Animate:    map[int]any{anim.PropValue: tt.to},
					Transition: map[string]any{"duration": time.Second, "ease": "linear"},
				}
				if tt.from != nil {
					m.Initial = map[int]any{anim.PropValue: tt.from}
				}

				require.InDelta(t, tt.want, tickedValue(t, tt.start, m, 500*time.Millisecond), 1e-4)
			})
		}
	})
}

func TestContext_Key(t *testing.T) {
	t.Run("EscapeCancelsDrag", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		ctx.Press(20, 20, 0)
		ctx.Motion(60, 20, 0) // drag
		require.True(t, ctx.Dragging)
		require.Equal(t, 1, ctx.Key("", "Escape", 0))
		require.True(t, w.cancelled)
	})

	t.Run("KeyRouting", func(t *testing.T) {
		ctx, _, w := inputRig(t)
		// hover over the widget: keys reach its handler
		ctx.Motion(20, 20, 0)
		require.Equal(t, 1, ctx.Key("a", "a", 0))
		require.Equal(t, 1, w.key)

		// focus takes precedence
		other := newHotChild(&eventLog{}, 100, 100, 20, 20)
		ctx.Root.Add(other.Base)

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
		require.Equal(t, 1, ctx.Key("", "s", Ctrl))
		require.Equal(t, 1, calls)
		// wrong modifiers: not the binding
		ctx.Key("", "s", 0)
		require.Equal(t, 1, calls)
	})

	t.Run("UndoKeys", func(t *testing.T) {
		ctx, root, _ := inputRig(t)
		n := &valueTestWidget{}
		InitBase(n, &n.Scalar)
		root.Add(n)
		inputBegin(ctx)
		n.SetValue(5)
		inputEnd(ctx)

		// Ctrl+Z through the key path
		require.Equal(t, 1, ctx.Key("", "z", Ctrl))
		require.InDelta(t, 0.0, n.Value, 0)
		require.Equal(t, 1, ctx.Key("", "z", Ctrl|Shift))
		require.InDelta(t, 5.0, n.Value, 0)
		require.Equal(t, 1, ctx.Key("", "z", Ctrl))
		require.Equal(t, 1, ctx.Key("", "y", Ctrl))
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

func TestContext_Wheel(t *testing.T) {
	t.Run("PreciseWheelBubblesInNotches", func(t *testing.T) {
		var events []InputEvent

		parent := InitBase(&wheelTestClass{handle: func(e *InputEvent) int {
			events = append(events, *e)

			return 1
		}})

		parent.Meta.Caps = CapPreciseWheel

		child := InitBase(&wheelTestClass{handle: func(*InputEvent) int { return 0 }})

		child.Meta = Metadata{Flags: ClsInteractive, Caps: CapPreciseWheel}
		parent.Add(child)

		ctx := NewContext(parent)
		t.Cleanup(ctx.Free)
		ctx.Configure(300, 200)

		parent.W, parent.H = 300, 200
		child.W, child.H = 100, 100

		ctx.Scroll(10, 10, 0.5, -0.25, 0)

		child.Meta.Caps = 0

		ctx.ScrollPx(10, 10, float32(Unit()), 0, 0)

		require.Len(t, events, 2)
		require.Equal(t, float32(0.5), events[0].WheelX)
		require.Equal(t, float32(-0.25), events[0].WheelY)
		require.Equal(t, float32(0.5), events[1].WheelX)
		require.Zero(t, events[1].WheelY)
		require.Zero(t, events[1].Mods)
	})

	t.Run("WheelReachesWidgetThenAncestors", func(t *testing.T) {
		r := gpu.NewRaster(300, 200)
		testFrame(r)
		testRD.ClipReset(300, 200)

		parentWheel := 0
		root := InitBase(&wheelTestClass{Meta: Metadata{Name: "wheel-parent"}, handle: func(*InputEvent) int {
			parentWheel++

			return 0
		}})
		ctx := NewContext(root)

		ctx.WinW, ctx.WinH = 300, 200
		root.X, root.Y, root.W, root.H = 0, 0, 300, 200

		childWheel := 0
		childHandled := false
		cls := &wheelTestClass{
			Meta: Metadata{Name: "wheel-child", Flags: ClsInteractive},
			handle: func(*InputEvent) int {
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
				Meta: Metadata{Flags: ClsInteractive, Caps: CapPreciseWheel},
				handle: func(*InputEvent) int {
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

		f0, l0 := ViewFractions(viewer, 0)

		f1, l1 := ViewFractions(viewer, 1)

		*viewer.viewSeen = [4]float32{f0, l0, f1, l1}

		require.Equal(t, 1, ctx.ScrollPx(n.X+5, n.Y+5, 0, float32(2*Unit()), 0))
		require.Greater(t, views, 0, "a view change inside the handler reaches the host")
	})

	t.Run("WheelFallsBackToDeepestContainer", func(t *testing.T) {
		ctx, root, _ := inputRig(t)
		// the widget is interactive; a sibling area is a plain container
		scrolled := 0
		view := InitBase(&wheelTestClass{Meta: Metadata{Name: "view-scroller"}, handle: func(*InputEvent) int {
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
		ctx.SetScrollPhase(ScrollEnd)
		ctx.ScrollPx(150, 100, 0, 0, 0)
		require.Equal(t, 2, raw)
	})
}

func TestContext_ContextMenu(t *testing.T) {
	t.Run("ContextClickTargetsHitWidget", func(t *testing.T) {
		r := gpu.NewRaster(300, 200)
		testFrame(r)
		testRD.ClipReset(300, 200)

		root := newTestStack().BaseWidget()
		ctx := NewContext(root)

		ctx.WinW, ctx.WinH = 300, 200
		root.X, root.Y, root.W, root.H = 0, 0, 300, 200

		var click PointerEvent

		ctx.On = func(e Event) {
			if e.EventKind() == EvContextClick {
				click = e.(PointerEvent)
			}
		}

		cls := &menuItemsTestClass{Meta: Metadata{Name: "menu-items", Flags: ClsInteractive}}
		w := InitBase(cls)

		w.X, w.Y, w.W, w.H = 10, 10, 50, 30
		root.Add(w)

		ctx.ContextMenu(20, 21, Shift)
		require.Equal(t, PointerEvent{N: w, Kind: EvContextClick, Mods: Shift, Button: 3, X: 20, Y: 21}, click)
	})

	t.Run("ContextClicksAreIndependent", func(t *testing.T) {
		first := NewContext(newTestStack())
		second := NewContext(newTestStack())

		defer first.Free()
		defer second.Free()

		calls := [2]int{}

		BindEvent(first, EvContextClick, func(Event) { calls[0]++ })
		BindEvent(second, EvContextClick, func(Event) { calls[1]++ })

		for _, ctx := range []*Context{first, second} {
			ctx.WinW, ctx.WinH = 100, 100
			ctx.Root.X, ctx.Root.Y, ctx.Root.W, ctx.Root.H = 0, 0, 100, 100

			node := InitBase(&menuItemTestClass{Meta: Metadata{Name: "menu-items", Flags: ClsInteractive}})

			node.X, node.Y, node.W, node.H = 0, 0, 100, 100
			ctx.Root.Add(node)
			ctx.ContextMenu(10, 10, 0)
		}

		require.Equal(t, [2]int{1, 1}, calls)
	})
}

func TestComboMatches(t *testing.T) {
	require.True(t, ComboMatches("ctrl+shift+x", Ctrl|Shift, "X"))
	require.False(t, ComboMatches("ctrl+shift+x", Ctrl, "x"))
	require.True(t, ComboMatches("ctrl++", Ctrl, "+"))
	require.False(t, ComboMatches("", 0, ""))
}

func TestContext_Scroll(t *testing.T) {
	ctx, root, _ := inputRig(t)

	var gotMods, gotDelta int

	cls := &wheelTestClass{
		Meta: Metadata{Name: "scroll-owner", Flags: ClsInteractive},
		handle: func(e *InputEvent) int {
			gotMods, gotDelta = e.Mods, e.Delta

			return 1
		},
	}
	owner := InitBase(cls)

	owner.X, owner.Y, owner.W, owner.H = 10, 10, 50, 30
	root.Add(owner)

	// dx > 0 is right: the wheel step is left (-1), with Shift
	ctx.Scroll(20, 20, 1, 0, 0)
	require.Equal(t, Shift, gotMods&(Shift|Ctrl|Alt))
	require.Equal(t, -1, gotDelta)
}

func TestContext_ScrollPx(t *testing.T) {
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
	ctx.SetScrollPhase(ScrollEnd)
	require.Equal(t, 1, ctx.ScrollPx(200, 150, 0, 0, 0))
	require.NotNil(t, ref)
}

func TestKeysymIs(t *testing.T) {
	require.True(t, KeysymIs("", ""))
	require.True(t, KeysymIs("Escape", "escape"))
	require.False(t, KeysymIs("Escape", "esc"))
	require.False(t, KeysymIs("", "a"))
	require.False(t, KeysymIs("é", "É")) // ASCII-only folding
	require.Equal(t, -1, timerFrame)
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

	require.Equal(t, 1, ctx.Rotate(30, 40, 15, Alt))
	require.Equal(t, "4 2 30 40", ref) // mods Alt=4, kind rotate=2, node-relative pos
	require.InDelta(t, 15.0, amount, 1e-6)
}

func TestContext_HideTooltip(t *testing.T) {
	t.Run("HideHoveredOwner", func(t *testing.T) {
		ctx, root := menuRig(t)
		defer ctx.Free()

		node := newTestCaption("Hover").BaseWidget()

		node.Desc = "Outside the owner's bounds"
		node.Weight = 0
		root.Add(node)

		r := gpu.NewRaster(400, 300)
		_, drawErr := ctx.Render(r, 400, 300, true)
		require.NoError(t, drawErr)

		ctx.Hover = node
		ctx.TooltipTimeout()

		_, drawErr = ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)
		require.True(t, ctx.TooltipVisible())
		node.SetVisible(false)

		_, drawErr = ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)

		full := gpu.NewRaster(400, 300)

		_, drawErr = ctx.Render(full, 400, 300, true)
		require.NoError(t, drawErr)
		require.True(t, slices.Equal(full.Pixels(), r.Pixels()), "partial frame retained tooltip pixels")
	})

	ctx, root := menuRig(t)
	node := newTestCaption("Hover").BaseWidget()

	node.Desc = "Tip"
	node.Weight = 0
	root.Add(node)

	r := gpu.NewRaster(400, 300)
	_, drawErr := ctx.Render(r, 400, 300, true)
	require.NoError(t, drawErr)

	ctx.PointerX, ctx.PointerY = node.X+5, node.Y+3
	ctx.Hover = node
	ctx.Grab = nil
	ctx.TooltipTimeout()
	require.True(t, ctx.TooltipVisible())
	require.NotEmpty(t, ctx.Dirty)

	rr := ctx.tip.rect
	require.Greater(t, rr.W(), 0)
	require.Greater(t, rr.H(), 0)

	px, py := rr.Xmin+rr.W()/2, rr.Ymin+rr.H()/2
	before := pixel(r, px, py)

	ctx.FullDirty = true
	_, drawErr = ctx.Render(r, 400, 300, true)
	require.NoError(t, drawErr)

	after := pixel(r, px, py)
	require.NotEqual(t, before, after, "the tooltip is drawn")

	// hiding damages its rect again
	ctx.Dirty = ctx.Dirty[:0]
	require.Equal(t, 1, ctx.HideTooltip())
	require.NotEmpty(t, ctx.Dirty)
}

type pointerProbe struct {
	Base
	presses, releases, moves, keys, ups, wheels []InputEvent
	double, blurred                             bool
	magnify, rotate                             float32
}

func (n *pointerProbe) Press(e *InputEvent) int {
	n.Ctx().Focus = &n.Base
	n.presses = append(n.presses, *e)

	return 1
}

func (n *pointerProbe) Dbl(e *InputEvent) int {
	n.double = true

	return n.Press(e)
}

func (n *pointerProbe) FinishEdit(bool) {
	n.blurred = true
}

func (n *pointerProbe) Release(e *InputEvent) int {
	n.releases = append(n.releases, *e)

	return 1
}

func (n *pointerProbe) PointerMove(e *InputEvent) int {
	n.moves = append(n.moves, *e)

	return 1
}

func (n *pointerProbe) Key(e *InputEvent) int {
	n.keys = append(n.keys, *e)

	return 1
}

func (n *pointerProbe) KeyUp(e *InputEvent) int {
	n.ups = append(n.ups, *e)

	return 1
}

func (n *pointerProbe) Wheel(e *InputEvent) int {
	n.wheels = append(n.wheels, *e)

	return 1
}

func (n *pointerProbe) Gesture(_ *InputEvent, kind int, amount float32) int {
	if kind == GestureMagnify {
		n.magnify = amount
	} else {
		n.rotate = amount
	}

	return 1
}

func pointerRig(t *testing.T) (*Context, *pointerProbe) {
	t.Helper()

	n := &pointerProbe{}
	InitBase(n)

	n.Meta = Metadata{Flags: ClsInteractive | ClsButtons, Caps: CapPointerGrab | CapPreciseWheel}

	ctx := NewContext(newTestStack(n))
	ctx.Configure(300, 200)
	t.Cleanup(ctx.Free)

	n.X, n.Y, n.W, n.H = 5, 5, 100, 100

	return ctx, n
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
	require.False(t, ctx.Dragging)
	require.Equal(t, 1, ctx.Motion(x+1, y+1, 0))

	motion := n.moves
	require.Len(t, motion, 1)
	require.False(t, ctx.Dragging)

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
	require.NotZero(t, press[1].Mods&Button2)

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
	ctx.OpenPopup(pop, owner.Base, nil)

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
	require.Nil(t, ctx.LastClickNode)

	ctx.EndEdit(true)
	require.True(t, n.blurred)
	require.Nil(t, ctx.Focus)
}

func TestContext_KeyRelease(t *testing.T) {
	ctx, n := pointerRig(t)
	x, y := n.X+5, n.Y+5
	ctx.Press(x, y, 0)

	require.Equal(t, 1, ctx.Key("a", "a", Shift))

	keys := n.keys
	require.Len(t, keys, 1)
	require.Equal(t, "a", keys[0].Text)
	require.Equal(t, "a", keys[0].Keysym)
	require.Equal(t, Shift, keys[0].Mods)

	require.Equal(t, 1, ctx.KeyRelease("a", Shift))

	ups := n.ups
	require.Len(t, ups, 1)
	require.Equal(t, "a", ups[0].Keysym)

	require.Equal(t, 1, ctx.Scroll(x, y, 0.5, -1.5, 0))

	wh := n.wheels
	require.Len(t, wh, 1)
	require.Equal(t, float32(0.5), wh[0].WheelX)
	require.Equal(t, float32(-1.5), wh[0].WheelY)

	require.Equal(t, 1, ctx.Magnify(x, y, 0.25, 0))
	require.Equal(t, float32(0.25), n.magnify)

	require.Equal(t, 1, ctx.Rotate(x, y, 12.5, 0))
	require.Equal(t, float32(12.5), n.rotate)
	ctx.Release(x, y, 0)
}

func TestContext_InWheel(t *testing.T) {
	ctx, n := pointerRig(t)
	x, y := n.X+5, n.Y+5
	require.Equal(t, 1, ctx.Wheel(x, y, -1, 0))

	wh := n.wheels
	require.Len(t, wh, 1)
	require.Equal(t, float32(-1), wh[0].WheelY)
}

func TestBase_SetCursor(t *testing.T) {
	ctx, n := pointerRig(t)
	ctx.Motion(n.X+5, n.Y+5, 0)
	require.Same(t, &n.Base, ctx.Hover)
	n.SetCursor(CursorHand)
	require.Equal(t, CursorHand, ctx.Cursor)
	n.SetCursor(CursorDefault)
	require.Equal(t, CursorDefault, ctx.Cursor)
}

type contactProbe struct {
	Base
	ids, phases []int
	onCancel    func()
}

func (n *contactProbe) Touch(_ *InputEvent, id, phase int) int {
	n.ids = append(n.ids, id)
	n.phases = append(n.phases, phase)

	if phase == TouchCancel && n.onCancel != nil {
		f := n.onCancel

		n.onCancel = nil

		f()
	}

	return 1
}

func TestContext_TouchRaw(t *testing.T) {
	n := &contactProbe{}
	InitBase(n)

	n.Meta.Flags = ClsInteractive

	ctx := NewContext(newTestStack(n))
	ctx.Configure(300, 200)
	t.Cleanup(ctx.Free)

	n.W, n.H = 100, 100

	require.Equal(t, 1, ctx.Touch(7, TouchDown, 20, 20, time.Second, 0))
	require.Same(t, &n.Base, ctx.Focus)

	ctx.Touch(7, TouchMove, 24, 20, 1010*time.Millisecond, 0)
	ctx.Touch(7, TouchUp, 24, 20, 1020*time.Millisecond, 0)
	require.Equal(t, []int{7, 7, 7}, n.ids)
	require.Equal(t, []int{TouchDown, TouchMove, TouchUp}, n.phases)

	n.onCancel = func() {
		ctx.Touch(2, TouchDown, 20, 20, 2*time.Second, 0)
	}

	ctx.Touch(1, TouchDown, 10, 10, 2*time.Second, 0)
	ctx.CancelTouches()

	before := len(n.phases)

	ctx.Touch(2, TouchMove, 21, 20, 3*time.Second, 0)
	require.Len(t, n.phases, before)
}

func TestContext_TouchPresses(t *testing.T) {
	ctx, n := pointerRig(t)

	n.Meta.Flags |= ClsDrags

	require.Equal(t, 1, ctx.Touch(1, TouchDown, 25, 25, time.Second, 0))
	require.Len(t, n.presses, 1)
	ctx.Touch(1, TouchMove, 35, 25, 1010*time.Millisecond, 0)
	require.NotEmpty(t, n.moves)
	ctx.Touch(1, TouchUp, 35, 25, 1020*time.Millisecond, 0)
	require.NotEmpty(t, n.releases)
}
