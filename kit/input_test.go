// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit/anim"

	"github.com/emad-elsaid/bui-go/gpu"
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
		var scheduled time.Duration
		var fire func()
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

	t.Run("MotionColorTrack", func(t *testing.T) {
		requireMotionEngine(t)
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
		requireMotionEngine(t)
		vars := anim.DefaultMotionVars()
		applyTransition(&vars, nil, 3)
		require.Equal(t, 800*time.Millisecond, vars.Duration, "Motion's keyframe duration")
		applyTransition(&vars, map[string]any{"duration": 200 * time.Millisecond}, 3)
		require.Equal(t, 200*time.Millisecond, vars.Duration)
	})

	t.Run("MotionScalarTracks", func(t *testing.T) {
		requireMotionEngine(t)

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

	t.Run("CustomPreciseWheelDrainsViewChanges", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		t.Cleanup(ctx.Free)
		root.W, root.H = 300, 200
		n := newCustomFixture()
		n.W, n.H = 40, 20
		root.Add(n)
		ctx.Configure(300, 200)
		viewer := newScrollTestWidget()
		root.Add(viewer)
		n.viewer = viewer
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
	require.Equal(t, -1, timerCustom)
}

func TestRawEvent(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 150
	root.X, root.Y, root.W, root.H = 0, 0, 200, 150
	root.SetEvents(true)
	var ref any
	var amount float64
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
		ctx.Render(r, 400, 300, true)
		ctx.Hover = node
		ctx.TooltipTimeout()
		ctx.Render(r, 400, 300, false)
		require.True(t, ctx.TooltipVisible())
		node.SetVisible(false)
		ctx.Render(r, 400, 300, false)
		full := gpu.NewRaster(400, 300)
		ctx.Render(full, 400, 300, true)
		require.True(t, slices.Equal(full.Pixels(), r.Pixels()), "partial frame retained tooltip pixels")
	})

	ctx, root := menuRig(t)
	node := newTestCaption("Hover").BaseWidget()
	node.Desc = "Tip"
	node.Weight = 0
	root.Add(node)
	r := gpu.NewRaster(400, 300)
	ctx.Render(r, 400, 300, true)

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
	ctx.Render(r, 400, 300, true)
	after := pixel(r, px, py)
	require.NotEqual(t, before, after, "the tooltip is drawn")

	// hiding damages its rect again
	ctx.Dirty = ctx.Dirty[:0]
	require.Equal(t, 1, ctx.HideTooltip())
	require.NotEmpty(t, ctx.Dirty)
}
