// Event dispatch: every kit event kind reaches the callback Handlers
// installs, with the payload the Python binding passes.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestDispatchEveryKind(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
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
	emit := ctx.Host.Emit
	emit(n, kit.EvClick, nil, 0, 0)
	emit(n, kit.EvChange, nil, 1, 0.5)
	emit(n, kit.EvToggle, ref, -1, 1)
	emit(n, kit.EvToggle, ref, 2, 0)
	emit(n, kit.EvMove, nil, 3, 4)
	emit(n, kit.EvRename, nil, 1, 0)
	emit(n, kit.EvActivate, nil, 1, 0)
	emit(n, kit.EvSubmit, nil, 1, 2)
	emit(n, kit.EvBrowse, nil, 0, 0)
	emit(n, kit.EvView, nil, 0, 0)
	emit(n, kit.EvScroll, nil, 2, 0.25)
	emit(n, kit.EvConfigure, nil, 300, 200)
	emit(n, kit.EvArea, nil, 1, 3)
	emit(n, kit.EvResize, nil, 240, 1)
	emit(n, kit.EvGesture, "0 2 5 6", 1.5, 0)
	emit(n, kit.EvKey, "x\tx", float64(kit.Ctrl), 0)
	emit(n, kit.EvWheel, "5 0 0 10 10", 2, 0)
	emit(n, kit.EvPress, "1 8", 5, 6)
	emit(n, kit.EvRelease, "2 8", 7, 8)
	emit(n, kit.EvDouble, "4 1", 9, 10)
	emit(n, kit.EvMotion, "3 1", 11, 12)
	emit(n, kit.EvEnter, "0 1", 0, 0)
	emit(n, kit.EvLeave, "1 1", 0, 0)
	emit(n, kit.EvKeyRelease, "\tz", float64(kit.Ctrl), 0)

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
	root := Column(StackOpts{})
	ctx := bind(root)
	n := Label("x", LabelOpts{})
	root.Add(n)
	got := false
	On(n, Handlers{Toggle: func(v bool) { got = v }})
	ctx.Host.Emit(n, kit.EvChange, nil, 0, 0)
	require.False(t, got)
	ctx.Host.Emit(n, kit.EvChange, nil, 1, 0)
	require.True(t, got)
}

func TestDispatchCallRunsBoundFunction(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
	n := Label("x", LabelOpts{})
	root.Add(n)
	On(n, Handlers{Click: func() {}})
	calls := 0
	ctx.Bind("ctrl+s", func() { calls++ })
	ctx.Host.Emit(nil, kit.EvCall, func() { calls++ }, 0, 0)
	require.Equal(t, 1, calls)
	// ref functions run even when the emitting node has its own handler
	ctx.Host.Emit(n, kit.EvCall, func() { calls++ }, 0, 0)
	require.Equal(t, 2, calls)
	ctx.Key("", "s", kit.Ctrl)
	require.Equal(t, 3, calls)
}

func TestEventsEnableRawDelivery(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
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
	root := Column(StackOpts{})
	ctx := bind(root)
	calls := 0
	On(root, Handlers{Click: func() { calls++ }})
	ctx.Host.Emit(root, kit.EvClick, nil, 0, 0)
	require.Equal(t, 1, calls)
	Unbind(ctx)
	ctx.Host.Emit(root, kit.EvClick, nil, 0, 0)
	require.Equal(t, 1, calls)
	Bind(ctx)
	ctx.Host.Emit(root, kit.EvClick, nil, 0, 0)
	require.Equal(t, 2, calls)
}
