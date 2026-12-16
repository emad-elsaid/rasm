// Tests for the input rules.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strconv"

	"testing"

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

func (c *eventClass) Press(*InputEvent) int { c.log.press++; return 1 }
func (c *eventClass) Dbl(*InputEvent) int   { c.log.dbl++; return 1 }
func (c *eventClass) Release(e *InputEvent) int {
	c.log.release++
	if e.Inside {
		c.log.clicks++
	}
	return 1
}
func (c *eventClass) Drag(*InputEvent) int { c.log.motion++; return 1 }
func (c *eventClass) Key(*InputEvent) int  { c.log.key++; return 1 }
func (c *eventClass) Cancel()              { c.log.cancelled = true }
func (c *eventClass) Leave() int           { c.log.leave++; return 1 }

type cursorTestClass struct{ Base }

func (*cursorTestClass) Press(*InputEvent) int { return 1 }
func (*cursorTestClass) Drag(*InputEvent) int  { return 1 }

type wheelTestClass struct {
	Base
	handle func(*InputEvent) int
}

func (c *wheelTestClass) Wheel(e *InputEvent) int { return c.handle(e) }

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
	return &eventClass{Base: Base{Meta: Metadata{Name: "hot-" + strconv.Itoa(hotSerial), Flags: ClsInteractive, Cursor: cursor}}, log: log}
}

type hotWidget struct {
	*Node
	*eventLog
}

func newHotChild(log *eventLog, x, y, w, h int) *hotWidget {
	cls := newEventClass(log, CursorDefault)
	n := InitBase(cls)
	n.X, n.Y, n.W, n.H = x, y, w, h
	return &hotWidget{n, log}
}

// enter is class-less: hover enter/leave fire through raw events, but
// the class hook is `leave` only; the enter count rides on raw events
// we can't see. Track hover directly instead.

func inputRig(t *testing.T) (*Context, *Node, *hotWidget, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	log := &eventLog{}
	w := newHotChild(log, 10, 10, 50, 30)
	root.Add(w.Node)
	return ctx, root, w, r
}

func TestPressReleaseClicks(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	require.Equal(t, 1, ctx.Press(20, 20, 0))
	require.Equal(t, w.Node, ctx.Grab)
	require.Equal(t, w.Node, ctx.Hover)
	require.Equal(t, 1, w.press)
	require.Equal(t, 1, ctx.Release(20, 20, 0))
	require.Nil(t, ctx.Grab)
	require.Equal(t, 1, w.release)
	require.Equal(t, 1, w.clicks)
}

func TestHoverEnterLeave(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	ctx.Motion(20, 20, 0)
	require.Equal(t, w.Node, ctx.Hover)
	ctx.Motion(200, 150, 0) // outside the widget
	require.Nil(t, ctx.Hover)
	require.Equal(t, 1, w.leave)
}

func TestDragThresholdAndMotion(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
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
}

func TestDoubleClick(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	ctx.Press(20, 20, 0)
	ctx.Release(20, 20, 0)
	// a second press within the window and range is a double: the
	// class's Dbl hook replaces Press
	before := w.press
	ctx.Press(21, 21, 0)
	require.Equal(t, before, w.press) // the double path skips Press
	require.Equal(t, 1, w.dbl)
	ctx.Release(21, 21, 0)
}

func TestEscapeCancelsDrag(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	ctx.Press(20, 20, 0)
	ctx.Motion(60, 20, 0) // drag
	require.True(t, ctx.Dragging)
	require.Equal(t, 1, ctx.Key("", "Escape", 0))
	require.True(t, w.cancelled)
}

func TestCancelPress(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	ctx.Press(20, 20, 0)
	require.Equal(t, 1, ctx.Cancel(0))
	require.Nil(t, ctx.Grab)
	require.True(t, w.cancelled)
	// no click: the release is seen outside
	require.Zero(t, w.clicks)
}

func TestDisabledWidgetIgnoresPress(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	SetPropNum(w.Node, "enabled", 0)
	ctx.Press(20, 20, 0)
	require.Nil(t, ctx.Grab)
	require.Zero(t, w.press)
}

func TestKeyRouting(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	// hover over the widget: keys reach its handler
	ctx.Motion(20, 20, 0)
	require.Equal(t, 1, ctx.Key("a", "a", 0))
	require.Equal(t, 1, w.key)

	// focus takes precedence
	other := newHotChild(&eventLog{}, 100, 100, 20, 20)
	ctx.Root.Add(other.Node)
	ctx.Focus = other.Node
	ctx.Key("b", "b", 0)
	require.Equal(t, 1, other.key)
}

func TestKeyBindingEmitsCall(t *testing.T) {
	ctx, _, _, _ := inputRig(t)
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
	ctx.Bind("ctrl+s", "bound")
	require.Equal(t, 1, ctx.Key("", "s", Ctrl))
	require.Equal(t, 1, calls)
	// wrong modifiers: not the binding
	ctx.Key("", "s", 0)
	require.Equal(t, 1, calls)
}

func TestUndoKeys(t *testing.T) {
	ctx, root, _, _ := inputRig(t)
	n := NewColumn().BaseWidget()
	root.Add(n)
	inputBegin(ctx)
	SetPropNum(n, "set_value", 5)
	inputEnd(ctx)

	// Ctrl+Z through the key path
	require.Equal(t, 1, ctx.Key("", "z", Ctrl))
	require.InDelta(t, 0.0, GetPropNum(n, "value"), 0)
	require.Equal(t, 1, ctx.Key("", "z", Ctrl|Shift))
	require.InDelta(t, 5.0, GetPropNum(n, "value"), 0)
	require.Equal(t, 1, ctx.Key("", "z", Ctrl))
	require.Equal(t, 1, ctx.Key("", "y", Ctrl))
	require.InDelta(t, 5.0, GetPropNum(n, "value"), 0)
}

func TestCursorFollowsHoverAndDrag(t *testing.T) {
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	set := -1
	ctx.SetHost(HostFuncs{CursorFunc: func(c int) { set = c }})

	log := &eventLog{}
	cls := &cursorTestClass{
		Base: Base{Meta: Metadata{Name: "cursor-test", Flags: ClsInteractive, Cursor: CursorText, DragCursor: CursorEW}},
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
}

func TestWheelReachesWidgetThenAncestors(t *testing.T) {
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	parentWheel := 0
	root := InitBase(&wheelTestClass{Base: Base{Meta: Metadata{Name: "wheel-parent"}}, handle: func(*InputEvent) int { parentWheel++; return 0 }})
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200

	childWheel := 0
	childHandled := false
	cls := &wheelTestClass{Base: Base{Meta: Metadata{Name: "wheel-child", Flags: ClsInteractive}}, handle: func(*InputEvent) int {
		childWheel++
		if childHandled {
			return 1
		}
		return 0
	}}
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
}

func TestContextMenuCollectsItems(t *testing.T) {
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	var opened *Node
	ctx.ContextMenuOpener = func(c *Context, owner *Node, items []MenuItem, label, current string, x, y int) *Node {
		opened = owner
		return nil
	}

	cls := &menuItemsTestClass{Base: Base{Meta: Metadata{Name: "menu-items", Flags: ClsInteractive}}}
	w := InitBase(cls)
	w.X, w.Y, w.W, w.H = 10, 10, 50, 30
	root.Add(w)

	ctx.ContextMenu(20, 20, 0)
	require.Equal(t, w, opened)
}

func TestContextMenuOpenersAreIndependent(t *testing.T) {
	first := NewContext(NewColumn())
	second := NewContext(NewColumn())
	defer first.Free()
	defer second.Free()
	calls := [2]int{}
	first.ContextMenuOpener = func(*Context, *Node, []MenuItem, string, string, int, int) *Node {
		calls[0]++
		return nil
	}
	second.ContextMenuOpener = func(*Context, *Node, []MenuItem, string, string, int, int) *Node {
		calls[1]++
		return nil
	}
	for _, ctx := range []*Context{first, second} {
		ctx.WinW, ctx.WinH = 100, 100
		ctx.Root.X, ctx.Root.Y, ctx.Root.W, ctx.Root.H = 0, 0, 100, 100
		node := InitBase(&menuItemTestClass{Base: Base{Meta: Metadata{Name: "menu-items", Flags: ClsInteractive}}})
		node.X, node.Y, node.W, node.H = 0, 0, 100, 100
		ctx.Root.Add(node)
		ctx.ContextMenu(10, 10, 0)
	}
	require.Equal(t, [2]int{1, 1}, calls)
}

func TestTooltipTimer(t *testing.T) {
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	var scheduled int
	var fire func()
	ctx.SetHost(HostFuncs{CanSchedule_: true, AfterFunc: func(ms int, f func()) Timer {
		scheduled = ms
		fire = f
		return nil
	}})

	type tooltipWidget struct{ Base }
	cls := &tooltipWidget{Base: Base{Meta: Metadata{Name: "tip", Flags: ClsInteractive}}}
	w := InitBase(cls)
	w.Desc = "a tooltip"
	w.X, w.Y, w.W, w.H = 10, 10, 50, 30
	root.Add(w)

	ctx.Motion(20, 20, 0)
	require.Equal(t, tooltipDelayMs, scheduled)
	fire()
	require.Equal(t, 1, ctx.TipShown)
}

func TestModalTakesPress(t *testing.T) {
	ctx, root, w, _ := inputRig(t)
	tool := NewColumn().BaseWidget()
	ctx.BeginModal(tool)
	ctx.Press(20, 20, 0)
	require.Nil(t, ctx.Grab) // the widget never saw it
	require.Zero(t, w.press)
	ctx.EndModal()
	require.Nil(t, ctx.Modal)

	// now the widget takes it again
	ctx.Press(20, 20, 0)
	require.Equal(t, w.Node, ctx.Grab)
	_ = root
}

func TestPopupsCloseOnOutsideClick(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	pop := NewColumn().BaseWidget()
	pop.X, pop.Y, pop.W, pop.H = 100, 100, 60, 40
	ctx.OpenPopup(pop, w.Node, nil)
	require.Equal(t, 1, ctx.PopupCount())

	ctx.Press(20, 20, 0) // outside the popup
	require.Zero(t, ctx.PopupCount())
}

func TestKeyEventsNodeSeesKeysFirst(t *testing.T) {
	ctx, _, w, _ := inputRig(t)
	w.Flags |= NFEvents
	ctx.Focus = w.Node
	var sawKey int
	ctx.Tap = func(e Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvKey {
			sawKey++
			ctx.KeyTaken() // the binding acted on it
		}
	}
	require.Equal(t, 1, ctx.Key("a", "a", 0))
	require.Equal(t, 1, sawKey)
	require.Zero(t, w.key) // taken: no widget saw it
}

func TestComboMatches(t *testing.T) {
	require.True(t, ComboMatches("ctrl+shift+x", Ctrl|Shift, "X"))
	require.False(t, ComboMatches("ctrl+shift+x", Ctrl, "x"))
	require.True(t, ComboMatches("ctrl++", Ctrl, "+"))
	require.False(t, ComboMatches("", 0, ""))
}

func TestButtonsNodeTakesRightPress(t *testing.T) {
	ctx, root, _, _ := inputRig(t)
	presses := 0
	cls := &pressCountTestClass{Base: Base{Meta: Metadata{Name: "editor-buttons", Flags: ClsInteractive | ClsButtons}}, count: &presses}
	editor := InitBase(cls)
	editor.X, editor.Y, editor.W, editor.H = 0, 40, 300, 100
	root.Add(editor)

	require.Equal(t, 1, ctx.ContextMenu(50, 60, 0))
	require.Equal(t, editor, ctx.Grab)
	require.Equal(t, 1, presses)
	require.Zero(t, ctx.NextButton)
	require.Equal(t, 3, ctx.PressButton)
}

func TestScrollHorizontalIsShiftWheel(t *testing.T) {
	ctx, root, _, _ := inputRig(t)
	var gotMods, gotDelta int
	cls := &wheelTestClass{Base: Base{Meta: Metadata{Name: "scroll-owner", Flags: ClsInteractive}},
		handle: func(e *InputEvent) int {
			gotMods, gotDelta = e.Mods, e.Delta
			return 1
		}}
	owner := InitBase(cls)
	owner.X, owner.Y, owner.W, owner.H = 10, 10, 50, 30
	root.Add(owner)

	// dx > 0 is right: the wheel step is left (-1), with Shift
	ctx.Scroll(20, 20, 1, 0, 0)
	require.Equal(t, Shift, gotMods&(Shift|Ctrl|Alt))
	require.Equal(t, -1, gotDelta)
}

func TestScrollPxEndSendsTheLiftedWheel(t *testing.T) {
	ctx, root, _, _ := inputRig(t)
	root.Flags |= NFEvents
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

type wheelViewer struct {
	*customTestClass
	viewer *Node
}

func (v wheelViewer) Event(_ any, _ *Node, e *CustomEvent) int {
	if e.Type != CustomWheel {
		return 0
	}
	v.viewer.Scroll += 5
	return 1
}

func TestCustomPreciseWheelDrainsViewChanges(t *testing.T) {
	ctx, n, _, _ := newCustomRig(t, customTestClass{w: 40, h: 20}, nil)
	viewer := InitBase(newScrollTestWidget()) // a view the handler can move
	n.Parent.Add(viewer)
	require.True(t, CustomSet(n, wheelViewer{&customTestClass{w: 40, h: 20}, viewer}, nil))
	var views int
	ctx.Tap = func(e Event) {
		if _, kind, _, _, _ := rawOf(e); kind == EvView {
			views++
		}
	}
	SetPropNum(viewer, "viewevents", 1)
	f0, l0 := ViewFractions(viewer, 0)
	f1, l1 := ViewFractions(viewer, 1)
	viewer.ViewSeen = [4]float32{f0, l0, f1, l1}

	require.Equal(t, 1, ctx.ScrollPx(n.X+5, n.Y+5, 0, float32(2*Unit()), 0))
	require.Greater(t, views, 0, "a view change inside the handler reaches the host")
}

func TestWheelFallsBackToDeepestContainer(t *testing.T) {
	ctx, root, _, _ := inputRig(t)
	// the widget is interactive; a sibling area is a plain container
	scrolled := 0
	view := InitBase(&wheelTestClass{Base: Base{Meta: Metadata{Name: "view-scroller"}}, handle: func(*InputEvent) int { scrolled++; return 1 }})
	view.X, view.Y, view.W, view.H = 100, 50, 100, 100
	root.Add(view)

	ctx.Wheel(150, 100, 1, 0) // no interactive node: the container scrolls
	require.Equal(t, 1, scrolled)
}

func TestKeysymIs(t *testing.T) {
	require.True(t, KeysymIs("", "")) // the C's both-empty case
	require.True(t, KeysymIs("Escape", "escape"))
	require.False(t, KeysymIs("Escape", "esc"))
	require.False(t, KeysymIs("", "a"))
	require.False(t, KeysymIs("é", "É")) // ASCII-only folding
	require.Equal(t, -1, timerCustom)
}

func TestEmptyClipboardPasteClearsSelection(t *testing.T) {
	ctx := NewContext(nil)
	ctx.ClipboardSet("")
	te := NewTextEdit("abc", true) // all selected
	TeKey(te, ctx, "", "v", Ctrl)
	require.Equal(t, "", te.Text)
}

func TestValuePasteTrimsASCIIOnly(t *testing.T) {
	n := NewBox().BaseWidget()
	ctx := NewContext(n)
	ctx.ClipboardSet(" \t42 \t")
	require.Equal(t, "42", pasteInto(n), "ASCII whitespace trims")

	ctx.ClipboardSet("\u00a042\u00a0")
	require.NotEqual(t, "42", pasteInto(n), "C isspace leaves NBSP")
}

func TestVectorKeyCopyPaste(t *testing.T) {
	root := NewColumn().BaseWidget()
	root.Flags |= NFVector
	ctx := NewContext(root)
	a, b := NewBox().BaseWidget(), NewBox().BaseWidget()
	a.Value, b.Value = 1, 2
	root.Add(a)
	root.Add(b)

	require.Equal(t, 1, vectorKey(root, &InputEvent{Keysym: "c", Mods: Ctrl | Alt}))
	require.Equal(t, "[1.000, 2.000]", ctx.ClipboardGet())

	ctx.ClipboardSet("[4, 5]")
	require.Equal(t, 1, vectorKey(root, &InputEvent{Keysym: "v", Mods: Ctrl | Alt}))
	require.InDelta(t, 4.0, a.Value, 0)
	require.InDelta(t, 5.0, b.Value, 0)

	// without both modifiers it is not the vector's key
	require.Zero(t, vectorKey(root, &InputEvent{Keysym: "c", Mods: Ctrl}))
}
