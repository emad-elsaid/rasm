// Event dispatch: every kit event kind reaches the callback Handlers
// installs, with the payload the Python binding passes.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestBindConfiguresContextMenu(t *testing.T) {
	ctx := kit.NewContext(kit.NewColumn())
	defer ctx.Free()
	Bind(ctx)
	require.NotNil(t, ctx.ContextMenuOpener)
	called := false
	ctx.ContextMenuOpener = func(*kit.Context, *kit.Node, []kit.MenuItem, string, string, int, int) *kit.Node {
		called = true
		return nil
	}
	Bind(ctx)
	ctx.ContextMenuOpener(ctx, nil, nil, "", "", 0, 0)
	require.True(t, called)
}

func TestDispatchEveryKind(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	n := ListView([]string{"one", "two"}, 0, ListViewOpts{})
	root.Add(n)

	type got struct {
		click               int
		change, changeA     int
		changeB             float64
		toggle              bool
		pin                 bool
		moveFrom, moveTo    int
		treeCol             int
		treeRef             any
		treeValue           bool
		renameIndex         int
		renameText          string
		activate            int
		submitA, submitB    float64
		browse, view        int
		scrollOp            int
		scrollB             float64
		configureW, confH   int
		areaIndex, areaWhat int
		resizeSize          int
		resizeHidden        bool
		gestureKind         int
		gestureAmount       float64
		keyText, keySym     string
		keyMods             int
		wheelDelta          float64
		wheelMods           int
		press               [4]int
		release             [4]int
		double              [4]int
		motionMods          int
		motionX, motionY    int
		enter, leave        int
		keyReleaseSym       string
		keyReleaseMods      int
	}
	var g got
	On(n, Handlers{
		Click:  func() { g.click++ },
		Change: func(*kit.Node) { g.change++ },
		ChangeArgs: func(_ *kit.Node, a, b float64) {
			g.changeA = int(a)
			g.changeB = b
		},
		Toggle: func(v bool) { g.toggle = v },
		Pin:    func(v bool) { g.pin = v },
		Move:   func(from, to int) { g.moveFrom, g.moveTo = from, to },
		TreeToggle: func(_ *kit.Node, ref any, col int, value bool) {
			g.treeRef, g.treeCol, g.treeValue = ref, col, value
		},
		Rename:   func(_ *kit.Node, index int, text string) { g.renameIndex, g.renameText = index, text },
		Activate: func(_ *kit.Node, index int) { g.activate = index },
		Submit: func(_ *kit.Node, a, b float64) {
			g.submitA, g.submitB = a, b
		},
		Browse:    func(*kit.Node) { g.browse++ },
		View:      func(*kit.Node) { g.view++ },
		Scroll:    func(_ *kit.Node, op int, amount float64) { g.scrollOp, g.scrollB = op, amount },
		Configure: func(_ *kit.Node, w, h int) { g.configureW, g.confH = w, h },
		Area:      func(_ *kit.Node, index, what int) { g.areaIndex, g.areaWhat = index, what },
		Resize:    func(_ *kit.Node, size int, hidden bool) { g.resizeSize, g.resizeHidden = size, hidden },
		Gesture:   func(_ *kit.Node, kind int, amount float64) { g.gestureKind, g.gestureAmount = kind, amount },
		Key: func(_ *kit.Node, text, keysym string, mods int) {
			g.keyText, g.keySym, g.keyMods = text, keysym, mods
		},
		Wheel: func(_ *kit.Node, delta float64, mods int) { g.wheelDelta, g.wheelMods = delta, mods },
		Press: func(_ *kit.Node, mods, button, x, y int) {
			g.press = [4]int{mods, button, x, y}
		},
		Release: func(_ *kit.Node, mods, button, x, y int) {
			g.release = [4]int{mods, button, x, y}
		},
		Double: func(_ *kit.Node, mods, button, x, y int) {
			g.double = [4]int{mods, button, x, y}
		},
		Motion: func(_ *kit.Node, mods, x, y int) {
			g.motionMods, g.motionX, g.motionY = mods, x, y
		},
		Enter: func(_ *kit.Node, mods int) { g.enter = mods },
		Leave: func(_ *kit.Node, mods int) { g.leave = mods },
		KeyRelease: func(_ *kit.Node, keysym string, mods int) {
			g.keyReleaseSym, g.keyReleaseMods = keysym, mods
		},
	})

	ref := &struct{ name string }{"row"}
	send := func(e kit.Event) { ctx.Deliver(n, e) }
	send(kit.ClickEvent{N: n})
	send(kit.ChangeEvent{N: n, A: 1, B: 0.5})
	send(kit.ToggleEvent{N: n, Column: -1, On: true, Item: ref})
	send(kit.ToggleEvent{N: n, Column: 2, On: false, Item: ref})
	send(kit.MoveEvent{N: n, From: 3, To: 4})
	send(kit.RenameEvent{N: n, Row: 1, Text: "two"})
	send(kit.ActivateEvent{N: n, Index: 1})
	send(kit.SubmitEvent{N: n, A: 1, B: 2})
	send(kit.BrowseEvent{N: n})
	send(kit.ViewEvent{N: n})
	send(kit.ScrollEvent{N: n, Mode: 2, Amount: 0.25})
	send(kit.ConfigureEvent{N: n, W: 300, H: 200})
	send(kit.AreaEvent{N: n, A: 1, B: 3})
	send(kit.ResizeEvent{N: n, Side: 240, Active: true})
	send(kit.GestureEvent{N: n, Kind: kit.GestureRotate, Amount: 1.5})
	send(kit.KeyEvent{N: n, Text: "x", Keysym: "x", Mods: kit.Ctrl, Down: true})
	send(kit.WheelEvent{N: n, Delta: 2, Mods: 5})
	send(kit.PointerEvent{N: n, Kind: kit.EvPress, Mods: 1, Button: 8, X: 5, Y: 6})
	send(kit.PointerEvent{N: n, Kind: kit.EvRelease, Mods: 2, Button: 8, X: 7, Y: 8})
	send(kit.PointerEvent{N: n, Kind: kit.EvDouble, Mods: 4, Button: 1, X: 9, Y: 10})
	send(kit.PointerEvent{N: n, Kind: kit.EvMotion, Mods: 3, Button: 1, X: 11, Y: 12})
	send(kit.PointerEvent{N: n, Kind: kit.EvEnter, Mods: 0, Button: 1})
	send(kit.PointerEvent{N: n, Kind: kit.EvLeave, Mods: 1, Button: 1})
	send(kit.KeyReleaseEvent{N: n, Keysym: "z", Mods: kit.Ctrl})

	require.Equal(t, 1, g.click)
	require.Equal(t, 1, g.change)
	require.Equal(t, 1, g.changeA)
	require.InDelta(t, 0.5, g.changeB, 1e-9)
	require.True(t, g.pin)
	require.True(t, g.toggle) // EvChange carried A=1
	require.Same(t, ref, g.treeRef)
	require.Equal(t, 2, g.treeCol)
	require.False(t, g.treeValue)
	require.Equal(t, 3, g.moveFrom)
	require.Equal(t, 4, g.moveTo)
	require.Equal(t, 1, g.renameIndex)
	require.Equal(t, "two", g.renameText)
	require.Equal(t, 1, g.activate)
	require.InDelta(t, 1, g.submitA, 1e-9)
	require.InDelta(t, 2, g.submitB, 1e-9)
	require.Equal(t, 1, g.browse)
	require.Equal(t, 1, g.view)
	require.Equal(t, 2, g.scrollOp)
	require.InDelta(t, 0.25, g.scrollB, 1e-9)
	require.Equal(t, 300, g.configureW)
	require.Equal(t, 200, g.confH)
	require.Equal(t, 1, g.areaIndex)
	require.Equal(t, 3, g.areaWhat)
	require.Equal(t, 240, g.resizeSize)
	require.True(t, g.resizeHidden)
	require.Equal(t, kit.GestureRotate, g.gestureKind)
	require.InDelta(t, 1.5, g.gestureAmount, 1e-9)
	require.Equal(t, "x", g.keyText)
	require.Equal(t, "x", g.keySym)
	require.Equal(t, kit.Ctrl, g.keyMods)
	require.InDelta(t, 2, g.wheelDelta, 1e-9)
	require.Equal(t, 5, g.wheelMods)
	require.Equal(t, [4]int{1, 8, 5, 6}, g.press)
	require.Equal(t, [4]int{2, 8, 7, 8}, g.release)
	require.Equal(t, [4]int{4, 1, 9, 10}, g.double)
	require.Equal(t, 3, g.motionMods)
	require.Equal(t, 11, g.motionX)
	require.Equal(t, 12, g.motionY)
	require.Zero(t, g.enter)
	require.Equal(t, 1, g.leave)
	require.Equal(t, "z", g.keyReleaseSym)
	require.Equal(t, kit.Ctrl, g.keyReleaseMods)
}

func TestDispatchChangeTogglePanelShape(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	n := Label("x", LabelOpts{})
	root.Add(n)
	got := false
	On(n, Handlers{Toggle: func(v bool) { got = v }})
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 0})
	require.False(t, got)
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 1})
	require.True(t, got)
}

func TestDispatchCallRunsBoundFunction(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	n := Label("x", LabelOpts{})
	root.Add(n)
	On(n, Handlers{Click: func() {}})
	calls := 0
	ctx.Bind("ctrl+s", func() { calls++ })
	ctx.Deliver(nil, kit.CallEvent{Fn: func() { calls++ }})
	require.Equal(t, 1, calls)
	// callables stay context-level even when emitted with a node
	ctx.Deliver(n, kit.CallEvent{N: n, Fn: func() { calls++ }})
	require.Equal(t, 2, calls)
	ctx.Key("", "s", kit.Ctrl)
	require.Equal(t, 3, calls)
}

func TestEventsEnableRawDelivery(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	n := Label("raw", LabelOpts{Opts: Opts{Events: true, ViewEvents: true}})
	plain := Label("plain", LabelOpts{})
	root.Add(n)
	root.Add(plain)
	require.NotZero(t, n.Flags&kit.NFEvents)
	require.NotZero(t, n.Flags&kit.NFViewEvents)
	require.Zero(t, plain.Flags&kit.NFEvents)

	keys, wheels, releases, presses, released := 0, 0, 0, 0, 0
	enters, leaves := 0, 0
	On(n, Handlers{
		Key:        func(_ *kit.Node, text, keysym string, mods int) { keys++ },
		Wheel:      func(_ *kit.Node, delta float64, mods int) { wheels++ },
		KeyRelease: func(_ *kit.Node, keysym string, mods int) { releases++ },
		Press:      func(_ *kit.Node, mods, button, x, y int) { presses++ },
		Release:    func(_ *kit.Node, mods, button, x, y int) { released++ },
		Enter:      func(_ *kit.Node, mods int) { enters++ },
		Leave:      func(_ *kit.Node, mods int) { leaves++ },
	})
	ctx.Configure(240, 160)
	x, y := n.X+n.W/2, n.Y+n.H/2
	ctx.Motion(x, y, 0)
	ctx.Key("a", "a", 0)
	ctx.Wheel(x, y, 1, 0)
	ctx.KeyRelease("a", 0)
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	require.Equal(t, 1, keys)
	require.Equal(t, 1, wheels)
	require.Equal(t, 1, releases)
	require.Equal(t, 1, presses)
	require.Equal(t, 1, released)
	require.Equal(t, 1, enters)

	ctx.Motion(plain.X+plain.W/2, plain.Y+plain.H/2, 0)
	require.Equal(t, 1, leaves)
	ctx.Key("b", "b", 0)
	require.Equal(t, 1, keys, "a node without Events gets no raw key")
}

func TestUnbindStopsDelivery(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	calls := 0
	On(root, Handlers{Click: func() { calls++ }})
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	Unbind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 2, calls)
}
